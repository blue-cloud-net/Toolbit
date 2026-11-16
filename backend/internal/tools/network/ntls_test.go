package network

import (
	"context"
	"net"
	"testing"
	"time"

	"github.com/blue-cloud-net/Toolbit/backend/internal/pkisvc"
	"github.com/blue-cloud-net/Toolbit/backend/internal/tlssvc"
)

// sm2Credential 是 SM2 密钥与自签证书。
type sm2Credential struct {
	// certPEM 是证书的 PEM。
	certPEM []byte
	// keyPEM 是私钥的 PEM。
	keyPEM []byte
}

// newSM2Credential 生成一张指定用途的 SM2 自签证书与私钥。
//
// NTLS 对两张证书的用途有硬性要求：签名证书必须 digitalSignature，
// 加密证书必须 keyEncipherment / dataEncipherment / keyAgreement。
func newSM2Credential(t *testing.T, cn string, keyUsage []string) sm2Credential {
	t.Helper()

	pair, err := pkisvc.Generate("SM2", 0, "")
	if err != nil {
		t.Fatalf("生成 SM2 密钥失败：%v", err)
	}
	serial, err := pkisvc.RandomSerial()
	if err != nil {
		t.Fatalf("生成序列号失败：%v", err)
	}
	cert, err := pkisvc.IssueCertificate(pkisvc.CertIssueOptions{
		Subject: []pkisvc.NameEntryInfo{
			{Field: "C", Value: "CN"},
			{Field: "O", Value: "Toolbit Test"},
			{Field: "CN", Value: cn},
		},
		Serial:           serial,
		NotBefore:        time.Now().Add(-time.Hour),
		NotAfter:         time.Now().Add(30 * 24 * time.Hour),
		SAN:              []string{"DNS:" + cn},
		KeyUsage:         keyUsage,
		ExtendedKeyUsage: []string{"serverAuth"},
		AutoKeyID:        true,
	}, pair.Public, pair.Private, nil)
	if err != nil {
		t.Fatalf("签发证书失败：%v", err)
	}
	defer func() { _ = cert.Close() }()

	certPEM, err := cert.MarshalPEM()
	if err != nil {
		t.Fatalf("导出证书失败：%v", err)
	}
	keyPEM, err := pair.Private.MarshalPKCS8PEM()
	if err != nil {
		t.Fatalf("导出私钥失败：%v", err)
	}
	return sm2Credential{certPEM: certPEM, keyPEM: keyPEM}
}

