package credentials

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

// charset 是字符池。
//
// 按**字符（rune）**存储而不是字节：多字节字符（中文、emoji）必须
// 整体参与选择，不能被按字节拆坏。
type charset []rune

// buildPool 构造字符池与各类字符集。
//
// 自定义字符集会先**去重**再剔除排除项：重复字符不增加熵，
// 却会白白占用字符池并让选择路径变长。
func buildPool(req *SecretGenRequest) (charset, []charset, error) {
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
func generatePassword(ctx context.Context, req *SecretGenRequest, pool charset, classes []charset) (string, error) {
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
