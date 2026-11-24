package formatting

import (
	"fmt"
	"strconv"
	"strings"
)

// JSONPath 路径段的种类。
const (
	// jsonPathStepKey 是对象成员（`.name` 或 `['name']`）。
	jsonPathStepKey = 'k'
	// jsonPathStepIndex 是数组下标（`[n]`）。
	jsonPathStepIndex = 'i'
	// jsonPathStepWildcard 是通配（`[*]`）。
	jsonPathStepWildcard = '*'
)

// jsonPathForms 返回受限 JSONPath 支持的形式（顺序稳定）。
//
// 只支持**定位**所需的语法：过滤器、递归下降与脚本表达式依赖具体实现，
// 各语言方言互不一致；工具宁可明确拒绝，也不给出「看起来能用」的近似解释。
func jsonPathForms() []string {
	return []string{"$", ".name", "['name']", "[n]", "[*]"}
}

// jsonPathStep 是路径中的一段。
type jsonPathStep struct {
	// kind 是段种类。
	kind byte
	// key 是成员名，仅 kind 为 jsonPathStepKey 时有效。
	key string
	// index 是下标，仅 kind 为 jsonPathStepIndex 时有效。
	index int
}

// jsonPathError 是路径语法错误的内部描述。
//
// offset 是 1-based 的字节偏移；错误响应**不**回显路径原文，
// 因此只携带简短的原因标记。
type jsonPathError struct {
	// reason 是简短原因标记（英文，不含用户输入）。
	reason string
	// offset 是出错位置，从 1 开始。
	offset int
}

// Error 返回错误描述。
func (e *jsonPathError) Error() string {
	return e.reason
}

// parseJSONPath 解析受限 JSONPath 子集。
//
// 支持：`$`（根）、`.name`、`['name']`（单双引号皆可）、`[n]`、`[*]`。
// 其它语法一律返回错误，由调用方转换成 `INVALID_FIELD`。
func parseJSONPath(path string) ([]jsonPathStep, *jsonPathError) {
	if path == "" {
		return nil, &jsonPathError{reason: "empty path", offset: 1}
	}
	if path[0] != '$' {
		return nil, &jsonPathError{reason: "must start with $", offset: 1}
	}

	steps := make([]jsonPathStep, 0, 4)

	for i := 1; i < len(path); {
		switch path[i] {
		case '.':
			i++
			if i < len(path) && path[i] == '.' {
				return nil, &jsonPathError{reason: "recursive descent", offset: i + 1}
			}
			start := i
			for i < len(path) && path[i] != '.' && path[i] != '[' {
				i++
			}
			name := path[start:i]
			if name == "" {
				return nil, &jsonPathError{reason: "missing member name", offset: start + 1}
			}
			if name == "*" {
				return nil, &jsonPathError{reason: "wildcard member", offset: start + 1}
			}
			// `.name` 形式只承载「紧凑」的键；含空白、引号或括号的键
			// 必须走 `['name']`，否则路径无法无歧义地回读。
			if !isJSONPathBareName(name) {
				return nil, &jsonPathError{reason: "unsupported member name", offset: start + 1}
			}
			steps = append(steps, jsonPathStep{kind: jsonPathStepKey, key: name})

		case '[':
			i++
			if i >= len(path) {
				return nil, &jsonPathError{reason: "missing bracket", offset: i}
			}
			switch {
			case path[i] == '*':
				i++
				if i >= len(path) || path[i] != ']' {
					return nil, &jsonPathError{reason: "malformed wildcard", offset: i + 1}
				}
				i++
				steps = append(steps, jsonPathStep{kind: jsonPathStepWildcard})

			case path[i] == '?' || path[i] == '(':
				// 过滤器 `[?(...)]` 与脚本 `[(...)]`：都不支持。
				return nil, &jsonPathError{reason: "filter or script", offset: i + 1}

			case path[i] == '\'' || path[i] == '"':
				quote := path[i]
				i++
				var name strings.Builder
				closed := false
				for i < len(path) {
					ch := path[i]
					if ch == '\\' && i+1 < len(path) {
						name.WriteByte(path[i+1])
						i += 2
						continue
					}
					if ch == quote {
						closed = true
						i++
						break
					}
					name.WriteByte(ch)
					i++
				}
				if !closed {
					return nil, &jsonPathError{reason: "unterminated name", offset: i}
				}
				if i >= len(path) || path[i] != ']' {
					return nil, &jsonPathError{reason: "missing bracket", offset: i + 1}
				}
				i++
				steps = append(steps, jsonPathStep{kind: jsonPathStepKey, key: name.String()})

			case path[i] >= '0' && path[i] <= '9':
				start := i
				for i < len(path) && path[i] >= '0' && path[i] <= '9' {
					i++
				}
				if i >= len(path) || path[i] != ']' {
					return nil, &jsonPathError{reason: "missing bracket", offset: i + 1}
				}
				index, err := strconv.Atoi(path[start:i])
				if err != nil {
					return nil, &jsonPathError{reason: "index out of range", offset: start + 1}
				}
				i++
				steps = append(steps, jsonPathStep{kind: jsonPathStepIndex, index: index})

			default:
				return nil, &jsonPathError{reason: "unsupported bracket", offset: i + 1}
			}

		default:
			return nil, &jsonPathError{reason: "unsupported segment", offset: i + 1}
		}
	}

	return steps, nil
}

