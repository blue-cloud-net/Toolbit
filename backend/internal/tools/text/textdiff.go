package text

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/blue-cloud-net/Toolbit/backend/internal/toolerr"
	"github.com/blue-cloud-net/Toolbit/backend/internal/tools"
)

// 差异对比模式。
const (
	// DiffModeText 按行做 LCS 对比。
	DiffModeText = "text"
	// DiffModeJSON 按结构化路径标注增删改。
	DiffModeJSON = "json"
)

// DiffMode 返回受支持的对比模式（顺序稳定）。
func DiffMode() []string {
	return []string{DiffModeText, DiffModeJSON}
}

// 差异操作类型。
const (
	// DiffOpEqual 未变更。
	DiffOpEqual = "equal"
	// DiffOpInsert 新增。
	DiffOpInsert = "insert"
	// DiffOpDelete 删除。
	DiffOpDelete = "delete"
	// DiffOpUpdate 值发生变化。
	DiffOpUpdate = "update"
)

// DiffInput 是对比输入。
type DiffInput struct {
	// Data 是文本内容。
	Data string `json:"data"`
}

// TextDiffRequest 是 text-diff 工具的请求。
type TextDiffRequest struct {
	// Mode 是对比模式：text / json；默认 text。
	Mode string `json:"mode"`
	// Left 是基准文本。
	Left DiffInput `json:"left"`
	// Right 是对比文本。
	Right DiffInput `json:"right"`
	// IgnoreWhitespace 是否忽略行尾空白。
	IgnoreWhitespace bool `json:"ignoreWhitespace"`
	// IgnoreCase 是否忽略大小写。
	IgnoreCase bool `json:"ignoreCase"`
	// IgnoreBlankLines 是否忽略空行。
	IgnoreBlankLines bool `json:"ignoreBlankLines"`
	// ContextLines 是每处差异保留的上下文行数；默认 3。
	ContextLines int `json:"contextLines"`
}

// 忽略规则码：响应里回显**实际生效**的规则。
const (
	// DiffIgnoreWhitespace 忽略行尾空白。
	DiffIgnoreWhitespace = "ignoreWhitespace"
	// DiffIgnoreCase 忽略大小写。
	DiffIgnoreCase = "ignoreCase"
	// DiffIgnoreBlankLines 忽略空行。
	DiffIgnoreBlankLines = "ignoreBlankLines"
)

// DiffHunk 是一处差异块（含上下文行）。
type DiffHunk struct {
	// LeftStart 是基准侧起始行号；该侧无内容时为 0。
	LeftStart int `json:"leftStart"`
	// RightStart 是对比侧起始行号；该侧无内容时为 0。
	RightStart int `json:"rightStart"`
	// Lines 是该块包含的行（含上下文行）。
	Lines []DiffLine `json:"lines"`
}

// DiffLine 是一行差异。
type DiffLine struct {
	// Op 是操作类型：equal / insert / delete。
	Op string `json:"op"`
	// LeftLineNum 是基准侧行号；该侧不存在时为 0。
	LeftLineNum int `json:"leftLineNum"`
	// RightLineNum 是对比侧行号；该侧不存在时为 0。
	RightLineNum int `json:"rightLineNum"`
	// Text 是行内容。
	Text string `json:"text"`
}

// DiffChange 是一处结构化差异。
type DiffChange struct {
	// Path 是结构化路径，如 `$.items[2].name`。
	Path string `json:"path"`
	// Op 是操作类型：insert / delete / update。
	Op string `json:"op"`
	// Left 是基准侧的值；不存在时为空串。
	Left string `json:"left"`
	// Right 是对比侧的值；不存在时为空串。
	Right string `json:"right"`
}

