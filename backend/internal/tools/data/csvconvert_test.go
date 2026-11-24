package data

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/blue-cloud-net/Toolbit/backend/internal/toolerr"
)

// TestCSVConvertCSVToJSON 断言 CSV 转 JSON。
func TestCSVConvertCSVToJSON(t *testing.T) {
	result, err := CSVConvert(t.Context(), &CSVConvertRequest{
		Operation: CSVToJSON,
		Input:     "name,age\nalice,30\nbob,25\n",
		HasHeader: true,
	})
	data := result.Data.(CSVConvertResult)
	if err != nil {
		t.Fatalf("转换失败：%v", err)
	}
	if data.RowCount != 2 {
		t.Errorf("行数 = %d，期望 2", data.RowCount)
	}
	if data.ColumnCount != 2 {
		t.Errorf("列数 = %d，期望 2", data.ColumnCount)
	}
	if len(data.Columns) != 2 || data.Columns[0] != "name" {
		t.Errorf("列名 = %v", data.Columns)
	}
}

// TestCSVConvertJSONToCSV 断言 JSON 转 CSV。
func TestCSVConvertJSONToCSV(t *testing.T) {
	result, err := CSVConvert(t.Context(), &CSVConvertRequest{
		Operation: JSONToCSV,
		Input:     `[{"name":"alice","age":30}]`,
		HasHeader: true,
	})
	data := result.Data.(CSVConvertResult)
	if err != nil {
		t.Fatalf("转换失败：%v", err)
	}
	if data.ColumnCount != 2 {
		t.Errorf("列数 = %d，期望 2", data.ColumnCount)
	}
}

// TestCSVConvertUnsupportedOperation 断言未知方向返回 INVALID_FIELD。
func TestCSVConvertUnsupportedOperation(t *testing.T) {
	_, err := CSVConvert(t.Context(), &CSVConvertRequest{
		Operation: "xmlToJson",
		Input:     "a",
	})
	assertCode(t, err, toolerr.CodeInvalidField)
}

// TestCSVConvertMissingInput 断言缺少输入返回 MISSING_FIELD。
func TestCSVConvertMissingInput(t *testing.T) {
	_, err := CSVConvert(t.Context(), &CSVConvertRequest{Operation: CSVToJSON})
	assertCode(t, err, toolerr.CodeMissingField)
}

// TestCSVConvertPresetDelimiter 断言分隔符预设生效（制表符）。
func TestCSVConvertPresetDelimiter(t *testing.T) {
	result, _, err := CSVConvertWithWarnings(t.Context(), &CSVConvertRequest{
		Operation:       CSVToJSON,
		Input:           "name\tage\nalice\t30\n",
		HasHeader:       true,
		DelimiterPreset: CSVDelimiterTab,
	})
	if err != nil {
		t.Fatalf("转换失败：%v", err)
	}
	data := result
	if data.ColumnCount != 2 || data.Columns[0] != "name" {
		t.Errorf("列名 = %v，期望 [name age]", data.Columns)
	}
	if !strings.Contains(data.Output, `"name":"alice"`) || !strings.Contains(data.Output, `"age":"30"`) {
		t.Errorf("输出 = %s，期望含 name:alice 与 age:30", data.Output)
	}
}

// TestCSVConvertCustomDelimiter 断言自定义分隔符生效。
func TestCSVConvertCustomDelimiter(t *testing.T) {
	result, _, err := CSVConvertWithWarnings(t.Context(), &CSVConvertRequest{
		Operation:       CSVToJSON,
		Input:           "name;age\nalice;30\n",
		HasHeader:       true,
		DelimiterPreset: CSVDelimiterCustom,
		Delimiter:       ";",
	})
	if err != nil {
		t.Fatalf("转换失败：%v", err)
	}
	if result.ColumnCount != 2 {
		t.Errorf("列数 = %d，期望 2", result.ColumnCount)
	}
	if !strings.Contains(result.Output, `"name":"alice"`) || !strings.Contains(result.Output, `"age":"30"`) {
		t.Errorf("输出 = %s，期望含 name:alice 与 age:30", result.Output)
	}
}

