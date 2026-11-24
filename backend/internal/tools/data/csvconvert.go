package data

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"strings"

	"github.com/blue-cloud-net/Toolbit/backend/internal/toolerr"
	"github.com/blue-cloud-net/Toolbit/backend/internal/tools"
)

// CSV 转换方向。
const (
	// CSVToJSON 是 CSV 转 JSON。
	CSVToJSON = "csvToJson"
	// JSONToCSV 是 JSON 转 CSV。
	JSONToCSV = "jsonToCsv"
)

// CSV 分隔符预设。
//
// 预设解决「单字符输入框录不进制表符」的问题：
// 制表符既不可见也不可粘贴，用户只能靠猜 —— 预设把常见分隔符变成一次点击。
const (
	// CSVDelimiterComma 是逗号预设（缺省）。
	CSVDelimiterComma = "comma"
	// CSVDelimiterTab 是制表符预设（TSV）。
	CSVDelimiterTab = "tab"
	// CSVDelimiterSemicolon 是分号预设。
	CSVDelimiterSemicolon = "semicolon"
	// CSVDelimiterPipe 是竖线预设。
	CSVDelimiterPipe = "pipe"
	// CSVDelimiterCustom 是自定义预设：分隔符取请求的 delimiter 字段。
	CSVDelimiterCustom = "custom"
)

// CSVOperation 返回受支持的转换方向（顺序稳定）。
func CSVOperation() []string {
	return []string{CSVToJSON, JSONToCSV}
}

// CSVDelimiterPresets 返回受支持的分隔符预设（顺序稳定）。
func CSVDelimiterPresets() []string {
	return []string{
		CSVDelimiterComma,
		CSVDelimiterTab,
		CSVDelimiterSemicolon,
		CSVDelimiterPipe,
		CSVDelimiterCustom,
	}
}

// CSVColumnsSpec 是列处理规格。
//
// 四组操作**按固定顺序**执行：select → drop → rename → order。
// 语义见 applyCSVColumns。
type CSVColumnsSpec struct {
	// Select 是要保留的列名；为空表示保留全部列。
	Select []string `json:"select"`
	// Order 是期望的列顺序；未列出的列按原顺序排在后面。
	Order []string `json:"order"`
	// Rename 是「旧列名 → 新列名」的映射。
	Rename map[string]string `json:"rename"`
	// Drop 是要丢弃的列名；**优先于** Select。
	Drop []string `json:"drop"`
}

// CSVPreview 是结果预览。
type CSVPreview struct {
	// Columns 是预览的列名。
	Columns []string `json:"columns"`
	// Rows 是预览的数据行，**最多 20 行**。
	Rows [][]string `json:"rows"`
}

// CSVConvertRequest 是 csv-convert 工具的请求。
type CSVConvertRequest struct {
	// Operation 是转换方向：csvToJson / jsonToCsv；缺省 csvToJson。
	Operation string `json:"operation"`
	// Input 是待转换的内容。
	Input string `json:"input"`
	// Delimiter 是自定义分隔符（单字符）；仅 delimiterPreset 为 custom 时使用。
	Delimiter string `json:"delimiter"`
	// DelimiterPreset 是分隔符预设：comma（缺省）/ tab / semicolon / pipe / custom。
	DelimiterPreset string `json:"delimiterPreset"`
	// HasHeader 是否首行为表头；缺省 false。
	HasHeader bool `json:"hasHeader"`
	// Pretty 是否输出缩进 JSON。
	Pretty bool `json:"pretty"`
	// Transpose 是否转置（行列互换）。
	Transpose bool `json:"transpose"`
	// TrimSpace 是否去除单元格两端空白。
	TrimSpace bool `json:"trimSpace"`
	// StrictQuotes 是否严格校验引号（关闭宽松引号解析）。
	StrictQuotes bool `json:"strictQuotes"`
	// Columns 是列处理规格（select / order / rename / drop）。
	Columns CSVColumnsSpec `json:"columns"`
}

// CSVConvertResult 是 csv-convert 工具的响应。
type CSVConvertResult struct {
	// Operation 是实际使用的转换方向。
	Operation string `json:"operation"`
	// Output 是转换结果。
	Output string `json:"output"`
	// RowCount 是数据行数（不含表头）。
	RowCount int `json:"rowCount"`
	// ColumnCount 是列数。
	ColumnCount int `json:"columnCount"`
	// Columns 是列名；无表头时为空。
	Columns []string `json:"columns"`
	// Preview 是结果预览；最多 20 行。
	Preview CSVPreview `json:"preview"`
}

