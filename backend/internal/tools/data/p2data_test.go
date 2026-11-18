package data

import (
	"context"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"

	"github.com/blue-cloud-net/Toolbit/backend/internal/toolerr"
)

// TestCSVKeepsLargeIntegers 覆盖「CSV 转换先把大整数解成浮点数导致精度丢失」：
// 9007199254740993 必须原样往返。
func TestCSVKeepsLargeIntegers(t *testing.T) {
	const big = "9007199254740993"
	input := `[{"id":` + big + `}]`

	result, err := CSVConvert(context.Background(), &CSVConvertRequest{
		Operation: JSONToCSV,
		Input:     input,
	})
	if err != nil {
		t.Fatalf("JSON 转 CSV 失败：%v", err)
	}
	output := result.Data.(CSVConvertResult).Output
	if !strings.Contains(output, big) {
		t.Errorf("输出 %q 丢失了大整数 %s", output, big)
	}
}

// TestCSVKeepsInt64Boundary 覆盖 int64 边界值。
func TestCSVKeepsInt64Boundary(t *testing.T) {
	const big = "9223372036854775807"
	result, err := CSVConvert(context.Background(), &CSVConvertRequest{
		Operation: JSONToCSV,
		Input:     `[{"id":` + big + `}]`,
	})
	if err != nil {
		t.Fatalf("JSON 转 CSV 失败：%v", err)
	}
	output := result.Data.(CSVConvertResult).Output
	if !strings.Contains(output, big) {
		t.Errorf("输出 %q 丢失了 int64 边界值", output)
	}
}

// TestCSVRejectsTrailingJSON 覆盖「嵌入 JSON 只读取首个值」：
// 尾随内容必须报错。
func TestCSVRejectsTrailingJSON(t *testing.T) {
	_, err := CSVConvert(context.Background(), &CSVConvertRequest{
		Operation: JSONToCSV,
		Input:     `[{"a":1}] {"b":2}`,
	})
	assertCode(t, err, toolerr.CodeInvalidField)
}

// TestCSVMultibyteDelimiter 覆盖「CSV 分隔符按单个 Unicode 字符校验却按首字节使用」：
// 中文逗号必须被当作一个分隔符。
func TestCSVMultibyteDelimiter(t *testing.T) {
	result, err := CSVConvert(context.Background(), &CSVConvertRequest{
		Operation: CSVToJSON,
		Input:     "a，b\nc，d\n",
		Delimiter: "，",
	})
	if err != nil {
		t.Fatalf("CSV 转 JSON 失败：%v", err)
	}
	data := result.Data.(CSVConvertResult)
	if data.ColumnCount != 2 {
		t.Errorf("列数 = %d，期望 2", data.ColumnCount)
	}
	if !strings.Contains(data.Output, `"c"`) {
		t.Errorf("输出 %q 未按中文逗号分列", data.Output)
	}
}

// TestCSVTabDelimiter 覆盖制表符分隔符。
func TestCSVTabDelimiter(t *testing.T) {
	result, err := CSVConvert(context.Background(), &CSVConvertRequest{
		Operation: CSVToJSON,
		Input:     "a\tb\nc\td\n",
		Delimiter: "\t",
	})
	if err != nil {
		t.Fatalf("CSV 转 JSON 失败：%v", err)
	}
	data := result.Data.(CSVConvertResult)
	if data.ColumnCount != 2 {
		t.Errorf("列数 = %d，期望 2", data.ColumnCount)
	}
}

// TestCSVRejectsInvalidDelimiter 覆盖「换行或 NUL 等不合法分隔符也未在校验中拒绝」。
func TestCSVRejectsInvalidDelimiter(t *testing.T) {
	for _, delimiter := range []string{"\n", "\x00", "\""} {
		_, err := CSVConvert(context.Background(), &CSVConvertRequest{
			Operation: CSVToJSON,
			Input:     "a,b\n",
			Delimiter: delimiter,
		})
		if err == nil {
			t.Errorf("分隔符 %q 应被拒绝", delimiter)
		}
	}
}

