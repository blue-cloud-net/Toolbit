package formatting

import (
	"strings"
	"testing"

	"github.com/blue-cloud-net/Toolbit/backend/internal/toolerr"
)

// TestParseJSONPathSupportedForms 覆盖受限子集的正例。
func TestParseJSONPathSupportedForms(t *testing.T) {
	cases := []struct {
		path  string
		steps []jsonPathStep
	}{
		{path: "$", steps: []jsonPathStep{}},
		{path: "$.a", steps: []jsonPathStep{{kind: jsonPathStepKey, key: "a"}}},
		{path: "$['a b']", steps: []jsonPathStep{{kind: jsonPathStepKey, key: "a b"}}},
		{path: `$["a b"]`, steps: []jsonPathStep{{kind: jsonPathStepKey, key: "a b"}}},
		{path: "$.items[0]", steps: []jsonPathStep{
			{kind: jsonPathStepKey, key: "items"},
			{kind: jsonPathStepIndex, index: 0},
		}},
		{path: "$.items[*]", steps: []jsonPathStep{
			{kind: jsonPathStepKey, key: "items"},
			{kind: jsonPathStepWildcard},
		}},
		{path: "$.a[2].b", steps: []jsonPathStep{
			{kind: jsonPathStepKey, key: "a"},
			{kind: jsonPathStepIndex, index: 2},
			{kind: jsonPathStepKey, key: "b"},
		}},
	}

	for _, item := range cases {
		steps, err := parseJSONPath(item.path)
		if err != nil {
			t.Errorf("路径 %q 解析失败：%v", item.path, err)
			continue
		}
		if len(steps) != len(item.steps) {
			t.Errorf("路径 %q 段数 = %d，期望 %d", item.path, len(steps), len(item.steps))
			continue
		}
		for i := range steps {
			if steps[i] != item.steps[i] {
				t.Errorf("路径 %q 第 %d 段 = %+v，期望 %+v", item.path, i, steps[i], item.steps[i])
			}
		}
	}
}

// TestParseJSONPathRejectsUnsupported 覆盖受限子集的反例。
func TestParseJSONPathRejectsUnsupported(t *testing.T) {
	paths := []string{
		"",            // 空路径
		"a",           // 缺 $
		"$..a",        // 递归下降
		"$.*",         // 通配成员
		"$.a[?(@.x)]", // 过滤器
		"$.a[(@.x)]",  // 脚本表达式
		"$.a[abc]",    // 非法下标
		"$.a[",        // 缺右括号
		"$['a",        // 引号未闭合
		"$.",          // 缺成员名
		"$.a b",       // 多余片段
		"$.a[-1]",     // 负下标
		"$.a[01]x",    // 下标后有多余内容
	}

	for _, path := range paths {
		if _, err := parseJSONPath(path); err == nil {
			t.Errorf("路径 %q 应被拒绝，实际通过", path)
		}
	}
}

// TestJoinJSONPathKeyRoundTrip 覆盖「复制出来的路径能粘回查询框」。
func TestJoinJSONPathKeyRoundTrip(t *testing.T) {
	cases := []string{"a", "a_b", "a1", "a b", "a.b", "a'b", `a\b`, "中文", ""}

	for _, key := range cases {
		path := joinJSONPathKey("$", key)
		steps, err := parseJSONPath(path)
		if err != nil {
			t.Errorf("键 %q 生成的路径 %q 无法解析：%v", key, path, err)
			continue
		}
		if len(steps) != 1 || steps[0].key != key {
			t.Errorf("键 %q 生成的路径 %q 回读为 %+v", key, path, steps)
		}
	}
}

// TestEvalJSONPathWildcard 覆盖数组与对象上的通配展开。
func TestEvalJSONPathWildcard(t *testing.T) {
	value, se := parseJSON(`{"items":[{"id":1},{"id":2}]}`)
	if se != nil {
		t.Fatalf("解析失败：%+v", se)
	}

	steps, err := parseJSONPath("$.items[*].id")
	if err != nil {
		t.Fatalf("路径解析失败：%v", err)
	}

	matches := evalJSONPath(value, steps)
	if len(matches) != 2 {
		t.Fatalf("命中数 = %d，期望 2", len(matches))
	}
	wantPaths := []string{"$.items[0].id", "$.items[1].id"}
	for i, want := range wantPaths {
		if matches[i].path != want {
			t.Errorf("第 %d 个路径 = %q，期望 %q", i, matches[i].path, want)
		}
	}
	if got := jsonValueText(matches[1].value); got != "2" {
		t.Errorf("第二个值 = %q，期望 2", got)
	}
}

