package tools

import (
	"encoding/json"
	"errors"
	"io"
	"strings"
)

// ErrTrailingJSON 表示输入在第一个 JSON 值之后还有内容。
var ErrTrailingJSON = errors.New("trailing content after JSON value")

// ParseSingleJSON 解析**单个** JSON 值。
//
// 只调用一次 Decode 会让「{"a":1} garbage」与「{"a":1} {"b":2}」被当成
// 合法输入：首个值被采用，尾随内容被**静默忽略**，用户不知道数据被丢掉。
//
// 因此 Decode 之后再取一个 token：
//   - 返回 io.EOF → 输入恰好是一个 JSON 值（末尾空白允许）；
//   - 返回任何其它结果（token 或语法错误）→ 有尾随内容，返回 ErrTrailingJSON。
//
// 数字按 json.Number 保留原文：大整数不会被 float64 舍入。
func ParseSingleJSON(text string, v any) error {
	dec := json.NewDecoder(strings.NewReader(text))
	dec.UseNumber()
	if err := dec.Decode(v); err != nil {
		return err
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return ErrTrailingJSON
	}
	return nil
}

// IsTrailingJSON 报告错误是否是「尾随内容」。
func IsTrailingJSON(err error) bool {
	return errors.Is(err, ErrTrailingJSON)
}
