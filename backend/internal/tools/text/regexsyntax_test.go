package text

import (
	"strings"
	"testing"
)

// TestRegexSource 断言标志前缀与扩展模式预处理。
func TestRegexSource(t *testing.T) {
	cases := []struct {
		name      string
		pattern   string
		flags     []string
		want      string
		wantPfx   int
		noPrefixX bool
	}{
		{"无标志", `abc`, nil, `abc`, 0, true},
		{"单标志", `abc`, []string{RegexFlagIgnoreCase}, `(?i)abc`, 4, true},
		{"多标志固定顺序", `abc`, []string{RegexFlagDotAll, RegexFlagIgnoreCase}, `(?is)abc`, 5, true},
		{"扩展模式删空白", "a b", []string{RegexFlagExtended}, `ab`, 0, true},
		{"扩展模式保留字符类空白", "a[ ]b", []string{RegexFlagExtended}, `a[ ]b`, 0, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			source, prefixLen := regexSource(tc.pattern, tc.flags)
			if source != tc.want {
				t.Errorf("源码 = %q，期望 %q", source, tc.want)
			}
			if prefixLen != tc.wantPfx {
				t.Errorf("前缀长度 = %d，期望 %d", prefixLen, tc.wantPfx)
			}
			if tc.noPrefixX && strings.Contains(source, "(?x") {
				t.Error("不应拼出 (?x)：RE2 不支持该标志")
			}
		})
	}
}

// TestBuildRegexErrorCodes 断言 Go 错误码映射为稳定码并定位。
func TestBuildRegexErrorCodes(t *testing.T) {
	cases := []struct {
		pattern  string
		wantCode string
		wantOff  int
	}{
		{`a(b`, "missingParen", 0},
		{`(` , "missingParen", 0},
		{`[z-a]`, "invalidCharRange", 1},
		{`\q`, "invalidEscape", 0},
		{`a**`, "invalidRepeatOp", 1},
		{`*a`, "missingRepeatArgument", 0},
		{`a\`, "trailingBackslash", 1},
		{`(?=b)`, "invalidPerlOp", 0},
	}
	for _, tc := range cases {
		t.Run(tc.pattern, func(t *testing.T) {
			_, reErr := compileRegex(tc.pattern, nil)
			if reErr == nil {
				t.Fatalf("%q 应编译失败", tc.pattern)
			}
			if reErr.MessageCode != tc.wantCode {
				t.Errorf("messageCode = %q，期望 %q", reErr.MessageCode, tc.wantCode)
			}
			if reErr.Offset != tc.wantOff {
				t.Errorf("offset = %d，期望 %d", reErr.Offset, tc.wantOff)
			}
			if reErr.Offset >= 0 && reErr.Position == nil {
				t.Error("已知偏移时应给出行列")
			}
		})
	}
}

// TestBuildRegexErrorMessageCodeIsStable 断言稳定码不含散文。
func TestBuildRegexErrorMessageCodeIsStable(t *testing.T) {
	_, reErr := compileRegex(`a(b`, nil)
	if strings.ContainsAny(reErr.MessageCode, " ：，。") {
		t.Errorf("稳定码不应含散文：%q", reErr.MessageCode)
	}
}

// TestLineColumnUnicode 断言列按字符计。
func TestLineColumnUnicode(t *testing.T) {
	cases := []struct {
		name       string
		source     string
		offset     int
		wantLine   int
		wantColumn int
	}{
		{"行首", "abc", 0, 1, 1},
		{"同行偏移", "abc", 2, 1, 3},
		{"多字节字符", "中文abc", 6, 1, 3},
		{"第二行", "ab\ncd", 3, 2, 1},
		{"越界回退", "abc", 99, 1, 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			line, column := lineColumn(tc.source, tc.offset)
			if line != tc.wantLine || column != tc.wantColumn {
				t.Errorf("行列 = %d:%d，期望 %d:%d", line, column, tc.wantLine, tc.wantColumn)
			}
		})
	}
}

// TestEmptyPatternError 断言空表达式的错误码。
func TestEmptyPatternError(t *testing.T) {
	reErr := emptyPatternError()
	if reErr.MessageCode != "emptyPattern" {
		t.Errorf("messageCode = %q", reErr.MessageCode)
	}
	if reErr.Offset != -1 || reErr.Position != nil {
		t.Errorf("空表达式不应有位置，实际 %+v", reErr)
	}
}