// TestJSONFormatQuerySingleNode 覆盖单目标命中。
func TestJSONFormatQuerySingleNode(t *testing.T) {
	res, err := JSONFormat(&JSONFormatRequest{
		Input:  TextInput{Data: `{"a":1}`},
		Action: ActionQuery,
		Path:   "$.a",
	})
	if err != nil {
		t.Fatalf("查询失败：%v", err)
	}
	if !res.Valid || !res.Found {
		t.Fatalf("valid=%v found=%v，期望均为 true", res.Valid, res.Found)
	}
	if res.NodeType != "number" {
		t.Errorf("节点类型 = %q，期望 number", res.NodeType)
	}
	if res.Value != "1" {
		t.Errorf("节点值 = %q，期望 1", res.Value)
	}
	if len(res.Matches) != 0 {
		t.Errorf("单目标不应下发 matches，实际 %d 条", len(res.Matches))
	}
}

// TestJSONFormatQueryMissing 覆盖「未命中不是错误」。
func TestJSONFormatQueryMissing(t *testing.T) {
	res, err := JSONFormat(&JSONFormatRequest{
		Input:  TextInput{Data: `{"a":1}`},
		Action: ActionQuery,
		Path:   "$.missing",
	})
	if err != nil {
		t.Fatalf("未命中不应报错，实际 %v", err)
	}
	if !res.Valid {
		t.Error("未命中时 valid 应为 true")
	}
	if res.Found {
		t.Error("未命中时 found 应为 false")
	}
}

// TestJSONFormatQueryWildcard 覆盖通配命中的响应结构。
func TestJSONFormatQueryWildcard(t *testing.T) {
	res, err := JSONFormat(&JSONFormatRequest{
		Input:  TextInput{Data: `{"items":[{"id":1},{"id":2}]}`},
		Action: ActionQuery,
		Path:   "$.items[*].id",
	})
	if err != nil {
		t.Fatalf("查询失败：%v", err)
	}
	if !res.Found {
		t.Fatal("通配应命中")
	}
	if len(res.Matches) != 2 {
		t.Fatalf("matches 数 = %d，期望 2", len(res.Matches))
	}
	if res.Matches[0].Path != "$.items[0].id" || res.Matches[0].Value != "1" {
		t.Errorf("第一条 = %+v", res.Matches[0])
	}
	if res.Matches[1].Path != "$.items[1].id" || res.Matches[1].Value != "2" {
		t.Errorf("第二条 = %+v", res.Matches[1])
	}
}

// TestJSONFormatQueryRequiresPath 覆盖「query 必须给 path」。
func TestJSONFormatQueryRequiresPath(t *testing.T) {
	_, err := JSONFormat(&JSONFormatRequest{
		Input:  TextInput{Data: `{}`},
		Action: ActionQuery,
	})
	if err == nil {
		t.Fatal("缺 path 应报错")
	}
	if got := err.(*toolerr.Error).Code; got != toolerr.CodeMissingField {
		t.Errorf("错误码 = %s，期望 MISSING_FIELD", got)
	}
}

// TestJSONFormatQueryRejectsUnsupportedPath 覆盖「不支持的路径报 INVALID_FIELD，
// 且不回显用户填写的路径」。
func TestJSONFormatQueryRejectsUnsupportedPath(t *testing.T) {
	paths := []string{"$.a[?(@.x)]", "$.a[(@.x)]", "$..a", "$.*"}

	for _, path := range paths {
		_, err := JSONFormat(&JSONFormatRequest{
			Input:  TextInput{Data: `{"a":1}`},
			Action: ActionQuery,
			Path:   path,
		})
		if err == nil {
			t.Errorf("路径 %q 应报错", path)
			continue
		}
		toolErr, ok := err.(*toolerr.Error)
		if !ok {
			t.Errorf("路径 %q 的错误类型 = %T，期望 *toolerr.Error", path, err)
			continue
		}
		if toolErr.Code != toolerr.CodeInvalidField {
			t.Errorf("路径 %q 的错误码 = %s，期望 INVALID_FIELD", path, toolErr.Code)
		}
		if toolErr.Params["field"] != "path" {
			t.Errorf("路径 %q 的 field = %v，期望 path", path, toolErr.Params["field"])
		}
		for _, value := range toolErr.Params {
			if text, ok := value.(string); ok && strings.Contains(text, path) {
				t.Errorf("路径 %q 的错误参数回显了输入：%q", path, text)
			}
		}
	}
}

