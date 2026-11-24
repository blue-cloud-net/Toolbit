package pki

import (
	"bytes"
	"context"
	"encoding/asn1"
	"encoding/base64"
	"encoding/pem"
	"strings"
	"testing"

	"github.com/blue-cloud-net/Toolbit/backend/internal/pkisvc"
	"github.com/blue-cloud-net/Toolbit/backend/internal/toolerr"
)

// selfSignedPair 生成一对自签证书与私钥（测试用）。
//
// 用工具层的 CertGen 而不是手写夹具：证书与私钥天然配对，
// 打包 PKCS#12 时不会因为「密钥不匹配」而失败。
func selfSignedPair(t *testing.T) (certPEM string, keyPEM string) {
	t.Helper()
	result, err := CertGen(context.Background(), &CertGenRequest{
		SignMode: pkisvc.SignModeSelf,
		Subject:  SubjectInput{CN: "toolbit.test"},
		Key:      KeyGenInput{Type: pkisvc.AlgEC, Curve: pkisvc.CurveP256},
	})
	if err != nil {
		t.Fatalf("签发自签证书失败：%v", err)
	}
	out := result.Data.(*CertGenResult)
	if out.CertPem == "" || out.PrivateKeyPem == "" {
		t.Fatal("自签证书或私钥为空")
	}
	return out.CertPem, out.PrivateKeyPem
}

// legacyPBEDER 构造一份「结构上带 legacy PBE 算法标识」的 DER。
//
// 它**不是**真正的 PKCS#12 容器，只用来验证判定路径：
// 容器结构里出现 legacy PBE 的 OID 时，必须报「不支持」，
// 而不是误报成「口令不正确」或「容器损坏」。
func legacyPBEDER(t *testing.T) []byte {
	t.Helper()
	// OID 1.2.840.113549.1.12.1.1（pbeWithSHA1And128BitRC4）的内容字节。
	der, err := asn1.Marshal(asn1.RawValue{
		Class: asn1.ClassUniversal,
		Tag:   asn1.TagOID,
		Bytes: []byte{0x2A, 0x86, 0x48, 0x86, 0xF7, 0x0D, 0x01, 0x0C, 0x01, 0x01},
	})
	if err != nil {
		t.Fatalf("构造 legacy OID 失败：%v", err)
	}
	return der
}

// --- p7b-pack ---

// TestP7BPackProducesRealDER 断言 p7b-pack 的二进制产物是**真实的 DER**。
//
// 前端据此走 base64 下载通道直接产出 .p7b 文件；
// 如果这里退化成文本形态，下载出来的文件无法被任何 PKCS#7 实现打开。
func TestP7BPackProducesRealDER(t *testing.T) {
	leaf := loadFixture(t, "leaf.crt.pem")
	ca := loadFixture(t, "ca.crt.pem")

	result, err := P7BPack(context.Background(), &P7BPackRequest{
		Certs: []PemBundle{
			{Data: leaf, Format: "pem"},
			{Data: ca, Format: "pem"},
		},
	})
	if err != nil {
		t.Fatalf("打包 PKCS#7 失败：%v", err)
	}
	out := result.Data.(*P7BOutput)

	der, err := base64.StdEncoding.DecodeString(out.DerBase64)
	if err != nil {
		t.Fatalf("derBase64 不是合法 base64：%v", err)
	}
	if len(der) == 0 {
		t.Fatal("derBase64 解出空内容")
	}
	if out.Length != len(der) {
		t.Errorf("length = %d，期望等于 DER 字节数 %d", out.Length, len(der))
	}

	// PEM 视图与 DER 视图必须是同一份字节。
	block, _ := pem.Decode([]byte(out.Pem))
	if block == nil {
		t.Fatal("PEM 视图解析失败")
	}
	if !bytes.Equal(block.Bytes, der) {
		t.Error("PEM 视图与 derBase64 不是同一份内容")
	}

	// DER 必须是可解析的 ASN.1 SEQUENCE，且真的含有证书正文。
	var root asn1.RawValue
	if _, err := asn1.Unmarshal(der, &root); err != nil {
		t.Fatalf("DER 不是合法 ASN.1：%v", err)
	}
	if root.Class != asn1.ClassUniversal || root.Tag != asn1.TagSequence {
		t.Errorf("DER 顶层不是 SEQUENCE：class=%d tag=%d", root.Class, root.Tag)
	}
	leafBlock, _ := pem.Decode([]byte(leaf))
	if leafBlock == nil {
		t.Fatal("叶子证书夹具不是 PEM")
	}
	if !bytes.Contains(der, leafBlock.Bytes) {
		t.Error("DER 里没有找到叶子证书正文")
	}
}

