package pki

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/blue-cloud-net/Toolbit/backend/internal/pkicli"
	"github.com/blue-cloud-net/Toolbit/backend/internal/pkisvc"
	"github.com/blue-cloud-net/Toolbit/backend/internal/toolerr"
)

// 夹具目录：测试用的证书链、CSR 与 CRL。
//
// 这些材料由 `openssl` **一次性生成**，仅用于本仓库的测试，
// **不是**任何真实系统的密钥或证书（见 AGENTS.md §5）。
const fixtureDir = "../../../testdata/fixtures/pki"

// loadFixture 读取一份夹具文件。
func loadFixture(t *testing.T, name string) string {
	t.Helper()
	path := filepath.Join(fixtureDir, name)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("读取夹具失败：%v", err)
	}
	return string(data)
}

// loadFixtureBase64 读取一份**二进制**夹具并返回 base64 文本。
func loadFixtureBase64(t *testing.T, name string) string {
	t.Helper()
	path := filepath.Join(fixtureDir, name)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("读取夹具失败：%v", err)
	}
	return base64.StdEncoding.EncodeToString(data)
}

// codeOf 取出错误码。
func codeOf(t *testing.T, err error) toolerr.Code {
	t.Helper()
	if err == nil {
		t.Fatal("期望有错误，实际为 nil")
	}
	var toolErr *toolerr.Error
	if !errors.As(err, &toolErr) {
		t.Fatalf("错误不是 toolerr.Error：%v", err)
	}
	return toolErr.Code
}

// hasWarning 报告警告列表里是否含有指定警告码。
func hasWarning(warnings []toolerr.Warning, code toolerr.WarningCode) bool {
	for _, w := range warnings {
		if w.Code == code {
			return true
		}
	}
	return false
}

// testCLI 返回可用的命令行调用器。
//
// 环境里没有 Tongsuo 命令行工具时**跳过**用例（而不是失败）：
// CI 与开发者本机不一定装了它。
func testCLI(t *testing.T) *pkicli.CLI {
	t.Helper()
	for _, path := range []string{
		os.Getenv("TOOLBIT_OPENSSL_BIN"),
		"/opt/tongsuo/bin/openssl",
		"/opt/tongsuo-master/bin/openssl",
	} {
		if path == "" {
			continue
		}
		cli := pkicli.New(path)
		if cli.Available() {
			return cli
		}
	}
	t.Skip("环境里没有 Tongsuo 命令行工具")
	return nil
}

func TestCertParse(t *testing.T) {
	res, err := CertParse(context.Background(), nil, &CertParseRequest{
		Input: PemBundle{Data: loadFixture(t, "leaf.crt.pem"), Format: "pem"},
	})
	if err != nil {
		t.Fatalf("CertParse 失败：%v", err)
	}
	data, ok := res.Data.(*CertParseResult)
	if !ok {
		t.Fatalf("响应类型异常：%T", res.Data)
	}
	if !strings.Contains(data.Certificate.SubjectText, "leaf.example.com") {
		t.Errorf("主体 = %q，期望包含 leaf.example.com", data.Certificate.SubjectText)
	}
	if data.Certificate.PublicKey.Algorithm != "RSA" {
		t.Errorf("算法 = %q，期望 RSA", data.Certificate.PublicKey.Algorithm)
	}
	if data.Certificate.PublicKey.Bits != 2048 {
		t.Errorf("位数 = %d，期望 2048", data.Certificate.PublicKey.Bits)
	}
	if data.Validity.Status != "valid" {
		t.Errorf("有效性 = %q，期望 valid", data.Validity.Status)
	}
	if data.SelfSigned {
		t.Error("SelfSigned = true，期望 false")
	}
	if len(data.Fingerprints) != 1 {
		t.Fatalf("指纹数量 = %d，期望 1（默认只算 SHA-256）", len(data.Fingerprints))
	}
	if data.Fingerprints[0].Algorithm != "sha256" {
		t.Errorf("指纹算法 = %q，期望 sha256", data.Fingerprints[0].Algorithm)
	}
	if data.RawDerBase64 == "" {
		t.Error("RawDerBase64 为空")
	}
	if !strings.HasPrefix(data.Pem, "-----BEGIN CERTIFICATE-----") {
		t.Errorf("Pem = %q，期望证书 PEM", data.Pem)
	}
	if data.PublicKey == nil {
		t.Fatal("PublicKey 为空")
	}
	if data.PublicKey.Algorithm != "RSA" {
		t.Errorf("公钥算法 = %q，期望 RSA", data.PublicKey.Algorithm)
	}
	if data.PublicKey.Modulus == "" {
		t.Error("公钥模数为空")
	}
	// 本用例传入 nil CLI：文本视图降级为空串（并给出 CLI_UNAVAILABLE 警告）。
	if data.TextView != "" {
		t.Errorf("CLI 不可用时 TextView 应为空串，实际 %q", data.TextView)
	}
	if !hasWarning(res.Warnings, toolerr.WarnCLIAvailable) {
		t.Errorf("缺少 CLI_UNAVAILABLE 警告：%v", res.Warnings)
	}
	sanFound := false
	for _, ext := range data.Certificate.Extensions {
		if ext.OID == "2.5.29.17" {
			sanFound = true
			if !strings.Contains(ext.Text, "DNS:leaf.example.com") {
				t.Errorf("SAN 扩展文本 = %q，期望包含 DNS:leaf.example.com", ext.Text)
			}
		}
	}
	if !sanFound {
		t.Error("扩展列表缺少 subjectAltName")
	}
}

func TestCertParseAllFingerprintAlgorithms(t *testing.T) {
	res, err := CertParse(context.Background(), nil, &CertParseRequest{
		Input:        PemBundle{Data: loadFixture(t, "leaf.crt.pem"), Format: "pem"},
		Fingerprints: []string{"md5", "sha1", "sha256", "sha384", "sha512", "sm3"},
	})
	if err != nil {
		t.Fatalf("CertParse 失败：%v", err)
	}
	data := res.Data.(*CertParseResult)
	if len(data.Fingerprints) != 6 {
		t.Fatalf("指纹数量 = %d，期望 6", len(data.Fingerprints))
	}
	for i, want := range []string{"md5", "sha1", "sha256", "sha384", "sha512", "sm3"} {
		if data.Fingerprints[i].Algorithm != want {
			t.Errorf("第 %d 个算法 = %q，期望 %q", i, data.Fingerprints[i].Algorithm, want)
		}
	}
}

func TestCertParseRejectsUnknownFingerprint(t *testing.T) {
	_, err := CertParse(context.Background(), nil, &CertParseRequest{
		Input:        PemBundle{Data: loadFixture(t, "leaf.crt.pem"), Format: "pem"},
		Fingerprints: []string{"sha999"},
	})
	if got := codeOf(t, err); got != toolerr.CodeUnsupportedAlgorithm {
		t.Errorf("错误码 = %s，期望 %s", got, toolerr.CodeUnsupportedAlgorithm)
	}
}