// DiffStat 是差异统计。
type DiffStat struct {
	// Added 是新增行数。
	Added int `json:"added"`
	// Removed 是删除行数。
	Removed int `json:"removed"`
	// Unchanged 是未变行数。
	Unchanged int `json:"unchanged"`
	// Changes 是结构化差异条数（JSON 模式）。
	Changes int `json:"changes"`
	// Hunks 是差异块数量（text 模式）。
	Hunks int `json:"hunks"`
}

// TextDiffResult 是 text-diff 工具的响应。
type TextDiffResult struct {
	// Mode 是实际使用的对比模式。
	Mode string `json:"mode"`
	// Identical 是否两侧完全一致。
	Identical bool `json:"identical"`
	// Lines 是行级差异（text 模式）。
	Lines []DiffLine `json:"lines"`
	// Changes 是结构化差异（json 模式）。
	Changes []DiffChange `json:"changes"`
	// AppliedIgnore 是**实际生效**的忽略规则（服务端回执）；顺序稳定。
	//
	// JSON 模式不套用行级忽略规则，此时为空数组。
	AppliedIgnore []string `json:"appliedIgnore"`
	// Hunks 是按上下文切分出的差异块（text 模式）。
	Hunks []DiffHunk `json:"hunks"`
	// OmittedLines 是未包含在任何差异块中的未变行数。
	OmittedLines int `json:"omittedLines"`
	// Stat 是差异统计。
	Stat DiffStat `json:"stat"`
}

// maxDiffInputBytes 是单侧输入的字节上限。
//
// 差异对比是 O(n·m) 的 LCS，文本越长耗时越久；限制输入长度保证响应可控。
const maxDiffInputBytes = 512 * 1024

// maxDiffLines 是单侧的最大行数。
const maxDiffLines = 20000

// maxDiffCells 是 LCS 动态规划允许的**乘积**上限（行数 × 行数）。
//
// 完整的 LCS 矩阵需要 (n+1)×(m+1) 个单元：只限制单侧行数时，
// 20000 × 20000 会分配约 3.2 GB。乘积上限把矩阵规模锁定在
// maxDiffCells 个单元以内（按 int32 单元计算约 32 MB）。
const maxDiffCells = 8_000_000

// TextDiff 对比两段文本的差异。
func TextDiff(ctx context.Context, req *TextDiffRequest) (tools.Result, error) {
	if err := req.Validate(); err != nil {
		return tools.Result{}, err
	}

	mode := req.Mode
	if mode == "" {
		mode = DiffModeText
	}

	if mode == DiffModeJSON {
		return diffJSON(req)
	}
	return diffText(ctx, req)
}

// diffText 做行级 LCS 对比。
func diffText(ctx context.Context, req *TextDiffRequest) (tools.Result, error) {
	leftLines := buildDiffLines(req.Left.Data, req)
	rightLines := buildDiffLines(req.Right.Data, req)

	ops, err := lcsDiff(ctx, leftLines, rightLines)
	if err != nil {
		return tools.Result{}, err
	}

	lines := make([]DiffLine, 0, len(ops))
	stat := DiffStat{}
	for _, op := range ops {
		switch op.op {
		case DiffOpEqual:
			stat.Unchanged++
		case DiffOpInsert:
			stat.Added++
		case DiffOpDelete:
			stat.Removed++
		}
		lines = append(lines, DiffLine{
			Op:           op.op,
			LeftLineNum:  op.leftNum,
			RightLineNum: op.rightNum,
			Text:         op.text,
		})
	}

	hunks, omitted := buildDiffHunks(lines, req.ContextLines)
	stat.Hunks = len(hunks)

	return tools.Result{Data: TextDiffResult{
		Mode:          DiffModeText,
		Identical:     stat.Added == 0 && stat.Removed == 0,
		Lines:         lines,
		Changes:       []DiffChange{},
		AppliedIgnore: appliedIgnoreRules(req),
		Hunks:         hunks,
		OmittedLines:  omitted,
		Stat:          stat,
	}}, nil
}

