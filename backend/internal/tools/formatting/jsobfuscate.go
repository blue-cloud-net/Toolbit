package formatting

import (
	"fmt"
	"strings"

	"github.com/evanw/esbuild/pkg/api"
)

// obfuscateJS 混淆 JavaScript：重命名标识符并压缩。
//
// 与 `minify` 的区别：`minify` **保留变量名**（只去空白与冗余语法），
// 因此调试友好；`obfuscate` 会把标识符改成短名，体积更小，
// 但**代码不再可读**。
//
// 顶层标识符（函数、类、变量）默认**不重命名** —— 模块语义要求顶层名字
// 保持可见。需要连顶层一起重命名时传 `iife`，把代码收进立即调用函数。
//
// ⚠️ 混淆**不是安全措施**：它不加密、不隐藏业务逻辑，
// 任何人拿到产物都能还原出等价代码。真正的保护要靠服务端授权。
//
// 解析与打印由 esbuild 完成 —— 它**不执行**任何代码。
func obfuscateJS(text string, mangle, keepNames, iife bool) (string, error) {
	opts := api.TransformOptions{
		Loader:            api.LoaderJS,
		MinifyWhitespace:  true,
		MinifySyntax:      true,
		MinifyIdentifiers: mangle,
		KeepNames:         keepNames,
	}
	if iife {
		// 收进 IIFE 后，顶层标识符也成为局部标识符，可以重命名。
		opts.Format = api.FormatIIFE
	}

	result := api.Transform(text, opts)
	if len(result.Errors) > 0 {
		return "", jsObfuscateError(result.Errors[0])
	}
	return string(result.Code), nil
}

// jsObfuscateError 把 esbuild 的诊断转成带行列的错误。
//
// 只回显**位置**与**原因**，不回显用户输入（AGENTS §4.5）。
func jsObfuscateError(msg api.Message) error {
	se := SyntaxError{Message: "invalid JavaScript"}
	if msg.Location != nil {
		// esbuild 的位置是 0-based，这里转成 1-based。
		se.Line = msg.Location.Line + 1
		se.Column = msg.Location.Column + 1
	}
	if text := msg.Text; text != "" {
		se.Message = sanitizeJSErrorText(text)
	}
	return &jsObfuscateSyntaxError{se: se}
}

// jsObfuscateSyntaxError 承载混淆阶段的语法错误。
type jsObfuscateSyntaxError struct {
	// se 是结构化的语法错误。
	se SyntaxError
}

// Error 返回错误描述。
func (e *jsObfuscateSyntaxError) Error() string {
	return fmt.Sprintf("%s (line %d, column %d)", e.se.Message, e.se.Line, e.se.Column)
}

// sanitizeJSErrorText 把 esbuild 的诊断文本收拾成一句可展示的原因。
//
// esbuild 的诊断里可能带上源码片段，因此只保留第一个句子，
// 并去掉可能含用户输入的部分。
func sanitizeJSErrorText(text string) string {
	text = strings.TrimSpace(text)
	if idx := strings.Index(text, ": "); idx > 0 && idx < 40 {
		text = text[:idx]
	}
	if idx := strings.IndexAny(text, "\n\r"); idx >= 0 {
		text = text[:idx]
	}
	if len(text) > 120 {
		text = text[:120]
	}
	if text == "" {
		return "invalid JavaScript"
	}
	return text
}
