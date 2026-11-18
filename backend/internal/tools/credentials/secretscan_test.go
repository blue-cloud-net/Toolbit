package credentials

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/blue-cloud-net/Toolbit/backend/internal/toolerr"
)

// scan 跑一次扫描并返回结果。
func scan(t *testing.T, content string, highEntropy bool) SecretScanResult {
	t.Helper()
	result, err := SecretScan(context.Background(), &SecretScanRequest{
		Content:     content,
		HighEntropy: highEntropy,
	})
	if err != nil {
		t.Fatalf("扫描失败：%v", err)
	}
	return result.Data.(SecretScanResult)
}

// findByRule 按规则标识找发现。
func findByRule(findings []SecretFinding, ruleID string) (SecretFinding, bool) {
	for _, f := range findings {
		if f.RuleID == ruleID {
			return f, true
		}
	}
	return SecretFinding{}, false
}

// TestSecretScanFindsPrivateKeyBlock 覆盖跨行私钥块。
func TestSecretScanFindsPrivateKeyBlock(t *testing.T) {
	content := "配置文件开始\n-----BEGIN RSA PRIVATE KEY-----\nMIIEowIBAAKCAQEA\n-----END RSA PRIVATE KEY-----\n配置结束"
	data := scan(t, content, false)

	f, ok := findByRule(data.Findings, "private_key_pem")
	if !ok {
		t.Fatalf("未发现私钥块：%+v", data.Findings)
	}
	if f.Line != 2 {
		t.Errorf("行号 = %d，期望 2", f.Line)
	}
	if f.Category != ScanCategoryPrivateKey {
		t.Errorf("类别 = %s，期望 %s", f.Category, ScanCategoryPrivateKey)
	}
	if f.Mask != "****" {
		t.Errorf("私钥遮罩 = %q，期望完全遮蔽", f.Mask)
	}
	if f.ValueLength == 0 {
		t.Error("私钥载荷长度不应为 0")
	}
	if data.Counts.PrivateKey != 1 {
		t.Errorf("私钥计数 = %d，期望 1", data.Counts.PrivateKey)
	}
}

// TestSecretScanFindsOpenSSHPrivateKey 覆盖 OpenSSH 私钥。
func TestSecretScanFindsOpenSSHPrivateKey(t *testing.T) {
	content := "id_rsa 内容：ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIExampleKeyMaterialOnly"
	data := scan(t, content, false)
	f, ok := findByRule(data.Findings, "ssh_private_key")
	if !ok {
		t.Fatalf("未发现 SSH 私钥：%+v", data.Findings)
	}
	if f.Mask != "****" {
		t.Errorf("SSH 私钥遮罩 = %q，期望完全遮蔽", f.Mask)
	}
}

// TestSecretScanFindsTokenPrefixes 覆盖常见令牌前缀。
func TestSecretScanFindsTokenPrefixes(t *testing.T) {
	cases := []struct {
		name    string
		content string
		ruleID  string
	}{
		{"云厂商访问密钥", "AWS_KEY=AKIAIOSFODNN7EXAMPLE", "aws_access_key_id"},
		{"代码托管令牌", "TOKEN=ghp_abcdefghijklmnopqrstuvwxyz0123456789", "github_token"},
		{"JWT", "jwt=eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiIxMjM0NTY3ODkwIn0.dozjgNryP4J3jVmNHl0w5N_XgL0n3I9PlFUP0THsR8U", "jwt"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			data := scan(t, c.content, false)
			f, ok := findByRule(data.Findings, c.ruleID)
			if !ok {
				t.Fatalf("未发现令牌：%+v", data.Findings)
			}
			if f.Category != ScanCategoryToken {
				t.Errorf("类别 = %s，期望 %s", f.Category, ScanCategoryToken)
			}
			if !strings.HasPrefix(f.Mask, f.Mask[:4]) || !strings.Contains(f.Mask, "****") {
				t.Errorf("令牌遮罩 = %q，期望保留前缀并遮蔽其余", f.Mask)
			}
		})
	}
}

// TestSecretScanFindsURLCredential 覆盖 URL 内嵌凭据。
func TestSecretScanFindsURLCredential(t *testing.T) {
	content := "DATABASE_URL=postgres://admin:S3cr3tP@ss@db.internal:5432/app"
	data := scan(t, content, false)
	f, ok := findByRule(data.Findings, "url_credential")
	if !ok {
		t.Fatalf("未发现 URL 凭据：%+v", data.Findings)
	}
	if f.Mask != "****" {
		t.Errorf("URL 凭据遮罩 = %q，期望完全遮蔽", f.Mask)
	}
	if f.ValueLength != len("S3cr3tP@ss") {
		t.Errorf("口令长度 = %d，期望 %d", f.ValueLength, len("S3cr3tP@ss"))
	}
}

// TestSecretScanFindsAssignedSecret 覆盖「配置键 = 值」。
func TestSecretScanFindsAssignedSecret(t *testing.T) {
	cases := []string{
		"password: hunter2",
		"DB_PASSWORD=\"hunter2\"",
		"client_secret = 'hunter2'",
		"api_key=hunter2",
	}
	for _, content := range cases {
		t.Run(content, func(t *testing.T) {
			data := scan(t, content, false)
			f, ok := findByRule(data.Findings, "assigned_secret")
			if !ok {
				t.Fatalf("未发现疑似口令：%+v", data.Findings)
			}
			if f.Category != ScanCategoryPassword {
				t.Errorf("类别 = %s，期望 %s", f.Category, ScanCategoryPassword)
			}
			if f.Mask != "****" {
				t.Errorf("口令遮罩 = %q，期望完全遮蔽", f.Mask)
			}
		})
	}
}

