package network

import (
	"context"
	"net"
	"testing"
	"time"

	"github.com/blue-cloud-net/Toolbit/backend/internal/netguard"
	"github.com/blue-cloud-net/Toolbit/backend/internal/pkisvc"
	"github.com/blue-cloud-net/Toolbit/backend/internal/tlssvc"
)

// algServer 在回环上起一个使用指定算法证书的 TLS 服务端。
//
// 返回监听地址、端口与关停函数。私钥在测试内生成，**不**落盘。
func algServer(t *testing.T, alg string) (string, int, func()) {
	t.Helper()

	bits, curve := 0, "P-256"
	if alg == "RSA" {
		bits, curve = 2048, ""
	}
	pair, err := pkisvc.Generate(alg, bits, curve)
	if err != nil {
		t.Fatalf("生成 %s 密钥失败：%v", alg, err)
	}

	serial, err := pkisvc.RandomSerial()
	if err != nil {
		t.Fatalf("生成序列号失败：%v", err)
	}
	cert, err := pkisvc.IssueCertificate(pkisvc.CertIssueOptions{
		Subject: []pkisvc.NameEntryInfo{
			{Field: "C", Value: "CN"},
			{Field: "O", Value: "Toolbit Test"},
			{Field: "CN", Value: "localhost"},
		},
		Serial:           serial,
		NotBefore:        time.Now().Add(-time.Hour),
		NotAfter:         time.Now().Add(30 * 24 * time.Hour),
		SAN:              []string{"DNS:localhost", "IP:127.0.0.1"},
		KeyUsage:         []string{"digitalSignature", "keyEncipherment"},
		ExtendedKeyUsage: []string{"serverAuth"},
		AutoKeyID:        true,
	}, pair.Public, pair.Private, nil)
	if err != nil {
		t.Fatalf("签发证书失败：%v", err)
	}

	certPEM, err := cert.MarshalPEM()
	if err != nil {
		t.Fatalf("导出证书失败：%v", err)
	}
	keyPEM, err := pair.Private.MarshalPKCS8PEM()
	if err != nil {
		t.Fatalf("导出私钥失败：%v", err)
	}

	raw, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("监听失败：%v", err)
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = tlssvc.Serve(raw, tlssvc.ServerOptions{
			CertPEM:    certPEM,
			KeyPEM:     keyPEM,
			MinVersion: tlssvc.VersionTLS12,
		})
	}()

	stopped := false
	cleanup := func() {
		if stopped {
			return
		}
		stopped = true
		_ = raw.Close()
		<-done
		_ = cert.Close()
		_ = pair.Close()
	}

	addr := raw.Addr().(*net.TCPAddr)
	return addr.IP.String(), addr.Port, cleanup
}

// TestProbeCredentialsSelectsMatchingAlgorithm 断言画像按算法挑证书。
//
// 服务端只有 ECC 证书：ECDSA 画像必须成功，RSA 画像必须失败。
func TestProbeCredentialsSelectsMatchingAlgorithm(t *testing.T) {
	host, port, cleanup := algServer(t, "EC")
	defer cleanup()

	guard := newScanGuard(t, port)
	sets, outcomes, err := ProbeCredentials(context.Background(), guard, CredentialProbeOptions{
		Host:      host,
		Port:      port,
		SNI:       "localhost",
		Probes:    []string{ProbeTLSRSA, ProbeTLSECDSA},
		TimeoutMs: 5000,
	})
	if err != nil {
		t.Fatalf("探测失败：%v", err)
	}

	byID := map[string]ProbeOutcome{}
	for _, outcome := range outcomes {
		byID[outcome.Id] = outcome
	}
	if byID[ProbeTLSECDSA].Supported != true {
		t.Errorf("ECDSA 画像应成功：%+v", byID[ProbeTLSECDSA])
	}
	if byID[ProbeTLSRSA].Supported != false {
		t.Errorf("RSA 画像应失败（服务端无 RSA 证书）：%+v", byID[ProbeTLSRSA])
	}

	if len(sets) != 1 || sets[0].Id != ProbeTLSECDSA {
		t.Fatalf("应只返回 ECDSA 一条链，实际 %+v", sets)
	}
	chain := sets[0]
	if chain.Role != RoleLeaf {
		t.Errorf("角色 = %q，期望 %q", chain.Role, RoleLeaf)
	}
	if chain.Chain == nil || chain.Chain.Count != 1 {
		t.Fatalf("链长 = %+v，期望 1", chain.Chain)
	}
	if chain.Certificate.Subject == "" {
		t.Error("主体为空")
	}
	if chain.ChainPem == "" {
		t.Error("PEM 为空")
	}
}