// maxCSVBytes 是待转换内容的字节上限。
const maxCSVBytes = 1024 * 1024

// csvPreviewLimit 是预览最多展示的行数。
const csvPreviewLimit = 20

// csvBOM 是 UTF-8 BOM（U+FEFF 的 UTF-8 编码）。
const csvBOM = "\uFEFF"

// CSVConvert 在 CSV 与 JSON 之间转换。
//
// 这是不带警告的便捷入口；工具执行器请用 CSVConvertWithWarnings，
// 否则「行数不齐」「已剥离 BOM」这类事实到不了前端。
func CSVConvert(ctx context.Context, req *CSVConvertRequest) (tools.Result, error) {
	result, warnings, err := CSVConvertWithWarnings(ctx, req)
	if err != nil {
		return tools.Result{}, err
	}
	return tools.Result{Data: result, Warnings: warnings}, nil
}

// CSVConvertWithWarnings 在 CSV 与 JSON 之间转换，并返回警告。
//
// 警告码取自 `toolerr.Warnings`（唯一事实来源），
// 参数只放结构化元信息（计数等），**不回显用户输入**。
func CSVConvertWithWarnings(_ context.Context, req *CSVConvertRequest) (CSVConvertResult, []toolerr.Warning, error) {
	if err := req.Validate(); err != nil {
		return CSVConvertResult{}, nil, err
	}

	operation := req.Operation
	if operation == "" {
		operation = CSVToJSON
	}

	if operation == JSONToCSV {
		result, warnings, err := jsonToCSV(req)
		if err != nil {
			return CSVConvertResult{}, nil, err
		}
		return result, warnings, nil
	}
	result, warnings, err := csvToJSON(req)
	if err != nil {
		return CSVConvertResult{}, nil, err
	}
	return result, warnings, nil
}

// csvTable 是中间表示：一行表头 + 若干等宽数据行。
//
// 两个方向都先落成这张表，再做列处理与转置 ——
// 这样「列处理」「转置」只需实现一次，两个方向的行为天然对称。
type csvTable struct {
	// header 是表头（列名）。
	header []string
	// rows 是数据行；每行与 header 等宽。
	rows [][]string
}

// csvToJSON 把 CSV 转成 JSON 数组。
func csvToJSON(req *CSVConvertRequest) (CSVConvertResult, []toolerr.Warning, error) {
	delimiter, err := csvResolveDelimiter(req.DelimiterPreset, req.Delimiter)
	if err != nil {
		return CSVConvertResult{}, nil, err
	}

	warnings := []toolerr.Warning{}
	input, stripped := stripCSVBOM(req.Input)
	if stripped {
		warnings = append(warnings, toolerr.NewWarning(toolerr.WarnCSVBOMStripped, nil))
	}

	reader := csv.NewReader(strings.NewReader(input))
	reader.Comma = delimiter
	// 各行列数可以不同：这里统一按表头宽度补位或截断，并下发警告。
	reader.FieldsPerRecord = -1
	// 严格模式下关闭宽松引号：引号不合法即报错。
	reader.LazyQuotes = !req.StrictQuotes

	records, err := reader.ReadAll()
	if err != nil {
		if req.StrictQuotes && isCSVQuoteError(err) {
			// 解析器原文**不**回显：只给稳定描述。
			return CSVConvertResult{}, nil, tools.InvalidField(
				"input", "well-formed CSV quotes", "unbalanced or misplaced quotes")
		}
		return CSVConvertResult{}, nil, tools.InvalidField("input", "valid CSV", "parse error")
	}

	if req.TrimSpace {
		for i := range records {
			for j := range records[i] {
				records[i][j] = strings.TrimSpace(records[i][j])
			}
		}
	}

	table, ragged := buildCSVTable(records, req.HasHeader)
	if ragged > 0 {
		warnings = append(warnings, toolerr.NewWarning(toolerr.WarnCSVRaggedRows, map[string]any{
			"rows": ragged,
		}))
	}

	table, err = applyCSVColumns(table, req.Columns)
	if err != nil {
		return CSVConvertResult{}, nil, err
	}
	if req.Transpose {
		table = transposeCSVTable(table)
	}

	output, err := marshalCSVRows(table.header, table.rows, req.Pretty)
	if err != nil {
		return CSVConvertResult{}, nil, tools.InvalidField("input", "valid CSV", "encode error")
	}

	return CSVConvertResult{
		Operation:   CSVToJSON,
		Output:      output,
		RowCount:    len(table.rows),
		ColumnCount: len(table.header),
		Columns:     table.header,
		Preview:     previewCSVTable(table),
	}, warnings, nil
}

