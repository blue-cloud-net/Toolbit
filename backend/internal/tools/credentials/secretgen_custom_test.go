package credentials

import (
	"context"
	"testing"
)

// TestSecretGenCustomCharsetOverridesCharsets 覆盖「自定义字符集整体覆盖字符集选择」：
// 响应回显的字符集必须与**实际生效**的一致，不能仍回显被覆盖的那几类。
func TestSecretGenCustomCharsetOverridesCharsets(t *testing.T) {
	result, err := SecretGen(context.Background(), &SecretGenRequest{
		Length:        16,
		Charsets:      []string{CharsetLower, CharsetUpper},
		CustomCharset: "abc",
	})
	if err != nil {
		t.Fatalf("生成失败：%v", err)
	}
	data := result.Data.(SecretGenResult)
	if len(data.Charsets) != 0 {
		t.Errorf("回显的字符集 = %v，期望为空（已被自定义字符集覆盖）", data.Charsets)
	}
	if data.PoolSize != 3 {
		t.Errorf("字符池大小 = %d，期望 3（只含自定义字符）", data.PoolSize)
	}
	for _, secret := range data.Secrets {
		for _, r := range secret {
			if r != 'a' && r != 'b' && r != 'c' {
				t.Errorf("秘密 %q 含字符池外的字符 %q", secret, r)
			}
		}
	}
}
