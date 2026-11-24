package encoding

import (
	"context"
	"encoding/base64"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestEncodingConvertBinaryResult(t *testing.T) {
	res, err := EncodingConvert(context.Background(), &EncodingConvertRequest{
		Input:          ByteInput{Data: "中文", Encoding: EncodingUTF8},
		From:           "utf-8",
		To:             "gbk",
		OutputEncoding: "utf8",
	})
	if err != nil {
		t.Fatalf("转换失败: %v", err)
	}

	got := res.Data.(EncodingConvertResult)
	if !got.Binary {
		t.Fatal("GBK 字节不是合法 UTF-8，binary 应为 true")
	}
	if got.BinaryBase64 == "" {
		t.Fatal("binaryBase64 不应为空")
	}

	raw, err := base64.StdEncoding.DecodeString(got.BinaryBase64)
	if err != nil {
		t.Fatalf("binaryBase64 不是合法 Base64: %v", err)
	}
	if utf8.Valid(raw) {
		t.Error("原始字节不应是合法 UTF-8")
	}
	if !strings.ContainsRune(got.Output, utf8.RuneError) {
		t.Errorf("文本视图应含替换字符，实际 = %q", got.Output)
	}
}

func TestEncodingConvertTextResult(t *testing.T) {
	res, err := EncodingConvert(context.Background(), &EncodingConvertRequest{
		Input:          ByteInput{Data: "中文", Encoding: EncodingUTF8},
		From:           "utf-8",
		To:             "utf-8",
		OutputEncoding: "utf8",
	})
	if err != nil {
		t.Fatalf("转换失败: %v", err)
	}

	got := res.Data.(EncodingConvertResult)
	if got.Binary {
		t.Error("合法 UTF-8 结果的 binary 应为 false")
	}
	if got.BinaryBase64 != "" {
		t.Error("非二进制结果不应带 binaryBase64")
	}
	if got.Output != "中文" {
		t.Errorf("输出 = %q，期望 %q", got.Output, "中文")
	}
}

func TestEncodingConvertHexOutputIsText(t *testing.T) {
	res, err := EncodingConvert(context.Background(), &EncodingConvertRequest{
		Input:          ByteInput{Data: "中文", Encoding: EncodingUTF8},
		From:           "utf-8",
		To:             "gbk",
		OutputEncoding: "hex",
	})
	if err != nil {
		t.Fatalf("转换失败: %v", err)
	}

	got := res.Data.(EncodingConvertResult)
	if got.Binary {
		t.Error("十六进制输出是文本，binary 应为 false")
	}
	if got.Encoding != "hex" {
		t.Errorf("输出编码 = %q，期望 %q", got.Encoding, "hex")
	}
}

func TestBase64DecodeBinaryResult(t *testing.T) {
	raw := []byte{0x00, 0xFF, 0xFE, 0x41}
	res, err := Base64(context.Background(), &Base64Request{
		Operation: Base64Decode,
		Input:     ByteInput{Data: base64.StdEncoding.EncodeToString(raw), Encoding: EncodingUTF8},
	})
	if err != nil {
		t.Fatalf("解码失败: %v", err)
	}

	got := res.Data.(Base64Result)
	if !got.Binary {
		t.Fatal("非 UTF-8 字节的 binary 应为 true")
	}
	decoded, err := base64.StdEncoding.DecodeString(got.BinaryBase64)
	if err != nil {
		t.Fatalf("binaryBase64 不是合法 Base64: %v", err)
	}
	if string(decoded) != string(raw) {
		t.Errorf("原始字节 = %v，期望 %v", decoded, raw)
	}
	if !strings.ContainsRune(got.Output, utf8.RuneError) {
		t.Errorf("文本视图应含替换字符，实际 = %q", got.Output)
	}
}

func TestBase64DecodeOutputEncodings(t *testing.T) {
	raw := []byte{0x00, 0xFF, 0xFE}
	encoded := base64.StdEncoding.EncodeToString(raw)

	cases := []struct {
		name       string
		encoding   string
		wantOutput string
		wantBinary bool
	}{
		{"utf8", "utf8", "��>", true},
		{"hex", "hex", "00fffe", false},
		{"base64", "base64", encoded, false},
		{"base64url", "base64url", base64.URLEncoding.EncodeToString(raw), false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res, err := Base64(context.Background(), &Base64Request{
				Operation:      Base64Decode,
				Input:          ByteInput{Data: encoded, Encoding: EncodingUTF8},
				OutputEncoding: tc.encoding,
			})
			if err != nil {
				t.Fatalf("解码失败: %v", err)
			}
			got := res.Data.(Base64Result)
			if got.Encoding != tc.encoding {
				t.Errorf("输出编码 = %q，期望 %q", got.Encoding, tc.encoding)
			}
			if got.Binary != tc.wantBinary {
				t.Errorf("binary = %v，期望 %v", got.Binary, tc.wantBinary)
			}
			if tc.encoding != "utf8" && got.Output != tc.wantOutput {
				t.Errorf("输出 = %q，期望 %q", got.Output, tc.wantOutput)
			}
		})
	}
}

