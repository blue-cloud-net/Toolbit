package credentials

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/blue-cloud-net/Toolbit/backend/internal/codecsvc"
	"github.com/blue-cloud-net/Toolbit/backend/internal/toolerr"
)

// TestRandomSecretDefaults 覆盖默认参数：32 字节、1 份、Base64。
func TestRandomSecretDefaults(t *testing.T) {
	result, err := RandomSecret(context.Background(), &RandomSecretRequest{})
	if err != nil {
		t.Fatalf("生成失败：%v", err)
	}
	data := result.Data.(RandomSecretResult)
	if data.Bytes != DefaultSecretBytes {
		t.Errorf("字节数 = %d，期望 %d", data.Bytes, DefaultSecretBytes)
	}
	if data.Count != DefaultSecretCount {
		t.Errorf("份数 = %d，期望 %d", data.Count, DefaultSecretCount)
	}
	if data.Encoding != codecsvc.EncodingBase64 {
		t.Errorf("编码 = %s，期望 %s", data.Encoding, codecsvc.EncodingBase64)
	}
	if len(data.Secrets) != 1 {
		t.Fatalf("生成条数 = %d，期望 1", len(data.Secrets))
	}
	if data.EntropyBits != DefaultSecretBytes*8 {
		t.Errorf("位数 = %d，期望 %d", data.EntropyBits, DefaultSecretBytes*8)
	}
}

// TestRandomSecretEncodedLength 覆盖「编码后长度」与字节数的换算关系。
func TestRandomSecretEncodedLength(t *testing.T) {
	cases := []struct {
		encoding string
		bytes    int
		want     int
	}{
		{codecsvc.EncodingHex, 16, 32},
		{codecsvc.EncodingHex, 1, 2},
		{codecsvc.EncodingBase64, 16, 24},
		{codecsvc.EncodingBase64, 1, 4},
		{codecsvc.EncodingBase64URL, 32, 44},
	}
	for _, c := range cases {
		result, err := RandomSecret(context.Background(), &RandomSecretRequest{
			Bytes:    c.bytes,
			Encoding: c.encoding,
		})
		if err != nil {
			t.Fatalf("生成失败：%v", err)
		}
		data := result.Data.(RandomSecretResult)
		if data.EncodedLength != c.want {
			t.Errorf("%s 编码 %d 字节的长度 = %d，期望 %d",
				c.encoding, c.bytes, data.EncodedLength, c.want)
		}
		if len([]rune(data.Secrets[0])) != c.want {
			t.Errorf("%s 编码 %d 字节的实际长度 = %d，期望 %d",
				c.encoding, c.bytes, len([]rune(data.Secrets[0])), c.want)
		}
	}
}

// TestRandomSecretIsRandom 覆盖「每次调用都应给出不同材料」。
func TestRandomSecretIsRandom(t *testing.T) {
	seen := map[string]bool{}
	for i := 0; i < 20; i++ {
		result, err := RandomSecret(context.Background(), &RandomSecretRequest{Bytes: 16})
		if err != nil {
			t.Fatalf("生成失败：%v", err)
		}
		value := result.Data.(RandomSecretResult).Secrets[0]
		if seen[value] {
			t.Fatalf("重复生成了相同材料：%s", value)
		}
		seen[value] = true
	}
}

// TestRandomSecretBatchCount 覆盖批量生成。
func TestRandomSecretBatchCount(t *testing.T) {
	result, err := RandomSecret(context.Background(), &RandomSecretRequest{
		Bytes: 8,
		Count: 5,
	})
	if err != nil {
		t.Fatalf("生成失败：%v", err)
	}
	data := result.Data.(RandomSecretResult)
	if len(data.Secrets) != 5 {
		t.Fatalf("生成条数 = %d，期望 5", len(data.Secrets))
	}
	for _, s := range data.Secrets {
		if len(s) == 0 {
			t.Error("存在空材料")
		}
	}
}

// TestRandomSecretRejectsInvalidInput 覆盖参数越界与非法编码。
func TestRandomSecretRejectsInvalidInput(t *testing.T) {
	cases := []struct {
		name string
		req  *RandomSecretRequest
		code toolerr.Code
	}{
		{"字节数越界", &RandomSecretRequest{Bytes: MaxSecretBytes + 1}, toolerr.CodeInvalidField},
		{"份数越界", &RandomSecretRequest{Count: MaxSecretCount + 1}, toolerr.CodeInvalidField},
		{"总量超限", &RandomSecretRequest{Bytes: 512, Count: 64}, toolerr.CodeInvalidField},
		{"分隔符过长", &RandomSecretRequest{Separator: strings.Repeat("x", 9)}, toolerr.CodeInvalidField},
		{"非法编码", &RandomSecretRequest{Encoding: "rot13"}, toolerr.CodeInvalidField},
		{"UTF-8 不是二进制编码", &RandomSecretRequest{Encoding: "utf8"}, toolerr.CodeInvalidField},
		{"非法用途", &RandomSecretRequest{Purpose: "nope"}, toolerr.CodeInvalidField},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := RandomSecret(context.Background(), c.req)
			var toolErr *toolerr.Error
			if !errors.As(err, &toolErr) {
				t.Fatalf("期望工具错误，实际 %v", err)
			}
			if toolErr.Code != c.code {
				t.Errorf("错误码 = %s，期望 %s", toolErr.Code, c.code)
			}
		})
	}
}

// TestRandomSecretTotalBudget 覆盖「单次总量预算」边界。
func TestRandomSecretTotalBudget(t *testing.T) {
	// 16 × 512 = 8192，正好在预算内。
	if _, err := RandomSecret(context.Background(), &RandomSecretRequest{
		Bytes: 512,
		Count: 16,
	}); err != nil {
		t.Fatalf("预算内的请求不应失败：%v", err)
	}
	// 17 × 512 = 8704，超出预算。
	_, err := RandomSecret(context.Background(), &RandomSecretRequest{
		Bytes: 512,
		Count: 17,
	})
	var toolErr *toolerr.Error
	if !errors.As(err, &toolErr) {
		t.Fatalf("期望工具错误，实际 %v", err)
	}
	if toolErr.Code != toolerr.CodeInvalidField {
		t.Errorf("错误码 = %s，期望 %s", toolErr.Code, toolerr.CodeInvalidField)
	}
}
