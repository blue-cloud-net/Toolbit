package tlssvc

import (
	"context"
	"net"
	"testing"
	"time"

	"github.com/blue-cloud-net/tongsuo-go/asym"
	"github.com/blue-cloud-net/tongsuo-go/meta"
	tsX509 "github.com/blue-cloud-net/tongsuo-go/x509"
)

// sm2Pair 是一对 SM2 密钥与自签证书。
type sm2Pair struct {
	// certPEM 是证书的 PEM。
	certPEM []byte
	// keyPEM 是私钥的 PEM。
	keyPEM []byte
}

// newSM2Pair 生成一张指定用途的 SM2 自签证书与私钥。
//
// usage 走 OpenSSL 的 KeyUsage 语法（如 `critical,digitalSignature`）。
// NTLS 对两张证书的用途有硬性要求：签名证书必须 digitalSignature，
// 加密证书必须 keyEncipherment / dataEncipherment / keyAgreement。
func newSM2Pair(t *testing.T, cn, usage string) sm2Pair {
	t.Helper()

	priv, err := asym.GenerateSM2()
	if err != nil {
		t.Fatalf("生成 SM2 密钥失败：%v", err)
	}
	defer func() { _ = asym.Close(priv) }()

	subject := tsX509.NewName().Add("CN", cn)
	cert := tsX509.NewCertificate()
	if err := cert.SetVersion(2); err != nil {
		t.Fatalf("设置版本失败：%v", err)
	}
	if err := cert.SetSerial(1); err != nil {
		t.Fatalf("设置序列号失败：%v", err)
	}
	if err := cert.SetIssuer(subject); err != nil {
		t.Fatalf("设置签发者失败：%v", err)
	}
	if err := cert.SetSubject(subject); err != nil {
		t.Fatalf("设置主体失败：%v", err)
	}
	now := time.Now()
	if err := cert.SetValidity(now.Add(-time.Hour), now.Add(365*24*time.Hour)); err != nil {
		t.Fatalf("设置有效期失败：%v", err)
	}
	if err := cert.SetPublicKey(priv.Public()); err != nil {
		t.Fatalf("设置公钥失败：%v", err)
	}
	if err := cert.AddBasicConstraints(true); err != nil {
		t.Fatalf("添加基本约束失败：%v", err)
	}
	if err := cert.AddKeyUsage(usage); err != nil {
		t.Fatalf("添加密钥用途失败：%v", err)
	}
	if err := cert.Sign(priv); err != nil {
		t.Fatalf("签名失败：%v", err)
	}
	defer func() { _ = cert.Close() }()

	certPEM, err := cert.MarshalPEM()
	if err != nil {
		t.Fatalf("导出证书失败：%v", err)
	}
	keyPEM, err := asym.MarshalPKCS8(priv, meta.FormatPEM, nil)
	if err != nil {
		t.Fatalf("导出私钥失败：%v", err)
	}
	return sm2Pair{certPEM: certPEM, keyPEM: keyPEM}
}

// startNTLSServer 起一个本地 NTLS（国密双证书）服务端。
func startNTLSServer(t *testing.T) (string, func()) {
	t.Helper()

	sign := newSM2Pair(t, "sign.toolbit.test", "critical,digitalSignature")
	enc := newSM2Pair(t, "enc.toolbit.test", "critical,keyEncipherment,dataEncipherment,keyAgreement")

	raw, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("监听失败：%v", err)
	}

	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = Serve(raw, ServerOptions{
			Mode:        ModeNTLS,
			SignCertPEM: sign.certPEM,
			SignKeyPEM:  sign.keyPEM,
			EncCertPEM:  enc.certPEM,
			EncKeyPEM:   enc.keyPEM,
		})
	}()

	stop := func() {
		_ = raw.Close()
		<-done
	}
	return raw.Addr().String(), stop
}

// startRFC8998Server 起一个本地 RFC 8998（国密 TLS 1.3 严格模式）服务端。
func startRFC8998Server(t *testing.T) (string, func()) {
	t.Helper()

	pair := newSM2Pair(t, "rfc8998.toolbit.test", "critical,digitalSignature")

	raw, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("监听失败：%v", err)
	}

	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = Serve(raw, ServerOptions{
			Mode:    ModeRFC8998,
			CertPEM: pair.certPEM,
			KeyPEM:  pair.keyPEM,
		})
	}()

	stop := func() {
		_ = raw.Close()
		<-done
	}
	return raw.Addr().String(), stop
}

