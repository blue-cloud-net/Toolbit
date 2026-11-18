package credentials

import (
	"context"
	"math"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/blue-cloud-net/Toolbit/backend/internal/tools"
)

// secret-scan 的资源边界。
const (
	// MaxScanBytes 是待检查文本的字节上限。
	MaxScanBytes = 1048576
	// MaxScanFindings 是返回的发现条数上限。
	MaxScanFindings = 1000
	// MaxScanLineLength 是单行参与匹配的字符数上限。
	//
	// 超长行（压缩后的 JS、Base64 数据）只扫描前若干字符，
	// 并在响应里置 `truncated`。
	MaxScanLineLength = 8192
)

// SecretScanRequest 是配置凭据检查工具的请求。
type SecretScanRequest struct {
	// Content 是待检查的文本（配置片段、`.env`、YAML、JSON 等）。
	Content string `json:"content"`
	// HighEntropy 是否启用高熵启发式。
	//
	// 它**默认关闭**：通用高熵规则的误报明显更多，
	// 只在用户明确需要时开启。
	HighEntropy bool `json:"highEntropy"`
}

// SecretScanResult 是配置凭据检查工具的响应。
type SecretScanResult struct {
	// Findings 是发现的疑似凭据；按行列升序排列。
	Findings []SecretFinding `json:"findings"`
	// Counts 是按类别统计的发现条数。
	Counts ScanCounts `json:"counts"`
	// ScannedLines 是实际检查的行数。
	ScannedLines int `json:"scannedLines"`
	// TotalFindings 是发现的**总**条数（可能大于 `findings` 的长度）。
	TotalFindings int `json:"totalFindings"`
	// Truncated 表示结果或输入被截断。
	Truncated bool `json:"truncated"`
	// HighEntropyEnabled 表示高熵启发式是否启用。
	HighEntropyEnabled bool `json:"highEntropyEnabled"`
}

// ScanCounts 是按类别统计的发现条数。
type ScanCounts struct {
	// PrivateKey 是私钥材料的条数。
	PrivateKey int `json:"privateKey"`
	// Token 是令牌的条数。
	Token int `json:"token"`
	// Password 是疑似明文口令的条数。
	Password int `json:"password"`
	// URLCredential 是 URL 内嵌凭据的条数。
	URLCredential int `json:"urlCredential"`
	// HighEntropy 是高熵随机串的条数。
	HighEntropy int `json:"highEntropy"`
}

// SecretFinding 是一条疑似凭据的发现。
type SecretFinding struct {
	// Line 是行号（1-based）。
	Line int `json:"line"`
	// Column 是列号（1-based，按字符计）。
	Column int `json:"column"`
	// EndColumn 是结束列号（不含）。
	EndColumn int `json:"endColumn"`
	// Category 是检测类别。
	Category string `json:"category"`
	// RuleID 是命中的规则标识。
	RuleID string `json:"ruleId"`
	// Severity 是严重程度。
	Severity string `json:"severity"`
	// Mask 是遮罩后的片段。
	//
	// 令牌类保留前 4 个字符以便**识别服务商**；
	// 口令、URL 凭据与私钥类**完全遮蔽**。
	Mask string `json:"mask"`
	// ValueLength 是被匹配材料的字符数。
	ValueLength int `json:"valueLength"`
	// Hint 是处理建议的稳定码；前端据此渲染文案。
	Hint string `json:"hint"`
}

// Validate 做字段级校验。
func (r *SecretScanRequest) Validate() error {
	if len(r.Content) > MaxScanBytes {
		return tools.InvalidField("content", []int{0, MaxScanBytes}, len(r.Content))
	}
	return nil
}

// scanCandidate 是扫描过程中的中间结果。
//
// 它同时保留字节偏移（用于判重叠）与字符列号（用于响应）。
type scanCandidate struct {
	// line 是行号（1-based）。
	line int
	// valStart 是取值在行内的起始字节偏移。
	valStart int
	// valEnd 是取值在行内的结束字节偏移（不含）。
	valEnd int
	// col 是取值的起始列号（1-based，按字符计）。
	col int
	// endCol 是取值的结束列号（不含，1-based）。
	endCol int
	// rule 是命中的规则。
	rule scanRule
	// value 是被匹配的取值。
	value string
}