// TestCSVConvertInvalidPreset 断言非法预设返回 INVALID_FIELD。
func TestCSVConvertInvalidPreset(t *testing.T) {
	_, _, err := CSVConvertWithWarnings(t.Context(), &CSVConvertRequest{
		Operation:       CSVToJSON,
		Input:           "a,b\n",
		DelimiterPreset: "space",
	})
	assertCode(t, err, toolerr.CodeInvalidField)
}

// TestCSVConvertInvalidCustomDelimiter 断言非法自定义分隔符返回 INVALID_FIELD。
func TestCSVConvertInvalidCustomDelimiter(t *testing.T) {
	_, _, err := CSVConvertWithWarnings(t.Context(), &CSVConvertRequest{
		Operation:       CSVToJSON,
		Input:           "a,b\n",
		DelimiterPreset: CSVDelimiterCustom,
		Delimiter:       "ab",
	})
	assertCode(t, err, toolerr.CodeInvalidField)
}

// TestCSVConvertMissingCustomDelimiter 断言自定义预设缺分隔符返回 INVALID_FIELD。
func TestCSVConvertMissingCustomDelimiter(t *testing.T) {
	_, _, err := CSVConvertWithWarnings(t.Context(), &CSVConvertRequest{
		Operation:       CSVToJSON,
		Input:           "a,b\n",
		DelimiterPreset: CSVDelimiterCustom,
	})
	assertCode(t, err, toolerr.CodeInvalidField)
}

// TestCSVConvertTrimSpace 断言去空白选项生效。
func TestCSVConvertTrimSpace(t *testing.T) {
	result, _, err := CSVConvertWithWarnings(t.Context(), &CSVConvertRequest{
		Operation: CSVToJSON,
		Input:     "name,age\n  alice  ,  30  \n",
		HasHeader: true,
		TrimSpace: true,
	})
	if err != nil {
		t.Fatalf("转换失败：%v", err)
	}
	if !strings.Contains(result.Output, `"name":"alice"`) || !strings.Contains(result.Output, `"age":"30"`) {
		t.Errorf("输出 = %s，期望单元格已去空白", result.Output)
	}
}

// TestCSVConvertTranspose 断言转置：原来的列变成行。
func TestCSVConvertTranspose(t *testing.T) {
	result, _, err := CSVConvertWithWarnings(t.Context(), &CSVConvertRequest{
		Operation: CSVToJSON,
		Input:     "name,age\nAlice,30\nBob,25\n",
		HasHeader: true,
		Transpose: true,
	})
	if err != nil {
		t.Fatalf("转换失败：%v", err)
	}
	if result.RowCount != 1 {
		t.Errorf("行数 = %d，期望 1", result.RowCount)
	}
	if result.ColumnCount != 3 {
		t.Errorf("列数 = %d，期望 3", result.ColumnCount)
	}
	want := `[{"name":"age","Alice":"30","Bob":"25"}]`
	if result.Output != want {
		t.Errorf("输出 = %s，期望 %s", result.Output, want)
	}
}

// TestCSVConvertTransposeIsReversible 断言转置可逆：转置两次回到原表。
//
// 端到端走 CSV → JSON → CSV（两侧都转置），
// 中间那步的列名取自 JSON 对象的键（按字典序），因此这里的列名取已排序的 a/b。
func TestCSVConvertTransposeIsReversible(t *testing.T) {
	forward, _, err := CSVConvertWithWarnings(t.Context(), &CSVConvertRequest{
		Operation: CSVToJSON,
		Input:     "a,b\nc,d\n",
		HasHeader: true,
		Transpose: true,
	})
	if err != nil {
		t.Fatalf("转置失败：%v", err)
	}
	if forward.Output != `[{"a":"b","c":"d"}]` {
		t.Errorf("转置输出 = %s", forward.Output)
	}
	back, _, err := CSVConvertWithWarnings(t.Context(), &CSVConvertRequest{
		Operation: JSONToCSV,
		Input:     forward.Output,
		HasHeader: true,
		Transpose: true,
	})
	if err != nil {
		t.Fatalf("回转失败：%v", err)
	}
	if back.Output != "a,b\nc,d\n" {
		t.Errorf("回转输出 = %q，期望 %q", back.Output, "a,b\nc,d\n")
	}
}

