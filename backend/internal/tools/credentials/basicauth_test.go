package credentials

import (
	"context"
	"encoding/base64"
	"errors"
	"testing"

	"github.com/blue-cloud-net/Toolbit/backend/internal/toolerr"
)

// TestBasicAuthEncode 覆盖生成：头值是 `Basic ` + Base64。
func TestBasicAuthEncode(t *testing.T) {
	result, err := BasicAuth(context.Background(), &BasicAuthRequest{
		Operation: BasicAuthEncode,
		Username:  "alice",
		Password:  "s3cret",
	})
	if err != nil {
		t.Fatalf("生成失败：%v", err)
	}
	data := result.Data.(BasicAuthResult)
	want := "Basic " + base64.StdEncoding.EncodeToString([]byte("alice:s3cret"))
	if data.Header != want {
		t.Errorf("头值 = %q，期望 %q", data.Header, want)
	}
	if data.Encoded != base64.StdEncoding.EncodeToString([]byte("alice:s3cret")) {
		t.Errorf("载荷 = %q", data.Encoded)
	}
	if data.Username != "alice" || data.Password != "s3cret" {
		t.Errorf("回显的用户名或口令不对：%q / %q", data.Username, data.Password)
	}
	if data.Charset != "UTF-8" {
		t.Errorf("字符集 = %q，期望 UTF-8", data.Charset)
	}
	if data.NonASCII {
		t.Error("纯 ASCII 凭据不应标记为非 ASCII")
	}
}

// TestBasicAuthEncodeKeepsColonInPassword 覆盖「口令里的冒号必须保留」。
func TestBasicAuthEncodeKeepsColonInPassword(t *testing.T) {
	result, err := BasicAuth(context.Background(), &BasicAuthRequest{
		Operation: BasicAuthEncode,
		Username:  "alice",
		Password:  "pa:ss:word",
	})
	if err != nil {
		t.Fatalf("生成失败：%v", err)
	}
	data := result.Data.(BasicAuthResult)
	decoded, err := base64.StdEncoding.DecodeString(data.Encoded)
	if err != nil {
		t.Fatalf("载荷不是合法 Base64：%v", err)
	}
	if string(decoded) != "alice:pa:ss:word" {
		t.Errorf("载荷 = %q", string(decoded))
	}
}

// TestBasicAuthRejectsColonInUsername 覆盖 RFC 7617：用户名不得含冒号。
func TestBasicAuthRejectsColonInUsername(t *testing.T) {
	_, err := BasicAuth(context.Background(), &BasicAuthRequest{
		Operation: BasicAuthEncode,
		Username:  "al:ice",
		Password:  "x",
	})
	var toolErr *toolerr.Error
	if !errors.As(err, &toolErr) {
		t.Fatalf("期望工具错误，实际 %v", err)
	}
	if toolErr.Code != toolerr.CodeInvalidField {
		t.Errorf("错误码 = %s，期望 %s", toolErr.Code, toolerr.CodeInvalidField)
	}
}

// TestBasicAuthRejectsControlChars 覆盖控制字符注入。
func TestBasicAuthRejectsControlChars(t *testing.T) {
	_, err := BasicAuth(context.Background(), &BasicAuthRequest{
		Operation: BasicAuthEncode,
		Username:  "alice",
		Password:  "bad\r\nX-Injected: 1",
	})
	var toolErr *toolerr.Error
	if !errors.As(err, &toolErr) {
		t.Fatalf("期望工具错误，实际 %v", err)
	}
	if toolErr.Code != toolerr.CodeInvalidField {
		t.Errorf("错误码 = %s，期望 %s", toolErr.Code, toolerr.CodeInvalidField)
	}
}

// TestBasicAuthDecode 覆盖解析：取第一个冒号作为分隔。
func TestBasicAuthDecode(t *testing.T) {
	header := "Basic " + base64.StdEncoding.EncodeToString([]byte("alice:pa:ss"))
	result, err := BasicAuth(context.Background(), &BasicAuthRequest{
		Operation: BasicAuthDecode,
		Header:    header,
	})
	if err != nil {
		t.Fatalf("解析失败：%v", err)
	}
	data := result.Data.(BasicAuthResult)
	if data.Username != "alice" {
		t.Errorf("用户名 = %q，期望 alice", data.Username)
	}
	if data.Password != "pa:ss" {
		t.Errorf("口令 = %q，期望 pa:ss", data.Password)
	}
}

// TestBasicAuthDecodeRoundTrip 覆盖生成与解析可互逆。
func TestBasicAuthDecodeRoundTrip(t *testing.T) {
	encoded, err := BasicAuth(context.Background(), &BasicAuthRequest{
		Operation: BasicAuthEncode,
		Username:  "user",
		Password:  "p@ss w0rd",
	})
	if err != nil {
		t.Fatalf("生成失败：%v", err)
	}
	decoded, err := BasicAuth(context.Background(), &BasicAuthRequest{
		Operation: BasicAuthDecode,
		Header:    encoded.Data.(BasicAuthResult).Header,
	})
	if err != nil {
		t.Fatalf("解析失败：%v", err)
	}
	data := decoded.Data.(BasicAuthResult)
	if data.Username != "user" || data.Password != "p@ss w0rd" {
		t.Errorf("往返后不一致：%q / %q", data.Username, data.Password)
	}
}

// TestBasicAuthDecodeRejectsInvalidHeader 覆盖非法头值的错误码。
func TestBasicAuthDecodeRejectsInvalidHeader(t *testing.T) {
	cases := []struct {
		name   string
		header string
		code   toolerr.Code
	}{
		{"缺少头值", "", toolerr.CodeMissingField},
		{"不是 Basic", "Bearer abcdef", toolerr.CodeInvalidField},
		{"载荷不是 Base64", "Basic !!!not-base64!!!", toolerr.CodeInvalidBase64},
		{"载荷没有冒号", "Basic " + base64.StdEncoding.EncodeToString([]byte("nocolon")), toolerr.CodeInvalidField},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := BasicAuth(context.Background(), &BasicAuthRequest{
				Operation: BasicAuthDecode,
				Header:    c.header,
			})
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

// TestBasicAuthDetectsNonASCII 覆盖「非 ASCII 凭据」的提示。
func TestBasicAuthDetectsNonASCII(t *testing.T) {
	result, err := BasicAuth(context.Background(), &BasicAuthRequest{
		Operation: BasicAuthEncode,
		Username:  "用户",
		Password:  "口令",
	})
	if err != nil {
		t.Fatalf("生成失败：%v", err)
	}
	data := result.Data.(BasicAuthResult)
	if !data.NonASCII {
		t.Error("非 ASCII 凭据应标记 nonAscii")
	}
	if data.Charset != "UTF-8" {
		t.Errorf("字符集 = %q，期望 UTF-8", data.Charset)
	}
}