// appliedIgnoreRules 返回**实际生效**的忽略规则（顺序稳定）。
//
// 规则码是稳定标识，文案由前端按 i18n 组装。
func appliedIgnoreRules(req *TextDiffRequest) []string {
	rules := []string{}
	if req.IgnoreWhitespace {
		rules = append(rules, DiffIgnoreWhitespace)
	}
	if req.IgnoreCase {
		rules = append(rules, DiffIgnoreCase)
	}
	if req.IgnoreBlankLines {
		rules = append(rules, DiffIgnoreBlankLines)
	}
	return rules
}

// diffJSON 做结构化路径差异对比。
func diffJSON(req *TextDiffRequest) (tools.Result, error) {
	leftValue, err := decodeJSONValue(req.Left.Data)
	if err != nil {
		return tools.Result{}, tools.InvalidField("left.data", "valid JSON", "parse error")
	}
	rightValue, err := decodeJSONValue(req.Right.Data)
	if err != nil {
		return tools.Result{}, tools.InvalidField("right.data", "valid JSON", "parse error")
	}

	changes := []DiffChange{}
	walkJSONDiff("$", leftValue, rightValue, &changes)

	// 路径排序让结果稳定，便于比对与快照。
	sort.SliceStable(changes, func(i, j int) bool {
		if changes[i].Path != changes[j].Path {
			return changes[i].Path < changes[j].Path
		}
		return changes[i].Op < changes[j].Op
	})

	stat := DiffStat{Changes: len(changes)}
	return tools.Result{Data: TextDiffResult{
		Mode:      DiffModeJSON,
		Identical: len(changes) == 0,
		Lines:     []DiffLine{},
		Changes:   changes,
		// JSON 模式按结构比对，不套用行级忽略规则。
		AppliedIgnore: []string{},
		Hunks:         []DiffHunk{},
		OmittedLines:  0,
		Stat:          stat,
	}}, nil
}

// diffLine 是参与比较的一行。
type diffLine struct {
	// num 是原始行号（1 基）。
	num int
	// text 是原文。
	text string
	// key 是比较键：按忽略规则归一化后的文本。
	key string
}

// buildDiffLines 切分文本并为每行计算比较键。
//
// 行号始终取**原始行号**：忽略空行不会让后续行的行号错位。
func buildDiffLines(text string, req *TextDiffRequest) []diffLine {
	raw := splitDiffLines(text)
	lines := make([]diffLine, 0, len(raw))
	for i, line := range raw {
		if req.IgnoreBlankLines && strings.TrimSpace(line) == "" {
			continue
		}
		lines = append(lines, diffLine{
			num:  i + 1,
			text: line,
			key:  diffKey(line, req),
		})
	}
	return lines
}

// diffKey 按忽略规则计算比较键。
//
// 行尾空白与大小写只影响**比较**，不影响输出：输出始终是原文。
func diffKey(line string, req *TextDiffRequest) string {
	key := line
	if req.IgnoreWhitespace {
		key = strings.TrimRight(key, " \t")
	}
	if req.IgnoreCase {
		key = strings.ToLower(key)
	}
	return key
}

// diffOp 是一次 LCS 转移的结果。
type diffOp struct {
	// op 是操作类型。
	op string
	// leftNum 是基准侧行号。
	leftNum int
	// rightNum 是对比侧行号。
	rightNum int
	// text 是行内容。
	text string
}

