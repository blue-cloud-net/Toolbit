package formatting

import "strings"

// JSON 方言。
const (
	// JSONDialectJSON 是标准 JSON（默认）。
	JSONDialectJSON = "json"
	// JSONDialectJSONC 是带注释的 JSONC。
	JSONDialectJSONC = "jsonc"
)

// JSONDialects 返回受支持的方言（顺序稳定）。
func JSONDialects() []string {
	return []string{JSONDialectJSON, JSONDialectJSONC}
}

// stripJSONC 把 JSONC 文本转成**等长**的 JSON 文本。
//
// 转换内容：
//
//   - `//` 行注释与 `/* */` 块注释被替换成**空格**；
//   - 尾逗号（逗号后面只跟 `}` 或 `]`）被替换成**空格**。
//
// 之所以替换成空格而不是删除：文本长度因此**不变**，
// 解析错误的位置仍然对得上**原文**，行号与列号才有意义。
//
// 字符串**内部**的内容原样保留 —— 里面的 `//` 与 `/*` 不是注释。
func stripJSONC(text string) (string, error) {
	buf := []byte(text)

	// inString 表示当前是否在字符串里。
	inString := false
	escaped := false

	for i := 0; i < len(buf); i++ {
		ch := buf[i]

		if inString {
			switch {
			case escaped:
				escaped = false
			case ch == '\\':
				escaped = true
			case ch == '"':
				inString = false
			}
			continue
		}

		switch {
		case ch == '"':
			inString = true

		case ch == '/' && i+1 < len(buf) && buf[i+1] == '/':
			// 行注释：抹到行尾，换行符保留。
			for i < len(buf) && buf[i] != '\n' {
				buf[i] = ' '
				i++
			}
			// 循环自增会跳过换行符，这里退回一格。
			i--

		case ch == '/' && i+1 < len(buf) && buf[i+1] == '*':
			// 块注释：抹到 `*/`，换行符保留（否则行号会错）。
			end := strings.Index(string(buf[i+2:]), "*/")
			if end < 0 {
				return "", errUnterminatedComment
			}
			for j := i; j < i+2+end+2 && j < len(buf); j++ {
				if buf[j] != '\n' {
					buf[j] = ' '
				}
			}
			i += 2 + end + 1

		case ch == ',':
			// 尾逗号：后面（跳过空白）只跟 `}` 或 `]` 时抹掉。
			if nextJSONCTokenIsClose(buf, i+1) {
				buf[i] = ' '
			}
		}
	}

	return string(buf), nil
}

// nextJSONCTokenIsClose 判断从 start 起的下一个非空白字符是不是 `}` 或 `]`。
func nextJSONCTokenIsClose(buf []byte, start int) bool {
	for i := start; i < len(buf); i++ {
		switch buf[i] {
		case ' ', '\t', '\r', '\n':
			continue
		case '}', ']':
			return true
		default:
			return false
		}
	}
	return false
}

// errUnterminatedComment 是块注释没有闭合时的错误。
var errUnterminatedComment = &jsoncError{reason: "unterminated comment"}

// jsoncError 是 JSONC 预处理阶段的错误。
type jsoncError struct {
	// reason 是错误原因（不含用户输入）。
	reason string
}

// Error 返回错误描述。
func (e *jsoncError) Error() string {
	return e.reason
}
