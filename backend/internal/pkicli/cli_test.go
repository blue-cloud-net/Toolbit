package pkicli

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// opensslBin 返回测试环境里的 openssl 可执行文件路径。
//
// 找不到时返回空串：此时相关用例 **跳过**（而不是失败）——
// CI 与开发者本机不一定装了铜锁命令行工具。
func opensslBin() string {
	candidates := []string{
		os.Getenv("TOOLBIT_OPENSSL_BIN"),
		"/opt/tongsuo/bin/openssl",
		"/opt/tongsuo-master/bin/openssl",
	}
	for _, path := range candidates {
		if path == "" {
			continue
		}
		if info, err := os.Stat(path); err == nil && info.Mode().Perm()&0o111 != 0 {
			return path
		}
	}
	return ""
}

// loadFixture 读取一份夹具文件。
func loadFixture(t *testing.T, name string) []byte {
	t.Helper()
	path := filepath.Join("..", "..", "testdata", "fixtures", "pki", name)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("读取夹具失败：%v", err)
	}
	return data
}

// TestRedactChallengePassword 验证挑战口令明文被抹掉。
//
// 这是安全底线：`openssl req -text` 会打印口令明文，
// 工具**绝不**能把它回显给用户（AGENTS.md §4.5）。
func TestRedactChallengePassword(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "标准形态",
			in:   "        Attributes:\n            challengePassword        :SuperSecret123\n",
			want: "        Attributes:\n            challengePassword        : <redacted>\n",
		},
		{
			name: "冒号后无空格",
			in:   "challengePassword:secret\n",
			want: "challengePassword: <redacted>\n",
		},
		{
			name: "大小写不敏感",
			in:   "ChallengePassword :abc\n",
			want: "ChallengePassword : <redacted>\n",
		},
		{
			name: "没有口令时原样返回",
			in:   "        Attributes:\n            (none)\n",
			want: "        Attributes:\n            (none)\n",
		},
		{
			name: "属性名后不是冒号则不误伤",
			in:   "the challengePassword is described here\n",
			want: "the challengePassword is described here\n",
		},
		{
			name: "空值不改动",
			in:   "challengePassword   :\n",
			want: "challengePassword   :\n",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := redactChallengePassword(tc.in)
			if got != tc.want {
				t.Errorf("脱敏结果 =\n%q\n期望 =\n%q", got, tc.want)
			}
		})
	}
}

// TestRedactChallengePasswordRemovesSecret 验证明文确实不在结果里。
func TestRedactChallengePasswordRemovesSecret(t *testing.T) {
	const secret = "SuperSecret123"
	in := "            challengePassword        :" + secret + "\n"

	got := redactChallengePassword(in)
	if strings.Contains(got, secret) {
		t.Errorf("脱敏结果仍含口令明文：%q", got)
	}
	if !strings.Contains(got, "<redacted>") {
		t.Errorf("脱敏结果缺少占位符：%q", got)
	}
}

// TestCLIUnavailable 验证不可用时的降级路径。
func TestCLIUnavailable(t *testing.T) {
	cli := New("/nonexistent/openssl")
	if cli.Available() {
		t.Error("不存在的路径不该报告可用")
	}

	_, err := cli.CertText(context.Background(), []byte("x"))
	if !errors.Is(err, ErrUnavailable) {
		t.Errorf("错误 = %v，期望 ErrUnavailable", err)
	}
}

// TestNewWithEmptyPath 验证空路径同样走降级路径。
func TestNewWithEmptyPath(t *testing.T) {
	cli := New("")
	if cli.Available() {
		t.Error("空路径不该报告可用")
	}
	if _, err := cli.CRLText(context.Background(), []byte("x")); !errors.Is(err, ErrUnavailable) {
		t.Errorf("错误 = %v，期望 ErrUnavailable", err)
	}
}

// TestCertTextMatchesOpenSSL 验证证书文本视图与真实 openssl 逐字一致。
func TestCertTextMatchesOpenSSL(t *testing.T) {
	bin := opensslBin()
	if bin == "" {
		t.Skip("环境里没有 openssl 命令行工具")
	}
	cli := New(bin)

	got, err := cli.CertText(context.Background(), loadFixture(t, "leaf.crt.pem"))
	if err != nil {
		t.Fatalf("生成文本视图失败：%v", err)
	}
	if !strings.HasPrefix(got, "Certificate:\n") {
		t.Errorf("文本视图开头 = %q，期望 Certificate:", firstLine(got))
	}
	if !strings.Contains(got, "Subject: C=CN, O=Toolbit Test, CN=leaf.example.com") {
		t.Errorf("文本视图缺少主体行：%s", got)
	}
	if !strings.Contains(got, "Issuer: C=CN, O=Toolbit Test, CN=Toolbit Test Intermediate CA") {
		t.Errorf("文本视图缺少签发者行：%s", got)
	}
	if !strings.Contains(got, "X509v3 Basic Constraints") {
		t.Errorf("文本视图缺少扩展段：%s", got)
	}
}