// TestDateCalcCountsCalendarDays 覆盖「日期差按自然日声明但实际按不足 24 小时截断」：
// 跨午夜不足 24 小时算 1 个自然日。
func TestDateCalcCountsCalendarDays(t *testing.T) {
	result, err := DateCalc(context.Background(), &DateCalcRequest{
		Operation: DateOpDiff,
		DateA:     "2024-01-01T23:00:00Z",
		DateB:     "2024-01-02T01:00:00Z",
	})
	if err != nil {
		t.Fatalf("日期差计算失败：%v", err)
	}
	if got := result.DiffDays; got != 1 {
		t.Errorf("自然日差 = %d，期望 1", got)
	}
}

// TestDateCalcReverseDiff 覆盖反向区间。
func TestDateCalcReverseDiff(t *testing.T) {
	result, err := DateCalc(context.Background(), &DateCalcRequest{
		Operation: DateOpDiff,
		DateA:     "2024-01-02",
		DateB:     "2024-01-01",
	})
	if err != nil {
		t.Fatalf("日期差计算失败：%v", err)
	}
	if got := result.DiffDays; got != -1 {
		t.Errorf("自然日差 = %d，期望 -1", got)
	}
}

// TestDateCalcWorkdaysIncludesEndDate 覆盖「workdays 可能漏掉结束日」。
func TestDateCalcWorkdaysIncludesEndDate(t *testing.T) {
	// 2024-01-01 是周一，2024-01-02 是周二。
	result, err := DateCalc(context.Background(), &DateCalcRequest{
		Operation: DateOpWorkdays,
		DateA:     "2024-01-01T23:00:00Z",
		DateB:     "2024-01-02T01:00:00Z",
	})
	if err != nil {
		t.Fatalf("工作日计算失败：%v", err)
	}
	if got := result.Workdays; got != 2 {
		t.Errorf("工作日数 = %d，期望 2（闭区间含结束日）", got)
	}
}

// TestUSCCRemainderZeroDoesNotPanic 覆盖「统一社会信用代码校验余数为零时越界崩溃」：
// 18 个 0 会让加权和对 31 取模为 0，此前会访问下标 31 而越界。
func TestUSCCRemainderZeroDoesNotPanic(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("校验统一社会信用代码时 panic：%v", r)
		}
	}()

	// 余数为 0：校验位应是字符集的第 0 个字符。
	result, err := IDValidate(context.Background(), &IDValidateRequest{
		Type:  "uscc",
		Value: "000000000000000000",
	})
	if err != nil {
		t.Fatalf("校验失败：%v", err)
	}
	data := result.Data.(IDValidateResult)
	if data.CheckDigit != "0" {
		t.Errorf("校验位 = %q，期望 %q", data.CheckDigit, "0")
	}
	if !data.Valid {
		t.Errorf("校验位匹配时应通过：%s", data.Issue)
	}
}

// TestUSCCWrongCheckDigit 覆盖「错误校验位返回业务结论而不 panic」。
func TestUSCCWrongCheckDigit(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("校验统一社会信用代码时 panic：%v", r)
		}
	}()

	result, err := IDValidate(context.Background(), &IDValidateRequest{
		Type:  "uscc",
		Value: "000000000000000001",
	})
	if err != nil {
		t.Fatalf("校验失败：%v", err)
	}
	data := result.Data.(IDValidateResult)
	if data.Valid {
		t.Error("校验位错误时应判定为无效")
	}
	if data.Issue == "" {
		t.Error("应给出校验结论")
	}
}

// TestJSONToTypesMergesHeterogeneousArray 覆盖「对象数组推断同名类型时只保留第一项字段」。
func TestJSONToTypesMergesHeterogeneousArray(t *testing.T) {
	out := genTypes(t, `[{"a":1},{"b":"x"}]`, LangTypeScript)
	if !strings.Contains(out, "a?: number") {
		t.Errorf("输出缺少可选字段 a：\n%s", out)
	}
	if !strings.Contains(out, "b?: string") {
		t.Errorf("输出缺少可选字段 b：\n%s", out)
	}
}