// TestCertParseEmptyExtensionsAreNull 锁定「无该扩展 → null」的契约口径。
//
// 上游 tongsuo-go 在扩展缺失时返回 nil，DTO 原样透传 ⇒ JSON 里是 `null`
// 而不是 `[]`。前端类型已同步声明为可空（见 frontend/src/types/certificate.ts），
// 这里用测试把口径钉死，避免有人「顺手」改成 []。
func TestCertParseEmptyExtensionsAreNull(t *testing.T) {
	res, err := CertParse(context.Background(), nil, &CertParseRequest{
		Input: PemBundle{Data: loadFixture(t, "ca.crt.pem"), Format: "pem"},
	})
	if err != nil {
		t.Fatalf("CertParse 失败：%v", err)
	}
	data := res.Data.(*CertParseResult)

	// ca.crt.pem 没有 SAN / KeyUsage / EKU 扩展。
	if data.Certificate.San != nil {
		t.Errorf("San = %v，期望 nil（无该扩展时编码为 null）", data.Certificate.San)
	}
	if data.Certificate.KeyUsage != nil {
		t.Errorf("KeyUsage = %v，期望 nil（无该扩展时编码为 null）", data.Certificate.KeyUsage)
	}
	if data.Certificate.ExtendedKeyUsage != nil {
		t.Errorf("ExtendedKeyUsage = %v，期望 nil（无该扩展时编码为 null）", data.Certificate.ExtendedKeyUsage)
	}

	// 序列化后必须是字面量 null。
	raw, err := json.Marshal(data.Certificate)
	if err != nil {
		t.Fatalf("序列化失败：%v", err)
	}
	for _, key := range []string{`"san":`, `"keyUsage":`, `"extendedKeyUsage":`} {
		if !strings.Contains(string(raw), key+"null") {
			t.Errorf("序列化结果里 %s 不是 null：%s", key, raw)
		}
	}

	// 有该扩展的证书则是数组。
	res, err = CertParse(context.Background(), nil, &CertParseRequest{
		Input: PemBundle{Data: loadFixture(t, "leaf.crt.pem"), Format: "pem"},
	})
	if err != nil {
		t.Fatalf("CertParse 失败：%v", err)
	}
	leaf := res.Data.(*CertParseResult)
	if len(leaf.Certificate.San) == 0 {
		t.Error("叶证书的 San 为空，期望至少一条")
	}
	if len(leaf.Certificate.KeyUsage) == 0 {
		t.Error("叶证书的 KeyUsage 为空，期望至少一条")
	}
}

func TestCertParseExpired(t *testing.T) {
	res, err := CertParse(context.Background(), nil, &CertParseRequest{
		Input: PemBundle{Data: loadFixture(t, "expired.crt.pem"), Format: "pem"},
	})
	if err != nil {
		t.Fatalf("CertParse 失败：%v", err)
	}
	data := res.Data.(*CertParseResult)
	if data.Validity.Status != "expired" {
		t.Errorf("有效性 = %q，期望 expired", data.Validity.Status)
	}
	if len(res.Warnings) == 0 {
		t.Error("过期证书应有警告")
	}
}

func TestCertParseInvalidTime(t *testing.T) {
	_, err := CertParse(context.Background(), nil, &CertParseRequest{
		Input:  PemBundle{Data: loadFixture(t, "leaf.crt.pem"), Format: "pem"},
		AtTime: "2026/01/01",
	})
	if got := codeOf(t, err); got != toolerr.CodeInvalidTime {
		t.Errorf("错误码 = %s，期望 %s", got, toolerr.CodeInvalidTime)
	}
}

func TestCertParseInvalidCertificate(t *testing.T) {
	_, err := CertParse(context.Background(), nil, &CertParseRequest{
		Input: PemBundle{Data: "not a certificate", Format: "pem"},
	})
	if got := codeOf(t, err); got != toolerr.CodeInvalidCert {
		t.Errorf("错误码 = %s，期望 %s", got, toolerr.CodeInvalidCert)
	}
}

func TestCSRParse(t *testing.T) {
	res, err := CSRParse(context.Background(), nil, &CSRParseRequest{
		Input: PemBundle{Data: loadFixture(t, "leaf.csr.pem"), Format: "pem"},
	})
	if err != nil {
		t.Fatalf("CSRParse 失败：%v", err)
	}
	data := res.Data.(*CSRParseResult)
	if !strings.Contains(data.SubjectText, "leaf.example.com") {
		t.Errorf("主体 = %q，期望包含 leaf.example.com", data.SubjectText)
	}
	if !data.SignatureValid {
		t.Error("SignatureValid = false，期望 true")
	}
	if data.ChallengePasswordPresent {
		t.Error("ChallengePasswordPresent = true，期望 false")
	}
	if len(data.FingerprintSha256) != 64 {
		t.Errorf("指纹长度 = %d，期望 64", len(data.FingerprintSha256))
	}
}

func TestCSRParseInvalid(t *testing.T) {
	_, err := CSRParse(context.Background(), nil, &CSRParseRequest{
		Input: PemBundle{Data: "not a csr", Format: "pem"},
	})
	if got := codeOf(t, err); got != toolerr.CodeInvalidCSR {
		t.Errorf("错误码 = %s，期望 %s", got, toolerr.CodeInvalidCSR)
	}
}

// TestCertParseTextView 验证证书文本视图由命令行工具生成。
//
// 文本视图必须与 `openssl x509 -text` **逐字一致**：
// 主体行是逗号形式（`C=CN, O=...`），不是服务端拼装的斜杠形式。
func TestCertParseTextView(t *testing.T) {
	cli := testCLI(t)

	res, err := CertParse(context.Background(), cli, &CertParseRequest{
		Input: PemBundle{Data: loadFixture(t, "leaf.crt.pem"), Format: "pem"},
	})
	if err != nil {
		t.Fatalf("CertParse 失败：%v", err)
	}
	data := res.Data.(*CertParseResult)

	if !strings.HasPrefix(data.TextView, "Certificate:\n") {
		t.Errorf("文本视图开头 = %q，期望 Certificate:", data.TextView)
	}
	if !strings.Contains(data.TextView, "Subject: C=CN, O=Toolbit Test, CN=leaf.example.com") {
		t.Errorf("文本视图缺少主体行：%s", data.TextView)
	}
	if hasWarning(res.Warnings, toolerr.WarnCLIAvailable) {
		t.Error("命令行工具可用时不应有 CLI_UNAVAILABLE 警告")
	}
}

// TestCSRParseTextView 验证 CSR 文本视图与 PEM 产物。
func TestCSRParseTextView(t *testing.T) {
	cli := testCLI(t)

	res, err := CSRParse(context.Background(), cli, &CSRParseRequest{
		Input: PemBundle{Data: loadFixture(t, "leaf.csr.pem"), Format: "pem"},
	})
	if err != nil {
		t.Fatalf("CSRParse 失败：%v", err)
	}
	data := res.Data.(*CSRParseResult)

	if !strings.HasPrefix(data.TextView, "Certificate Request:\n") {
		t.Errorf("文本视图开头 = %q，期望 Certificate Request:", data.TextView)
	}
	if !strings.Contains(data.TextView, "Subject: C=CN, O=Toolbit Test, CN=leaf.example.com") {
		t.Errorf("文本视图缺少主体行：%s", data.TextView)
	}
	if !strings.HasPrefix(data.Pem, "-----BEGIN CERTIFICATE REQUEST-----") {
		t.Errorf("Pem = %q，期望 CSR PEM", data.Pem)
	}
}