// TestCSVTransposeIsInvolutive 断言转置在表层面是自反的（转置两次回到原表）。
func TestCSVTransposeIsInvolutive(t *testing.T) {
	table := &csvTable{
		header: []string{"name", "age"},
		rows:   [][]string{{"Alice", "30"}, {"Bob", "25"}},
	}
	once := transposeCSVTable(table)
	twice := transposeCSVTable(once)
	if strings.Join(twice.header, ",") != strings.Join(table.header, ",") {
		t.Errorf("二次转置表头 = %v，期望 %v", twice.header, table.header)
	}
	if len(twice.rows) != len(table.rows) {
		t.Fatalf("二次转置行数 = %d，期望 %d", len(twice.rows), len(table.rows))
	}
	for i := range table.rows {
		if strings.Join(twice.rows[i], ",") != strings.Join(table.rows[i], ",") {
			t.Errorf("二次转置第 %d 行 = %v，期望 %v", i, twice.rows[i], table.rows[i])
		}
	}
}

// TestCSVConvertJSONToCSVTranspose 断言 JSON 转 CSV 也支持转置。
func TestCSVConvertJSONToCSVTranspose(t *testing.T) {
	result, _, err := CSVConvertWithWarnings(t.Context(), &CSVConvertRequest{
		Operation: JSONToCSV,
		Input:     `[{"name":"Alice","age":30}]`,
		HasHeader: true,
		Transpose: true,
	})
	if err != nil {
		t.Fatalf("转换失败：%v", err)
	}
	want := "age,30\nname,Alice\n"
	if result.Output != want {
		t.Errorf("输出 = %q，期望 %q", result.Output, want)
	}
}

// TestCSVConvertColumnsSelectRenameOrder 断言列选择、重命名与排序。
func TestCSVConvertColumnsSelectRenameOrder(t *testing.T) {
	result, _, err := CSVConvertWithWarnings(t.Context(), &CSVConvertRequest{
		Operation: CSVToJSON,
		Input:     "a,b,c\n1,2,3\n",
		HasHeader: true,
		Columns: CSVColumnsSpec{
			Select: []string{"a", "c"},
			Order:  []string{"c"},
			Rename: map[string]string{"a": "alpha"},
		},
	})
	if err != nil {
		t.Fatalf("转换失败：%v", err)
	}
	want := `[{"c":"3","alpha":"1"}]`
	if result.Output != want {
		t.Errorf("输出 = %s，期望 %s", result.Output, want)
	}
	if len(result.Columns) != 2 || result.Columns[0] != "c" {
		t.Errorf("列名 = %v，期望 [c alpha]", result.Columns)
	}
}

// TestCSVConvertColumnsDropWinsOverSelect 断言 drop 优先于 select。
func TestCSVConvertColumnsDropWinsOverSelect(t *testing.T) {
	result, _, err := CSVConvertWithWarnings(t.Context(), &CSVConvertRequest{
		Operation: CSVToJSON,
		Input:     "a,b,c\n1,2,3\n",
		HasHeader: true,
		Columns: CSVColumnsSpec{
			Select: []string{"a", "b"},
			Drop:   []string{"b"},
		},
	})
	if err != nil {
		t.Fatalf("转换失败：%v", err)
	}
	if len(result.Columns) != 1 || result.Columns[0] != "a" {
		t.Errorf("列名 = %v，期望 [a]", result.Columns)
	}
}

// TestCSVConvertRenameConflict 断言重命名重名返回 INVALID_FIELD。
func TestCSVConvertRenameConflict(t *testing.T) {
	_, _, err := CSVConvertWithWarnings(t.Context(), &CSVConvertRequest{
		Operation: CSVToJSON,
		Input:     "a,b\n1,2\n",
		HasHeader: true,
		Columns: CSVColumnsSpec{
			Rename: map[string]string{"a": "b"},
		},
	})
	assertCode(t, err, toolerr.CodeInvalidField)
}

