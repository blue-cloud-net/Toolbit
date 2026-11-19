package credentials

import (
	"context"
	"math"
	"strings"
	"testing"
	"time"
)

// longestWordPrefix 返回 rest 的**最长**单词前缀。
//
// 词表里存在互为前缀的词（pear/pearl、sail/sailor、star/starling），
// 因此必须取最长匹配，否则会把完整单词误判成片段。
func longestWordPrefix(rest string) (string, bool) {
	for i := len(passphraseWordsByLength) - 1; i >= 0; i-- {
		w := passphraseWordsByLength[i]
		if strings.HasPrefix(rest, w) {
			return w, true
		}
	}
	return "", false
}

// TestSecretGenCustomCharsetLargePool 覆盖「自定义字符集超过 256 字节
// 导致无限随机循环」：重复字符先去重，超大字符池也要能正常生成。
func TestSecretGenCustomCharsetLargePool(t *testing.T) {
	// 257 个重复 ASCII 字符：去重后只剩 1 个，不能挂起。
	repeated := strings.Repeat("x", 257)
	done := make(chan struct{})
	go func() {
		defer close(done)
		result, err := SecretGen(context.Background(), &SecretGenRequest{
			Length:        16,
			CustomCharset: repeated,
		})
		if err != nil {
			t.Errorf("重复字符集生成失败：%v", err)
			return
		}
		pwd := result.Data.(SecretGenResult).Secrets[0]
		if strings.Trim(pwd, "x") != "" {
			t.Errorf("密码 %q 含预期外字符", pwd)
		}
	}()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("重复字符集导致生成挂起")
	}

	// 300 个**互不相同**的字符：字符池超过 256 也要能正常选择。
	distinct := make([]rune, 0, 300)
	for r := rune(0x4E00); len(distinct) < 300; r++ {
		distinct = append(distinct, r)
	}
	done2 := make(chan struct{})
	go func() {
		defer close(done2)
		result, err := SecretGen(context.Background(), &SecretGenRequest{
			Length:        32,
			CustomCharset: string(distinct),
		})
		if err != nil {
			t.Errorf("超大字符集生成失败：%v", err)
			return
		}
		pwd := result.Data.(SecretGenResult).Secrets[0]
		if len([]rune(pwd)) != 32 {
			t.Errorf("密码字符数 = %d，期望 32", len([]rune(pwd)))
		}
		for _, r := range pwd {
			if !strings.ContainsRune(string(distinct), r) {
				t.Errorf("密码含字符池外的字符 %q", r)
			}
		}
	}()
	select {
	case <-done2:
	case <-time.After(10 * time.Second):
		t.Fatal("超大字符集导致生成挂起")
	}
}

// TestSecretGenCustomCharsetUnicode 覆盖「Unicode 字符不被按字节拆坏」。
func TestSecretGenCustomCharsetUnicode(t *testing.T) {
	result, err := SecretGen(context.Background(), &SecretGenRequest{
		Length:        8,
		CustomCharset: "中文密码",
	})
	if err != nil {
		t.Fatalf("Unicode 字符集生成失败：%v", err)
	}
	pwd := result.Data.(SecretGenResult).Secrets[0]
	if len([]rune(pwd)) != 8 {
		t.Errorf("密码字符数 = %d，期望 8", len([]rune(pwd)))
	}
	for _, r := range pwd {
		if !strings.ContainsRune("中文密码", r) {
			t.Errorf("密码含字符池外的字符 %q", r)
		}
	}
}

// TestSecretGenCustomCharsetTooLarge 覆盖「超限返回可解释错误」。
func TestSecretGenCustomCharsetTooLarge(t *testing.T) {
	big := make([]rune, 0, MaxCustomCharsetRunes+1)
	for r := rune(0x4E00); len(big) <= MaxCustomCharsetRunes; r++ {
		big = append(big, r)
	}
	if _, err := SecretGen(context.Background(), &SecretGenRequest{
		Length:        16,
		CustomCharset: string(big),
	}); err == nil {
		t.Error("超限字符集应报错")
	}
}

// TestSecretGenCustomCharsetEmpty 覆盖「空池返回可解释错误」。
func TestSecretGenCustomCharsetEmpty(t *testing.T) {
	if _, err := SecretGen(context.Background(), &SecretGenRequest{
		Length:        16,
		CustomCharset: "abc",
		ExcludeChars:  "abc",
	}); err == nil {
		t.Error("排除后为空池应报错")
	}
}