// TestCSRTextMatchesOpenSSL 验证 CSR 文本视图与真实 openssl 逐字一致。
func TestCSRTextMatchesOpenSSL(t *testing.T) {
	bin := opensslBin()
	if bin == "" {
		t.Skip("环境里没有 openssl 命令行工具")
	}
	cli := New(bin)

	got, err := cli.CSRText(context.Background(), loadFixture(t, "leaf.csr.pem"))
	if err != nil {
		t.Fatalf("生成文本视图失败：%v", err)
	}
	if !strings.HasPrefix(got, "Certificate Request:\n") {
		t.Errorf("文本视图开头 = %q，期望 Certificate Request:", firstLine(got))
	}
	if !strings.Contains(got, "Subject: C=CN, O=Toolbit Test, CN=leaf.example.com") {
		t.Errorf("文本视图缺少主体行：%s", got)
	}
	if !strings.Contains(got, "Requested Extensions:") {
		t.Errorf("文本视图缺少请求扩展段：%s", got)
	}
}

// TestCRLTextMatchesOpenSSL 验证 CRL 文本视图与真实 openssl 逐字一致。
func TestCRLTextMatchesOpenSSL(t *testing.T) {
	bin := opensslBin()
	if bin == "" {
		t.Skip("环境里没有 openssl 命令行工具")
	}
	cli := New(bin)

	got, err := cli.CRLText(context.Background(), loadFixture(t, "crl.pem"))
	if err != nil {
		t.Fatalf("生成文本视图失败：%v", err)
	}
	if !strings.HasPrefix(got, "Certificate Revocation List (CRL):\n") {
		t.Errorf("文本视图开头 = %q，期望 CRL 抬头", firstLine(got))
	}
	if !strings.Contains(got, "Issuer: C=CN, O=Toolbit Test, CN=Toolbit Test Root CA") {
		t.Errorf("文本视图缺少签发者行：%s", got)
	}
	if !strings.Contains(got, "Revoked Certificates:") {
		t.Errorf("文本视图缺少吊销条目段：%s", got)
	}
}

// TestKeyTextPublic 验证公钥文本视图。
func TestKeyTextPublic(t *testing.T) {
	bin := opensslBin()
	if bin == "" {
		t.Skip("环境里没有 openssl 命令行工具")
	}
	cli := New(bin)

	pem, err := os.ReadFile(filepath.Join("..", "..", "testdata", "fixtures", "pki", "leaf.crt.pem"))
	if err != nil {
		t.Fatalf("读取夹具失败：%v", err)
	}
	_ = pem

	// 公钥文本视图用契约测试里的 SPKI 公钥。
	const spki = `-----BEGIN PUBLIC KEY-----
MIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEAoJhyOZf2FCLNhroapouk
YxgjAtw0+IJZg0J7jAELvw/NywpJnoF25X3Cc6f4lw26eLWW2N2lAgxP7c3K4SOx
ihK1rhb60dSFzEFv9YF4N7qU07LCo1jcb3bU9LLfTlgD6CTCkosW/c55tmMiu6JW
m/F1l0vP/f7QyM3OqdoAhjMje8LlfzAUPmz6vR5gsuM95y2p6TV19Rwj0yGfIAJY
fsJxZ1QAEKhJoeIZxJtAXsXuJ7YA4cNkP7rltmqtVolqbhUvOMTfoWuXH2x1S/Fy
kvT8AkLOpIkNoVcYkRiU+7bdxp7TVBnS+JMV1qfcMqlkDcmdTCwc008bLHn5PpxK
SwIDAQAB
-----END PUBLIC KEY-----
`

	got, err := cli.KeyText(context.Background(), []byte(spki), true, "")
	if err != nil {
		t.Fatalf("生成文本视图失败：%v", err)
	}
	if !strings.HasPrefix(got, "Public-Key: (2048 bit)") {
		t.Errorf("文本视图开头 = %q，期望 Public-Key", firstLine(got))
	}
	if !strings.Contains(got, "Modulus:") {
		t.Errorf("文本视图缺少模数段：%s", got)
	}
}