// TestCRLParseTextView 验证 CRL 文本视图与 PEM 产物。
func TestCRLParseTextView(t *testing.T) {
	cli := testCLI(t)

	res, err := CRLParse(context.Background(), cli, &CRLParseRequest{
		Input: PemBundle{Data: loadFixture(t, "crl.pem"), Format: "pem"},
	})
	if err != nil {
		t.Fatalf("CRLParse 失败：%v", err)
	}
	data := res.Data.(*CRLParseResult)

	if !strings.HasPrefix(data.TextView, "Certificate Revocation List (CRL):\n") {
		t.Errorf("文本视图开头 = %q，期望 CRL 抬头", data.TextView)
	}
	if !strings.Contains(data.TextView, "Revoked Certificates:") {
		t.Errorf("文本视图缺少吊销条目段：%s", data.TextView)
	}
	if !strings.HasPrefix(data.Pem, "-----BEGIN X509 CRL-----") {
		t.Errorf("Pem = %q，期望 CRL PEM", data.Pem)
	}
	if data.Version != 2 {
		t.Errorf("版本 = %d，期望 2（v2）", data.Version)
	}
}

func TestPEMDerToDER(t *testing.T) {
	res, err := PEMDer(context.Background(), &PEMDerRequest{
		Input: PemBundle{Data: loadFixture(t, "leaf.crt.pem"), Format: "pem"},
		Type:  TypeCert,
		To:    ToDER,
	})
	if err != nil {
		t.Fatalf("PEMDer 失败：%v", err)
	}
	data := res.Data.(*PEMDerResult)
	if data.Output.Format != "der" {
		t.Errorf("格式 = %q，期望 der", data.Output.Format)
	}
	if data.Output.Encoding != "base64" {
		t.Errorf("编码 = %q，期望 base64", data.Output.Encoding)
	}
	if data.Output.Data == "" {
		t.Error("输出为空")
	}
	if data.BlockCount != 1 {
		t.Errorf("块数 = %d，期望 1", data.BlockCount)
	}
}

func TestPEMDerToPEM(t *testing.T) {
	der := loadFixtureBase64(t, "leaf.crt.der")
	res, err := PEMDer(context.Background(), &PEMDerRequest{
		Input: PemBundle{Data: der, Format: "der"},
		Type:  TypeCert,
		To:    ToPEM,
	})
	if err != nil {
		t.Fatalf("PEMDer 失败：%v", err)
	}
	data := res.Data.(*PEMDerResult)
	if !strings.Contains(data.Output.Data, "BEGIN CERTIFICATE") {
		t.Errorf("输出不含 CERTIFICATE 块：%q", data.Output.Data)
	}
}

func TestPEMDerRejectsMultipleBlocksToDER(t *testing.T) {
	_, err := PEMDer(context.Background(), &PEMDerRequest{
		Input: PemBundle{Data: loadFixture(t, "chain.pem"), Format: "pem"},
		Type:  TypeCert,
		To:    ToDER,
	})
	if got := codeOf(t, err); got != toolerr.CodeUnsupportedFormat {
		t.Errorf("错误码 = %s，期望 %s", got, toolerr.CodeUnsupportedFormat)
	}
}

func TestPEMDerRejectsUnknownTarget(t *testing.T) {
	_, err := PEMDer(context.Background(), &PEMDerRequest{
		Input: PemBundle{Data: loadFixture(t, "leaf.crt.pem"), Format: "pem"},
		To:    "hex",
	})
	if got := codeOf(t, err); got != toolerr.CodeUnsupportedFormat {
		t.Errorf("错误码 = %s，期望 %s", got, toolerr.CodeUnsupportedFormat)
	}
}

func TestASN1View(t *testing.T) {
	res, err := ASN1View(context.Background(), &ASN1ViewRequest{
		Input: PemBundle{Data: loadFixtureBase64(t, "leaf.crt.der"), Format: "der"},
	})
	if err != nil {
		t.Fatalf("ASN1View 失败：%v", err)
	}
	data := res.Data.(*ASN1ViewResult)
	if data.Tree.Number != 16 {
		t.Errorf("根节点 = %d，期望 16（SEQUENCE）", data.Tree.Number)
	}
	if data.NodeCount < 3 {
		t.Errorf("节点数 = %d，期望 >= 3", data.NodeCount)
	}
	if !strings.Contains(data.HexDump, "00000000:") {
		t.Errorf("十六进制转储格式异常：%q", data.HexDump[:minInt(len(data.HexDump), 40)])
	}
}

func TestASN1ViewRejectsBadDepth(t *testing.T) {
	_, err := ASN1View(context.Background(), &ASN1ViewRequest{
		Input:    PemBundle{Data: loadFixtureBase64(t, "leaf.crt.der"), Format: "der"},
		MaxDepth: 1000,
	})
	if got := codeOf(t, err); got != toolerr.CodeInvalidField {
		t.Errorf("错误码 = %s，期望 %s", got, toolerr.CodeInvalidField)
	}
}

func TestChainParse(t *testing.T) {
	res, err := ChainParse(context.Background(), &ChainParseRequest{
		Bundle: PemBundle{Data: loadFixture(t, "chain.pem"), Format: "pem"},
	})
	if err != nil {
		t.Fatalf("ChainParse 失败：%v", err)
	}
	data := res.Data.(*ChainParseResult)
	if data.Count != 3 {
		t.Errorf("证书数 = %d，期望 3", data.Count)
	}
	if len(data.Chain) != 3 {
		t.Fatalf("链长度 = %d，期望 3", len(data.Chain))
	}
	if !strings.Contains(data.Chain[0].Info.SubjectText, "leaf.example.com") {
		t.Errorf("链首 = %q，期望叶证书", data.Chain[0].Info.SubjectText)
	}
	if !strings.Contains(data.Chain[2].Info.SubjectText, "Root CA") {
		t.Errorf("链尾 = %q，期望根证书", data.Chain[2].Info.SubjectText)
	}
	if !data.SelfSigned {
		t.Error("SelfSigned = false，期望 true")
	}
	if data.MissingRoot {
		t.Error("MissingRoot = true，期望 false")
	}

	roles := []string{"leaf", "intermediate", "root"}
	for i, want := range roles {
		if data.Chain[i].Role != want {
			t.Errorf("第 %d 张的角色 = %q，期望 %q", i, data.Chain[i].Role, want)
		}
	}
	for i, cert := range data.Chain {
		if !cert.Link.Ok {
			t.Errorf("第 %d 张的连接异常：%+v", i, cert.Link)
		}
		if cert.Link.Method != "keyid" && i < 2 {
			t.Errorf("第 %d 张的连接方式 = %q，期望 keyid", i, cert.Link.Method)
		}
		if len(cert.Fingerprints) != 1 {
			t.Errorf("第 %d 张的指纹数量 = %d，期望 1（默认只算 SHA-256）", i, len(cert.Fingerprints))
			continue
		}
		if cert.Fingerprints[0].Algorithm != "sha256" {
			t.Errorf("第 %d 张的指纹算法 = %q，期望 sha256", i, cert.Fingerprints[0].Algorithm)
		}
		if len(cert.Fingerprints[0].Value) != 64 {
			t.Errorf("第 %d 张的指纹长度 = %d，期望 64", i, len(cert.Fingerprints[0].Value))
		}
		if cert.PublicKey == nil || cert.PublicKey.Modulus == "" {
			t.Errorf("第 %d 张缺少公钥细节", i)
		}
	}
	if data.Chain[2].Link.Method != "self" {
		t.Errorf("根证书的连接方式 = %q，期望 self", data.Chain[2].Link.Method)
	}
	if data.Chain[0].Validity.Status != "valid" {
		t.Errorf("叶证书有效性 = %q，期望 valid", data.Chain[0].Validity.Status)
	}
}

