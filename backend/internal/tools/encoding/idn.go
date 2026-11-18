package encoding

import (
	"context"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/net/idna"

	"github.com/blue-cloud-net/Toolbit/backend/internal/toolerr"
	"github.com/blue-cloud-net/Toolbit/backend/internal/tools"
)

// IDN 转换的选项。
const (
	// IDNDirectionAuto 表示按输入自动判断方向。
	IDNDirectionAuto = "auto"
	// IDNDirectionToASCII 表示把 Unicode 域名转成 Punycode。
	IDNDirectionToASCII = "toAscii"
	// IDNDirectionToUnicode 表示把 Punycode 转回 Unicode。
	IDNDirectionToUnicode = "toUnicode"
)

// IDN 转换的配置文件。
const (
	// IDNProfileUTS46 是 UTS #46 非过渡映射（浏览器与 DNS 解析常用）。
	IDNProfileUTS46 = "uts46"
	// IDNProfileTransitional 是 UTS #46 过渡映射（兼容 IDNA2003）。
	IDNProfileTransitional = "transitional"
	// IDNProfileRegistration 是注册校验（RFC 5891 §4）。
	IDNProfileRegistration = "registration"
)

// IDN 转换的限额。
const (
	// maxIDNInputRunes 是输入的字符数上限。
	maxIDNInputRunes = 512
	// maxIDNLabelBytes 是单个标签的 ASCII 字节上限。
	maxIDNLabelBytes = 63
	// maxIDNTotalBytes 是整个域名的 ASCII 字节上限。
	maxIDNTotalBytes = 253
)

// IDNDirections 返回受支持的方向选项（顺序稳定）。
func IDNDirections() []string {
	return []string{IDNDirectionAuto, IDNDirectionToASCII, IDNDirectionToUnicode}
}

// IDNProfiles 返回受支持的配置文件（顺序稳定）。
func IDNProfiles() []string {
	return []string{IDNProfileUTS46, IDNProfileTransitional, IDNProfileRegistration}
}

// IDN 结论的严重级别。
const (
	// IDNSeverityError 表示该问题使域名不可用。
	IDNSeverityError = "error"
	// IDNSeverityWarn 表示该问题值得注意，但不阻断使用。
	IDNSeverityWarn = "warn"
	// IDNSeverityInfo 表示仅供参考的提示。
	IDNSeverityInfo = "info"
)

// IDNConvertRequest 是 idn-convert 工具的请求。
type IDNConvertRequest struct {
	// Input 是待转换的域名。
	Input string `json:"input"`
	// Direction 是转换方向；默认 auto。
	Direction string `json:"direction"`
	// Profile 是 IDNA 配置；默认 uts46。
	Profile string `json:"profile"`
}

// IDNConvertResult 是 idn-convert 工具的响应。
type IDNConvertResult struct {
	// Input 是回显的输入。
	Input string `json:"input"`
	// Direction 是实际执行的方向。
	Direction string `json:"direction"`
	// Profile 是实际使用的 IDNA 配置。
	Profile string `json:"profile"`
	// Output 是转换结果。
	Output string `json:"output"`
	// Valid 报告域名是否可用。
	Valid bool `json:"valid"`
	// Labels 是逐标签的转换明细。
	Labels []IDNLabel `json:"labels"`
	// Findings 是发现的问题。
	Findings []IDNFinding `json:"findings"`
}

// IDNLabel 是一个标签的转换结果。
type IDNLabel struct {
	// Index 是标签序号（从 0 开始）。
	Index int `json:"index"`
	// Unicode 是 Unicode 形式。
	Unicode string `json:"unicode"`
	// ASCII 是 Punycode（ASCII）形式。
	ASCII string `json:"ascii"`
	// Changed 报告转换是否改变了该标签。
	Changed bool `json:"changed"`
	// Scripts 是该标签涉及的书写系统。
	Scripts []string `json:"scripts"`
}