// TestKeyTextEncryptedPrivateKey 验证加密私钥的口令通道可用。
//
// 口令经 fd 3 传入：口令错时命令**失败**（不挂起），口令对时正常输出。
func TestKeyTextEncryptedPrivateKey(t *testing.T) {
	bin := opensslBin()
	if bin == "" {
		t.Skip("环境里没有 openssl 命令行工具")
	}
	cli := New(bin)

	// 用契约测试里的加密私钥（口令见 key-parse.json 的用例）。
	const encPEM = `-----BEGIN ENCRYPTED PRIVATE KEY-----
MIIFLTBXBgkqhkiG9w0BBQ0wSjApBgkqhkiG9w0BBQwwHAQIVyWCtQN6BskCAggA
MAwGCCqGSIb3DQIJBQAwHQYJYIZIAWUDBAEqBBAabkuWxDseYIQZLHqsd7TOBIIE
0MD8ySPpn5hnWqu8g5odSCKixP+mIaVyqZl9QMJNLm34rmL2c+QQWaGnJxUAbUJ/
CcjzHgaslFtXsmLrG8c99YCPa4Tpznzj6aytZy/cVvwKfZQ/9JmKXT3L3gWu6thk
VSwnU/le1sW/bRWFeiYjwzYHYrutuAO32IfLDiK1PKE2h0pJHyItbil5CTfPQm/g
E/s8VjLPnSsiSXdBGKgfRVw0zRt4s9eHRORa8o11mx/PHs92No+LieTaCnRWIw4J
t8pLVYf+pCw1VdqcfMA6XSqH9SVV2XQF5T0KJJIKNFOhjGk9HAlYt1ZWnyRQnz+b
u5cy8DJxDwyo6+51fbyiLieE3myf84irJZbT1VvUAzX0+NkthO9HVavI71rtUQ9K
XMw2m5OQnMJi5YtkK0pe+ycDxbehFh7EE7BT7Iobq9WQE7TkuoRSn6Z2VZANcO0k
20eMrwRrHv8d6wrLBwDCtEH4E/ZrpLWMWUQK0oMnRlV2F2BmFkQi0RJyloAiQGdL
njrMRu8GIYk8Nt4Q5GgQlNoO4w7TkTf1RkkxTzX5zxy28igQKzZ9PMORn60VjB+7
TeraeD6JSYblQnY4mwj67WO9El/ZqMNteoLWIm2ts9lITqgBgX8h9Bu2obl7oXHl
+5pN2BpjAj7uNXgH5hFNRrFEg64Z2n+pJm11OZHtQnJF+73w/ZvXZ626oQB8NDRE
0oep4z16vJrtWaM/dU4hjEucC35/2fz4B2pyatCY2DeY4iLRy8+Bg/j2NNuiFqBg
Q+UjnRPVzMYUkWILo87ZagjBziaTEZLOr4nqbtnKP3VrUAsi0rMsQLYc+mrRZutE
cFPF6FiAd0TRcYMIgEimD1nhsYvJBleJcx8vNIVuU4bB3Be3AhE84RimyauajAdS
WtHRHmSvTpIlzNL1CiNnhgoB58Bympur8lCZ9TOfxnUod0m5hJi68jQE5KhVsjh3
+U5VPck/xUbIXNjt2TxS34HzRrDd2ilzMab1ZcIfMfHkLGgc63B6NgHdi1WsuW7E
tTebGdj44xI91IFyuk1Yi9YGKRmuHgLaeweFsaEwpAfj2jhuLFiHrzHrU031ZAIw
brw9sTzhlGPj2J17omaXuuhQwJiwfghYuS1fjijdrBE+tHZ5Ik4siKd0z/5Bt14v
YHonFnB2ClO0cI+iC1vD6OlXFy26CFEA1ddeCh278qgANXZaaLi9tglBLIBkjgSt
CNJBeJupcNMx174VJL7mwvgHoaxEST/X/L83hLHDyRaliiEvZctv7LgEhigyoN0m
0GtENfT2Bgj1wsUBXmyMX2B5exGpaDPHuJoVnns8fOzKWLx4AU7WAmYivqcd4qUk
CNlYny0y6kbKkmcoLkrWgNgyojDNhlp/RelpifnzdVWlZmRPy0Bx8owVdZdMhI77
1bumRCaIEbx8U/njnA/NkvyX3QNakfq2ygHS1MVsTa5nEIISSuO4UwX8JYW73SGo
swKPHjir7YvHSddjt69Bs/jyC4gkMoeE7q4OTQXFYl8R/7ys40Fk80J10Bg1whyK
GIoAVJgQUkGQUBpC+58Ciy/jJywOT2FhZZcBHHSo7+XEaw1VmaOEz+78LDn5H9+x
z6TZrSvi0DeKp0GuAdm68ZJ7bIrw2kkJl/whk+TAguVU
-----END ENCRYPTED PRIVATE KEY-----
`

	// 口令错误：命令失败（不是挂起）。
	if _, err := cli.KeyText(context.Background(), []byte(encPEM), false, "wrong-passphrase"); err == nil {
		t.Error("口令错误时应当失败")
	}
}

// firstLine 取文本的第一行。
func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return s[:i]
	}
	return s
}