// TestChainParseMultiFingerprint 验证链上每张证书都能按请求的算法集算指纹。
func TestChainParseMultiFingerprint(t *testing.T) {
	res, err := ChainParse(context.Background(), &ChainParseRequest{
		Bundle:       PemBundle{Data: loadFixture(t, "chain.pem"), Format: "pem"},
		Fingerprints: []string{"sha256", "sha1", "sm3"},
	})
	if err != nil {
		t.Fatalf("ChainParse 失败：%v", err)
	}
	data := res.Data.(*ChainParseResult)
	if len(data.Chain) != 3 {
		t.Fatalf("链长度 = %d，期望 3", len(data.Chain))
	}
	for i, cert := range data.Chain {
		if len(cert.Fingerprints) != 3 {
			t.Errorf("第 %d 张的指纹数量 = %d，期望 3", i, len(cert.Fingerprints))
			continue
		}
		for j, want := range []string{"sha256", "sha1", "sm3"} {
			if cert.Fingerprints[j].Algorithm != want {
				t.Errorf("第 %d 张的第 %d 个算法 = %q，期望 %q", i, j, cert.Fingerprints[j].Algorithm, want)
			}
			if cert.Fingerprints[j].Value == "" {
				t.Errorf("第 %d 张的第 %d 个指纹值为空", i, j)
			}
		}
	}
}

// TestChainParseRejectsUnknownFingerprint 验证非法指纹算法被拒。
func TestChainParseRejectsUnknownFingerprint(t *testing.T) {
	_, err := ChainParse(context.Background(), &ChainParseRequest{
		Bundle:       PemBundle{Data: loadFixture(t, "chain.pem"), Format: "pem"},
		Fingerprints: []string{"sha999"},
	})
	if got := codeOf(t, err); got != toolerr.CodeUnsupportedAlgorithm {
		t.Errorf("错误码 = %s，期望 %s", got, toolerr.CodeUnsupportedAlgorithm)
	}
}

func TestChainParseReportsBrokenLink(t *testing.T) {
	// 只给叶证书：签发者不在输入里 → 缺中间 CA。
	res, err := ChainParse(context.Background(), &ChainParseRequest{
		Bundle: PemBundle{Data: loadFixture(t, "leaf.crt.pem"), Format: "pem"},
	})
	if err != nil {
		t.Fatalf("ChainParse 失败：%v", err)
	}
	data := res.Data.(*ChainParseResult)
	if data.MissingRoot != true {
		t.Error("MissingRoot = false，期望 true")
	}
	if len(data.Chain) != 1 {
		t.Fatalf("链长度 = %d，期望 1", len(data.Chain))
	}
	if data.Chain[0].Link.Ok {
		t.Error("断链时 Link.Ok 应为 false")
	}
	if data.Chain[0].Link.Reason != "missing_intermediate" {
		t.Errorf("断链原因 = %q，期望 missing_intermediate", data.Chain[0].Link.Reason)
	}
}

// TestChainParseDetectsMissingIntermediate 验证「叶 + 根（缺中间 CA）」的断链诊断。
//
// 这个组合是自签名判定的陷阱：根证书排在排序结果末尾且自签名，
// 若拿它判定链尾就会误报「不缺根」，并把叶证书标成根。
func TestChainParseDetectsMissingIntermediate(t *testing.T) {
	leaf := loadFixture(t, "leaf.crt.pem")
	root := loadFixture(t, "ca.crt.pem")

	res, err := ChainParse(context.Background(), &ChainParseRequest{
		Bundle: PemBundle{Data: leaf + root, Format: "pem"},
	})
	if err != nil {
		t.Fatalf("ChainParse 失败：%v", err)
	}
	data := res.Data.(*ChainParseResult)
	if data.MissingRoot != true {
		t.Error("MissingRoot = false，期望 true（根证书接不进主链）")
	}
	if data.SelfSigned != false {
		t.Error("SelfSigned = true，期望 false（主链链尾是叶证书）")
	}
	if len(data.Chain) != 2 {
		t.Fatalf("链长度 = %d，期望 2", len(data.Chain))
	}
	if data.Chain[0].Role != "leaf" {
		t.Errorf("链首角色 = %q，期望 leaf", data.Chain[0].Role)
	}
	if data.Chain[0].Link.Ok {
		t.Error("链首 Link.Ok = true，期望 false")
	}
	if data.Chain[0].Link.Reason != "missing_intermediate" {
		t.Errorf("链首断链原因 = %q，期望 missing_intermediate", data.Chain[0].Link.Reason)
	}
	if data.Chain[1].Role != "unlinked" {
		t.Errorf("链尾角色 = %q，期望 unlinked", data.Chain[1].Role)
	}
}

func TestChainParseReordersInput(t *testing.T) {
	root := loadFixture(t, "ca.crt.pem")
	inter := loadFixture(t, "inter.crt.pem")
	leaf := loadFixture(t, "leaf.crt.pem")

	res, err := ChainParse(context.Background(), &ChainParseRequest{
		Bundle: PemBundle{Data: root + inter + leaf, Format: "pem"},
	})
	if err != nil {
		t.Fatalf("ChainParse 失败：%v", err)
	}
	data := res.Data.(*ChainParseResult)
	if data.Ordered {
		t.Error("Ordered = true，期望 false（输入是乱的）")
	}
	if !strings.Contains(data.Chain[0].Info.SubjectText, "leaf.example.com") {
		t.Errorf("链首 = %q，期望叶证书", data.Chain[0].Info.SubjectText)
	}
}

func TestChainVerify(t *testing.T) {
	res, err := ChainVerify(context.Background(), &ChainVerifyRequest{
		Bundle:       PemBundle{Data: loadFixture(t, "chain.pem"), Format: "pem"},
		TrustedRoots: []PemBundle{{Data: loadFixture(t, "ca.crt.pem"), Format: "pem"}},
		Host:         "leaf.example.com",
	})
	if err != nil {
		t.Fatalf("ChainVerify 失败：%v", err)
	}
	data := res.Data.(*ChainVerifyResult)
	if !data.Valid {
		t.Errorf("Valid = false，期望 true；errors=%v", data.Errors)
	}
	if !data.HostnameMatch {
		t.Error("HostnameMatch = false，期望 true")
	}
	if data.ImplicitTrust {
		t.Error("ImplicitTrust = true，期望 false（显式给了 trustedRoots）")
	}
}

func TestChainVerifyHostnameMismatch(t *testing.T) {
	res, err := ChainVerify(context.Background(), &ChainVerifyRequest{
		Bundle:       PemBundle{Data: loadFixture(t, "chain.pem"), Format: "pem"},
		TrustedRoots: []PemBundle{{Data: loadFixture(t, "ca.crt.pem"), Format: "pem"}},
		Host:         "other.example.com",
	})
	if err != nil {
		t.Fatalf("ChainVerify 失败：%v", err)
	}
	data := res.Data.(*ChainVerifyResult)
	if data.HostnameMatch {
		t.Error("HostnameMatch = true，期望 false")
	}
	if data.HostnameError == "" {
		t.Error("HostnameError 为空")
	}
}

func TestChainVerifyImplicitTrust(t *testing.T) {
	res, err := ChainVerify(context.Background(), &ChainVerifyRequest{
		Bundle: PemBundle{Data: loadFixture(t, "chain.pem"), Format: "pem"},
	})
	if err != nil {
		t.Fatalf("ChainVerify 失败：%v", err)
	}
	data := res.Data.(*ChainVerifyResult)
	if !data.ImplicitTrust {
		t.Error("ImplicitTrust = false，期望 true")
	}
}

