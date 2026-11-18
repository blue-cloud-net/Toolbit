package formatting

// jsTemplateFrame 是模板字符串的一层上下文。
type jsTemplateFrame struct {
	// inExpr 为真表示当前处在 ${} 插值里（否则是原始文本段）。
	inExpr bool
	// depth 是插值内的花括号深度。
	//
	// 插值里可以有对象字面量：`${{a: 1}}`；
	// 只有深度归零时的 } 才是插值的结束。
	depth int
}

// jsTemplateLines 返回「行首落在模板字符串原始文本里」的行号集合（从 0 开始）。
//
// 打印器（tdewolff/parse）把模板字符串的内容**原样**输出，
// 因此这些行的行首空白、引号与分号都属于**字符串内容**：
// 缩进重映射与引号/分号改写都必须跳过它们，
// 否则会改掉字符串的值。
//
// 这里用一个小型词法扫描器定位模板字符串：
// 处理反引号、${} 插值（含嵌套）、普通字符串、行注释、块注释与正则字面量。
func jsTemplateLines(src string) map[int]bool {
	lines := make(map[int]bool)
	if !containsBacktick(src) {
		return lines
	}

	var stack []jsTemplateFrame
	var (
		inString       bool
		quote          byte
		inLineComment  bool
		inBlockComment bool
		inRegex        bool
		inRegexClass   bool
		prev           byte
	)

	line := 0
	i := 0
	for i < len(src) {
		c := src[i]

		// 模板字符串的原始文本段。
		if len(stack) > 0 && !stack[len(stack)-1].inExpr {
			switch {
			case c == '\\':
				if i+1 < len(src) && src[i+1] == '\n' {
					line++
					lines[line] = true
				}
				i += 2
				continue
			case c == '`':
				stack = stack[:len(stack)-1]
				prev = '`'
				i++
				continue
			case c == '$' && i+1 < len(src) && src[i+1] == '{':
				top := &stack[len(stack)-1]
				top.inExpr = true
				top.depth = 0
				i += 2
				continue
			case c == '\n':
				line++
				// 下一行的行首已经属于原始文本。
				lines[line] = true
			}
			i++
			continue
		}

		switch {
		case inLineComment:
			if c == '\n' {
				inLineComment = false
				line++
			}
			i++

		case inBlockComment:
			if c == '*' && i+1 < len(src) && src[i+1] == '/' {
				inBlockComment = false
				i += 2
				continue
			}
			if c == '\n' {
				line++
			}
			i++

		case inString:
			if c == '\\' {
				if i+1 < len(src) && src[i+1] == '\n' {
					line++
					lines[line] = true
				}
				i += 2
				continue
			}
			if c == quote {
				inString = false
			}
			if c == '\n' {
				// 字符串没有闭合：按结束处理。
				inString = false
				line++
			}
			i++

		case inRegex:
			if c == '\\' {
				i += 2
				continue
			}
			if c == '[' {
				inRegexClass = true
				i++
				continue
			}
			if c == ']' && inRegexClass {
				inRegexClass = false
				i++
				continue
			}
			if c == '/' && !inRegexClass {
				inRegex = false
				prev = '/'
				i++
				continue
			}
			if c == '\n' {
				inRegex = false
				line++
			}
			i++

		default:
			switch {
			case c == '/' && i+1 < len(src) && src[i+1] == '/':
				inLineComment = true
				i += 2
				continue
			case c == '/' && i+1 < len(src) && src[i+1] == '*':
				inBlockComment = true
				i += 2
				continue
			case c == '"' || c == '\'':
				inString = true
				quote = c
				prev = c
				i++
				continue
			case c == '`':
				stack = append(stack, jsTemplateFrame{})
				prev = c
				i++
				continue
			case c == '{':
				if len(stack) > 0 && stack[len(stack)-1].inExpr {
					stack[len(stack)-1].depth++
				}
			case c == '}':
				if len(stack) > 0 && stack[len(stack)-1].inExpr {
					top := &stack[len(stack)-1]
					if top.depth > 0 {
						top.depth--
					} else {
						top.inExpr = false
					}
				}
			case c == '/' && jsRegexAllowed(prev):
				inRegex = true
				inRegexClass = false
				i++
				continue
			case c == '\n':
				line++
			}
			if !jsSpace(c) {
				prev = c
			}
			i++
		}
	}

	return lines
}

// containsBacktick 报告文本里是否有反引号。
func containsBacktick(src string) bool {
	for i := 0; i < len(src); i++ {
		if src[i] == '`' {
			return true
		}
	}
	return false
}

// jsSpace 报告字符是否是空白。
func jsSpace(c byte) bool {
	switch c {
	case ' ', '\t', '\n', '\r', '\v', '\f':
		return true
	}
	return false
}

// jsRegexAllowed 判断 '/' 在此位置是否是正则字面量的开始。
//
// 规则：前一个有效字符是标识符、数字、')'、']'、'}' 时，
// '/' 是除号；否则是正则的开始。
func jsRegexAllowed(prev byte) bool {
	switch prev {
	case 0:
		return true
	case ')', ']', '}':
		return false
	}
	if prev >= 'a' && prev <= 'z' {
		return false
	}
	if prev >= 'A' && prev <= 'Z' {
		return false
	}
	if prev >= '0' && prev <= '9' {
		return false
	}
	switch prev {
	case '_', '$':
		return false
	}
	return true
}
