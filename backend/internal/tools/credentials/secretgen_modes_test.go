package credentials

import (
	"context"
	"encoding/base64"
	"encoding/hex"
	"strings"
	"testing"
)

// TestSecretGenModesAreValidated 覆盖「模式是必填且受枚举约束的」。
func TestSecretGenModesAreValidated(t *testing.T) {
	if _, err := SecretGen(context.Background(), &SecretGenRequest{
		Mode: "quantum",
	}); err == nil {
		t.Error("未知模式应报错")
	}
	for _, mode := range SecretModes() {
		if _, err := SecretGen(context.Background(), &SecretGenRequest{
			Mode:   mode,
			Length: 16,
		}); err != nil {
			t.Errorf("模式 %q 应可用：%v", mode, err)
		}
	}
}

// TestSecretGenTemplateFillsUnsetFields 覆盖「模板只填充未显式指定的字段」：
// 只给模板时，字符集与「每类至少一个」由模板补齐。
func TestSecretGenTemplateFillsUnsetFields(t *testing.T) {
	cases := []struct {
		template        string
		wantCharsets    []string
		wantRequireEach bool
	}{
		{
			template:     SecretTemplateSimple,
			wantCharsets: []string{CharsetLower, CharsetUpper, CharsetDigit},
		},
		{
			template:        SecretTemplateStrong,
			wantCharsets:    []string{CharsetLower, CharsetUpper, CharsetDigit, CharsetSymbol},
			wantRequireEach: true,
		},
		{
			template:     SecretTemplatePin,
			wantCharsets: []string{CharsetDigit},
		},
	}
	for _, tc := range cases {
		result, err := SecretGen(context.Background(), &SecretGenRequest{
			Template: tc.template,
			Length:   16,
		})
		if err != nil {
			t.Fatalf("模板 %q 生成失败：%v", tc.template, err)
		}
		data := result.Data.(SecretGenResult)
		if data.Template != tc.template {
			t.Errorf("模板 %q 的响应模板 = %q", tc.template, data.Template)
		}
		if !sameStrings(data.Charsets, tc.wantCharsets) {
			t.Errorf("模板 %q 的字符集 = %v，期望 %v",
				tc.template, data.Charsets, tc.wantCharsets)
		}
		if data.RequireEachClass != tc.wantRequireEach {
			t.Errorf("模板 %q 的「每类至少一个」 = %v，期望 %v",
				tc.template, data.RequireEachClass, tc.wantRequireEach)
		}
	}
}

// TestSecretGenTemplateIsRejectedOutsideCharsetMode 覆盖「模板只作用于字符池模式」。
func TestSecretGenTemplateIsRejectedOutsideCharsetMode(t *testing.T) {
	for _, mode := range []string{SecretModePassphrase, SecretModeBytes} {
		if _, err := SecretGen(context.Background(), &SecretGenRequest{
			Mode:     mode,
			Length:   16,
			Template: SecretTemplateStrong,
		}); err == nil {
			t.Errorf("模式 %q 不应接受策略模板", mode)
		}
	}
}

// TestSecretGenExplicitCharsetsWinOverTemplate 覆盖「用户显式给出的值优先」：
// 显式指定字符集时，模板不覆盖它。
func TestSecretGenExplicitCharsetsWinOverTemplate(t *testing.T) {
	result, err := SecretGen(context.Background(), &SecretGenRequest{
		Template: SecretTemplateStrong,
		Charsets: []string{CharsetDigit},
		Length:   16,
	})
	if err != nil {
		t.Fatalf("生成失败：%v", err)
	}
	data := result.Data.(SecretGenResult)
	if !sameStrings(data.Charsets, []string{CharsetDigit}) {
		t.Errorf("字符集 = %v，期望仅数字", data.Charsets)
	}
}

// TestSecretGenBytesModeEntropyIsExact 覆盖「随机字节的熵是精确值」：
// 字节数 × 8，不做保守估计。
func TestSecretGenBytesModeEntropyIsExact(t *testing.T) {
	result, err := SecretGen(context.Background(), &SecretGenRequest{
		Mode:   SecretModeBytes,
		Length: 32,
	})
	if err != nil {
		t.Fatalf("随机字节生成失败：%v", err)
	}
	data := result.Data.(SecretGenResult)
	if data.EntropyMethod != EntropyMethodBytes {
		t.Errorf("熵计算方式 = %q，期望 %q", data.EntropyMethod, EntropyMethodBytes)
	}
	if data.EntropyBits != 256 {
		t.Errorf("熵 = %v，期望 256", data.EntropyBits)
	}
	if data.EncodedLength != 44 {
		t.Errorf("编码后长度 = %d，期望 44", data.EncodedLength)
	}
	if data.PoolSize != 0 {
		t.Errorf("字符池大小 = %d，期望 0", data.PoolSize)
	}
	if data.Mode != SecretModeBytes {
		t.Errorf("模式 = %q，期望 %q", data.Mode, SecretModeBytes)
	}
	if len(data.Charsets) != 0 {
		t.Errorf("随机字节模式的字符集 = %v，期望为空", data.Charsets)
	}
}

