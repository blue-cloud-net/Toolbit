package api

import (
	"testing"
)

// testSecret 是测试用的固定密钥。
var testSecret = []byte("0123456789abcdef0123456789abcdef")

// TestVisitorKeyIsPseudoAnonymous 验证访客键是伪匿名值而非原值。
func TestVisitorKeyIsPseudoAnonymous(t *testing.T) {
	raw := "b3f1c2de-4a56-7890-abcd-ef1234567890"
	key, err := visitorKey(testSecret, raw)
	if err != nil {
		t.Fatalf("派生访客键失败: %v", err)
	}
	if key == "" {
		t.Fatal("访客键不应为空")
	}
	if len(key) != 32 {
		t.Errorf("访客键长度 = %d，期望 32 个十六进制字符", len(key))
	}
	if key == raw {
		t.Error("访客键不得等于原值")
	}

	// 同一原值始终得到同一键（可算累计访客）。
	again, err := visitorKey(testSecret, raw)
	if err != nil {
		t.Fatalf("派生访客键失败: %v", err)
	}
	if again != key {
		t.Error("同一原值应得到同一访客键")
	}

	// 不同密钥得到不同键（换实例即换标识）。
	other, err := visitorKey([]byte("ffffffffffffffffffffffffffffffff"), raw)
	if err != nil {
		t.Fatalf("派生访客键失败: %v", err)
	}
	if other == key {
		t.Error("不同密钥应得到不同访客键")
	}
}

// TestVisitorKeyRejectsInvalidFormat 验证非法标识被拒绝。
func TestVisitorKeyRejectsInvalidFormat(t *testing.T) {
	invalid := []string{
		"",
		"has space",
		"has/slash",
		"has\nnewline",
		"has\"quote",
		"waytoolongidentifiervalue-that-definitely-exceeds-the-sixtyfour-character-limit",
	}
	for _, raw := range invalid {
		key, err := visitorKey(testSecret, raw)
		if err != nil {
			t.Fatalf("派生访客键失败（%q）: %v", raw, err)
		}
		if key != "" {
			t.Errorf("非法标识 %q 应被拒绝，却得到 %q", raw, key)
		}
	}
}

// TestIPDayHashRotatesDaily 验证日盐按日轮换：同日相同、跨日不同。
func TestIPDayHashRotatesDaily(t *testing.T) {
	day1, err := ipDayHash(testSecret, "203.0.113.7", "2026-11-10")
	if err != nil {
		t.Fatalf("派生日盐哈希失败: %v", err)
	}
	day1Again, err := ipDayHash(testSecret, "203.0.113.7", "2026-11-10")
	if err != nil {
		t.Fatalf("派生日盐哈希失败: %v", err)
	}
	if day1 != day1Again {
		t.Error("同一天同一 IP 的哈希应保持稳定")
	}

	day2, err := ipDayHash(testSecret, "203.0.113.7", "2026-11-11")
	if err != nil {
		t.Fatalf("派生日盐哈希失败: %v", err)
	}
	if day1 == day2 {
		t.Error("跨日的哈希应不同，否则可跨日关联同一 IP")
	}

	otherIP, err := ipDayHash(testSecret, "198.51.100.9", "2026-11-10")
	if err != nil {
		t.Fatalf("派生日盐哈希失败: %v", err)
	}
	if day1 == otherIP {
		t.Error("不同 IP 的哈希不应相同")
	}
}