// TestSecretScanIgnoresPlaceholders 覆盖占位符不应被报出来。
func TestSecretScanIgnoresPlaceholders(t *testing.T) {
	cases := []string{
		"password: changeme",
		"password: ${DB_PASSWORD}",
		"password: {{ vault_password }}",
		"password: <your-password>",
		"password: xxxx",
		"token_type: bearer",
	}
	for _, content := range cases {
		t.Run(content, func(t *testing.T) {
			data := scan(t, content, false)
			if _, ok := findByRule(data.Findings, "assigned_secret"); ok {
				t.Fatalf("占位符不应被报出：%+v", data.Findings)
			}
		})
	}
}

// TestSecretScanWithoutMatchReturnsEmptyArray 覆盖「无匹配时返回空数组」。
func TestSecretScanWithoutMatchReturnsEmptyArray(t *testing.T) {
	data := scan(t, "这是一段普通说明文字\n没有任何凭据。", false)
	if data.Findings == nil {
		t.Fatal("findings 不应为 null")
	}
	if len(data.Findings) != 0 {
		t.Fatalf("发现条数 = %d，期望 0", len(data.Findings))
	}
	if data.TotalFindings != 0 {
		t.Errorf("总条数 = %d，期望 0", data.TotalFindings)
	}
	if data.ScannedLines != 2 {
		t.Errorf("扫描行数 = %d，期望 2", data.ScannedLines)
	}
}

// TestSecretScanHighEntropyIsOptIn 覆盖高熵启发式默认关闭。
func TestSecretScanHighEntropyIsOptIn(t *testing.T) {
	content := "blob = 8f3c1d9e7b5a2c4f6e8d0b1a3c5e7f90"

	off := scan(t, content, false)
	if _, ok := findByRule(off.Findings, "high_entropy"); ok {
		t.Fatalf("高熵规则默认应关闭：%+v", off.Findings)
	}
	if off.HighEntropyEnabled {
		t.Error("响应应标明高熵规则未启用")
	}

	on := scan(t, content, true)
	f, ok := findByRule(on.Findings, "high_entropy")
	if !ok {
		t.Fatalf("显式开启后应发现高熵串：%+v", on.Findings)
	}
	if f.Severity != SeverityInfo {
		t.Errorf("严重程度 = %s，期望 %s", f.Severity, SeverityInfo)
	}
	if !on.HighEntropyEnabled {
		t.Error("响应应标明高熵规则已启用")
	}
}

// TestSecretScanHighEntropyIgnoresShortStrings 覆盖高熵规则的长度门槛。
func TestSecretScanHighEntropyIgnoresShortStrings(t *testing.T) {
	data := scan(t, "x = 8f3c1d9e7b5a", true)
	if _, ok := findByRule(data.Findings, "high_entropy"); ok {
		t.Fatalf("过短的串不应被报出：%+v", data.Findings)
	}
}

// TestSecretScanMaskNeverLeaksFullValue 覆盖「遮罩不回显完整凭据」。
func TestSecretScanMaskNeverLeaksFullValue(t *testing.T) {
	secrets := []string{
		"AKIAIOSFODNN7EXAMPLE",
		"ghp_abcdefghijklmnopqrstuvwxyz0123456789",
		"hunter2",
	}
	for _, secret := range secrets {
		content := "value=" + secret
		data := scan(t, content, false)
		for _, f := range data.Findings {
			if strings.Contains(f.Mask, secret) {
				t.Errorf("遮罩泄露了完整凭据：%q", f.Mask)
			}
		}
	}
}

// TestSecretScanPositionIsRuneBased 覆盖「列号按字符计」。
func TestSecretScanPositionIsRuneBased(t *testing.T) {
	content := "注释说明文字：password=hunter2"
	data := scan(t, content, false)
	f, ok := findByRule(data.Findings, "assigned_secret")
	if !ok {
		t.Fatalf("未发现疑似口令：%+v", data.Findings)
	}
	// 「注释说明文字：password=」是 16 个字符，口令从第 17 个字符开始。
	if f.Column != 17 {
		t.Errorf("列号 = %d，期望 17", f.Column)
	}
}

// TestSecretScanRejectsOversizedContent 覆盖体积上限。
func TestSecretScanRejectsOversizedContent(t *testing.T) {
	_, err := SecretScan(context.Background(), &SecretScanRequest{
		Content: strings.Repeat("a", MaxScanBytes+1),
	})
	var toolErr *toolerr.Error
	if !errors.As(err, &toolErr) {
		t.Fatalf("期望工具错误，实际 %v", err)
	}
	if toolErr.Code != toolerr.CodeInvalidField {
		t.Errorf("错误码 = %s，期望 %s", toolErr.Code, toolerr.CodeInvalidField)
	}
}

// TestSecretScanFindsAreSorted 覆盖「按行列升序」。
func TestSecretScanFindsAreSorted(t *testing.T) {
	content := "first=AKIAIOSFODNN7EXAMPLE\nsecond=ghp_abcdefghijklmnopqrstuvwxyz0123456789\nthird=password=hunter2"
	data := scan(t, content, false)
	if len(data.Findings) < 2 {
		t.Fatalf("发现条数 = %d，期望至少 2", len(data.Findings))
	}
	for i := 1; i < len(data.Findings); i++ {
		prev, cur := data.Findings[i-1], data.Findings[i]
		if cur.Line < prev.Line ||
			(cur.Line == prev.Line && cur.Column < prev.Column) {
			t.Fatalf("发现未按行列升序：%+v", data.Findings)
		}
	}
}