// TestP7BExtractReturnsPerCertPEM 断言每张证书都有独立 PEM。
//
// 前端据此为每张证书提供 cert-<i>.pem 下载。
func TestP7BExtractReturnsPerCertPEM(t *testing.T) {
	leaf := loadFixture(t, "leaf.crt.pem")
	ca := loadFixture(t, "ca.crt.pem")

	packed, err := P7BPack(context.Background(), &P7BPackRequest{
		Certs: []PemBundle{
			{Data: leaf, Format: "pem"},
			{Data: ca, Format: "pem"},
		},
	})
	if err != nil {
		t.Fatalf("打包 PKCS#7 失败：%v", err)
	}
	out := packed.Data.(*P7BOutput)

	extracted, err := P7BExtract(context.Background(), &P7BExtractRequest{
		Container: PemBundle{Data: out.DerBase64, Format: "base64"},
	})
	if err != nil {
		t.Fatalf("提取 PKCS#7 失败：%v", err)
	}
	res := extracted.Data.(*P7BExtractResult)
	if res.Count != 2 {
		t.Errorf("证书数 = %d，期望 2", res.Count)
	}
	if len(res.Pems) != res.Count {
		t.Fatalf("PEM 数 = %d，期望等于证书数 %d", len(res.Pems), res.Count)
	}
	if len(res.Certificates) != res.Count {
		t.Errorf("证书元信息数 = %d，期望 %d", len(res.Certificates), res.Count)
	}
	for i, item := range res.Pems {
		block, _ := pem.Decode([]byte(item))
		if block == nil {
			t.Fatalf("第 %d 张证书不是 PEM", i)
		}
		if block.Type != "CERTIFICATE" {
			t.Errorf("第 %d 张证书类型 = %s，期望 CERTIFICATE", i, block.Type)
		}
	}
}

// --- pfx-pack / pfx-parse ---

// TestPFXPackAndParseExposesCertPemAndCaPems 断言 pfx-parse 给出
// certPem 与 caPems[]：前端据此提供 cert.pem 与 chain.pem 下载。
func TestPFXPackAndParseExposesCertPemAndCaPems(t *testing.T) {
	certPEM, keyPEM := selfSignedPair(t)
	caPEM := loadFixture(t, "ca.crt.pem")

	packed, err := PFXPack(context.Background(), &PFXPackRequest{
		Cert: PemBundle{Data: certPEM, Format: "pem"},
		Key:  KeyInput{Data: keyPEM, Format: "pem"},
		CaCerts: []PemBundle{
			{Data: caPEM, Format: "pem"},
		},
		Passphrase: "toolbit-test",
	})
	if err != nil {
		t.Fatalf("打包 PKCS#12 失败：%v", err)
	}
	pfx := packed.Data.(*PFXOutput)
	if pfx.Encoding != "base64" {
		t.Errorf("encoding = %s，期望 base64", pfx.Encoding)
	}
	der, err := base64.StdEncoding.DecodeString(pfx.Base64)
	if err != nil {
		t.Fatalf("base64 不是合法 base64：%v", err)
	}
	if pfx.Length != len(der) {
		t.Errorf("length = %d，期望等于字节数 %d", pfx.Length, len(der))
	}

	parsed, err := PFXParse(context.Background(), &PFXParseRequest{
		Container: PemBundle{Data: pfx.Base64, Format: "base64"},
		Passphrase: "toolbit-test",
	})
	if err != nil {
		t.Fatalf("解析 PKCS#12 失败：%v", err)
	}
	res := parsed.Data.(*PFXParseResult)
	if !res.HasPrivateKey {
		t.Error("容器应含私钥")
	}
	if res.CertPem == "" {
		t.Fatal("certPem 为空")
	}
	block, _ := pem.Decode([]byte(res.CertPem))
	if block == nil || block.Type != "CERTIFICATE" {
		t.Error("certPem 不是证书 PEM")
	}
	if res.CaCount != 1 {
		t.Errorf("caCount = %d，期望 1", res.CaCount)
	}
	if len(res.CaPems) != res.CaCount {
		t.Fatalf("caPems 数 = %d，期望等于 caCount %d", len(res.CaPems), res.CaCount)
	}
	for i, item := range res.CaPems {
		caBlock, _ := pem.Decode([]byte(item))
		if caBlock == nil || caBlock.Type != "CERTIFICATE" {
			t.Errorf("第 %d 个 CA PEM 不是证书", i)
		}
	}
	if len(res.CaCertificates) != res.CaCount {
		t.Errorf("caCertificates 数 = %d，期望 %d", len(res.CaCertificates), res.CaCount)
	}
}