// TestSecretGenBytesModeEncodings 覆盖「随机字节按指定编码输出」。
func TestSecretGenBytesModeEncodings(t *testing.T) {
	hexResult, err := SecretGen(context.Background(), &SecretGenRequest{
		Mode:     SecretModeBytes,
		Length:   16,
		Encoding: "hex",
	})
	if err != nil {
		t.Fatalf("十六进制生成失败：%v", err)
	}
	hexData := hexResult.Data.(SecretGenResult)
	raw, err := hex.DecodeString(hexData.Secrets[0])
	if err != nil {
		t.Fatalf("十六进制输出不可解码：%v", err)
	}
	if len(raw) != 16 {
		t.Errorf("解码后字节数 = %d，期望 16", len(raw))
	}

	b64Result, err := SecretGen(context.Background(), &SecretGenRequest{
		Mode:     SecretModeBytes,
		Length:   16,
		Encoding: "base64",
	})
	if err != nil {
		t.Fatalf("Base64 生成失败：%v", err)
	}
	b64Data := b64Result.Data.(SecretGenResult)
	if _, err := base64.StdEncoding.DecodeString(b64Data.Secrets[0]); err != nil {
		t.Fatalf("Base64 输出不可解码：%v", err)
	}
}

// TestSecretGenBytesModeRejectsInvalidInput 覆盖「随机字节的边界与枚举」。
func TestSecretGenBytesModeRejectsInvalidInput(t *testing.T) {
	cases := []struct {
		name string
		req  SecretGenRequest
	}{
		{"字节数越界", SecretGenRequest{Mode: SecretModeBytes, Length: 4096}},
		{"份数越界", SecretGenRequest{Mode: SecretModeBytes, Length: 8, Count: 1000}},
		{"总字节数超预算", SecretGenRequest{Mode: SecretModeBytes, Length: 512, Count: 64}},
		{"不支持的编码", SecretGenRequest{Mode: SecretModeBytes, Length: 8, Encoding: "utf8"}},
		{"未知用途", SecretGenRequest{Mode: SecretModeBytes, Length: 8, Purpose: "master"}},
	}
	for _, tc := range cases {
		req := tc.req
		if _, err := SecretGen(context.Background(), &req); err == nil {
			t.Errorf("%s：应报错", tc.name)
		}
	}
}

// TestSecretGenSeparatorsAreNotOverloaded 覆盖「批次分隔符与单词分隔符不是一回事」：
// passphrase 模式的 WordSeparator 只影响单词之间，
// Separator 只影响多份结果之间。
func TestSecretGenSeparatorsAreNotOverloaded(t *testing.T) {
	result, err := SecretGen(context.Background(), &SecretGenRequest{
		Mode:          SecretModePassphrase,
		Length:        24,
		WordCount:     3,
		WordSeparator: ".",
		Separator:     "\n",
	})
	if err != nil {
		t.Fatalf("可发音口令生成失败：%v", err)
	}
	data := result.Data.(SecretGenResult)
	if len(data.Secrets) != 1 {
		t.Fatalf("秘密数 = %d，期望 1", len(data.Secrets))
	}
	if strings.Contains(data.Secrets[0], "\n") {
		t.Errorf("单份秘密 %q 不应含批次分隔符", data.Secrets[0])
	}
	if !strings.Contains(data.Secrets[0], ".") {
		t.Errorf("秘密 %q 不含单词分隔符", data.Secrets[0])
	}

	batch, err := SecretGen(context.Background(), &SecretGenRequest{
		Mode:      SecretModeCharset,
		Length:    12,
		Count:     3,
		Separator: "\n",
	})
	if err != nil {
		t.Fatalf("批量生成失败：%v", err)
	}
	batchData := batch.Data.(SecretGenResult)
	if strings.Count(batchData.Text, "\n") != 2 {
		t.Errorf("拼接文本 %q 的批次分隔符数量不对", batchData.Text)
	}
}

// TestSecretGenPassphraseLengthRange 覆盖「可发音口令的长度边界与单词数」。
func TestSecretGenPassphraseLengthRange(t *testing.T) {
	if _, err := SecretGen(context.Background(), &SecretGenRequest{
		Mode:   SecretModePassphrase,
		Length: 4,
	}); err == nil {
		t.Error("过短的可发音口令长度应报错")
	}
	if _, err := SecretGen(context.Background(), &SecretGenRequest{
		Mode:   SecretModePassphrase,
		Length: 128,
	}); err == nil {
		t.Error("过长的可发音口令长度应报错")
	}
	if _, err := SecretGen(context.Background(), &SecretGenRequest{
		Mode:      SecretModePassphrase,
		Length:    24,
		WordCount: 13,
	}); err == nil {
		t.Error("过大的单词数应报错")
	}
	result, err := SecretGen(context.Background(), &SecretGenRequest{
		Mode:   SecretModePassphrase,
		Length: 24,
	})
	if err != nil {
		t.Fatalf("可发音口令生成失败：%v", err)
	}
	data := result.Data.(SecretGenResult)
	if data.Mode != SecretModePassphrase {
		t.Errorf("模式 = %q，期望 %q", data.Mode, SecretModePassphrase)
	}
	if data.EntropyMethod != EntropyMethodPassphrase {
		t.Errorf("熵计算方式 = %q，期望 %q", data.EntropyMethod, EntropyMethodPassphrase)
	}
	if data.Template != "" {
		t.Errorf("可发音口令不应带策略模板，实际 %q", data.Template)
	}
}

// sameStrings 报告两个字符串切片是否逐项相同。
func sameStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