// startNTLSServer 在回环上起一个 NTLS（国密双证书）服务端。
//
// 返回监听地址、端口与关停函数。
func startNTLSServer(t *testing.T) (string, int, func()) {
	t.Helper()

	sign := newSM2Credential(t, "sign.ntls.test", []string{"digitalSignature"})
	enc := newSM2Credential(t, "enc.ntls.test", []string{"keyEncipherment", "dataEncipherment", "keyAgreement"})

	raw, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("监听失败：%v", err)
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = tlssvc.Serve(raw, tlssvc.ServerOptions{
			Mode:        tlssvc.ModeNTLS,
			SignCertPEM: sign.certPEM,
			SignKeyPEM:  sign.keyPEM,
			EncCertPEM:  enc.certPEM,
			EncKeyPEM:   enc.keyPEM,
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
	}

	addr := raw.Addr().(*net.TCPAddr)
	return addr.IP.String(), addr.Port, cleanup
}

// TestProbeCredentialsFetchesNTLSDualCertificates 断言 NTLS 站点的双证书被抓回。
//
// 这是「国密双证书抓取」的端到端回归：客户端走 NTLS 协议，
// 服务端发出签名证书与加密证书两条链，工具必须**分别**取回并归位。
func TestProbeCredentialsFetchesNTLSDualCertificates(t *testing.T) {
	if len(tlssvc.EnumerateSuites(tlssvc.VersionNTLS)) == 0 {
		t.Skip("本机构建未启用 NTLS 套件")
	}

	host, port, cleanup := startNTLSServer(t)
	defer cleanup()

	guard := newScanGuard(t, port)
	sets, outcomes, err := ProbeCredentials(context.Background(), guard, CredentialProbeOptions{
		Host:      host,
		Port:      port,
		SNI:       "sign.ntls.test",
		Probes:    []string{ProbeNTLS},
		TimeoutMs: 8000,
	})
	if err != nil {
		t.Fatalf("探测失败：%v", err)
	}

	byID := map[string]ProbeOutcome{}
	for _, outcome := range outcomes {
		byID[outcome.Id] = outcome
	}
	if !byID[ProbeNTLS].Supported {
		t.Fatalf("NTLS 画像应成功：%+v", byID[ProbeNTLS])
	}
	if byID[ProbeNTLS].Protocol != "NTLS" {
		t.Errorf("协议名 = %q，期望 %q", byID[ProbeNTLS].Protocol, "NTLS")
	}
	if byID[ProbeNTLS].Version != "NTLS1.1" {
		t.Errorf("版本 = %q，期望 %q", byID[ProbeNTLS].Version, "NTLS1.1")
	}

	if len(sets) != 2 {
		t.Fatalf("应返回两条链（签名 + 加密），实际 %d", len(sets))
	}
	roles := map[string]bool{}
	for _, chain := range sets {
		roles[chain.Role] = true
	}
	if !roles[RoleSign] || !roles[RoleEnc] {
		t.Errorf("角色应含 sign 与 enc，实际 %v", roles)
	}
	for _, chain := range sets {
		if chain.Chain == nil || chain.Chain.Count == 0 {
			t.Errorf("角色 %s 的链为空", chain.Role)
		}
		if chain.ChainPem == "" {
			t.Errorf("角色 %s 的 PEM 为空", chain.Role)
		}
	}
}

// TestChainFetchFetchesNTLSDualCertificates 断言 cert-chain-fetch 能取到 NTLS 双证书。
func TestChainFetchFetchesNTLSDualCertificates(t *testing.T) {
	if len(tlssvc.EnumerateSuites(tlssvc.VersionNTLS)) == 0 {
		t.Skip("本机构建未启用 NTLS 套件")
	}

	host, port, cleanup := startNTLSServer(t)
	defer cleanup()

	guard := newScanGuard(t, port)
	result, err := ChainFetch(context.Background(), guard, &ChainFetchRequest{
		Host:       host,
		Port:       port,
		ServerName: "sign.ntls.test",
		Probes:     []string{ProbeNTLS},
		TimeoutMs:  8000,
	})
	if err != nil {
		t.Fatalf("抓取失败：%v", err)
	}

	fetch, ok := result.Data.(ChainFetchResult)
	if !ok {
		t.Fatalf("响应类型 = %T", result.Data)
	}
	if len(fetch.Chains) != 2 {
		t.Fatalf("链数 = %d，期望 2", len(fetch.Chains))
	}
	// 兼容字段指向首条链。
	if fetch.ChainPem == "" {
		t.Error("兼容字段 chainPem 为空")
	}
	if fetch.ChainSummary.Count == 0 {
		t.Error("兼容字段 chainSummary 为空")
	}
}

// startRFC8998Server 在回环上起一个 RFC 8998（国密 TLS 1.3 严格模式）服务端。
func startRFC8998Server(t *testing.T) (string, int, func()) {
	t.Helper()

	cred := newSM2Credential(t, "rfc8998.test", []string{"digitalSignature"})

	raw, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("监听失败：%v", err)
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = tlssvc.Serve(raw, tlssvc.ServerOptions{
			Mode:    tlssvc.ModeRFC8998,
			CertPEM: cred.certPEM,
			KeyPEM:  cred.keyPEM,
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
	}

	addr := raw.Addr().(*net.TCPAddr)
	return addr.IP.String(), addr.Port, cleanup
}

// TestProbeCredentialsFetchesRFC8998Certificate 断言国密 TLS 1.3 严格模式可用。
func TestProbeCredentialsFetchesRFC8998Certificate(t *testing.T) {
	if !tlssvc.HasSuite("TLS_SM4_GCM_SM3") && !tlssvc.HasSuite("TLS_SM4_CCM_SM3") {
		t.Skip("本机构建未启用 RFC 8998 的 SM4 套件")
	}

	host, port, cleanup := startRFC8998Server(t)
	defer cleanup()

	guard := newScanGuard(t, port)
	sets, outcomes, err := ProbeCredentials(context.Background(), guard, CredentialProbeOptions{
		Host:      host,
		Port:      port,
		SNI:       "rfc8998.test",
		Probes:    []string{ProbeRFC8998},
		TimeoutMs: 8000,
	})
	if err != nil {
		t.Fatalf("探测失败：%v", err)
	}

	byID := map[string]ProbeOutcome{}
	for _, outcome := range outcomes {
		byID[outcome.Id] = outcome
	}
	if !byID[ProbeRFC8998].Supported {
		t.Fatalf("RFC 8998 画像应成功：%+v", byID[ProbeRFC8998])
	}
	if byID[ProbeRFC8998].Protocol != "RFC8998" {
		t.Errorf("协议名 = %q，期望 %q", byID[ProbeRFC8998].Protocol, "RFC8998")
	}
	if byID[ProbeRFC8998].Version != "TLS1.3" {
		t.Errorf("版本 = %q，期望 TLS1.3", byID[ProbeRFC8998].Version)
	}
	if cipher := byID[ProbeRFC8998].Cipher; cipher != "TLS_SM4_GCM_SM3" && cipher != "TLS_SM4_CCM_SM3" {
		t.Errorf("套件 = %q，期望 SM4 套件", cipher)
	}

	if len(sets) != 1 {
		t.Fatalf("应返回一条链，实际 %d", len(sets))
	}
	if sets[0].Role != RoleLeaf {
		t.Errorf("角色 = %q，期望 %q", sets[0].Role, RoleLeaf)
	}
}