func TestChainVerifyInvalidCertificate(t *testing.T) {
	_, err := ChainVerify(context.Background(), &ChainVerifyRequest{
		Bundle: PemBundle{Data: "not a certificate", Format: "pem"},
	})
	if err == nil {
		t.Fatal("非法证书应报错")
	}
}

func TestChainRepair(t *testing.T) {
	res, err := ChainRepair(context.Background(), &ChainRepairRequest{
		Cert:          PemBundle{Data: loadFixture(t, "leaf.crt.pem"), Format: "pem"},
		Intermediates: []PemBundle{{Data: loadFixture(t, "inter.crt.pem"), Format: "pem"}},
		TrustedRoots:  []PemBundle{{Data: loadFixture(t, "ca.crt.pem"), Format: "pem"}},
	})
	if err != nil {
		t.Fatalf("ChainRepair 失败：%v", err)
	}
	data := res.Data.(*ChainRepairResult)
	if data.AddedCount != 2 {
		t.Errorf("补充数 = %d，期望 2", data.AddedCount)
	}
	if len(data.ChainPem) != 3 {
		t.Errorf("链长度 = %d，期望 3", len(data.ChainPem))
	}
	if !data.ReachedRoot {
		t.Error("ReachedRoot = false，期望 true")
	}
	if data.Note != "reached_root" {
		t.Errorf("结论 = %q，期望 reached_root", data.Note)
	}
	if len(data.AddedFroms) != 2 || data.AddedFroms[0] != "intermediates" {
		t.Errorf("来源 = %v，期望首项为 intermediates", data.AddedFroms)
	}
}

func TestChainRepairNoCandidates(t *testing.T) {
	res, err := ChainRepair(context.Background(), &ChainRepairRequest{
		Cert: PemBundle{Data: loadFixture(t, "leaf.crt.pem"), Format: "pem"},
	})
	if err != nil {
		t.Fatalf("ChainRepair 失败：%v", err)
	}
	data := res.Data.(*ChainRepairResult)
	if data.AddedCount != 0 {
		t.Errorf("补充数 = %d，期望 0", data.AddedCount)
	}
	if data.Note != "already_complete" {
		t.Errorf("结论 = %q，期望 already_complete", data.Note)
	}
}

func TestCRLParse(t *testing.T) {
	res, err := CRLParse(context.Background(), nil, &CRLParseRequest{
		Input: PemBundle{Data: loadFixture(t, "crl.pem"), Format: "pem"},
	})
	if err != nil {
		t.Fatalf("CRLParse 失败：%v", err)
	}
	data := res.Data.(*CRLParseResult)
	if len(data.Revoked) != 1 {
		t.Fatalf("吊销条目数 = %d，期望 1", len(data.Revoked))
	}
	if data.Revoked[0].ReasonCode != 1 {
		t.Errorf("原因码 = %d，期望 1", data.Revoked[0].ReasonCode)
	}
	if data.Revoked[0].ReasonText != "keyCompromise" {
		t.Errorf("原因名 = %q，期望 keyCompromise", data.Revoked[0].ReasonText)
	}
	if !strings.Contains(data.IssuerText, "Root CA") {
		t.Errorf("签发者 = %q，期望包含 Root CA", data.IssuerText)
	}
}

func TestCRLParseInvalid(t *testing.T) {
	_, err := CRLParse(context.Background(), nil, &CRLParseRequest{
		Input: PemBundle{Data: "not a crl", Format: "pem"},
	})
	if got := codeOf(t, err); got != toolerr.CodeInvalidCRL {
		t.Errorf("错误码 = %s，期望 %s", got, toolerr.CodeInvalidCRL)
	}
}

// minInt 返回两数中的较小者。
func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// ── v0.6.0：写侧工具的单元测试 ────────────────────────────────────
//
// 覆盖「正例 + 反例」各一，重点在字段校验与错误码映射；
// 密码学正确性由 pkisvc 的测试与本文件的端到端链路负责。

func TestCSRGenAndParseBack(t *testing.T) {
	result, err := CSRGen(context.Background(), nil, &CSRGenRequest{
		CertType: CSRPresetServer,
		Subject:  SubjectInput{C: "CN", O: "Toolbit Test", CN: "unit.example.com"},
		Key:      KeyGenInput{Type: "EC", Curve: "P-256"},
		Sans:     []pkisvc.SANEntry{{Type: pkisvc.SANTypeDNS, Value: "unit.example.com"}},
	})
	if err != nil {
		t.Fatalf("生成 CSR 失败：%v", err)
	}
	out := result.Data.(*CSRGenResult)
	if out.CsrPem == "" || out.PrivateKeyPem == "" {
		t.Fatal("CSR 与私钥都应返回")
	}
	if !out.Info.SignatureValid {
		t.Error("刚生成的 CSR 自签名应校验通过")
	}
	if out.KeyType != "EC" || out.KeyCurve != "P-256" {
		t.Errorf("密钥参数 = %s/%s，期望 EC/P-256", out.KeyType, out.KeyCurve)
	}
	if out.PrivateKeyFormat != PrivateKeyFormatPKCS8 {
		t.Errorf("私钥格式 = %q，期望 %q", out.PrivateKeyFormat, PrivateKeyFormatPKCS8)
	}

	// 用已有私钥生成时**不**返回私钥。
	existing := CSRGenRequest{
		Subject:            SubjectInput{CN: "unit2.example.com"},
		ExistingPrivateKey: &KeyInput{Data: out.PrivateKeyPem, Format: "pem"},
	}
	reused, err := CSRGen(context.Background(), nil, &existing)
	if err != nil {
		t.Fatalf("用已有私钥生成 CSR 失败：%v", err)
	}
	if reused.Data.(*CSRGenResult).PrivateKeyPem != "" {
		t.Error("使用已有私钥时不应返回私钥")
	}
}

func TestCSRGenRejectsUnknownType(t *testing.T) {
	_, err := CSRGen(context.Background(), nil, &CSRGenRequest{
		CertType: "unknown",
		Subject:  SubjectInput{CN: "x.example.com"},
	})
	if err == nil {
		t.Fatal("未知生成类型应报错")
	}
}

// TestCSRGenDigest 验证签名摘要参数生效并校验兼容性。
func TestCSRGenDigest(t *testing.T) {
	// 正例：RSA + SHA-384。
	result, err := CSRGen(context.Background(), nil, &CSRGenRequest{
		CertType: CSRPresetServer,
		Subject:  SubjectInput{CN: "digest.example.com"},
		Key:      KeyGenInput{Type: "RSA", Bits: 2048},
		Digest:   pkisvc.DigestSHA384,
	})
	if err != nil {
		t.Fatalf("生成 CSR 失败：%v", err)
	}
	out := result.Data.(*CSRGenResult)
	if out.Digest != pkisvc.DigestSHA384 {
		t.Errorf("回显的摘要 = %q，期望 %q", out.Digest, pkisvc.DigestSHA384)
	}
	if out.Info.SignatureAlgorithm != "RSA-SHA384" {
		t.Errorf("签名算法 = %q，期望 RSA-SHA384", out.Info.SignatureAlgorithm)
	}
	if !out.Info.SignatureValid {
		t.Error("自签名校验应通过")
	}

	// 反例一：未知摘要名。
	_, err = CSRGen(context.Background(), nil, &CSRGenRequest{
		Subject: SubjectInput{CN: "digest.example.com"},
		Key:     KeyGenInput{Type: "EC", Curve: "P-256"},
		Digest:  "NOT-A-DIGEST",
	})
	if codeOf(t, err) != toolerr.CodeInvalidField {
		t.Errorf("未知摘要名的错误码 = %v，期望 INVALID_FIELD", codeOf(t, err))
	}

	// 反例二：摘要与密钥算法不兼容（SM2 只接受 SM3）。
	_, err = CSRGen(context.Background(), nil, &CSRGenRequest{
		Subject: SubjectInput{CN: "digest.example.com"},
		Key:     KeyGenInput{Type: "SM2"},
		Digest:  pkisvc.DigestSHA256,
	})
	if codeOf(t, err) != toolerr.CodeUnsupportedAlgorithm {
		t.Errorf("不兼容摘要的错误码 = %v，期望 UNSUPPORTED_ALGORITHM", codeOf(t, err))
	}
}