// IDNFinding 是转换过程中发现的一个问题。
//
// 只给**稳定代码**与严重级别，具体文案由前端按代码本地化，
// 因此响应里不会出现后端拼装的自由文本。
type IDNFinding struct {
	// Code 是问题的稳定标识。
	Code string `json:"code"`
	// Severity 是严重级别：error / warn / info。
	Severity string `json:"severity"`
	// LabelIndex 是相关标签的序号；-1 表示与具体标签无关。
	LabelIndex int `json:"labelIndex"`
	// Scripts 是相关标签涉及的书写系统。
	Scripts []string `json:"scripts"`
}

// idnScriptNames 是本工具关注的书写系统。
//
// 只列常见的、可被同形替换的脚本；其余脚本不参与混用判定。
var idnScriptNames = []string{
	"Latin",
	"Han",
	"Cyrillic",
	"Greek",
	"Arabic",
	"Hebrew",
	"Hiragana",
	"Katakana",
	"Hangul",
	"Devanagari",
	"Thai",
}

// idnJapaneseScripts 是可组合的日文书写系统。
var idnJapaneseScripts = map[string]bool{
	"Han":      true,
	"Hiragana": true,
	"Katakana": true,
}

// Validate 做字段级校验。
func (r *IDNConvertRequest) Validate() error {
	input := strings.TrimSpace(r.Input)
	if input == "" {
		return tools.MissingField("input")
	}
	if !utf8.ValidString(r.Input) {
		return toolerr.Newf(toolerr.CodeInvalidEncoding, map[string]any{
			"field": "input",
		})
	}
	if utf8.RuneCountInString(r.Input) > maxIDNInputRunes {
		return toolerr.Newf(toolerr.CodeTooLarge, map[string]any{
			"field":    "input",
			"maxRunes": maxIDNInputRunes,
		})
	}
	for _, r := range r.Input {
		if unicode.IsControl(r) {
			return tools.InvalidField("input", "printable characters", "control character")
		}
	}
	direction := strings.TrimSpace(r.Direction)
	if direction != "" && idnCanonical(IDNDirections(), direction) == "" {
		return tools.InvalidField("direction", IDNDirections(), direction)
	}
	profile := strings.TrimSpace(r.Profile)
	if profile != "" && idnCanonical(IDNProfiles(), profile) == "" {
		return tools.InvalidField("profile", IDNProfiles(), profile)
	}
	return nil
}

// IDNConvert 在 Unicode 与 Punycode 之间转换域名。
//
// 本工具**只做转换与形式检查**：它不查 DNS，也不比对同形字符数据库，
// 因此「脚本混用」只是一条提示，**不构成**安全结论。
func IDNConvert(_ context.Context, req *IDNConvertRequest) (tools.Result, error) {
	if err := req.Validate(); err != nil {
		return tools.Result{}, err
	}

	profileName := idnCanonical(IDNProfiles(), req.Profile)
	if profileName == "" {
		profileName = IDNProfileUTS46
	}
	profile := idnProfile(profileName)

	direction := idnCanonical(IDNDirections(), req.Direction)
	if direction == "" || direction == IDNDirectionAuto {
		direction = idnResolveDirection(req.Input)
	}

	normalized := normalizeIDNSeparators(req.Input)
	parts := strings.Split(normalized, ".")

	result := IDNConvertResult{
		Input:     req.Input,
		Direction: direction,
		Profile:   profileName,
		Valid:     true,
		Labels:    []IDNLabel{},
		Findings:  []IDNFinding{},
	}

	converted := make([]string, 0, len(parts))
	for index, part := range parts {
		label, findings := idnConvertLabel(profile, direction, index, part)
		result.Labels = append(result.Labels, label)
		for _, finding := range findings {
			result.Findings = append(result.Findings, finding)
			if finding.Severity == IDNSeverityError {
				result.Valid = false
			}
		}
		if direction == IDNDirectionToASCII {
			converted = append(converted, label.ASCII)
		} else {
			converted = append(converted, label.Unicode)
		}
	}

	result.Output = strings.Join(converted, ".")

	// 整体长度按 ASCII 形式计算：DNS 里传输的就是它。
	if total := len(result.Output); total > maxIDNTotalBytes {
		result.Valid = false
		result.Findings = append(result.Findings, IDNFinding{
			Code:       "domain-too-long",
			Severity:   IDNSeverityError,
			LabelIndex: -1,
			Scripts:    []string{},
		})
	}
	if result.Valid && result.Output == result.Input {
		result.Findings = append(result.Findings, IDNFinding{
			Code:       "no-change",
			Severity:   IDNSeverityInfo,
			LabelIndex: -1,
			Scripts:    []string{},
		})
	}

	return tools.Result{Data: result}, nil
}