// jsonToCSV 把 JSON 数组转成 CSV。
func jsonToCSV(req *CSVConvertRequest) (CSVConvertResult, []toolerr.Warning, error) {
	delimiter, err := csvResolveDelimiter(req.DelimiterPreset, req.Delimiter)
	if err != nil {
		return CSVConvertResult{}, nil, err
	}

	warnings := []toolerr.Warning{}
	input, stripped := stripCSVBOM(req.Input)
	if stripped {
		warnings = append(warnings, toolerr.NewWarning(toolerr.WarnCSVBOMStripped, nil))
	}

	var value any
	if err := tools.ParseSingleJSON(input, &value); err != nil {
		if tools.IsTrailingJSON(err) {
			return CSVConvertResult{}, nil, tools.InvalidField("input", "single JSON value", "trailing content")
		}
		return CSVConvertResult{}, nil, tools.InvalidField("input", "valid JSON", "parse error")
	}

	rows, ok := value.([]any)
	if !ok {
		return CSVConvertResult{}, nil, tools.InvalidField("input", "JSON array", "not an array")
	}

	// 列名取所有对象的键并集并排序，保证同一份数据每次生成同样的表头。
	columns := []string{}
	seen := map[string]bool{}
	for _, row := range rows {
		object, ok := row.(map[string]any)
		if !ok {
			// 非对象元素没有列，忽略。
			continue
		}
		for key := range object {
			if !seen[key] {
				seen[key] = true
				columns = append(columns, key)
			}
		}
	}
	sortStrings(columns)

	// 缺键补空串：所有行与表头等宽，后续的列处理与转置才有一致的形状。
	table := &csvTable{header: columns, rows: [][]string{}}
	for _, row := range rows {
		object, ok := row.(map[string]any)
		if !ok {
			continue
		}
		record := make([]string, len(columns))
		for i, column := range columns {
			record[i] = formatJSONScalar(object[column])
		}
		if req.TrimSpace {
			for i := range record {
				record[i] = strings.TrimSpace(record[i])
			}
		}
		table.rows = append(table.rows, record)
	}

	table, err = applyCSVColumns(table, req.Columns)
	if err != nil {
		return CSVConvertResult{}, nil, err
	}
	if req.Transpose {
		table = transposeCSVTable(table)
	}

	var builder strings.Builder
	writer := csv.NewWriter(&builder)
	writer.Comma = delimiter

	if req.HasHeader {
		if err := writer.Write(table.header); err != nil {
			return CSVConvertResult{}, nil, tools.InvalidField("input", "valid JSON", "encode error")
		}
	}
	for _, record := range table.rows {
		if err := writer.Write(record); err != nil {
			return CSVConvertResult{}, nil, tools.InvalidField("input", "valid JSON", "encode error")
		}
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		return CSVConvertResult{}, nil, tools.InvalidField("input", "valid JSON", "encode error")
	}

	return CSVConvertResult{
		Operation:   JSONToCSV,
		Output:      builder.String(),
		RowCount:    len(table.rows),
		ColumnCount: len(table.header),
		Columns:     table.header,
		Preview:     previewCSVTable(table),
	}, warnings, nil
}

// buildCSVTable 把解析出的记录落成「表头 + 等宽数据行」。
//
// 返回的第二个值是**被补位或截断的行数**：行数列数与表头不一致时，
// 少的补空串、多的截断，并记进 CSV_RAGGED_ROWS 警告。
func buildCSVTable(records [][]string, hasHeader bool) (*csvTable, int) {
	if len(records) == 0 {
		return &csvTable{header: []string{}, rows: [][]string{}}, 0
	}

	header := []string{}
	data := records
	if hasHeader {
		header = append(header, records[0]...)
		data = records[1:]
	} else {
		// 无表头时按列序号生成列名，保证 JSON 键稳定。
		for i := range records[0] {
			header = append(header, "column"+itoa(i+1))
		}
	}

	width := len(header)
	ragged := 0
	rows := make([][]string, 0, len(data))
	for _, record := range data {
		switch {
		case len(record) < width:
			// 少列：补空串。
			padded := make([]string, width)
			copy(padded, record)
			rows = append(rows, padded)
			ragged++
		case len(record) > width:
			// 多列：截断。
			rows = append(rows, append([]string{}, record[:width]...))
			ragged++
		default:
			rows = append(rows, append([]string{}, record...))
		}
	}

	return &csvTable{header: header, rows: rows}, ragged
}