// TestPFXParseRejectsWrongPassphrase 断言口令错误与容器损坏分开报。
func TestPFXParseRejectsWrongPassphrase(t *testing.T) {
	certPEM, keyPEM := selfSignedPair(t)

	packed, err := PFXPack(context.Background(), &PFXPackRequest{
		Cert:       PemBundle{Data: certPEM, Format: "pem"},
		Key:        KeyInput{Data: keyPEM, Format: "pem"},
		Passphrase: "toolbit-test",
	})
	if err != nil {
		t.Fatalf("打包 PKCS#12 失败：%v", err)
	}
	pfx := packed.Data.(*PFXOutput)

	_, err = PFXParse(context.Background(), &PFXParseRequest{
		Container:  PemBundle{Data: pfx.Base64, Format: "base64"},
		Passphrase: "wrong-pass",
	})
	if got := codeOf(t, err); got != toolerr.CodePassphraseIncorrect {
		t.Errorf("错误码 = %s，期望 %s", got, toolerr.CodePassphraseIncorrect)
	}
}

// TestPFXPackRejectsMismatchedKey 断言私钥与证书不配对时被显式拒绝。
func TestPFXPackRejectsMismatchedKey(t *testing.T) {
	other := loadFixture(t, "leaf.crt.pem")

	_, err := PFXPack(context.Background(), &PFXPackRequest{
		Cert: PemBundle{Data: other, Format: "pem"},
		Key:  KeyInput{Data: generateKeyPEM(t), Format: "pem"},
	})
	if got := codeOf(t, err); got != toolerr.CodeKeyMismatch {
		t.Errorf("错误码 = %s，期望 %s", got, toolerr.CodeKeyMismatch)
	}
}

// generateKeyPEM 生成一把与任何夹具证书都不配对的私钥。
func generateKeyPEM(t *testing.T) string {
	t.Helper()
	pair, err := pkisvc.Generate(pkisvc.AlgEC, 0, pkisvc.CurveP256)
	if err != nil {
		t.Fatalf("生成密钥失败：%v", err)
	}
	defer func() { _ = pair.Close() }()
	pemBytes, err := pair.Private.MarshalPKCS8PEM()
	if err != nil {
		t.Fatalf("导出私钥失败：%v", err)
	}
	return string(pemBytes)
}

// --- pfx-change-password ---