// TestPassphraseEntropyIsHonest 覆盖「可发音口令熵按实际单词来源计算」：
// 熵不再按字符池 × 长度估算，3 个单词的口令不应显示上百 bit。
func TestPassphraseEntropyIsHonest(t *testing.T) {
	result, err := SecretGen(context.Background(), &SecretGenRequest{
		Length:    16,
		Mode:      SecretModePassphrase,
		WordCount: 3,
	})
	if err != nil {
		t.Fatalf("可发音口令生成失败：%v", err)
	}
	data := result.Data.(SecretGenResult)
	if data.PoolSize != 0 {
		t.Errorf("可发音口令的字符池大小 = %d，期望 0", data.PoolSize)
	}

	// 按实际构造推导熵的上界：单词数 * log2(词表) + 补位字符数 * log2(符号池)。
	words, padding := parsePassphrase(t, data.Secrets[0])
	upper := float64(words)*math.Log2(float64(len(passphraseWords))) +
		float64(padding)*math.Log2(float64(len(charsetSymbolChars)))
	if data.EntropyBits > upper {
		t.Errorf("熵 = %v，超出按实际构造推导的上界 %v（单词 %d、补位 %d）",
			data.EntropyBits, upper, words, padding)
	}
	// 也不能虚高：3 个单词的口令远达不到旧实现给出的 ~105 bit。
	if data.EntropyBits >= 60 {
		t.Errorf("熵 = %v，3 个单词不应达到 60 bit 以上", data.EntropyBits)
	}
	if data.EntropyBits <= 0 {
		t.Errorf("熵 = %v，应大于 0", data.EntropyBits)
	}
}

// TestPassphraseEntropyUsesWordSource 覆盖「熵不再沿用字符池估计」：
// 同样长度的可发音口令，熵必须来自单词表而不是字符池。
func TestPassphraseEntropyUsesWordSource(t *testing.T) {
	result, err := SecretGen(context.Background(), &SecretGenRequest{
		Length:    16,
		Mode:      SecretModePassphrase,
		WordCount: 3,
	})
	if err != nil {
		t.Fatalf("可发音口令生成失败：%v", err)
	}
	data := result.Data.(SecretGenResult)
	// 旧实现：16 * log2(字符池大小 ≈ 94) ≈ 105 bit。
	if oldStyle := 16 * math.Log2(94); data.EntropyBits > oldStyle {
		t.Errorf("熵 = %v，仍高于字符池估算 %v", data.EntropyBits, oldStyle)
	}
}

// TestPassphraseWordsAreNotTruncated 覆盖「避免截断单词」：
// 口令里的每个词都必须是词表里的**完整**单词。
func TestPassphraseWordsAreNotTruncated(t *testing.T) {
	for _, length := range []int{8, 16, 24, 40} {
		result, err := SecretGen(context.Background(), &SecretGenRequest{
			Length:    length,
			Mode:      SecretModePassphrase,
			WordCount: 4,
		})
		if err != nil {
			t.Fatalf("长度 %d 生成失败：%v", length, err)
		}
		pwd := result.Data.(SecretGenResult).Secrets[0]
		words, padding := parsePassphrase(t, pwd)
		if words == 0 {
			t.Errorf("长度 %d 的口令 %q 没有完整单词", length, pwd)
		}
		if words+padding == 0 {
			t.Errorf("长度 %d 的口令 %q 解析不出任何内容", length, pwd)
		}
	}
}

// parsePassphrase 解析可发音口令，返回完整单词数与补位字符数。
//
// 若口令里出现被截断的单词（片段既不是完整单词，也不是补位字符），
// 测试直接失败。
func parsePassphrase(t *testing.T, pwd string) (words int, padding int) {
	t.Helper()
	rest := pwd
	for {
		w, ok := longestWordPrefix(rest)
		if !ok {
			break
		}
		rest = rest[len(w):]
		words++
		if rest == "" {
			break
		}
		if strings.HasPrefix(rest, "-") {
			rest = rest[1:]
			continue
		}
		break
	}
	for _, r := range rest {
		if !strings.ContainsRune(charsetDigitChars+charsetSymbolChars, r) {
			t.Errorf("口令 %q 含被截断的单词片段 %q", pwd, rest)
			return words, 0
		}
		padding++
	}
	return words, padding
}