func TestCharsetPairStatus(t *testing.T) {
	cases := []struct {
		from       string
		to         string
		wantStatus string
		wantReason string
	}{
		{"utf-8", "utf-8", SupportSupported, ""},
		{"utf-8", "utf-16", SupportSupported, ""},
		{"utf-8", "gbk", SupportConditional, ReasonLossyPossible},
		{"utf-8", "latin-1", SupportConditional, ReasonLossyPossible},
		{"gbk", "utf-8", SupportSupported, ""},
		{"gbk", "big5", SupportConditional, ReasonLossyPossible},
		{"latin-1", "utf-8", SupportSupported, ""},
		{"latin-1", "gbk", SupportSupported, ""},
	}
	for _, tc := range cases {
		t.Run(tc.from+"→"+tc.to, func(t *testing.T) {
			status, reason := charsetPairStatus(tc.from, tc.to)
			if status != tc.wantStatus || reason != tc.wantReason {
				t.Errorf("状态 = (%q, %q)，期望 (%q, %q)", status, reason, tc.wantStatus, tc.wantReason)
			}
		})
	}
}

func TestEncodingConvertSupport(t *testing.T) {
	res, err := EncodingConvert(context.Background(), &EncodingConvertRequest{
		Input:          ByteInput{Data: "中文", Encoding: EncodingUTF8},
		From:           "utf-8",
		To:             "gbk",
		OutputEncoding: "utf8",
	})
	if err != nil {
		t.Fatalf("转换失败: %v", err)
	}

	report := res.Data.(EncodingConvertResult).Support
	if report.Status != SupportConditional {
		t.Errorf("整体状态 = %q，期望 %q", report.Status, SupportConditional)
	}

	to := findItem(report.Items, "to")
	if to == nil {
		t.Fatal("缺少 to 项")
	}
	if to.Status != SupportConditional || to.Reason != ReasonLossyPossible {
		t.Errorf("to 项 = %+v，期望 conditional/LOSSY_POSSIBLE", to)
	}

	var foundGBK bool
	for _, combo := range report.Combinations {
		if combo.Kind == SupportKindCharset && combo.From == "utf-8" && combo.To == "gbk" {
			foundGBK = true
			if combo.Status != SupportConditional || combo.Reason != ReasonLossyPossible {
				t.Errorf("utf-8→gbk 组合 = %+v", combo)
			}
		}
		if combo.Kind == SupportKindCharset && combo.To == "utf-16" {
			t.Error("utf-8→utf-16 应受支持，不应出现在组合列表里")
		}
	}
	if !foundGBK {
		t.Error("组合列表缺少 utf-8→gbk")
	}
}

func TestEncodingConvertSupportAutoDetect(t *testing.T) {
	res, err := EncodingConvert(context.Background(), &EncodingConvertRequest{
		Input:          ByteInput{Data: "hello", Encoding: EncodingUTF8},
		From:           "auto",
		To:             "utf-8",
		OutputEncoding: "base64",
	})
	if err != nil {
		t.Fatalf("转换失败: %v", err)
	}

	report := res.Data.(EncodingConvertResult).Support
	from := findItem(report.Items, "from")
	if from == nil {
		t.Fatal("缺少 from 项")
	}
	if from.Status != SupportConditional || from.Reason != ReasonAutoDetectLimited {
		t.Errorf("from 项 = %+v，期望 conditional/AUTO_DETECT_LIMITED", from)
	}
}

