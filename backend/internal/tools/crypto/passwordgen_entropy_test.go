package crypto

import (
	"context"
	"math"
	"testing"
)

// genEntropy 运行一次 password-gen 并取回熵。
func genEntropy(t *testing.T, req *PasswordGenRequest) float64 {
	t.Helper()
	result, err := PasswordGen(context.Background(), req)
	if err != nil {
		t.Fatalf("生成失败：%v", err)
	}
	return result.Data.(PasswordGenResult).EntropyBits
}

// TestEntropyMethodIsReported 覆盖「响应必须说明熵是怎么算出来的」。
func TestEntropyMethodIsReported(t *testing.T) {
	result, err := PasswordGen(context.Background(), &PasswordGenRequest{
		Length: 16,
		Count:  1,
	})
	if err != nil {
		t.Fatalf("生成失败：%v", err)
	}
	data := result.Data.(PasswordGenResult)
	if data.EntropyMethod != EntropyMethodCharset {
		t.Errorf("熵计算方式 = %q，期望 %q", data.EntropyMethod, EntropyMethodCharset)
	}

	pass, err := PasswordGen(context.Background(), &PasswordGenRequest{
		Length:   24,
		Count:    1,
		Template: PasswordTemplatePassphrase,
	})
	if err != nil {
		t.Fatalf("生成可发音口令失败：%v", err)
	}
	passData := pass.Data.(PasswordGenResult)
	if passData.EntropyMethod != EntropyMethodPassphrase {
		t.Errorf("可发音口令的熵计算方式 = %q，期望 %q",
			passData.EntropyMethod, EntropyMethodPassphrase)
	}
}

// TestConstrainedEntropyIsNotInflated 覆盖「启用每类至少一个后，
// 报告的熵不得高于字符池 × 长度的朴素公式」。
//
// 朴素公式把「每类至少一个」当成「完全自由选择」，会**高估**实际取值空间。
func TestConstrainedEntropyIsNotInflated(t *testing.T) {
	charsets := []string{CharsetLower, CharsetUpper, CharsetDigit, CharsetSymbol}
	pool, _, err := buildPool(&PasswordGenRequest{Charsets: charsets})
	if err != nil {
		t.Fatalf("构造字符池失败：%v", err)
	}
	naive := 16 * math.Log2(float64(len(pool)))

	constrained := genEntropy(t, &PasswordGenRequest{
		Length:           16,
		Charsets:         charsets,
		RequireEachClass: true,
	})
	if constrained > naive {
		t.Errorf("受约束熵 = %v，高于朴素公式 %v", constrained, naive)
	}
	if constrained <= 0 {
		t.Errorf("受约束熵 = %v，应大于 0", constrained)
	}

	// 不加约束时，报告值应与朴素公式一致（容斥退化为单项）。
	free := genEntropy(t, &PasswordGenRequest{
		Length:           16,
		Charsets:         charsets,
		RequireEachClass: false,
	})
	if math.Abs(free-naive) > 1e-9 {
		t.Errorf("无约束熵 = %v，期望 %v", free, naive)
	}
}

// TestShortConstrainedEntropyIsHonest 覆盖「短口令不得虚报强度」。
//
// 两类字符（各 26 个）生成长度 4 的口令时，实际取值空间是
// 「至少含一个小写与一个大写」的字符串数 52⁴ − 26⁴ − 26⁴ = 6397664；
// 而朴素公式会给 52⁴ = 7311616。
func TestShortConstrainedEntropyIsHonest(t *testing.T) {
	got := genEntropy(t, &PasswordGenRequest{
		Length:           4,
		Charsets:         []string{CharsetLower, CharsetUpper},
		RequireEachClass: true,
	})
	want := math.Log2(6397664)
	if math.Abs(got-want) > 1e-6 {
		t.Errorf("熵 = %v，期望 %v（6397664 种取值空间）", got, want)
	}
}

// TestEntropyNeverExceedsPoolSpace 覆盖「任何参数组合下，
// 报告熵都不得超过字符池的取值空间」。
func TestEntropyNeverExceedsPoolSpace(t *testing.T) {
	cases := []PasswordGenRequest{
		{Length: 4, Charsets: []string{CharsetLower}, RequireEachClass: true},
		{Length: 8, Charsets: []string{CharsetLower, CharsetUpper}, RequireEachClass: true},
		{Length: 12, Charsets: []string{CharsetDigit, CharsetSymbol}, RequireEachClass: true},
		{Length: 32, Charsets: []string{CharsetLower, CharsetDigit}, RequireEachClass: true},
	}
	for _, req := range cases {
		got := genEntropy(t, &req)
		pool := 0.0
		for _, cs := range req.Charsets {
			switch cs {
			case CharsetLower:
				pool += 26
			case CharsetUpper:
				pool += 26
			case CharsetDigit:
				pool += 10
			case CharsetSymbol:
				pool += 32
			}
		}
		naive := float64(req.Length) * math.Log2(pool)
		if got > naive+1e-9 {
			t.Errorf("length=%d 熵 = %v，高于朴素公式 %v", req.Length, got, naive)
		}
	}
}

// TestEntropyWithLargePoolDoesNotOverflow 覆盖「大字符池与长口令组合下，
// 中间结果不得溢出」。
//
// 1024 字符的池配 128 位口令时，P^L 远超 float64 的表示范围，
// 因此熵必须用精确整数计算后再换算。
func TestEntropyWithLargePoolDoesNotOverflow(t *testing.T) {
	pool := make([]rune, 0, 1024)
	for r := rune(0x4E00); len(pool) < 1024; r++ {
		pool = append(pool, r)
	}
	custom := string(pool)

	got := genEntropy(t, &PasswordGenRequest{
		Length:        128,
		CustomCharset: custom,
	})
	naive := 128 * math.Log2(1024)
	if math.Abs(got-naive) > 1e-6 {
		t.Errorf("熵 = %v，期望 %v", got, naive)
	}
	if math.IsInf(got, 0) || math.IsNaN(got) {
		t.Errorf("熵 = %v，应为有限值", got)
	}
}
