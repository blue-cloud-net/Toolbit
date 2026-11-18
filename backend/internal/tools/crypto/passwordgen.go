package crypto

import (
	"context"

	"github.com/blue-cloud-net/Toolbit/backend/internal/cryptosvc"
	"github.com/blue-cloud-net/Toolbit/backend/internal/tools"
)

// 密码字符集。
const (
	// CharsetLower 是小写字母。
	CharsetLower = "lower"
	// CharsetUpper 是大写字母。
	CharsetUpper = "upper"
	// CharsetDigit 是数字。
	CharsetDigit = "digit"
	// CharsetSymbol 是符号。
	CharsetSymbol = "symbol"
)

const (
	// charsetLowerChars 是小写字母表。
	charsetLowerChars = "abcdefghijklmnopqrstuvwxyz"
	// charsetUpperChars 是大写字母表。
	charsetUpperChars = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	// charsetDigitChars 是数字表。
	charsetDigitChars = "0123456789"
	// charsetSymbolChars 是符号表。
	charsetSymbolChars = "!@#$%^&*()-_=+[]{}|;:,.<>?/~"
	// ambiguousChars 是易混字符。
	ambiguousChars = "0Oo1lI"
)

// 密码参数边界。
const (
	// MinPasswordLength 是密码最短长度。
	MinPasswordLength = 4
	// MaxPasswordLength 是密码最长长度。
	MaxPasswordLength = 128
	// MaxPasswordCount 是单次生成的最大数量。
	MaxPasswordCount = 100
	// MaxCustomCharsetRunes 是自定义字符集的**字符数**上限。
	//
	// 按字符数（而不是字节数）计：多字节字符同样只算一个。
	MaxCustomCharsetRunes = 1024
)

// 口令策略模板。
const (
	// PasswordTemplateSimple 是简单口令模板。
	PasswordTemplateSimple = "simple"
	// PasswordTemplateStrong 是强口令模板。
	PasswordTemplateStrong = "strong"
	// PasswordTemplatePin 是数字口令模板。
	PasswordTemplatePin = "pin"
	// PasswordTemplatePassphrase 是可发音口令模板。
	PasswordTemplatePassphrase = "passphrase"
)

// PasswordTemplate 返回受支持的策略模板（顺序稳定）。
func PasswordTemplate() []string {
	return []string{
		PasswordTemplateSimple, PasswordTemplateStrong,
		PasswordTemplatePin, PasswordTemplatePassphrase,
	}
}

// charset 是字符池。
//
// 按**字符（rune）**存储而不是字节：多字节字符（中文、emoji）必须
// 整体参与选择，不能被按字节拆坏。
type charset []rune

// PasswordGenRequest 是密码生成工具的请求。
type PasswordGenRequest struct {
	// Length 是密码长度；默认 16。
	Length int `json:"length"`
	// Count 是生成数量；默认 1。
	Count int `json:"count"`
	// Charsets 是字符集集合。
	Charsets []string `json:"charsets"`
	// ExcludeAmbiguous 是否排除易混字符。
	ExcludeAmbiguous bool `json:"excludeAmbiguous"`
	// RequireEachClass 是否要求每类字符至少出现一次。
	RequireEachClass bool `json:"requireEachClass"`
	// CustomCharset 是自定义字符集；非空时覆盖 Charsets。
	CustomCharset string `json:"customCharset"`
	// Template 是策略模板；留空表示不套模板。
	Template string `json:"template"`
	// Separator 是批量生成时的分隔符；留空用换行。
	Separator string `json:"separator"`
	// ExcludeChars 是要额外排除的字符。
	ExcludeChars string `json:"excludeChars"`
	// WordCount 是可发音口令的单词数；默认 3。
	WordCount int `json:"wordCount"`
}

// PasswordGenResult 是密码生成工具的响应。
type PasswordGenResult struct {
	// Passwords 是生成的密码列表。
	Passwords []string `json:"passwords"`
	// EntropyBits 是单个密码的估算熵（bit）。
	EntropyBits float64 `json:"entropyBits"`
	// EntropyMethod 是熵的计算方式：charset | passphrase。
	//
	// 它说明这个数**怎么算出来的**，避免调用方把它当成
	// 「任意用户口令的真实熵」。
	EntropyMethod string `json:"entropyMethod"`
	// Template 是实际使用的策略模板。
	Template string `json:"template"`
	// PoolSize 是字符池大小；可发音口令为空。
	PoolSize int `json:"poolSize"`
}