// TestCSRGenWithPQCKey 验证后量子密钥可签出 CSR。
func TestCSRGenWithPQCKey(t *testing.T) {
	result, err := CSRGen(context.Background(), nil, &CSRGenRequest{
		CertType: CSRPresetServer,
		Subject:  SubjectInput{CN: "pqc.unit.example.com"},
		Key:      KeyGenInput{Type: pkisvc.AlgMLDSA44},
	})
	if err != nil {
		t.Fatalf("生成后量子 CSR 失败：%v", err)
	}
	out := result.Data.(*CSRGenResult)
	if out.KeyType != pkisvc.AlgMLDSA44 {
		t.Errorf("密钥类型 = %s，期望 %s", out.KeyType, pkisvc.AlgMLDSA44)
	}
	if !out.Info.SignatureValid {
		t.Error("后量子 CSR 自签名应校验通过")
	}
	if out.Digest != "" {
		t.Errorf("后量子密钥没有摘要概念，回显 = %q，期望空", out.Digest)
	}
}

// TestCSRGenRejectsPQCMismatch 验证后量子密钥的摘要与算法不兼容时报错。
func TestCSRGenRejectsPQCMismatch(t *testing.T) {
	// 反例一：显式摘要与后量子签名密钥不兼容。
	_, err := CSRGen(context.Background(), nil, &CSRGenRequest{
		CertType: CSRPresetServer,
		Subject:  SubjectInput{CN: "pqc.unit.example.com"},
		Key:      KeyGenInput{Type: pkisvc.AlgMLDSA44},
		Digest:   pkisvc.DigestSHA256,
	})
	if codeOf(t, err) != toolerr.CodeUnsupportedAlgorithm {
		t.Errorf("不兼容摘要的错误码 = %v，期望 UNSUPPORTED_ALGORITHM", codeOf(t, err))
	}

	// 反例二：ML-KEM 只能密钥封装，不能签名。
	_, err = CSRGen(context.Background(), nil, &CSRGenRequest{
		CertType: CSRPresetServer,
		Subject:  SubjectInput{CN: "pqc.unit.example.com"},
		Key:      KeyGenInput{Type: pkisvc.AlgMLKEM768},
	})
	if codeOf(t, err) != toolerr.CodeUnsupportedAlgorithm {
		t.Errorf("ML-KEM 的错误码 = %v，期望 UNSUPPORTED_ALGORITHM", codeOf(t, err))
	}
}

// TestCertGenWithPQCKey 验证后量子密钥可签发自签证书。
func TestCertGenWithPQCKey(t *testing.T) {
	result, err := CertGen(context.Background(), &CertGenRequest{
		SignMode:     pkisvc.SignModeSelf,
		Subject:      SubjectInput{CN: "pqc.self.unit.example.com"},
		Key:          KeyGenInput{Type: pkisvc.AlgMLDSA44},
		NotAfterDays: 30,
	})
	if err != nil {
		t.Fatalf("后量子自签证书失败：%v", err)
	}
	out := result.Data.(*CertGenResult)
	if out.KeyType != pkisvc.AlgMLDSA44 {
		t.Errorf("密钥类型 = %s，期望 %s", out.KeyType, pkisvc.AlgMLDSA44)
	}
	if len(out.ChainPem) != 1 {
		t.Errorf("自签模式的链长度 = %d，期望 1", len(out.ChainPem))
	}
}

func TestCertGenSelfSigned(t *testing.T) {
	result, err := CertGen(context.Background(), &CertGenRequest{
		SignMode:         pkisvc.SignModeSelf,
		Subject:          SubjectInput{CN: "self.unit.example.com"},
		Key:              KeyGenInput{Type: "EC", Curve: "P-256"},
		NotAfterDays:     30,
		BasicConstraints: &BasicConstraintsInput{IsCA: true, PathLen: 1},
	})
	if err != nil {
		t.Fatalf("自签证书失败：%v", err)
	}
	out := result.Data.(*CertGenResult)
	if out.Serial == "" || out.PrivateKeyPem == "" {
		t.Fatal("序列号与私钥都应返回")
	}
	if len(out.ChainPem) != 1 {
		t.Errorf("自签模式的链长度 = %d，期望 1", len(out.ChainPem))
	}
}

func TestCertGenRejectsBadSignMode(t *testing.T) {
	_, err := CertGen(context.Background(), &CertGenRequest{SignMode: "peer"})
	if err == nil {
		t.Fatal("未知签发模式应报错")
	}
}

func TestCertGenRequiresIssuerForCA(t *testing.T) {
	_, err := CertGen(context.Background(), &CertGenRequest{
		SignMode: pkisvc.SignModeCA,
		Subject:  SubjectInput{CN: "x.example.com"},
	})
	if err == nil {
		t.Fatal("ca 模式缺少 issuer 应报错")
	}
}

func TestCRLGenRejectsReservedReason(t *testing.T) {
	_, err := CRLGen(context.Background(), &CRLGenRequest{
		IssuerCert: PemBundle{Data: loadFixture(t, "ca.crt.pem"), Format: "pem"},
		IssuerKey:  KeyInput{Data: "-----BEGIN PRIVATE KEY-----\nAAAA\n-----END PRIVATE KEY-----\n", Format: "pem"},
		Revoked: []CRLRevokeInput{{
			Cert:       PemBundle{Data: loadFixture(t, "leaf.crt.pem"), Format: "pem"},
			ReasonCode: 7,
		}},
	})
	if err == nil {
		t.Fatal("保留原因码 7 应被拒绝")
	}
}

func TestRevocationCheckRejectsGarbage(t *testing.T) {
	_, err := RevocationCheck(context.Background(), &RevocationCheckRequest{
		Cert: PemBundle{Data: loadFixture(t, "leaf.crt.pem"), Format: "pem"},
		Crl:  PemBundle{Data: "not a crl", Format: "pem"},
	})
	if err == nil {
		t.Fatal("非法 CRL 应报错")
	}
}

func TestOCSPRequestRejectsUnsupportedHash(t *testing.T) {
	_, err := OCSPRequest(context.Background(), &OCSPRequestInput{
		Cert:   PemBundle{Data: loadFixture(t, "leaf.crt.pem"), Format: "pem"},
		Issuer: PemBundle{Data: loadFixture(t, "inter.crt.pem"), Format: "pem"},
		Hash:   "sha512",
	})
	if err == nil {
		t.Fatal("不支持的 OCSP 哈希算法应报错")
	}
}

func TestP7BPackRejectsEmpty(t *testing.T) {
	_, err := P7BPack(context.Background(), &P7BPackRequest{})
	if err == nil {
		t.Fatal("空证书列表应报错")
	}
}