// TestHandshakeNTLSReportsDualCertificates 断言 NTLS 握手能拿到签名链与加密链。
func TestHandshakeNTLSReportsDualCertificates(t *testing.T) {
	if len(EnumerateSuites(VersionNTLS)) == 0 {
		t.Skip("本机构建未启用 NTLS 套件")
	}

	addr, stop := startNTLSServer(t)
	defer stop()

	session, err := dial(t, addr, Options{ServerName: "localhost", Mode: ModeNTLS})
	if err != nil {
		t.Fatalf("NTLS 握手失败：%v", err)
	}
	defer func() { _ = session.Close() }()

	state := session.State()
	if !state.NTLS {
		t.Error("快照未标记 NTLS")
	}
	if state.Protocol != "NTLS" {
		t.Errorf("协议名 = %q，期望 %q", state.Protocol, "NTLS")
	}
	if state.Version != VersionNTLS {
		t.Errorf("版本 = %d，期望 %d", state.Version, VersionNTLS)
	}
	if state.VersionName != "NTLS1.1" {
		t.Errorf("版本名 = %q，期望 %q", state.VersionName, "NTLS1.1")
	}
	if len(state.PeerCertificates) == 0 {
		t.Fatal("未取到 NTLS 签名证书链")
	}
	if len(state.PeerEncCertificates) == 0 {
		t.Fatal("未取到 NTLS 加密证书链")
	}
	if string(state.PeerCertificates[0]) == string(state.PeerEncCertificates[0]) {
		t.Error("签名叶证书与加密叶证书不应相同")
	}
	if state.CipherName == "" {
		t.Error("套件名为空")
	}
}

// TestHandshakeRFC8998NegotiatesSM4 断言 RFC 8998 严格模式协商出 TLS 1.3 与 SM4 套件。
func TestHandshakeRFC8998NegotiatesSM4(t *testing.T) {
	if !HasSuite("TLS_SM4_GCM_SM3") && !HasSuite("TLS_SM4_CCM_SM3") {
		t.Skip("本机构建未启用 RFC 8998 的 SM4 套件")
	}

	addr, stop := startRFC8998Server(t)
	defer stop()

	session, err := dial(t, addr, Options{ServerName: "localhost", Mode: ModeRFC8998})
	if err != nil {
		t.Fatalf("RFC 8998 握手失败：%v", err)
	}
	defer func() { _ = session.Close() }()

	state := session.State()
	if state.Protocol != "RFC8998" {
		t.Errorf("协议名 = %q，期望 %q", state.Protocol, "RFC8998")
	}
	if state.Version != VersionTLS13 {
		t.Errorf("版本 = %d，期望 TLS 1.3（%d）", state.Version, VersionTLS13)
	}
	if state.CipherName != "TLS_SM4_GCM_SM3" && state.CipherName != "TLS_SM4_CCM_SM3" {
		t.Errorf("套件 = %q，期望 SM4 套件", state.CipherName)
	}
	if len(state.PeerCertificates) == 0 {
		t.Error("未取到对端证书")
	}
	if len(state.PeerEncCertificates) != 0 {
		t.Error("非 NTLS 连接不应有加密证书链")
	}
}

// TestHandshakeTLSHasNoEncryptionChain 断言普通 TLS 连接不带加密证书链。
func TestHandshakeTLSHasNoEncryptionChain(t *testing.T) {
	addr, stop := startServer(t, VersionTLS12)
	defer stop()

	session, err := dial(t, addr, Options{ServerName: "localhost"})
	if err != nil {
		t.Fatalf("握手失败：%v", err)
	}
	defer func() { _ = session.Close() }()

	state := session.State()
	if state.NTLS {
		t.Error("普通 TLS 连接不应标记 NTLS")
	}
	if state.Protocol != "TLS" {
		t.Errorf("协议名 = %q，期望 %q", state.Protocol, "TLS")
	}
	if len(state.PeerEncCertificates) != 0 {
		t.Error("普通 TLS 连接不应有加密证书链")
	}
}

// TestModeString 断言模式名的展示形态。
func TestModeString(t *testing.T) {
	cases := map[Mode]string{
		ModeTLS:     "TLS",
		ModeNTLS:    "NTLS",
		ModeRFC8998: "RFC8998",
		Mode(0xff):  "TLS",
	}
	for mode, want := range cases {
		if got := mode.String(); got != want {
			t.Errorf("模式 %d 名称 = %q，期望 %q", mode, got, want)
		}
	}
}