// TestCSVConvertRenameConflictHidesColumnNames 断言重名错误不回显列名。
func TestCSVConvertRenameConflictHidesColumnNames(t *testing.T) {
	_, _, err := CSVConvertWithWarnings(t.Context(), &CSVConvertRequest{
		Operation: CSVToJSON,
		Input:     "secret,other\n1,2\n",
		HasHeader: true,
		Columns: CSVColumnsSpec{
			Rename: map[string]string{"secret": "other"},
		},
	})
	toolErr, ok := err.(*toolerr.Error)
	if !ok {
		t.Fatalf("期望 *toolerr.Error，实际 %T", err)
	}
	raw, marshalErr := json.Marshal(toolErr.Params)
	if marshalErr != nil {
		t.Fatalf("序列化参数失败：%v", marshalErr)
	}
	if strings.Contains(string(raw), "secret") || strings.Contains(string(raw), "other") {
		t.Errorf("错误参数回显了列名：%s", raw)
	}
}

// TestCSVConvertStrictQuotes 断言严格引号下引号非法返回 INVALID_FIELD。
func TestCSVConvertStrictQuotes(t *testing.T) {
	_, _, err := CSVConvertWithWarnings(t.Context(), &CSVConvertRequest{
		Operation:    CSVToJSON,
		Input:        "a,b\n\"unclosed,2\n",
		HasHeader:    true,
		StrictQuotes: true,
	})
	assertCode(t, err, toolerr.CodeInvalidField)
}

// TestCSVConvertStrictQuotesHidesParserText 断言严格引号错误不回显解析器原文。
func TestCSVConvertStrictQuotesHidesParserText(t *testing.T) {
	_, _, err := CSVConvertWithWarnings(t.Context(), &CSVConvertRequest{
		Operation:    CSVToJSON,
		Input:        "a,b\n\"unclosed,2\n",
		HasHeader:    true,
		StrictQuotes: true,
	})
	toolErr, ok := err.(*toolerr.Error)
	if !ok {
		t.Fatalf("期望 *toolerr.Error，实际 %T", err)
	}
	raw, marshalErr := json.Marshal(toolErr.Params)
	if marshalErr != nil {
		t.Fatalf("序列化参数失败：%v", marshalErr)
	}
	// 解析器原文（extraneous or missing \" in quoted-field）与输入片段都不得出现。
	if strings.Contains(string(raw), "unclosed") || strings.Contains(string(raw), "extraneous") {
		t.Errorf("错误参数回显了输入或解析器原文：%s", raw)
	}
}

// TestCSVConvertLazyQuotesAcceptsBrokenQuotes 断言默认仍允许宽松引号。
func TestCSVConvertLazyQuotesAcceptsBrokenQuotes(t *testing.T) {
	result, _, err := CSVConvertWithWarnings(t.Context(), &CSVConvertRequest{
		Operation: CSVToJSON,
		Input:     "a,b\n\"unclosed,2\n",
		HasHeader: true,
	})
	if err != nil {
		t.Fatalf("转换失败：%v", err)
	}
	if result.RowCount != 1 {
		t.Errorf("行数 = %d，期望 1", result.RowCount)
	}
}

// TestCSVConvertRaggedRows 断言行数不齐时补位或截断并下发警告。
func TestCSVConvertRaggedRows(t *testing.T) {
	result, warnings, err := CSVConvertWithWarnings(t.Context(), &CSVConvertRequest{
		Operation: CSVToJSON,
		Input:     "a,b,c\n1,2\n3,4,5,6\n",
		HasHeader: true,
	})
	if err != nil {
		t.Fatalf("转换失败：%v", err)
	}
	if result.ColumnCount != 3 {
		t.Errorf("列数 = %d，期望 3", result.ColumnCount)
	}
	want := `[{"a":"1","b":"2","c":""},{"a":"3","b":"4","c":"5"}]`
	if result.Output != want {
		t.Errorf("输出 = %s，期望 %s", result.Output, want)
	}
	found := false
	for _, warning := range warnings {
		if warning.Code != toolerr.WarnCSVRaggedRows {
			continue
		}
		found = true
		rows, ok := warning.Params["rows"].(int)
		if !ok || rows != 2 {
			t.Errorf("警告参数 rows = %v，期望 2", warning.Params["rows"])
		}
	}
	if !found {
		t.Errorf("缺少警告 %s，实际 %v", toolerr.WarnCSVRaggedRows, warnings)
	}
}