func TestP7BPackAndExtract(t *testing.T) {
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
	if out.CertCount != 2 {
		t.Errorf("证书数 = %d，期望 2", out.CertCount)
	}

	extracted, err := P7BExtract(context.Background(), &P7BExtractRequest{
		Container: PemBundle{Data: out.Pem, Format: "pem"},
	})
	if err != nil {
		t.Fatalf("提取 PKCS#7 失败：%v", err)
	}
	if extracted.Data.(*P7BExtractResult).Count != 2 {
		t.Errorf("提取证书数 = %d，期望 2", extracted.Data.(*P7BExtractResult).Count)
	}
}

func TestP7BExtractRejectsGarbage(t *testing.T) {
	_, err := P7BExtract(context.Background(), &P7BExtractRequest{
		Container: PemBundle{Data: "MAM=", Format: "base64"},
	})
	if err == nil {
		t.Fatal("非法 PKCS#7 应报错")
	}
}

func TestCAAGenProducesZoneLines(t *testing.T) {
	result, err := CAAGen(context.Background(), &CAAGenRequest{
		Domain: "example.com",
		Ttl:    3600,
		Records: []CAARecordInput{
			{Tag: CAATagIssue, Value: "letsencrypt.org"},
			{Tag: CAATagIodef, Value: "mailto:security@example.com"},
		},
	})
	if err != nil {
		t.Fatalf("生成 CAA 记录失败：%v", err)
	}
	out := result.Data.(*CAAGenResult)
	if out.Count != 2 {
		t.Errorf("记录数 = %d，期望 2", out.Count)
	}
	if !strings.Contains(out.ZoneLines[0], "CAA 0 issue \"letsencrypt.org\"") {
		t.Errorf("区域行格式不符：%s", out.ZoneLines[0])
	}
}

func TestCAAGenRejectsUnknownTag(t *testing.T) {
	_, err := CAAGen(context.Background(), &CAAGenRequest{
		Domain:  "example.com",
		Records: []CAARecordInput{{Tag: "unknown", Value: "x"}},
	})
	if err == nil {
		t.Fatal("未知 CAA 标签应报错")
	}
}

// ── CSR 生成增强：模式、预设、私钥口令 ─────────────────────────────

// TestCSRGenEncryptedPrivateKey 验证私钥口令加密路径。
func TestCSRGenEncryptedPrivateKey(t *testing.T) {
	result, err := CSRGen(context.Background(), nil, &CSRGenRequest{
		Subject:              SubjectInput{CN: "secret.example.com"},
		Key:                  KeyGenInput{Type: "EC", Curve: "P-256"},
		PrivateKeyPassphrase: "unit-test-pass",
		PrivateKeyCipher:     "AES-256-CBC",
	})
	if err != nil {
		t.Fatalf("生成 CSR 失败：%v", err)
	}
	out := result.Data.(*CSRGenResult)
	if out.PrivateKeyFormat != PrivateKeyFormatPKCS8Encrypted {
		t.Errorf("私钥格式 = %q，期望 %q", out.PrivateKeyFormat, PrivateKeyFormatPKCS8Encrypted)
	}
	if !strings.Contains(out.PrivateKeyPem, "ENCRYPTED PRIVATE KEY") {
		t.Errorf("私钥应为加密形态：\n%s", out.PrivateKeyPem)
	}
	if strings.Contains(out.PrivateKeyPem, "unit-test-pass") {
		t.Error("私钥口令不应出现在响应里")
	}

	// 密文私钥应能被口令解开并重新装载。
	decrypted, err := pkisvc.DecryptPrivateKey([]byte(out.PrivateKeyPem), "unit-test-pass")
	if err != nil {
		t.Fatalf("解密私钥失败：%v", err)
	}
	if !strings.Contains(string(decrypted), "PRIVATE KEY") {
		t.Errorf("解密结果不是私钥：\n%s", decrypted)
	}
}

// TestCSRGenFromCertificate 验证「由证书导出 CSR」模式。
func TestCSRGenFromCertificate(t *testing.T) {
	// 先造一张证书与它的私钥。
	generated, err := CertGen(context.Background(), &CertGenRequest{
		SignMode:     pkisvc.SignModeSelf,
		Subject:      SubjectInput{CN: "from-cert.example.com"},
		Key:          KeyGenInput{Type: "EC", Curve: "P-256"},
		NotAfterDays: 30,
	})
	if err != nil {
		t.Fatalf("生成证书失败：%v", err)
	}
	pair := generated.Data.(*CertGenResult)

	result, err := CSRGen(context.Background(), nil, &CSRGenRequest{
		Mode:               CSRModeFromCert,
		Certificate:        &PemBundle{Data: pair.ChainPem[0], Format: "pem"},
		ExistingPrivateKey: &KeyInput{Data: pair.PrivateKeyPem, Format: "pem"},
	})
	if err != nil {
		t.Fatalf("由证书导出 CSR 失败：%v", err)
	}
	out := result.Data.(*CSRGenResult)
	if out.Mode != CSRModeFromCert {
		t.Errorf("模式 = %q，期望 %q", out.Mode, CSRModeFromCert)
	}
	if !out.Info.SignatureValid {
		t.Error("导出的 CSR 自签名应校验通过")
	}
	if out.PrivateKeyPem != "" {
		t.Error("使用已有私钥时不应返回私钥")
	}
	if !strings.Contains(out.Info.SubjectText, "from-cert.example.com") {
		t.Errorf("主体 = %q，期望沿用证书主体", out.Info.SubjectText)
	}
}

// TestCSRGenFromCertificateRejectsMismatchedKey 验证私钥与证书不配对时报错。
func TestCSRGenFromCertificateRejectsMismatchedKey(t *testing.T) {
	generated, err := CertGen(context.Background(), &CertGenRequest{
		SignMode:     pkisvc.SignModeSelf,
		Subject:      SubjectInput{CN: "mismatch.example.com"},
		Key:          KeyGenInput{Type: "EC", Curve: "P-256"},
		NotAfterDays: 30,
	})
	if err != nil {
		t.Fatalf("生成证书失败：%v", err)
	}
	pair := generated.Data.(*CertGenResult)

	other, err := CSRGen(context.Background(), nil, &CSRGenRequest{
		Subject: SubjectInput{CN: "other.example.com"},
		Key:     KeyGenInput{Type: "EC", Curve: "P-256"},
	})
	if err != nil {
		t.Fatalf("生成对照私钥失败：%v", err)
	}
	otherKey := other.Data.(*CSRGenResult).PrivateKeyPem

	_, err = CSRGen(context.Background(), nil, &CSRGenRequest{
		Mode:               CSRModeFromCert,
		Certificate:        &PemBundle{Data: pair.ChainPem[0], Format: "pem"},
		ExistingPrivateKey: &KeyInput{Data: otherKey, Format: "pem"},
	})
	if err == nil {
		t.Fatal("私钥与证书不配对应报错")
	}
	var toolErr *toolerr.Error
	if !errors.As(err, &toolErr) || toolErr.Code != toolerr.CodeKeyMismatch {
		t.Fatalf("期望 KEY_MISMATCH，实际 %v", err)
	}
}

// TestCSRGenRejectsUnknownMode 验证未知模式被拒绝。
func TestCSRGenRejectsUnknownMode(t *testing.T) {
	_, err := CSRGen(context.Background(), nil, &CSRGenRequest{
		Mode:    "nope",
		Subject: SubjectInput{CN: "x.example.com"},
	})
	if err == nil {
		t.Fatal("未知模式应报错")
	}
}