// lcsDiff 用最长公共子序列对齐两段行。
//
// 实现是标准的动态规划回溯。
//
// 矩阵规模受**乘积预算**限制：单侧行数再大，n×m 超过
// maxDiffCells 时直接返回可控错误，而不是分配几 GB 内存。
// 单元用 int32 存储，把预算内的峰值内存压到约 32 MB。
//
// 计算过程**响应 ctx 取消**：取消后立刻返回，不继续占用 CPU。
func lcsDiff(ctx context.Context, left, right []diffLine) ([]diffOp, error) {
	n, m := len(left), len(right)
	if n == 0 && m == 0 {
		return []diffOp{}, nil
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if int64(n)*int64(m) > maxDiffCells {
		return nil, toolerr.Newf(toolerr.CodeTooLarge, map[string]any{
			"field":      "left.data",
			"reason":     "line count product exceeds the diff budget",
			"maxCells":   maxDiffCells,
			"leftLines":  n,
			"rightLines": m,
		})
	}

	// dp[i][j] 是 left[i:] 与 right[j:] 的 LCS 长度。
	dp := make([][]int32, n+1)
	for i := range dp {
		dp[i] = make([]int32, m+1)
	}
	for i := n - 1; i >= 0; i-- {
		if i%256 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, toolerr.Newf(toolerr.CodeTimeout, map[string]any{
					"reason": "diff computation canceled",
				})
			}
		}
		for j := m - 1; j >= 0; j-- {
			if left[i].key == right[j].key {
				dp[i][j] = dp[i+1][j+1] + 1
				continue
			}
			if dp[i+1][j] >= dp[i][j+1] {
				dp[i][j] = dp[i+1][j]
			} else {
				dp[i][j] = dp[i][j+1]
			}
		}
	}

	ops := make([]diffOp, 0, n+m)
	i, j := 0, 0
	for i < n && j < m {
		switch {
		case left[i].key == right[j].key:
			ops = append(ops, diffOp{op: DiffOpEqual, leftNum: left[i].num, rightNum: right[j].num, text: left[i].text})
			i++
			j++
		case dp[i+1][j] >= dp[i][j+1]:
			ops = append(ops, diffOp{op: DiffOpDelete, leftNum: left[i].num, rightNum: 0, text: left[i].text})
			i++
		default:
			ops = append(ops, diffOp{op: DiffOpInsert, leftNum: 0, rightNum: right[j].num, text: right[j].text})
			j++
		}
	}
	for ; i < n; i++ {
		ops = append(ops, diffOp{op: DiffOpDelete, leftNum: left[i].num, rightNum: 0, text: left[i].text})
	}
	for ; j < m; j++ {
		ops = append(ops, diffOp{op: DiffOpInsert, leftNum: 0, rightNum: right[j].num, text: right[j].text})
	}
	return ops, nil
}

// buildDiffHunks 按上下文行数把差异切成若干块。
//
// 返回差异块与**未包含在任何块中**的未变行数（省略行数）。
func buildDiffHunks(lines []DiffLine, contextLines int) ([]DiffHunk, int) {
	changed := []int{}
	for i, line := range lines {
		if line.Op != DiffOpEqual {
			changed = append(changed, i)
		}
	}
	if len(changed) == 0 {
		return []DiffHunk{}, len(lines)
	}

	type span struct {
		start int
		end   int
	}
	spans := []span{}
	for _, idx := range changed {
		start := idx - contextLines
		if start < 0 {
			start = 0
		}
		end := idx + contextLines
		if end > len(lines)-1 {
			end = len(lines) - 1
		}
		if len(spans) > 0 && start <= spans[len(spans)-1].end+1 {
			if end > spans[len(spans)-1].end {
				spans[len(spans)-1].end = end
			}
			continue
		}
		spans = append(spans, span{start: start, end: end})
	}

	hunks := make([]DiffHunk, 0, len(spans))
	covered := 0
	for _, s := range spans {
		block := lines[s.start : s.end+1]
		hunk := DiffHunk{Lines: block}
		for _, line := range block {
			if line.LeftLineNum > 0 {
				hunk.LeftStart = line.LeftLineNum
				break
			}
		}
		for _, line := range block {
			if line.RightLineNum > 0 {
				hunk.RightStart = line.RightLineNum
				break
			}
		}
		hunks = append(hunks, hunk)
		covered += len(block)
	}
	return hunks, len(lines) - covered
}