// TestCSVConvertStripsBOM 断言剥离 UTF-8 BOM 并下发警告。
func TestCSVConvertStripsBOM(t *testing.T) {
	result, warnings, err := CSVConvertWithWarnings(t.Context(), &CSVConvertRequest{
		Operation: CSVToJSON,
		Input:     "\uFEFFname,age\nalice,30\n",
		HasHeader: true,
	})
	if err != nil {
		t.Fatalf("转换失败：%v", err)
	}
	if len(result.Columns) != 2 || result.Columns[0] != "name" {
		t.Errorf("列名 = %v，期望 [name age]", result.Columns)
	}
	found := false
	for _, warning := range warnings {
		if warning.Code == toolerr.WarnCSVBOMStripped {
			found = true
		}
	}
	if !found {
		t.Errorf("缺少警告 %s，实际 %v", toolerr.WarnCSVBOMStripped, warnings)
	}
}

// TestCSVConvertPreviewLimit 断言预览最多 20 行。
func TestCSVConvertPreviewLimit(t *testing.T) {
	var builder strings.Builder
	builder.WriteString("name\n")
	for i := 0; i < 25; i++ {
		builder.WriteString("row\n")
	}
	result, _, err := CSVConvertWithWarnings(t.Context(), &CSVConvertRequest{
		Operation: CSVToJSON,
		Input:     builder.String(),
		HasHeader: true,
	})
	if err != nil {
		t.Fatalf("转换失败：%v", err)
	}
	if result.RowCount != 25 {
		t.Errorf("行数 = %d，期望 25", result.RowCount)
	}
	if len(result.Preview.Rows) != 20 {
		t.Errorf("预览行数 = %d，期望 20", len(result.Preview.Rows))
	}
	if len(result.Preview.Columns) != 1 || result.Preview.Columns[0] != "name" {
		t.Errorf("预览列名 = %v", result.Preview.Columns)
	}
}

// TestCSVConvertHasHeaderDefaultsToFalse 断言 hasHeader 缺省为 false。
func TestCSVConvertHasHeaderDefaultsToFalse(t *testing.T) {
	result, _, err := CSVConvertWithWarnings(t.Context(), &CSVConvertRequest{
		Operation: CSVToJSON,
		Input:     "name,age\nalice,30\n",
	})
	if err != nil {
		t.Fatalf("转换失败：%v", err)
	}
	if len(result.Columns) != 2 || result.Columns[0] != "column1" {
		t.Errorf("列名 = %v，期望 [column1 column2]", result.Columns)
	}
	if result.RowCount != 2 {
		t.Errorf("行数 = %d，期望 2（首行也是数据行）", result.RowCount)
	}
}

// TestCSVConvertDuplicateHeaderColumns 断言重名表头只保留最后一列的取值。
//
// 用户自己写的表头可能重复（如 `a,a`）。旧实现用 map 收列，同名列以最后一列为准；
// 新实现手工拼装 JSON，必须保持同样语义 —— 否则会写出带重名键的 JSON。
func TestCSVConvertDuplicateHeaderColumns(t *testing.T) {
	result, _, err := CSVConvertWithWarnings(t.Context(), &CSVConvertRequest{
		Operation: CSVToJSON,
		Input:     "a,a\n1,2\n",
		HasHeader: true,
	})
	if err != nil {
		t.Fatalf("转换失败：%v", err)
	}
	if len(result.Columns) != 2 || result.Columns[0] != "a" {
		t.Errorf("列名 = %v，期望 [a a]", result.Columns)
	}
	if result.Output != `[{"a":"2"}]` {
		t.Errorf("输出 = %s，期望 [{\"a\":\"2\"}]", result.Output)
	}
	var decoded []map[string]string
	if err := json.Unmarshal([]byte(result.Output), &decoded); err != nil {
		t.Fatalf("输出不是合法 JSON：%v", err)
	}
	if len(decoded) != 1 || len(decoded[0]) != 1 || decoded[0]["a"] != "2" {
		t.Errorf("解析结果 = %v，期望只有一个键 a=2", decoded)
	}
}