// TestCSRGenRejectsInvalidSAN 验证非法 SAN 被拒绝。
func TestCSRGenRejectsInvalidSAN(t *testing.T) {
	_, err := CSRGen(context.Background(), nil, &CSRGenRequest{
		Subject: SubjectInput{CN: "x.example.com"},
		Sans:    []pkisvc.SANEntry{{Type: pkisvc.SANTypeIP, Value: "300.1.1.1"}},
	})
	if err == nil {
		t.Fatal("非法 IP 的 SAN 应报错")
	}
	var toolErr *toolerr.Error
	if !errors.As(err, &toolErr) || toolErr.Code != toolerr.CodeSANInvalid {
		t.Fatalf("期望 SAN_INVALID，实际 %v", err)
	}
}

// TestCSRGenWithEd25519 验证 Ed25519 也能签出 CSR。
func TestCSRGenWithEd25519(t *testing.T) {
	result, err := CSRGen(context.Background(), nil, &CSRGenRequest{
		Subject: SubjectInput{CN: "ed25519.example.com"},
		Key:     KeyGenInput{Type: "Ed25519"},
	})
	if err != nil {
		t.Fatalf("生成 Ed25519 CSR 失败：%v", err)
	}
	out := result.Data.(*CSRGenResult)
	if out.KeyType != "Ed25519" {
		t.Errorf("密钥类型 = %q，期望 Ed25519", out.KeyType)
	}
	if !out.Info.SignatureValid {
		t.Error("Ed25519 CSR 自签名应校验通过")
	}
}

// TestCSRPresets 验证预设集合完整且可按标识查找。
func TestCSRPresets(t *testing.T) {
	presets := CSRPresets()
	if len(presets) != 6 {
		t.Fatalf("预设数量 = %d，期望 6", len(presets))
	}
	for _, id := range []string{
		CSRPresetServer,
		CSRPresetClient,
		CSRPresetEmail,
		CSRPresetCodeSigning,
		CSRPresetCA,
		CSRPresetIntermediateCA,
	} {
		preset := csrPreset(id)
		if preset == nil {
			t.Errorf("缺少预设 %q", id)
			continue
		}
		if len(preset.KeyUsage) == 0 {
			t.Errorf("预设 %q 缺少默认密钥用途", id)
		}
	}
	if csrPreset("nope") != nil {
		t.Error("未知标识不应命中预设")
	}
}

// TestCSRGenPresetDrivesExtensions 验证未显式提交扩展时，
// 服务端按用途预设补齐密钥用途与基本约束。
//
// 前端的「基础模式」只提交主体、备用名与密钥参数，扩展由预设决定；
// 这条测试守住该行为：客户端不提交扩展 ≠ 产物没有扩展。
func TestCSRGenPresetDrivesExtensions(t *testing.T) {
	cases := []struct {
		preset string
		// isCA 为 nil 表示该预设**不应**带基本约束扩展（叶证书预设）。
		isCA *bool
	}{
		{CSRPresetServer, nil},
		{CSRPresetCA, boolPtr(true)},
		{CSRPresetIntermediateCA, boolPtr(true)},
	}

	for _, tc := range cases {
		result, err := CSRGen(context.Background(), nil, &CSRGenRequest{
			CertType: tc.preset,
			Subject:  SubjectInput{CN: "preset.example.com"},
			Key:      KeyGenInput{Type: "EC", Curve: "P-256"},
		})
		if err != nil {
			t.Fatalf("预设 %q 生成 CSR 失败：%v", tc.preset, err)
		}
		out := result.Data.(*CSRGenResult)

		if len(out.Info.KeyUsage) == 0 {
			t.Errorf("预设 %q 未补齐密钥用途", tc.preset)
		}
		if tc.isCA == nil {
			if out.Info.BasicConstraints != nil {
				t.Errorf("预设 %q 不应带基本约束扩展", tc.preset)
			}
			continue
		}
		if out.Info.BasicConstraints == nil {
			t.Errorf("预设 %q 未补齐基本约束", tc.preset)
			continue
		}
		if out.Info.BasicConstraints.IsCA != *tc.isCA {
			t.Errorf("预设 %q 的 IsCA = %v，期望 %v",
				tc.preset, out.Info.BasicConstraints.IsCA, *tc.isCA)
		}
	}
}

// boolPtr 返回一个指向入参的布尔指针（测试辅助）。
func boolPtr(v bool) *bool {
	return &v
}

// TestCSRGenExplicitBasicConstraintsWins 验证显式提交的基本约束优先于预设。
func TestCSRGenExplicitBasicConstraintsWins(t *testing.T) {
	result, err := CSRGen(context.Background(), nil, &CSRGenRequest{
		CertType:         CSRPresetCA,
		Subject:          SubjectInput{CN: "leaf.example.com"},
		Key:              KeyGenInput{Type: "EC", Curve: "P-256"},
		BasicConstraints: &BasicConstraintsInput{IsCA: false, PathLen: -1},
	})
	if err != nil {
		t.Fatalf("生成 CSR 失败：%v", err)
	}
	out := result.Data.(*CSRGenResult)
	if out.Info.BasicConstraints == nil {
		t.Fatal("显式提交的基本约束应生效")
	}
	if out.Info.BasicConstraints.IsCA {
		t.Error("显式提交 IsCA=false 时不应被预设改写为 CA")
	}
}

// ── CSR 合规体检 ─────────────────────────────────────────────────

// TestCSRCheckReportsFindings 验证体检能报告具体问题。
func TestCSRCheckReportsFindings(t *testing.T) {
	// 生成一张没有 SAN 的 CSR：应报「无 SAN」与「CN 未被覆盖」。
	generated, err := CSRGen(context.Background(), nil, &CSRGenRequest{
		Subject: SubjectInput{CN: "leaf.example.com"},
		Key:     KeyGenInput{Type: "EC", Curve: "P-256"},
	})
	if err != nil {
		t.Fatalf("生成 CSR 失败：%v", err)
	}
	csrPem := generated.Data.(*CSRGenResult).CsrPem

	result, err := CSRCheck(&CSRCheckRequest{
		Input: PemBundle{Data: csrPem, Format: "pem"},
	})
	if err != nil {
		t.Fatalf("体检失败：%v", err)
	}
	out := result.Data.(*CSRCheckResult)
	if out.Summary.Warn < 2 {
		t.Errorf("警告数 = %d，期望至少 2（无 SAN + CN 未覆盖）", out.Summary.Warn)
	}
	if out.Summary.Fail != 0 {
		t.Errorf("不合规数 = %d，期望 0", out.Summary.Fail)
	}

	ids := map[string]string{}
	for _, check := range out.Checks {
		ids[check.ID] = check.Level
		if check.Message == "" {
			t.Errorf("规则 %q 缺少文案", check.ID)
		}
	}
	if ids[CSRCheckSANPresent] != CSRCheckWarn {
		t.Errorf("san-present 等级 = %q，期望 warn", ids[CSRCheckSANPresent])
	}
	if ids[CSRCheckCNInSAN] != CSRCheckWarn {
		t.Errorf("cn-in-san 等级 = %q，期望 warn", ids[CSRCheckCNInSAN])
	}
	if ids[CSRCheckSignatureValid] != CSRCheckPass {
		t.Errorf("signature-valid 等级 = %q，期望 pass", ids[CSRCheckSignatureValid])
	}
}

// TestCSRCheckRejectsGarbage 验证非法输入被拒绝。
func TestCSRCheckRejectsGarbage(t *testing.T) {
	_, err := CSRCheck(&CSRCheckRequest{
		Input: PemBundle{Data: "not a csr", Format: "pem"},
	})
	if err == nil {
		t.Fatal("非法输入应报错")
	}
}