// applyCSVColumns 按固定顺序执行列处理。
//
// 顺序：**select → drop → rename → order**。
//
//  1. select 非空 → 只保留这些列（保持原相对顺序）；
//  2. drop → 丢弃这些列；**drop 优先于 select**，两者同时出现时以 drop 为准；
//  3. rename → 把旧列名映射为新名；新名与其它列重名时报错（不回显列名）；
//  4. order → 列过的按该顺序排在前面，其余列按原顺序排在后面。
func applyCSVColumns(table *csvTable, spec CSVColumnsSpec) (*csvTable, error) {
	header := append([]string{}, table.header...)
	rows := projectCSVRows(table.rows, nil)

	if len(spec.Select) > 0 {
		keep := map[string]bool{}
		for _, name := range spec.Select {
			keep[name] = true
		}
		indexes := []int{}
		kept := []string{}
		for i, name := range header {
			if keep[name] {
				indexes = append(indexes, i)
				kept = append(kept, name)
			}
		}
		header = kept
		rows = projectCSVRows(rows, indexes)
	}

	if len(spec.Drop) > 0 {
		drop := map[string]bool{}
		for _, name := range spec.Drop {
			drop[name] = true
		}
		indexes := []int{}
		kept := []string{}
		for i, name := range header {
			if !drop[name] {
				indexes = append(indexes, i)
				kept = append(kept, name)
			}
		}
		header = kept
		rows = projectCSVRows(rows, indexes)
	}

	if len(spec.Rename) > 0 {
		renamed := make([]string, len(header))
		for i, name := range header {
			if next, ok := spec.Rename[name]; ok && next != "" {
				renamed[i] = next
				continue
			}
			renamed[i] = name
		}
		// 重名会让 JSON 对象静默丢列，因此直接报错。
		// 错误**不回显列名**：只给稳定描述。
		seen := map[string]bool{}
		for _, name := range renamed {
			if seen[name] {
				return nil, tools.InvalidField(
					"columns", "unique column names", "duplicate column name after rename")
			}
			seen[name] = true
		}
		header = renamed
	}

	if len(spec.Order) > 0 {
		rank := map[string]int{}
		for i, name := range spec.Order {
			if _, ok := rank[name]; ok {
				continue
			}
			rank[name] = i
		}
		// 列过的列按 order 的次序排前面，其余列按原顺序排在后面。
		indexes := make([]int, len(header))
		for i := range indexes {
			indexes[i] = i
		}
		stableSortByRank(indexes, func(i int) int {
			position, ok := rank[header[i]]
			if !ok {
				return len(spec.Order)
			}
			return position
		})
		header = projectCSVHeader(header, indexes)
		rows = projectCSVRows(rows, indexes)
	}

	return &csvTable{header: header, rows: rows}, nil
}

// transposeCSVTable 转置整张表。
//
// 语义：把「表头行 + 数据行」看成矩阵做转置 ——
// **原来的列变成行**，原来的行（连同表头行）变成新表的一行。
//
// 新表的列名取原表第一列的内容；表头行因此变成新表的第一列。
// 由于矩阵转置是自反的，该操作**可逆**：转置两次回到原表。
func transposeCSVTable(table *csvTable) *csvTable {
	matrix := make([][]string, 0, len(table.rows)+1)
	matrix = append(matrix, append([]string{}, table.header...))
	for _, row := range table.rows {
		matrix = append(matrix, append([]string{}, row...))
	}
	if len(matrix) == 0 {
		return &csvTable{header: []string{}, rows: [][]string{}}
	}

	width := 0
	for _, row := range matrix {
		if len(row) > width {
			width = len(row)
		}
	}
	for i := range matrix {
		for len(matrix[i]) < width {
			matrix[i] = append(matrix[i], "")
		}
	}

	transposed := make([][]string, width)
	for j := range width {
		row := make([]string, len(matrix))
		for i := range matrix {
			row[i] = matrix[i][j]
		}
		transposed[j] = row
	}

	return &csvTable{header: transposed[0], rows: transposed[1:]}
}