// splitDiffLines 按行切分文本。
//
// 末尾空行不计入：多数编辑器在行尾换行后不再视其为一行。
func splitDiffLines(text string) []string {
	if text == "" {
		return []string{}
	}
	normalized := strings.ReplaceAll(text, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")
	if len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}

// decodeJSONValue 解析 JSON 文本。
//
// 用 json.Number 保留数字原文，避免 `1` 与 `1.0` 被判成不同值。
//
// 只接受**单个** JSON 值：尾随内容（第二个值或垃圾字符）必须报错，
// 否则输入被静默截断而用户不知情。
func decodeJSONValue(text string) (any, error) {
	var value any
	if err := tools.ParseSingleJSON(text, &value); err != nil {
		return nil, err
	}
	return value, nil
}

// walkJSONDiff 递归比对两个 JSON 值并收集差异。
func walkJSONDiff(path string, left, right any, changes *[]DiffChange) {
	leftMap, leftIsMap := left.(map[string]any)
	rightMap, rightIsMap := right.(map[string]any)
	if leftIsMap && rightIsMap {
		keys := map[string]struct{}{}
		for key := range leftMap {
			keys[key] = struct{}{}
		}
		for key := range rightMap {
			keys[key] = struct{}{}
		}
		names := make([]string, 0, len(keys))
		for key := range keys {
			names = append(names, key)
		}
		sort.Strings(names)
		for _, key := range names {
			childPath := path + "." + key
			leftValue, leftOK := leftMap[key]
			rightValue, rightOK := rightMap[key]
			switch {
			case leftOK && !rightOK:
				*changes = append(*changes, DiffChange{
					Path: childPath, Op: DiffOpDelete,
					Left: formatJSONValue(leftValue), Right: "",
				})
			case !leftOK && rightOK:
				*changes = append(*changes, DiffChange{
					Path: childPath, Op: DiffOpInsert,
					Left: "", Right: formatJSONValue(rightValue),
				})
			default:
				walkJSONDiff(childPath, leftValue, rightValue, changes)
			}
		}
		return
	}

	leftArr, leftIsArr := left.([]any)
	rightArr, rightIsArr := right.([]any)
	if leftIsArr && rightIsArr {
		maxLen := len(leftArr)
		if len(rightArr) > maxLen {
			maxLen = len(rightArr)
		}
		for idx := 0; idx < maxLen; idx++ {
			childPath := fmt.Sprintf("%s[%d]", path, idx)
			switch {
			case idx >= len(leftArr):
				*changes = append(*changes, DiffChange{
					Path: childPath, Op: DiffOpInsert,
					Left: "", Right: formatJSONValue(rightArr[idx]),
				})
			case idx >= len(rightArr):
				*changes = append(*changes, DiffChange{
					Path: childPath, Op: DiffOpDelete,
					Left: formatJSONValue(leftArr[idx]), Right: "",
				})
			default:
				walkJSONDiff(childPath, leftArr[idx], rightArr[idx], changes)
			}
		}
		return
	}

	// 标量：先比**类型**再比值。
	//
	// 只比渲染文本会把不同类型的标量判成相同：
	// 数字 1 与字符串 "1"、布尔 true 与字符串 "true"、
	// null 与字符串 "null" 的渲染结果一样。
	if !sameJSONValue(left, right) {
		*changes = append(*changes, DiffChange{
			Path: path, Op: DiffOpUpdate,
			Left: formatJSONValue(left), Right: formatJSONValue(right),
		})
	}
}

// sameJSONValue 判断两个 JSON 标量的类型与值是否相同。
//
// 数字按**数值**比较：1 与 1.0 是同一个值（只是写法不同）；
// 字符串按**原文**比较（JSON 字符串没有大小写折叠）。
func sameJSONValue(left, right any) bool {
	leftNum, leftIsNum := left.(json.Number)
	rightNum, rightIsNum := right.(json.Number)
	if leftIsNum || rightIsNum {
		if !leftIsNum || !rightIsNum {
			return false
		}
		return sameJSONNumber(leftNum, rightNum)
	}

	leftKind := jsonValueKind(left)
	rightKind := jsonValueKind(right)
	if leftKind != rightKind {
		return false
	}
	switch leftKind {
	case "null":
		return true
	case "string":
		return left.(string) == right.(string)
	case "bool":
		return left.(bool) == right.(bool)
	default:
		return formatJSONValue(left) == formatJSONValue(right)
	}
}

// sameJSONNumber 比较两个数字字面量。
//
// 优先按数值比较：1 与 1.0 相等。
// 无法转成浮点数（超大整数）时退回**字面量**比较。
func sameJSONNumber(left, right json.Number) bool {
	leftFloat, leftErr := left.Float64()
	rightFloat, rightErr := right.Float64()
	if leftErr == nil && rightErr == nil {
		return leftFloat == rightFloat
	}
	return left.String() == right.String()
}

// jsonValueKind 返回 JSON 值的类型标识。
func jsonValueKind(value any) string {
	switch value.(type) {
	case nil:
		return "null"
	case string:
		return "string"
	case json.Number:
		return "number"
	case bool:
		return "bool"
	default:
		return "other"
	}
}

// formatJSONValue 把 JSON 值渲染成稳定的单行文本。
//
// 字符串**保留引号**：否则字符串 "1" 与数字 1 的展示无法区分。
func formatJSONValue(value any) string {
	switch typed := value.(type) {
	case nil:
		return "null"
	case string:
		return jsonQuoteString(typed)
	case json.Number:
		return typed.String()
	case bool:
		if typed {
			return "true"
		}
		return "false"
	default:
		raw, err := json.Marshal(value)
		if err != nil {
			return ""
		}
		return string(raw)
	}
}

// jsonQuoteString 把字符串渲染成带引号的 JSON 字面量。
func jsonQuoteString(value string) string {
	raw, err := json.Marshal(value)
	if err != nil {
		return `""`
	}
	return string(raw)
}

// Validate 做字段级校验。
func (r *TextDiffRequest) Validate() error {
	mode := r.Mode
	if mode == "" {
		mode = DiffModeText
	}
	switch mode {
	case DiffModeText, DiffModeJSON:
	default:
		return tools.InvalidField("mode", DiffMode(), mode)
	}

	// ⚠️ `text` 模式**允许一侧为空**：
	// 「把新文件与空基线对比」「删除整个文件」是常见场景。
	//
	// `json` 模式仍要求两侧都是合法 JSON（空串不是合法 JSON）。
	if mode == DiffModeText {
		if len(r.Left.Data) == 0 && len(r.Right.Data) == 0 {
			return tools.MissingField("left.data")
		}
	} else {
		if len(r.Left.Data) == 0 {
			return tools.MissingField("left.data")
		}
		if len(r.Right.Data) == 0 {
			return tools.MissingField("right.data")
		}
	}
	if len(r.Left.Data) > maxDiffInputBytes {
		return tools.InvalidField("left.data", []int{0, maxDiffInputBytes}, len(r.Left.Data))
	}
	if len(r.Right.Data) > maxDiffInputBytes {
		return tools.InvalidField("right.data", []int{0, maxDiffInputBytes}, len(r.Right.Data))
	}
	if len(splitDiffLines(r.Left.Data)) > maxDiffLines {
		return tools.InvalidField("left.data", []int{0, maxDiffLines}, maxDiffLines)
	}
	if len(splitDiffLines(r.Right.Data)) > maxDiffLines {
		return tools.InvalidField("right.data", []int{0, maxDiffLines}, maxDiffLines)
	}
	if r.ContextLines < 0 || r.ContextLines > 100 {
		return tools.InvalidField("contextLines", []int{0, 100}, r.ContextLines)
	}
	return nil
}