// TestJSONFormatDuplicateKeyPosition 覆盖「重复键给出真实位置」。
func TestJSONFormatDuplicateKeyPosition(t *testing.T) {
	res, err := JSONFormat(&JSONFormatRequest{Input: TextInput{Data: `{"a":1,"a":2}`}})
	if err != nil {
		t.Fatalf("解析失败：%v", err)
	}
	if res.Valid {
		t.Fatal("重复键应判为非法")
	}
	if res.Error == nil {
		t.Fatal("缺少 error")
	}
	if res.Error.Line != 1 || res.Error.Column != 8 {
		t.Errorf("位置 = %d:%d，期望 1:8", res.Error.Line, res.Error.Column)
	}
	if res.Error.Offset != 8 {
		t.Errorf("offset = %d，期望 8", res.Error.Offset)
	}
}

// TestJSONFormatTrailingContentPosition 覆盖「尾随内容给出真实位置」。
func TestJSONFormatTrailingContentPosition(t *testing.T) {
	res, err := JSONFormat(&JSONFormatRequest{Input: TextInput{Data: `{"a":1} extra`}})
	if err != nil {
		t.Fatalf("解析失败：%v", err)
	}
	if res.Valid || res.Error == nil {
		t.Fatalf("尾随内容应判为非法，实际 valid=%v error=%+v", res.Valid, res.Error)
	}
	if res.Error.Line != 1 || res.Error.Column != 9 {
		t.Errorf("位置 = %d:%d，期望 1:9", res.Error.Line, res.Error.Column)
	}
	if res.Error.Message != "trailing content" {
		t.Errorf("原因 = %q，期望 trailing content", res.Error.Message)
	}
}

// TestJSONFormatJSONCUnterminatedCommentPosition 覆盖「JSONC 去注释失败
// 也给出真实位置」。
func TestJSONFormatJSONCUnterminatedCommentPosition(t *testing.T) {
	res, err := JSONFormat(&JSONFormatRequest{
		Input:   TextInput{Data: "{\n  \"a\": 1, /* x\n}"},
		Dialect: JSONDialectJSONC,
	})
	if err != nil {
		t.Fatalf("解析失败：%v", err)
	}
	if res.Valid || res.Error == nil {
		t.Fatalf("未闭合注释应判为非法，实际 valid=%v", res.Valid)
	}
	if res.Error.Line != 2 || res.Error.Column != 11 {
		t.Errorf("位置 = %d:%d，期望 2:11", res.Error.Line, res.Error.Column)
	}
}

// TestQueryActionIsJSONOnly 覆盖「query 只属于 json-format」。
func TestQueryActionIsJSONOnly(t *testing.T) {
	if err := validateJSONAction(ActionQuery); err != nil {
		t.Errorf("json-format 应接受 query，实际 %v", err)
	}
	if err := validateAction(ActionQuery); err == nil {
		t.Error("其它格式化工具不应接受 query")
	}
}

// TestJSONFormatQueryShippedExample 断言**前端示例**里的路径确实能命中。
//
// 示例是用户点第一下的入口；它一旦失效，工具看起来就是坏的。
// 这里的输入与 `frontend/src/tools/formatting/json-format/example.ts`
// 的 QUERY_EXAMPLE 保持一致。
func TestJSONFormatQueryShippedExample(t *testing.T) {
	res, err := JSONFormat(&JSONFormatRequest{
		Input: TextInput{
			Data: `{"store":{"book":[{"title":"入门","price":39},{"title":"进阶","price":59}]}}`,
		},
		Action: ActionQuery,
		Path:   "$.store.book[0].title",
	})
	if err != nil {
		t.Fatalf("查询失败：%v", err)
	}
	if !res.Found || res.NodeType != "string" || res.Value != `"入门"` {
		t.Errorf("found=%v nodeType=%q value=%q，期望命中字符串节点 \"入门\"",
			res.Found, res.NodeType, res.Value)
	}
}

// TestJSONFormatQueryJSONC 覆盖「query 与 JSONC 可以组合」：
// 注释先被抹成等长空白，路径仍按原键序求值。
func TestJSONFormatQueryJSONC(t *testing.T) {
	res, err := JSONFormat(&JSONFormatRequest{
		Input:   TextInput{Data: "{\n  // 注释\n  \"a\": [1, 2] }"},
		Action:  ActionQuery,
		Path:    "$.a[*]",
		Dialect: JSONDialectJSONC,
	})
	if err != nil {
		t.Fatalf("查询失败：%v", err)
	}
	if len(res.Matches) != 2 {
		t.Fatalf("通配命中 %d 条，期望 2 条", len(res.Matches))
	}
	if res.Matches[0].Path != "$.a[0]" || res.Matches[1].Path != "$.a[1]" {
		t.Errorf("规范化路径 = %q，期望 $.a[0] 与 $.a[1]", res.Matches)
	}
}