// previewCSVTable 生成预览：最多 20 行。
func previewCSVTable(table *csvTable) CSVPreview {
	preview := CSVPreview{
		Columns: append([]string{}, table.header...),
		Rows:    [][]string{},
	}
	for i, row := range table.rows {
		if i >= csvPreviewLimit {
			break
		}
		preview.Rows = append(preview.Rows, append([]string{}, row...))
	}
	return preview
}

// projectCSVRows 按列下标投影数据行；indexes 为空表示原样复制。
func projectCSVRows(rows [][]string, indexes []int) [][]string {
	projected := make([][]string, 0, len(rows))
	for _, row := range rows {
		if indexes == nil {
			projected = append(projected, append([]string{}, row...))
			continue
		}
		cells := make([]string, 0, len(indexes))
		for _, index := range indexes {
			if index < len(row) {
				cells = append(cells, row[index])
				continue
			}
			cells = append(cells, "")
		}
		projected = append(projected, cells)
	}
	return projected
}

// projectCSVHeader 按列下标投影表头。
func projectCSVHeader(header []string, indexes []int) []string {
	projected := make([]string, 0, len(indexes))
	for _, index := range indexes {
		if index < len(header) {
			projected = append(projected, header[index])
			continue
		}
		projected = append(projected, "")
	}
	return projected
}

// stableSortByRank 按 rank 稳定排序下标切片。
func stableSortByRank(indexes []int, rank func(int) int) {
	for i := 1; i < len(indexes); i++ {
		for j := i; j > 0 && rank(indexes[j]) < rank(indexes[j-1]); j-- {
			indexes[j], indexes[j-1] = indexes[j-1], indexes[j]
		}
	}
}

// marshalCSVRows 把表渲染成 JSON 数组。
//
// 手工拼装是为了**保持列顺序**：Go 的 map 序列化会把键按字典序排，
// `order` 指定的顺序会被打乱。键名与取值都走 encoding/json 转义。
//
// 表头可能有重名列（用户自己写的表头）。与旧行为一致：**同名列以最后一列为准**，
// JSON 里只出现一个键 —— 否则会写出带重名键的 JSON。
func marshalCSVRows(header []string, rows [][]string, pretty bool) (string, error) {
	if len(rows) == 0 {
		return "[]", nil
	}

	lastIndex := make(map[string]int, len(header))
	for i, name := range header {
		lastIndex[name] = i
	}
	emitted := make([]int, 0, len(header))
	for i, name := range header {
		if lastIndex[name] == i {
			emitted = append(emitted, i)
		}
	}

	var buffer bytes.Buffer
	buffer.WriteString("[")
	for rowIndex, row := range rows {
		if pretty {
			buffer.WriteString("\n  {")
		} else {
			buffer.WriteString("{")
		}
		for position, columnIndex := range emitted {
			name := header[columnIndex]
			value := ""
			if columnIndex < len(row) {
				value = row[columnIndex]
			}
			key, err := json.Marshal(name)
			if err != nil {
				return "", err
			}
			cell, err := json.Marshal(value)
			if err != nil {
				return "", err
			}
			if pretty {
				buffer.WriteString("\n    ")
			}
			buffer.Write(key)
			buffer.WriteString(":")
			if pretty {
				buffer.WriteString(" ")
			}
			buffer.Write(cell)
			if position < len(emitted)-1 {
				buffer.WriteString(",")
			}
		}
		if pretty {
			buffer.WriteString("\n  }")
		} else {
			buffer.WriteString("}")
		}
		if rowIndex < len(rows)-1 {
			buffer.WriteString(",")
		}
	}
	if pretty {
		buffer.WriteString("\n]")
	} else {
		buffer.WriteString("]")
	}
	return buffer.String(), nil
}

// stripCSVBOM 剥离输入开头的 UTF-8 BOM。
//
// 返回剥离后的文本与是否剥离过：BOM 会被解析器当成第一列的一部分，
// 必须显式剥掉并下发警告。
func stripCSVBOM(input string) (string, bool) {
	if strings.HasPrefix(input, csvBOM) {
		return strings.TrimPrefix(input, csvBOM), true
	}
	return input, false
}

// isCSVQuoteError 判断解析错误是否由引号引起。
func isCSVQuoteError(err error) bool {
	var parseError *csv.ParseError
	if !errors.As(err, &parseError) {
		return false
	}
	return errors.Is(parseError.Err, csv.ErrQuote) || errors.Is(parseError.Err, csv.ErrBareQuote)
}