// SecretScan 检查配置文本中的疑似凭据。
//
// 本工具**只做静态检查**：不保存材料、不调用第三方接口、
// 也不验证凭据的有效性。结果是**线索**，不是结论。
func SecretScan(_ context.Context, req *SecretScanRequest) (tools.Result, error) {
	if err := req.Validate(); err != nil {
		return tools.Result{}, err
	}

	content := req.Content
	idx := newLineIndex(content)
	lines := strings.Split(content, "\n")

	findings := make([]SecretFinding, 0, 16)
	counts := ScanCounts{}
	truncated := false

	// 1) 私钥块：跨行匹配，先处理。
	blockFindings, covered := scanPrivateKeyBlocks(content, idx)
	findings = append(findings, blockFindings...)

	// 2) 其余规则逐行匹配。
	candidates := make([]scanCandidate, 0, 16)
	for i, raw := range lines {
		lineNo := i + 1
		if covered[lineNo] {
			continue
		}
		line := strings.TrimSuffix(raw, "\r")
		runes := []rune(line)
		if len(runes) > MaxScanLineLength {
			runes = runes[:MaxScanLineLength]
			truncated = true
		}
		scanPart := string(runes)

		candidates = append(candidates, matchLineRules(scanPart, lineNo)...)
		if req.HighEntropy {
			candidates = append(candidates, matchHighEntropy(scanPart, lineNo)...)
		}
	}

	// 3) 去重：同一段材料只保留优先级最高的一条。
	candidates = dedupeCandidates(candidates)
	for _, c := range candidates {
		findings = append(findings, candidateToFinding(c))
	}

	// 4) 排序（行、列）与截断。
	sort.SliceStable(findings, func(i, j int) bool {
		if findings[i].Line != findings[j].Line {
			return findings[i].Line < findings[j].Line
		}
		return findings[i].Column < findings[j].Column
	})

	total := len(findings)
	if total > MaxScanFindings {
		findings = findings[:MaxScanFindings]
		truncated = true
	}

	for _, f := range findings {
		switch f.Category {
		case ScanCategoryPrivateKey:
			counts.PrivateKey++
		case ScanCategoryToken:
			counts.Token++
		case ScanCategoryPassword:
			counts.Password++
		case ScanCategoryURLCredential:
			counts.URLCredential++
		case ScanCategoryHighEntropy:
			counts.HighEntropy++
		}
	}

	result := SecretScanResult{
		Findings:           findings,
		Counts:             counts,
		ScannedLines:       len(lines),
		TotalFindings:      total,
		Truncated:          truncated,
		HighEntropyEnabled: req.HighEntropy,
	}
	return tools.Result{Data: result}, nil
}

// matchLineRules 在一行上应用全部单行规则。
func matchLineRules(line string, lineNo int) []scanCandidate {
	out := make([]scanCandidate, 0, 4)
	rules := make([]scanRule, 0, len(tokenRules)+3)
	rules = append(rules, tokenRules...)
	rules = append(rules, sshPrivateKeyRule, urlCredentialRule, assignmentRule)

	for _, rule := range rules {
		matches := rule.Pattern.FindAllStringSubmatchIndex(line, -1)
		for _, m := range matches {
			valStart, valEnd := m[0], m[1]
			if rule.Group > 0 {
				g := 2 * rule.Group
				if g+1 >= len(m) || m[g] < 0 {
					continue
				}
				valStart, valEnd = m[g], m[g+1]
			}
			value := line[valStart:valEnd]
			if rule.Filter != nil && !rule.Filter(value) {
				continue
			}
			out = append(out, scanCandidate{
				line:     lineNo,
				valStart: valStart,
				valEnd:   valEnd,
				col:      utf8.RuneCountInString(line[:valStart]) + 1,
				endCol:   utf8.RuneCountInString(line[:valEnd]) + 1,
				rule:     rule,
				value:    value,
			})
		}
	}
	return out
}

// matchHighEntropy 在一行上寻找疑似随机串。
func matchHighEntropy(line string, lineNo int) []scanCandidate {
	out := make([]scanCandidate, 0, 2)
	matches := highEntropyPattern.FindAllStringIndex(line, -1)
	for _, m := range matches {
		value := line[m[0]:m[1]]
		if len([]rune(value)) < MinHighEntropyLength {
			continue
		}
		if shannonEntropy(value) < MinHighEntropyBitsPerChar {
			continue
		}
		out = append(out, scanCandidate{
			line:     lineNo,
			valStart: m[0],
			valEnd:   m[1],
			col:      utf8.RuneCountInString(line[:m[0]]) + 1,
			endCol:   utf8.RuneCountInString(line[:m[1]]) + 1,
			rule: scanRule{
				ID:            "high_entropy",
				Category:      ScanCategoryHighEntropy,
				Severity:      SeverityInfo,
				Hint:          "high_entropy",
				Priority:      PriorityHighEntropy,
				PrefixVisible: true,
			},
			value: value,
		})
	}
	return out
}

// dedupeCandidates 去掉互相重叠的候选，保留优先级最高的一条。
//
// 优先级：私钥 > 令牌 > URL 凭据 > 配置赋值 > 高熵启发式。
// 同一优先级下保留**更靠前**的匹配。
func dedupeCandidates(candidates []scanCandidate) []scanCandidate {
	ordered := make([]scanCandidate, len(candidates))
	copy(ordered, candidates)
	sort.SliceStable(ordered, func(i, j int) bool {
		if ordered[i].rule.Priority != ordered[j].rule.Priority {
			return ordered[i].rule.Priority < ordered[j].rule.Priority
		}
		if ordered[i].line != ordered[j].line {
			return ordered[i].line < ordered[j].line
		}
		return ordered[i].valStart < ordered[j].valStart
	})

	out := make([]scanCandidate, 0, len(ordered))
	accepted := make([]scanCandidate, 0, len(ordered))
	for _, c := range ordered {
		if overlapsAccepted(accepted, c) {
			continue
		}
		accepted = append(accepted, c)
		out = append(out, c)
	}
	return out
}