// Validate 做字段级校验。
func (r *PasswordGenRequest) Validate() error {
	if r.Length == 0 {
		r.Length = 16
	}
	if r.Count == 0 {
		r.Count = 1
	}
	if r.Length < MinPasswordLength || r.Length > MaxPasswordLength {
		return tools.InvalidField("length",
			[]int{MinPasswordLength, MaxPasswordLength}, r.Length)
	}
	if r.Count < 1 || r.Count > MaxPasswordCount {
		return tools.InvalidField("count", []int{1, MaxPasswordCount}, r.Count)
	}
	if r.Template != "" && !containsString(PasswordTemplate(), r.Template) {
		return tools.InvalidField("template", PasswordTemplate(), r.Template)
	}
	if r.WordCount < 0 || r.WordCount > 12 {
		return tools.InvalidField("wordCount", []int{0, 12}, r.WordCount)
	}
	if len(r.ExcludeChars) > 64 {
		return tools.InvalidField("excludeChars", []int{0, 64}, len(r.ExcludeChars))
	}
	if len(r.Separator) > 16 {
		return tools.InvalidField("separator", []int{0, 16}, len(r.Separator))
	}

	// 套用策略模板：模板给出字符集与约束的默认值。
	switch r.Template {
	case PasswordTemplateSimple:
		r.applyTemplate([]string{CharsetLower, CharsetUpper, CharsetDigit}, false)
	case PasswordTemplateStrong:
		r.applyTemplate([]string{CharsetLower, CharsetUpper, CharsetDigit, CharsetSymbol}, true)
	case PasswordTemplatePin:
		r.applyTemplate([]string{CharsetDigit}, false)
	case PasswordTemplatePassphrase:
		// 可发音口令走独立的单词表，不使用字符池。
		if r.WordCount == 0 {
			r.WordCount = 3
		}
		if r.Length < 8 || r.Length > 64 {
			return tools.InvalidField("length", []int{8, 64}, r.Length)
		}
	}

	if len(r.Charsets) == 0 && r.CustomCharset == "" {
		r.Charsets = []string{CharsetLower, CharsetUpper, CharsetDigit, CharsetSymbol}
	}
	for _, cs := range r.Charsets {
		switch cs {
		case CharsetLower, CharsetUpper, CharsetDigit, CharsetSymbol:
		default:
			return tools.InvalidField("charsets",
				[]string{CharsetLower, CharsetUpper, CharsetDigit, CharsetSymbol}, cs)
		}
	}
	if r.CustomCharset != "" && r.RequireEachClass {
		return tools.InvalidField("requireEachClass", false, true)
	}
	return nil
}

// applyTemplate 套用策略模板的默认参数。
//
// 模板只填充**未显式指定**的字段，用户显式给出的值优先。
func (r *PasswordGenRequest) applyTemplate(charsets []string, requireEachClass bool) {
	if len(r.Charsets) == 0 && r.CustomCharset == "" {
		r.Charsets = charsets
	}
	if !r.RequireEachClass {
		r.RequireEachClass = requireEachClass
	}
}

// PasswordGen 生成随机密码。
//
// 随机源是 Tongsuo 的 CSPRNG；字符选择使用**拒绝采样**避免模偏差
// （见 cryptosvc.RandomIndex：支持任意大小的字符池）。
func PasswordGen(ctx context.Context, req *PasswordGenRequest) (tools.Result, error) {
	if err := req.Validate(); err != nil {
		return tools.Result{}, err
	}

	// 可发音口令走独立路径：它由单词表拼成，不使用字符池。
	if req.Template == PasswordTemplatePassphrase {
		return generatePassphrases(ctx, req)
	}

	pool, classes, err := buildPool(req)
	if err != nil {
		return tools.Result{}, err
	}

	passwords := make([]string, 0, req.Count)
	for i := 0; i < req.Count; i++ {
		pwd, err := generatePassword(ctx, req, pool, classes)
		if err != nil {
			return tools.Result{}, err
		}
		passwords = append(passwords, pwd)
	}

	// 熵按**取值空间**计算：启用「每类至少一个」时取值空间被约束，
	// 报告值因此**低于**字符池 × 长度的朴素公式（保守，不夸大）。
	entropy := estimateCharsetEntropy(req.Length, pool, classes, req.RequireEachClass)

	return tools.Result{Data: PasswordGenResult{
		Passwords:     passwords,
		EntropyBits:   entropy,
		EntropyMethod: EntropyMethodCharset,
		Template:      req.Template,
		PoolSize:      len(pool),
	}}, nil
}