// csvResolveDelimiter 解析实际使用的分隔符。
//
// 优先级：预设 > delimiter 字段。
// 预设缺省（空串）时按**旧行为**取 delimiter 字段，为空则逗号 ——
// 只发 delimiter 的老客户端必须继续可用。
func csvResolveDelimiter(preset, raw string) (rune, error) {
	switch preset {
	case "":
		if raw == "" {
			return ',', nil
		}
		return csvDelimiter(raw)
	case CSVDelimiterComma:
		return ',', nil
	case CSVDelimiterTab:
		return '\t', nil
	case CSVDelimiterSemicolon:
		return ';', nil
	case CSVDelimiterPipe:
		return '|', nil
	case CSVDelimiterCustom:
		if raw == "" {
			return 0, tools.InvalidField("delimiter", "single character", "empty custom delimiter")
		}
		return csvDelimiter(raw)
	default:
		return 0, tools.InvalidField("delimiterPreset", CSVDelimiterPresets(), preset)
	}
}

// formatJSONScalar 把 JSON 值转成 CSV 单元格文本。
func formatJSONScalar(value any) string {
	switch typed := value.(type) {
	case nil:
		return ""
	case string:
		return typed
	case bool:
		if typed {
			return "true"
		}
		return "false"
	case float64:
		return formatJSONNumber(typed)
	case json.Number:
		// 原样输出数字字面量：大整数不会被改写。
		return typed.String()
	default:
		raw, err := json.Marshal(value)
		if err != nil {
			return ""
		}
		return string(raw)
	}
}

// csvDelimiter 解析并校验 CSV 分隔符。
//
// 分隔符是**单个字符**：按 rune 取值而不是首字节，
// 否则中文逗号“，”会变成 U+00EF 而静默切错列。
//
// encoding/csv 不接受换行、NUL 与引号作为分隔符（会破坏格式本身），
// 这里提前拒绝并给出可解释的错误。
func csvDelimiter(raw string) (rune, error) {
	if raw == "" {
		return ',', nil
	}
	runes := []rune(raw)
	if len(runes) != 1 {
		return 0, tools.InvalidField("delimiter", "single character", len(runes))
	}
	delimiter := runes[0]
	switch delimiter {
	case '\n', '\r', 0, '"':
		// 非法字符**不回显**：只给稳定描述。
		return 0, tools.InvalidField("delimiter",
			"printable character except quote and newline", "unsupported delimiter character")
	}
	return delimiter, nil
}

// formatJSONNumber 把浮点数转成不带多余小数的文本。
func formatJSONNumber(value float64) string {
	if value == float64(int64(value)) {
		return itoa(int(int64(value)))
	}
	return strings.TrimRight(strings.TrimRight(formatFloat(value), "0"), ".")
}

// formatFloat 渲染浮点数。
func formatFloat(value float64) string {
	raw, err := json.Marshal(value)
	if err != nil {
		return "0"
	}
	return string(raw)
}

// sortStrings 原地排序字符串切片。
func sortStrings(items []string) {
	for i := 1; i < len(items); i++ {
		for j := i; j > 0 && items[j] < items[j-1]; j-- {
			items[j], items[j-1] = items[j-1], items[j]
		}
	}
}

// itoa 把整数转成字符串。
func itoa(value int) string {
	if value == 0 {
		return "0"
	}
	negative := value < 0
	if negative {
		value = -value
	}
	digits := []byte{}
	for value > 0 {
		digits = append([]byte{byte('0' + value%10)}, digits...)
		value /= 10
	}
	if negative {
		return "-" + string(digits)
	}
	return string(digits)
}

// Validate 做字段级校验。
func (r *CSVConvertRequest) Validate() error {
	operation := r.Operation
	if operation == "" {
		operation = CSVToJSON
	}
	if !containsString(CSVOperation(), operation) {
		return tools.InvalidField("operation", CSVOperation(), operation)
	}
	if strings.TrimSpace(r.Input) == "" {
		return tools.MissingField("input")
	}
	if len(r.Input) > maxCSVBytes {
		return tools.InvalidField("input", []int{0, maxCSVBytes}, len(r.Input))
	}
	if _, err := csvResolveDelimiter(r.DelimiterPreset, r.Delimiter); err != nil {
		return err
	}
	return nil
}