// jsonPathMatch 是路径命中的一个节点。
type jsonPathMatch struct {
	// path 是规范化后的路径（可直接粘回查询框）。
	path string
	// value 是节点值。
	value any
}

// evalJSONPath 按路径段求值，返回所有命中的节点。
//
// 对象成员与数组下标都必须存在，否则该分支直接落空；
// 通配 `[*]` 对数组按下标展开、对对象按成员展开。
func evalJSONPath(root any, steps []jsonPathStep) []jsonPathMatch {
	matches := []jsonPathMatch{{path: "$", value: root}}

	for _, step := range steps {
		next := make([]jsonPathMatch, 0, len(matches))
		for _, match := range matches {
			switch step.kind {
			case jsonPathStepKey:
				object, ok := match.value.(*jsonObject)
				if !ok {
					continue
				}
				if index, ok := object.index[step.key]; ok {
					next = append(next, jsonPathMatch{
						path:  joinJSONPathKey(match.path, step.key),
						value: object.members[index].Value,
					})
				}

			case jsonPathStepIndex:
				array, ok := match.value.(*jsonArray)
				if !ok || step.index >= len(array.items) {
					continue
				}
				next = append(next, jsonPathMatch{
					path:  fmt.Sprintf("%s[%d]", match.path, step.index),
					value: array.items[step.index],
				})

			case jsonPathStepWildcard:
				switch v := match.value.(type) {
				case *jsonArray:
					for index, item := range v.items {
						next = append(next, jsonPathMatch{
							path:  fmt.Sprintf("%s[%d]", match.path, index),
							value: item,
						})
					}
				case *jsonObject:
					for _, member := range v.members {
						next = append(next, jsonPathMatch{
							path:  joinJSONPathKey(match.path, member.Key),
							value: member.Value,
						})
					}
				}
			}
		}
		matches = next
	}

	return matches
}

// jsonPathHasWildcard 判断路径是否含通配段。
func jsonPathHasWildcard(steps []jsonPathStep) bool {
	for _, step := range steps {
		if step.kind == jsonPathStepWildcard {
			return true
		}
	}
	return false
}

// jsonNodeType 返回节点的 JSON 类型名。
func jsonNodeType(value any) string {
	switch value.(type) {
	case *jsonObject:
		return "object"
	case *jsonArray:
		return "array"
	case string:
		return "string"
	case bool:
		return "boolean"
	case nil:
		return "null"
	default:
		return "number"
	}
}

// joinJSONPathKey 把对象成员并入规范化路径。
//
// 标识符形态的键用 `.name`，其余用 `['name']`（并转义引号与反斜杠），
// 这样复制出来的路径总能原样粘回查询框。
func joinJSONPathKey(base string, key string) string {
	if isJSONPathIdentifier(key) {
		return base + "." + key
	}
	return base + "['" + strings.NewReplacer(`\`, `\\`, `'`, `\'`).Replace(key) + "']"
}

// isJSONPathBareName 判断 `.name` 形式的键是否可用。
//
// 只拒绝会破坏路径解析的字符（空白、引号、方括号）；
// 中文等非 ASCII 键在 `.name` 下可用，含特殊字符的键请改走 `['name']`。
func isJSONPathBareName(name string) bool {
	for _, r := range name {
		switch r {
		case ' ', '\t', '\r', '\n', '"', '\'', '[', ']':
			return false
		}
	}
	return true
}

// isJSONPathIdentifier 判断键名能否用 `.name` 形式表示。
func isJSONPathIdentifier(key string) bool {
	if key == "" {
		return false
	}
	for i, r := range key {
		switch {
		case r == '_':
		case r >= 'a' && r <= 'z':
		case r >= 'A' && r <= 'Z':
		case i > 0 && r >= '0' && r <= '9':
		default:
			return false
		}
	}
	return true
}