// TestProbeCredentialsAllProfiles 断言默认探测覆盖全部画像。
func TestProbeCredentialsAllProfiles(t *testing.T) {
	host, port, cleanup := algServer(t, "EC")
	defer cleanup()

	guard := newScanGuard(t, port)
	sets, outcomes, err := ProbeCredentials(context.Background(), guard, CredentialProbeOptions{
		Host:      host,
		Port:      port,
		SNI:       "localhost",
		TimeoutMs: 5000,
	})
	if err != nil {
		t.Fatalf("探测失败：%v", err)
	}
	if len(outcomes) != len(ProbeIDs()) {
		t.Errorf("结论数 = %d，期望 %d", len(outcomes), len(ProbeIDs()))
	}
	for _, outcome := range outcomes {
		if outcome.Id == "" {
			t.Error("结论缺少画像标识")
		}
		if !outcome.Supported && outcome.Reason == "" {
			t.Errorf("失败的画像缺少归因：%+v", outcome)
		}
	}
	// 单证书站点：基线画像与算法画像命中同一张叶证书，去重后只留一份，
	// 且保留更具体的算法画像标识。
	if len(sets) != 1 {
		t.Fatalf("单证书站点应只返回一个凭据集，实际 %d：%+v", len(sets), sets)
	}
	if sets[0].Id != ProbeTLSECDSA {
		t.Errorf("凭据集标识 = %q，期望 %q", sets[0].Id, ProbeTLSECDSA)
	}
}

// TestProbeCredentialsDeduplicatesByLeaf 断言不同画像命中同一张叶证书时只留一份。
func TestProbeCredentialsDeduplicatesByLeaf(t *testing.T) {
	host, port, cleanup := algServer(t, "EC")
	defer cleanup()

	guard := newScanGuard(t, port)
	sets, _, err := ProbeCredentials(context.Background(), guard, CredentialProbeOptions{
		Host:      host,
		Port:      port,
		SNI:       "localhost",
		Probes:    []string{ProbeTLSDefault, ProbeTLSECDSA},
		TimeoutMs: 5000,
	})
	if err != nil {
		t.Fatalf("探测失败：%v", err)
	}
	if len(sets) != 1 {
		t.Fatalf("应去重为一个凭据集，实际 %d：%+v", len(sets), sets)
	}
	if sets[0].Id != ProbeTLSECDSA {
		t.Errorf("应保留更具体的画像标识，实际 %q", sets[0].Id)
	}
}

// TestValidateProbeIDs 断言画像标识校验。
func TestValidateProbeIDs(t *testing.T) {
	ids, err := ValidateProbeIDs(nil)
	if err != nil {
		t.Fatalf("空集合应当合法：%v", err)
	}
	if len(ids) != len(ProbeIDs()) {
		t.Errorf("空集合应展开为全部画像，实际 %d", len(ids))
	}

	ids, err = ValidateProbeIDs([]string{ProbeNTLS, ProbeNTLS})
	if err != nil {
		t.Fatalf("重复标识应当合法：%v", err)
	}
	if len(ids) != 1 {
		t.Errorf("重复标识应去重，实际 %d", len(ids))
	}

	if _, err := ValidateProbeIDs([]string{"no-such-probe"}); err == nil {
		t.Error("未知标识应当被拒绝")
	}
}

// TestProbeCredentialsRejectsUnknownProbe 断言未知画像标识返回 INVALID_FIELD。
func TestProbeCredentialsRejectsUnknownProbe(t *testing.T) {
	guard := netguard.New(netguard.Config{Enabled: true})
	_, _, err := ProbeCredentials(context.Background(), guard, CredentialProbeOptions{
		Host:   "127.0.0.1",
		Probes: []string{"no-such-probe"},
	})
	if err == nil {
		t.Fatal("期望校验失败")
	}
}