// overlapsAccepted 报告候选是否与已接受的候选重叠。
func overlapsAccepted(accepted []scanCandidate, c scanCandidate) bool {
	for _, a := range accepted {
		if a.line != c.line {
			continue
		}
		if c.valStart < a.valEnd && a.valStart < c.valEnd {
			return true
		}
	}
	return false
}

// candidateToFinding 把候选转换成响应条目。
func candidateToFinding(c scanCandidate) SecretFinding {
	return SecretFinding{
		Line:        c.line,
		Column:      c.col,
		EndColumn:   c.endCol,
		Category:    c.rule.Category,
		RuleID:      c.rule.ID,
		Severity:    c.rule.Severity,
		Mask:        maskValue(c.value, c.rule.PrefixVisible),
		ValueLength: len([]rune(c.value)),
		Hint:        c.rule.Hint,
	}
}

// maskValue 返回遮罩后的片段。
//
// 令牌类保留前 4 个字符（用于识别服务商）；
// 其余类别完全遮蔽。
func maskValue(value string, prefixVisible bool) string {
	runes := []rune(value)
	if !prefixVisible || len(runes) <= 4 {
		return "****"
	}
	return string(runes[:4]) + "…****"
}

// shannonEntropy 计算字符串的香农熵（bit/字符）。
func shannonEntropy(s string) float64 {
	runes := []rune(s)
	if len(runes) == 0 {
		return 0
	}
	counts := make(map[rune]int, len(runes))
	for _, r := range runes {
		counts[r]++
	}
	total := float64(len(runes))
	entropy := 0.0
	for _, c := range counts {
		p := float64(c) / total
		entropy -= p * math.Log2(p)
	}
	return entropy
}

// lineIndex 是内容到行列的映射。
type lineIndex struct {
	// starts 是每一行的起始字节偏移。
	starts []int
}

// newLineIndex 建立行起始偏移表。
func newLineIndex(content string) *lineIndex {
	starts := []int{0}
	for i := 0; i < len(content); i++ {
		if content[i] == '\n' {
			starts = append(starts, i+1)
		}
	}
	return &lineIndex{starts: starts}
}

// locate 把字节偏移映射到行号（1-based）与行内字节偏移。
func (li *lineIndex) locate(offset int) (line int, lineOffset int) {
	i := sort.SearchInts(li.starts, offset+1) - 1
	if i < 0 {
		i = 0
	}
	if i >= len(li.starts) {
		i = len(li.starts) - 1
	}
	return i + 1, offset - li.starts[i]
}

// scanPrivateKeyBlocks 找出跨行的私钥块。
//
// 返回发现列表与被私钥块覆盖的行号集合（这些行不再做单行匹配）。
func scanPrivateKeyBlocks(content string, idx *lineIndex) ([]SecretFinding, map[int]bool) {
	covered := map[int]bool{}
	findings := make([]SecretFinding, 0, 1)

	begins := pemPrivateKeyPattern.FindAllStringSubmatchIndex(content, -1)
	for _, m := range begins {
		if m[0] < 0 {
			continue
		}
		lineNo, _ := idx.locate(m[0])
		header := ""
		if len(m) >= 4 && m[2] >= 0 {
			header = content[m[2]:m[3]]
		}

		// 找与之配对的结尾标记；找不到时按「未闭合」处理。
		blockEnd := len(content)
		endLine := lineNo
		if tail := pemPrivateKeyEndPattern.FindStringIndex(content[m[1]:]); tail != nil {
			blockEnd = m[1] + tail[0]
			endLine, _ = idx.locate(blockEnd)
		}

		payload := strings.TrimSpace(content[m[1]:blockEnd])
		marker := content[m[0]:m[1]]

		for l := lineNo; l <= endLine; l++ {
			covered[l] = true
		}

		findings = append(findings, SecretFinding{
			Line:        lineNo,
			Column:      utf8.RuneCountInString(content[idx.starts[lineNo-1]:m[0]]) + 1,
			EndColumn:   utf8.RuneCountInString(content[idx.starts[lineNo-1]:m[0]]) + 1 + len([]rune(marker)),
			Category:    ScanCategoryPrivateKey,
			RuleID:      privateKeyRuleID(header),
			Severity:    SeverityHigh,
			Mask:        "****",
			ValueLength: len([]rune(payload)),
			Hint:        "private_key_block",
		})
	}
	return findings, covered
}

// privateKeyRuleID 按私钥块类型给出规则标识。
func privateKeyRuleID(header string) string {
	switch {
	case strings.Contains(header, "OPENSSH"):
		return "private_key_openssh"
	case strings.Contains(header, "PGP"):
		return "private_key_pgp"
	default:
		return "private_key_pem"
	}
}