// TestJSONToTypesReservedWordAndCollision 覆盖「保留字与清洗碰撞」。
func TestJSONToTypesReservedWordAndCollision(t *testing.T) {
	out := genTypes(t, `{"a-b":1,"ab":2,"func":3}`, LangGo)
	// a-b 与 ab 清洗后同名：必须去重。
	if !strings.Contains(out, "Ab float64") || !strings.Contains(out, "Ab2 float64") {
		t.Errorf("输出未对清洗碰撞去重：\n%s", out)
	}
	// func 是 Go 保留字：必须改名。
	if strings.Contains(out, "\tFunc ") {
		t.Errorf("输出把保留字 func 当成标识符：\n%s", out)
	}
	if !strings.Contains(out, "FuncField") {
		t.Errorf("输出未给保留字改名：\n%s", out)
	}
	// 原 JSON 名必须保留在 tag 里。
	if !strings.Contains(out, `json:"a-b"`) {
		t.Errorf("输出丢失了原 JSON 键：\n%s", out)
	}
}

// TestJSONToTypesSanitizesRootName 覆盖「rootName 只验证清洗后非空却使用原值」。
func TestJSONToTypesSanitizesRootName(t *testing.T) {
	out := generateTypesWithRoot(t, `{"a":1}`, LangGo, "1 Root")
	if strings.Contains(out, "1 Root") {
		t.Errorf("输出使用了未清洗的根类型名：\n%s", out)
	}
}

// TestJSONToTypesRustKeepsJSONKey 覆盖「TypeScript 键名被改写而无映射」：
// Rust 用 serde rename 保留原名。
func TestJSONToTypesRustKeepsJSONKey(t *testing.T) {
	out := genTypes(t, `{"a-b":1}`, LangRust)
	if !strings.Contains(out, `#[serde(rename = "a-b")]`) {
		t.Errorf("Rust 输出未保留原 JSON 键：\n%s", out)
	}
}

// TestJSONToTypesRejectsTrailingJSON 覆盖「嵌入 JSON 只读取首个值」。
func TestJSONToTypesRejectsTrailingJSON(t *testing.T) {
	_, err := JSONToTypes(context.Background(), &JSONToTypesRequest{
		Input: `{"a":1} garbage`,
	})
	assertCode(t, err, toolerr.CodeInvalidField)
}

// genTypes 生成指定语言的类型定义文本。
func genTypes(t *testing.T, input, language string) string {
	t.Helper()
	return generateTypesWithRoot(t, input, language, "")
}

// generateTypesWithRoot 生成指定语言与根类型名的类型定义文本。
func generateTypesWithRoot(t *testing.T, input, language, rootName string) string {
	t.Helper()
	result, err := JSONToTypes(context.Background(), &JSONToTypesRequest{
		Input:    input,
		Language: language,
		RootName: rootName,
	})
	if err != nil {
		t.Fatalf("生成 %s 类型失败：%v", language, err)
	}
	return result.Data.(JSONToTypesResult).Output
}

// TestJSONToTypesMergesNestedSamples 覆盖嵌套对象字段复用与更新已生成的定义。
func TestJSONToTypesMergesNestedSamples(t *testing.T) {
	output := genTypes(t, `[{"item":{"first":1}},{"item":{"second":true}}]`, LangTypeScript)
	if !strings.Contains(output, "first?: number") || !strings.Contains(output, "second?: boolean") {
		t.Fatalf("嵌套字段未合并为可选字段：%s", output)
	}
	if strings.Count(output, "export interface RootItemItem") != 1 {
		t.Fatalf("同一路径生成多个类型：%s", output)
	}
}

// TestJSONToTypesGoFieldCollisions 验证导出后重名及特殊 JSON 键的产物可编译。
func TestJSONToTypesGoFieldCollisions(t *testing.T) {
	output := genTypes(t, `{"foo":1,"Foo":2,"a-b":true,"ab":false,"-1":1,"a\"b":2,"x\ny":3}`, LangGo)
	files := token.NewFileSet()
	parsed, err := parser.ParseFile(files, "generated.go", output, parser.AllErrors)
	if err != nil {
		t.Fatalf("产物语法错误：%v\n%s", err, output)
	}
	config := types.Config{}
	if _, err := config.Check("generated", files, []*ast.File{parsed}, nil); err != nil {
		t.Fatalf("产物类型错误：%v\n%s", err, output)
	}
}