func TestEncodingConvertSupportBOM(t *testing.T) {
	bom := true
	res, err := EncodingConvert(context.Background(), &EncodingConvertRequest{
		Input:          ByteInput{Data: "hello", Encoding: EncodingUTF8},
		From:           "utf-8",
		To:             "gbk",
		BOM:            &bom,
		OutputEncoding: "base64",
	})
	if err != nil {
		t.Fatalf("转换失败: %v", err)
	}

	report := res.Data.(EncodingConvertResult).Support
	item := findItem(report.Items, "bom")
	if item == nil {
		t.Fatal("缺少 bom 项")
	}
	if item.Status != SupportConditional || item.Reason != ReasonBOMNotApplicable {
		t.Errorf("bom 项 = %+v，期望 conditional/BOM_NOT_APPLICABLE", item)
	}
}

func TestBase64Support(t *testing.T) {
	cases := []struct {
		name      string
		req       *Base64Request
		wantItem  string
		wantState string
		wantRsn   string
	}{
		{
			name:      "encode 的输出编码不适用",
			req:       &Base64Request{Operation: Base64Encode, Input: ByteInput{Data: "x", Encoding: EncodingUTF8}},
			wantItem:  "outputEncoding",
			wantState: SupportUnsupported,
			wantRsn:   ReasonOutputEncodingDecodeOnly,
		},
		{
			name:      "decode 的输出编码可用",
			req:       &Base64Request{Operation: Base64Decode, Input: ByteInput{Data: "eA==", Encoding: EncodingUTF8}},
			wantItem:  "outputEncoding",
			wantState: SupportSupported,
			wantRsn:   "",
		},
		{
			name:      "encode 的目标变体不适用",
			req:       &Base64Request{Operation: Base64Encode, Input: ByteInput{Data: "x", Encoding: EncodingUTF8}},
			wantItem:  "targetVariant",
			wantState: SupportUnsupported,
			wantRsn:   ReasonTargetVariantConvertOnly,
		},
		{
			name:      "convert 的输入编码受限",
			req:       &Base64Request{Operation: Base64Convert, Input: ByteInput{Data: "x", Encoding: EncodingHex}},
			wantItem:  "input.encoding",
			wantState: SupportUnsupported,
			wantRsn:   ReasonConvertInputUTF8Only,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			report := base64Support(tc.req)
			item := findItem(report.Items, tc.wantItem)
			if item == nil {
				t.Fatalf("缺少 %s 项", tc.wantItem)
			}
			if item.Status != tc.wantState || item.Reason != tc.wantRsn {
				t.Errorf("%s 项 = %+v，期望 (%q, %q)", tc.wantItem, item, tc.wantState, tc.wantRsn)
			}
		})
	}
}

func TestBase64SupportCombinations(t *testing.T) {
	report := base64Support(&Base64Request{
		Operation: Base64Encode,
		Input:     ByteInput{Data: "x", Encoding: EncodingUTF8},
	})

	var found bool
	for _, combo := range report.Combinations {
		if combo.To == "variant:"+Base64VariantAuto {
			found = true
			if combo.Status != SupportUnsupported || combo.Reason != ReasonAutoOnlyConvert {
				t.Errorf("variant:auto 组合 = %+v", combo)
			}
		}
	}
	if !found {
		t.Error("组合列表缺少 variant:auto")
	}

	// encode 的当前请求本身是可行的：不适用的字段不影响整体状态。
	if report.Status != SupportSupported {
		t.Errorf("整体状态 = %q，期望 %q", report.Status, SupportSupported)
	}
}

// findItem 在报告里找某个选项。
func findItem(items []SupportItem, name string) *SupportItem {
	for i := range items {
		if items[i].Item == name {
			return &items[i]
		}
	}
	return nil
}