// idnProfile 构造指定名称的 IDNA 配置。
//
// 三种配置的差别：
//   - uts46：UTS #46 非过渡映射（`ß` 不变 `ss`），带双向规则；
//   - transitional：UTS #46 过渡映射（`ß` → `ss`），带双向规则；
//   - registration：注册校验（不做映射，不符合就拒绝）。
func idnProfile(name string) *idna.Profile {
	switch name {
	case IDNProfileTransitional:
		return idna.New(
			idna.MapForLookup(),
			idna.Transitional(true),
			idna.BidiRule(),
		)
	case IDNProfileRegistration:
		return idna.New(
			idna.ValidateForRegistration(),
			idna.BidiRule(),
		)
	default:
		return idna.New(
			idna.MapForLookup(),
			idna.Transitional(false),
			idna.BidiRule(),
		)
	}
}

// idnResolveDirection 按输入判断转换方向。
//
// 含非 ASCII 字符时按「转 Punycode」处理；
// 纯 ASCII 输入按「转 Unicode」处理，以便把 `xn--` 还原成原文。
func idnResolveDirection(input string) string {
	for _, r := range input {
		if r > unicode.MaxASCII {
			return IDNDirectionToASCII
		}
	}
	return IDNDirectionToUnicode
}

// normalizeIDNSeparators 把 Unicode 的域名分隔符归一成 "."。
//
// U+3002（表意句点）、U+FF0E 与 U+FF61 都会在 DNS 里被当作 "."。
func normalizeIDNSeparators(input string) string {
	return strings.NewReplacer(
		"。", ".",
		"．", ".",
		"｡", ".",
	).Replace(input)
}

