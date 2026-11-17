package encoding

import (
	"strings"
	"testing"
	"time"
)

// TestHTMLEscapeDecodeInvalidEntityNoLoop 覆盖「HTML 实体解码在非法实体后
// 出现合法实体时进入死循环」：非法片段必须原样保留，且不能挂起。
func TestHTMLEscapeDecodeInvalidEntityNoLoop(t *testing.T) {
	const input = "&#oops; middle &#65; suffix"

	type outcome struct {
		out     string
		changed int
		err     error
	}
	done := make(chan outcome, 1)
	go func() {
		result, err := HTMLEscape(t.Context(), &HTMLEscapeRequest{
			Mode:  HTMLEscapeDecode,
			Input: input,
		})
		if err != nil {
			done <- outcome{err: err}
			return
		}
		data := result.Data.(HTMLEscapeResult)
		done <- outcome{out: data.Output, changed: data.ChangedCount}
	}()

	var got outcome
	select {
	case got = <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("实体解码在非法实体后死循环")
	}
	if got.err != nil {
		t.Fatalf("解码失败：%v", got.err)
	}

	// 合法实体 &#65; 必须被解码。
	if !strings.Contains(got.out, "A") {
		t.Errorf("输出 %q 缺少解码后的字符", got.out)
	}
	// 非法片段必须原样保留，不能被删掉。
	if !strings.Contains(got.out, "&#oops;") {
		t.Errorf("输出 %q 丢失了非法实体片段", got.out)
	}
	if got.changed != 1 {
		t.Errorf("替换数 = %d，期望 1", got.changed)
	}
}

// TestHTMLEscapeDecodeKeepsPlainText 覆盖「保留非法片段和普通文本」。
func TestHTMLEscapeDecodeKeepsPlainText(t *testing.T) {
	result, err := HTMLEscape(t.Context(), &HTMLEscapeRequest{
		Mode:  HTMLEscapeDecode,
		Input: "a &amp; b &#x41; c &#999999999; d",
	})
	if err != nil {
		t.Fatalf("解码失败：%v", err)
	}
	data := result.Data.(HTMLEscapeResult)
	if !strings.Contains(data.Output, "a & b") {
		t.Errorf("输出 %q 未解码命名实体", data.Output)
	}
	if !strings.Contains(data.Output, "A") {
		t.Errorf("输出 %q 未解码十六进制实体", data.Output)
	}
	// 越界的码点不是合法实体，必须原样保留。
	if !strings.Contains(data.Output, "&#999999999;") {
		t.Errorf("输出 %q 丢失了越界实体", data.Output)
	}
}