// buildPool 构造字符池与各类字符集。
//
// 自定义字符集会先**去重**再剔除排除项：重复字符不增加熵，
// 却会白白占用字符池并让选择路径变长。
func buildPool(req *PasswordGenRequest) (charset, []charset, error) {
	if req.CustomCharset != "" {
		pool := dedupeRunes(req.CustomCharset)
		if req.ExcludeAmbiguous {
			pool = removeRunes(pool, ambiguousChars)
		}
		pool = removeRunes(pool, req.ExcludeChars)
		if len(pool) == 0 {
			return nil, nil, tools.InvalidField("customCharset", "non-empty", "")
		}
		if len(pool) > MaxCustomCharsetRunes {
			return nil, nil, tools.InvalidField("customCharset",
				[]int{1, MaxCustomCharsetRunes}, len(pool))
		}
		return pool, nil, nil
	}

	classes := make([]charset, 0, len(req.Charsets))
	pool := make(charset, 0, 64)
	for _, cs := range req.Charsets {
		var chars charset
		switch cs {
		case CharsetLower:
			chars = dedupeRunes(charsetLowerChars)
		case CharsetUpper:
			chars = dedupeRunes(charsetUpperChars)
		case CharsetDigit:
			chars = dedupeRunes(charsetDigitChars)
		case CharsetSymbol:
			chars = dedupeRunes(charsetSymbolChars)
		}
		if req.ExcludeAmbiguous {
			chars = removeRunes(chars, ambiguousChars)
		}
		chars = removeRunes(chars, req.ExcludeChars)
		if len(chars) == 0 {
			continue
		}
		classes = append(classes, chars)
		pool = append(pool, chars...)
	}
	if len(classes) == 0 {
		return nil, nil, tools.InvalidField("charsets", "non-empty after filtering", req.Charsets)
	}
	// 字符池去重：不同字符集之间理论上不重叠，但排除项可能造成重叠。
	pool = dedupeRuneList(pool)
	return pool, classes, nil
}

// generatePassword 生成一个密码。
func generatePassword(ctx context.Context, req *PasswordGenRequest, pool charset, classes []charset) (string, error) {
	out := make(charset, 0, req.Length)

	// 每类至少一个。
	if req.RequireEachClass && len(classes) > 0 {
		if len(classes) > req.Length {
			return "", tools.InvalidField("length",
				"at least the number of character classes", req.Length)
		}
		for _, class := range classes {
			c, err := pick(ctx, class)
			if err != nil {
				return "", err
			}
			out = append(out, c)
		}
	}

	for len(out) < req.Length {
		c, err := pick(ctx, pool)
		if err != nil {
			return "", err
		}
		out = append(out, c)
	}

	// 打乱顺序，使「每类一个」的固定位置不泄露。
	if err := shuffle(ctx, out); err != nil {
		return "", err
	}
	return string(out), nil
}

// pick 从字符集中均匀选一个字符。
//
// 下标由 cryptosvc.RandomIndex 给出：它支持**任意**大小的字符池，
// 不会在字符数超过 256 时退化成死循环。
func pick(ctx context.Context, cs charset) (rune, error) {
	n := len(cs)
	if n == 0 {
		return 0, tools.InvalidField("charset", "non-empty", "")
	}
	idx, err := cryptosvc.RandomIndex(ctx, n)
	if err != nil {
		return 0, err
	}
	return cs[idx], nil
}

// shuffle 用 Fisher-Yates 洗牌。
func shuffle(ctx context.Context, cs charset) error {
	for i := len(cs) - 1; i > 0; i-- {
		j, err := cryptosvc.RandomIndex(ctx, i+1)
		if err != nil {
			return err
		}
		cs[i], cs[j] = cs[j], cs[i]
	}
	return nil
}

// dedupeRunes 把字符串转成字符池并去重（保留首次出现顺序）。
func dedupeRunes(s string) charset {
	out := make(charset, 0, len(s))
	for _, r := range s {
		out = append(out, r)
	}
	return dedupeRuneList(out)
}

// dedupeRuneList 去重并保留首次出现顺序。
func dedupeRuneList(cs charset) charset {
	seen := make(map[rune]struct{}, len(cs))
	out := make(charset, 0, len(cs))
	for _, r := range cs {
		if _, ok := seen[r]; ok {
			continue
		}
		seen[r] = struct{}{}
		out = append(out, r)
	}
	return out
}

// removeRunes 从字符集中移除指定字符。
func removeRunes(cs charset, remove string) charset {
	if remove == "" || len(cs) == 0 {
		return cs
	}
	drop := make(map[rune]struct{}, len(remove))
	for _, r := range remove {
		drop[r] = struct{}{}
	}
	out := make(charset, 0, len(cs))
	for _, r := range cs {
		if _, ok := drop[r]; ok {
			continue
		}
		out = append(out, r)
	}
	return out
}