// idnConvertLabel 转换单个标签。
//
// 返回标签结果与该标签发现的问题列表（可能为空）。
func idnConvertLabel(profile *idna.Profile, direction string, index int, part string) (IDNLabel, []IDNFinding) {
	label := IDNLabel{
		Index:   index,
		Unicode: part,
		ASCII:   part,
		Changed: false,
		Scripts: []string{},
	}
	findings := []IDNFinding{}

	if part == "" {
		findings = append(findings, IDNFinding{
			Code:       "empty-label",
			Severity:   IDNSeverityError,
			LabelIndex: index,
			Scripts:    []string{},
		})
		return label, findings
	}

	// 双重编码要**独立于** profile 判定：带校验的解码会直接报错，
	// 那样就看不出「套了两层 xn--」这个根因。
	if decoded, decErr := idna.Punycode.ToUnicode(part); decErr == nil {
		if strings.HasPrefix(decoded, "xn--") {
			findings = append(findings, IDNFinding{
				Code:       "double-encoded",
				Severity:   IDNSeverityWarn,
				LabelIndex: index,
				Scripts:    idnScripts(decoded),
			})
		}
	}

	var primary, secondary string
	var err error
	if direction == IDNDirectionToASCII {
		primary, err = profile.ToASCII(part)
		secondary, _ = profile.ToUnicode(part)
	} else {
		primary, err = profile.ToUnicode(part)
		secondary, _ = profile.ToASCII(part)
	}
	if err != nil {
		// 转换失败时库会返回**部分**结果；保留它，但标记为不可用。
		if primary == "" {
			primary = part
		}
	}

	if direction == IDNDirectionToASCII {
		label.ASCII = primary
		label.Unicode = secondary
	} else {
		label.Unicode = primary
		label.ASCII = secondary
	}
	label.Changed = label.ASCII != part || label.Unicode != part
	label.Scripts = idnScripts(label.Unicode)

	if err != nil {
		findings = append(findings, IDNFinding{
			Code:       "invalid-label",
			Severity:   IDNSeverityError,
			LabelIndex: index,
			Scripts:    label.Scripts,
		})
	}
	if len(label.ASCII) > maxIDNLabelBytes {
		findings = append(findings, IDNFinding{
			Code:       "label-too-long",
			Severity:   IDNSeverityError,
			LabelIndex: index,
			Scripts:    label.Scripts,
		})
	}
	if strings.Contains(part, "xn--") && !strings.HasPrefix(label.ASCII, "xn--") {
		findings = append(findings, IDNFinding{
			Code:       "malformed-alabel",
			Severity:   IDNSeverityError,
			LabelIndex: index,
			Scripts:    label.Scripts,
		})
	}
	if idnHyphenPosition(label.ASCII) {
		findings = append(findings, IDNFinding{
			Code:       "hyphen-position",
			Severity:   IDNSeverityWarn,
			LabelIndex: index,
			Scripts:    label.Scripts,
		})
	}
	if idnMixedScripts(label.Scripts) {
		findings = append(findings, IDNFinding{
			Code:       "mixed-scripts",
			Severity:   IDNSeverityWarn,
			LabelIndex: index,
			Scripts:    label.Scripts,
		})
	}
	return label, findings
}

// idnHyphenPosition 判断连字符位置是否不合规。
//
// 规则：不允许以连字符开头或结尾；第 3、4 位是连字符时保留
// （`xn--` 前缀本身就是这种形式），其余位置的 `--` 不允许。
func idnHyphenPosition(ascii string) bool {
	if ascii == "" {
		return false
	}
	if strings.HasPrefix(ascii, "-") || strings.HasSuffix(ascii, "-") {
		return true
	}
	if strings.HasPrefix(ascii, "xn--") {
		return false
	}
	return strings.Contains(ascii, "--")
}

// idnScripts 判定标签涉及的书写系统。
//
// 只统计**常见**脚本；数字、连字符等通用字符不计入。
func idnScripts(label string) []string {
	found := map[string]bool{}
	for _, r := range label {
		for _, name := range idnScriptNames {
			table, ok := unicode.Scripts[name]
			if !ok {
				continue
			}
			if unicode.Is(table, r) {
				found[name] = true
				break
			}
		}
	}
	out := make([]string, 0, len(found))
	for _, name := range idnScriptNames {
		if found[name] {
			out = append(out, name)
		}
	}
	return out
}

// idnMixedScripts 判断标签是否混用了多种书写系统。
//
// 拉丁字母与其它脚本混用、或两种以上非拉丁脚本混用，都算混用；
// 日文的「汉字 + 平假名 + 片假名」组合是正常用法，不算。
func idnMixedScripts(scripts []string) bool {
	if len(scripts) < 2 {
		return false
	}
	hasLatin := false
	others := 0
	allJapanese := true
	for _, name := range scripts {
		if name == "Latin" {
			hasLatin = true
			continue
		}
		others++
		if !idnJapaneseScripts[name] {
			allJapanese = false
		}
	}
	if hasLatin && others > 0 {
		return true
	}
	return others > 1 && !allJapanese
}

// idnContains 判断列表是否包含目标值。
func idnContains(items []string, target string) bool {
	for _, item := range items {
		if item == target {
			return true
		}
	}
	return false
}

// idnCanonical 给出规范名称。
//
// 比较**大小写不敏感**，返回列表里的规范写法；
// 没有匹配时返回空串。
func idnCanonical(items []string, value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	for _, item := range items {
		if strings.EqualFold(item, value) {
			return item
		}
	}
	return ""
}