// TestPFXChangePasswordRotatesPassphrase 断言改密后新口令可用、旧口令失效。
func TestPFXChangePasswordRotatesPassphrase(t *testing.T) {
	certPEM, keyPEM := selfSignedPair(t)

	packed, err := PFXPack(context.Background(), &PFXPackRequest{
		Cert:       PemBundle{Data: certPEM, Format: "pem"},
		Key:        KeyInput{Data: keyPEM, Format: "pem"},
		Passphrase: "old-pass",
	})
	if err != nil {
		t.Fatalf("打包 PKCS#12 失败：%v", err)
	}
	pfx := packed.Data.(*PFXOutput)

	changed, err := PFXChangePassword(context.Background(), &PFXChangePasswordRequest{
		Container:     PemBundle{Data: pfx.Base64, Format: "base64"},
		OldPassphrase: "old-pass",
		NewPassphrase: "new-pass",
	})
	if err != nil {
		t.Fatalf("修改口令失败：%v", err)
	}
	out := changed.Data.(*PFXOutput)
	if out.Base64 == pfx.Base64 {
		t.Error("改密后的容器与原容器相同")
	}

	if _, err := PFXParse(context.Background(), &PFXParseRequest{
		Container:  PemBundle{Data: out.Base64, Format: "base64"},
		Passphrase: "new-pass",
	}); err != nil {
		t.Fatalf("用新口令解析失败：%v", err)
	}

	_, err = PFXParse(context.Background(), &PFXParseRequest{
		Container:  PemBundle{Data: out.Base64, Format: "base64"},
		Passphrase: "old-pass",
	})
	if got := codeOf(t, err); got != toolerr.CodePassphraseIncorrect {
		t.Errorf("旧口令错误码 = %s，期望 %s", got, toolerr.CodePassphraseIncorrect)
	}
}

// TestPFXChangePasswordRequiresBothPassphrases 断言两个口令都必填。
func TestPFXChangePasswordRequiresBothPassphrases(t *testing.T) {
	_, err := PFXChangePassword(context.Background(), &PFXChangePasswordRequest{
		Container: PemBundle{Data: "MAM=", Format: "base64"},
	})
	if got := codeOf(t, err); got != toolerr.CodeMissingField {
		t.Errorf("错误码 = %s，期望 %s", got, toolerr.CodeMissingField)
	}
}

// TestPFXParseRejectsLegacyPBE 断言 legacy PBE 容器走「不支持」分支。
//
func TestPFXParseRejectsLegacyPBE(t *testing.T) {
	der := legacyPBEDER(t)
	_, err := PFXParse(context.Background(), &PFXParseRequest{
		Container:  PemBundle{Data: base64.StdEncoding.EncodeToString(der), Format: "der"},
		Passphrase: "whatever",
	})
	if got := codeOf(t, err); got != toolerr.CodeUnsupportedPKCS12Legacy {
		t.Errorf("错误码 = %s，期望 %s",
			got, toolerr.CodeUnsupportedPKCS12Legacy)
	}
}

// TestPFXChangePasswordRejectsLegacyPBE 断言 legacy PBE 容器改密同样被拒。
//
// 与 pfx-parse 用同一个判定入口：legacy 容器即使用对口令也读不出来，
// 必须与「口令不正确」区分开。
func TestPFXChangePasswordRejectsLegacyPBE(t *testing.T) {
	der := legacyPBEDER(t)
	_, err := PFXChangePassword(context.Background(), &PFXChangePasswordRequest{
		Container:     PemBundle{Data: base64.StdEncoding.EncodeToString(der), Format: "der"},
		OldPassphrase: "old-pass",
		NewPassphrase: "new-pass",
	})
	if got := codeOf(t, err); got != toolerr.CodeUnsupportedPKCS12Legacy {
		t.Errorf("错误码 = %s，期望 %s",
			got, toolerr.CodeUnsupportedPKCS12Legacy)
	}
}

// TestLegacyPBEFormatMarkerIsNotEchoed 断言 legacy 标识只出现在错误参数里，
// 且不会被当成用户输入回显到对外文案。
func TestLegacyPBEFormatMarkerIsNotEchoed(t *testing.T) {
	der := legacyPBEDER(t)
	encoded := base64.StdEncoding.EncodeToString(der)
	_, err := PFXParse(context.Background(), &PFXParseRequest{
		Container:  PemBundle{Data: encoded, Format: "der"},
		Passphrase: "whatever",
	})
	if err == nil {
		t.Fatal("期望有错误")
	}
	toolErr := toolerr.From(err)
	if toolErr.Code != toolerr.CodeUnsupportedPKCS12Legacy {
		t.Errorf("错误码 = %s，期望 %s", toolErr.Code, toolerr.CodeUnsupportedPKCS12Legacy)
	}
	message := toolerr.Message(toolErr.Code)
	if strings.Contains(message, encoded) || strings.Contains(message, "whatever") {
		t.Error("错误文案回显了用户输入")
	}
}