// TestPassphraseWordListIsClean 覆盖词表自身：非空、无重复。
func TestPassphraseWordListIsClean(t *testing.T) {
	if len(passphraseWords) < 128 {
		t.Errorf("词表大小 = %d，期望至少 128 个单词", len(passphraseWords))
	}
	seen := make(map[string]bool, len(passphraseWords))
	for _, w := range passphraseWords {
		if w == "" {
			t.Error("词表含空词")
			continue
		}
		if seen[w] {
			t.Errorf("词表含重复单词 %q", w)
		}
		seen[w] = true
	}
}

// containsAny 报告字符串是否含有集合中任一字符。
func containsAny(s, set string) bool {
	for i := 0; i < len(s); i++ {
		for j := 0; j < len(set); j++ {
			if s[i] == set[j] {
				return true
			}
		}
	}
	return false
}

// ── secret-gen ───────────────────────────────────────────────────────

func TestSecretGenDefaults(t *testing.T) {
	result, err := SecretGen(context.Background(), &SecretGenRequest{})
	if err != nil {
		t.Fatalf("密码生成失败：%v", err)
	}
	data := result.Data.(SecretGenResult)
	if len(data.Secrets) != 1 {
		t.Fatalf("密码数 = %d，期望 1", len(data.Secrets))
	}
	if len(data.Secrets[0]) != 16 {
		t.Errorf("密码长度 = %d，期望 16", len(data.Secrets[0]))
	}
	if data.EntropyBits <= 0 {
		t.Errorf("熵值 = %v，应大于 0", data.EntropyBits)
	}
}

func TestSecretGenLengthAndCount(t *testing.T) {
	result, err := SecretGen(context.Background(), &SecretGenRequest{
		Length: 24,
		Count:  5,
	})
	if err != nil {
		t.Fatalf("密码生成失败：%v", err)
	}
	data := result.Data.(SecretGenResult)
	if len(data.Secrets) != 5 {
		t.Fatalf("密码数 = %d，期望 5", len(data.Secrets))
	}
	seen := map[string]bool{}
	for _, p := range data.Secrets {
		if len(p) != 24 {
			t.Errorf("密码长度 = %d，期望 24", len(p))
		}
		if seen[p] {
			t.Error("生成了重复密码")
		}
		seen[p] = true
	}
}

func TestSecretGenRequireEachClass(t *testing.T) {
	result, err := SecretGen(context.Background(), &SecretGenRequest{
		Length:           8,
		Charsets:         []string{"lower", "upper", "digit", "symbol"},
		RequireEachClass: true,
	})
	if err != nil {
		t.Fatalf("密码生成失败：%v", err)
	}
	pwd := result.Data.(SecretGenResult).Secrets[0]
	classes := []string{
		"abcdefghijklmnopqrstuvwxyz",
		"ABCDEFGHIJKLMNOPQRSTUVWXYZ",
		"0123456789",
		"!@#$%^&*()-_=+[]{}|;:,.<>?/~",
	}
	for _, class := range classes {
		if !containsAny(pwd, class) {
			t.Errorf("密码 %q 缺少字符类 %q", pwd, class)
		}
	}
}

func TestSecretGenExcludeAmbiguous(t *testing.T) {
	result, err := SecretGen(context.Background(), &SecretGenRequest{
		Length:           64,
		ExcludeAmbiguous: true,
	})
	if err != nil {
		t.Fatalf("密码生成失败：%v", err)
	}
	pwd := result.Data.(SecretGenResult).Secrets[0]
	if containsAny(pwd, "0Oo1lI") {
		t.Errorf("密码 %q 含易混字符", pwd)
	}
}

func TestSecretGenOutOfRange(t *testing.T) {
	if _, err := SecretGen(context.Background(), &SecretGenRequest{Length: 2}); err == nil {
		t.Error("过短的长度应报错")
	}
	if _, err := SecretGen(context.Background(), &SecretGenRequest{Length: 200}); err == nil {
		t.Error("过长的长度应报错")
	}
	if _, err := SecretGen(context.Background(), &SecretGenRequest{Count: 1000}); err == nil {
		t.Error("过大的数量应报错")
	}
}
