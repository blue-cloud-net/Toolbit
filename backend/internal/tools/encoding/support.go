package encoding

import (
	"strconv"

	"github.com/blue-cloud-net/Toolbit/backend/internal/codecsvc"
)

// 支持状态。
const (
	// SupportSupported 表示当前组合受支持。
	SupportSupported = "supported"
	// SupportConditional 表示当前组合可用，但有前提或代价。
	SupportConditional = "conditional"
	// SupportUnsupported 表示当前组合不被支持。
	SupportUnsupported = "unsupported"
)

// 稳定原因码。
//
// 后端**只给码，不给文案**：文案由前端 i18n 负责，
// 这样提示与错误信息都不会回显用户输入。
const (
	// ReasonAutoDetectLimited 表示源字符集靠自动探测，只能识别有限的几种。
	ReasonAutoDetectLimited = "AUTO_DETECT_LIMITED"
	// ReasonLossyPossible 表示目标字符集无法表示源字符集的全部字符。
	ReasonLossyPossible = "LOSSY_POSSIBLE"
	// ReasonBOMNotApplicable 表示目标字符集没有字节序标记。
	ReasonBOMNotApplicable = "BOM_NOT_APPLICABLE"
	// ReasonAutoOnlyConvert 表示自动识别变体只在 convert 操作可用。
	ReasonAutoOnlyConvert = "AUTO_ONLY_CONVERT"
	// ReasonConvertInputUTF8Only 表示 convert 的输入只能是 UTF-8 文本。
	ReasonConvertInputUTF8Only = "CONVERT_INPUT_UTF8_ONLY"
	// ReasonOutputEncodingDecodeOnly 表示输出编码只在 decode 操作可用。
	ReasonOutputEncodingDecodeOnly = "OUTPUT_ENCODING_DECODE_ONLY"
	// ReasonTargetVariantConvertOnly 表示目标变体只在 convert 操作可用。
	ReasonTargetVariantConvertOnly = "TARGET_VARIANT_CONVERT_ONLY"
)

// 支持组合的类型。
const (
	// SupportKindCharset 表示「源字符集 → 目标字符集」的组合。
	SupportKindCharset = "charset"
	// SupportKindOption 表示「选项字段」或「选项字段:取值」的组合。
	SupportKindOption = "option"
)

// SupportItem 说明一个选项在当前请求下的可用性。
type SupportItem struct {
	// Item 是选项字段名（如 `from` / `variant` / `input.encoding`）。
	Item string `json:"item"`
	// Value 是该选项的当前取值。
	Value string `json:"value"`
	// Status 是支持状态。
	Status string `json:"status"`
	// Reason 是稳定原因码；受支持时为空。
	Reason string `json:"reason,omitempty"`
}

// SupportCombination 说明一个「源 → 目标」组合的可用性。
type SupportCombination struct {
	// Kind 是组合类型：`charset` 或 `option`。
	Kind string `json:"kind"`
	// From 是源取值（字符集名或操作名）。
	From string `json:"from"`
	// To 是目标取值。
	//
	// `charset` 时是目标字符集名；`option` 时是「字段名」或「字段名:取值」。
	To string `json:"to"`
	// Status 是支持状态。
	Status string `json:"status"`
	// Reason 是稳定原因码；受支持时为空。
	Reason string `json:"reason,omitempty"`
}

// SupportReport 是响应里的**逐项**支持说明。
//
// 它回答「哪些组合能用、哪些不能、为什么」，
// 避免把「不支持」压缩成一条笼统的错误。
type SupportReport struct {
	// Status 是整体状态：任一当前项不可用则不是 supported。
	Status string `json:"status"`
	// Items 是逐个选项字段的说明。
	Items []SupportItem `json:"items"`
	// Combinations 是逐个「源 → 目标」组合的说明。
	Combinations []SupportCombination `json:"combinations"`
}

// 字符集覆盖度层级：层级越高能表示的字符越多。
const (
	// repertoireNarrow 是单字节字符集（Latin-1）。
	repertoireNarrow = iota + 1
	// repertoireCJK 是中日韩表意字符集（GBK / Big5 / Shift_JIS）。
	repertoireCJK
	// repertoireWide 是 Unicode 全谱系（UTF-8 / UTF-16 族）。
	repertoireWide
)

// charsetRepertoire 返回字符集的覆盖度层级。
//
// 未登记的字符集按最宽处理：宁可提示有损，也不要漏报。
func charsetRepertoire(charset string) int {
	switch charset {
	case codecsvc.CharsetGBK, codecsvc.CharsetBig5, codecsvc.CharsetShiftJIS:
		return repertoireCJK
	case codecsvc.CharsetLatin1:
		return repertoireNarrow
	default:
		return repertoireWide
	}
}

// charsetPairStatus 判定「源字符集 → 目标字符集」组合的状态。
//
// 覆盖度低于目标、或两个同级的表意字符集互转时，
// 都可能出现无法表示的字符：标为 conditional 并给出 LOSSY_POSSIBLE。
func charsetPairStatus(from, to string) (string, string) {
	if from == to {
		return SupportSupported, ""
	}

	src := charsetRepertoire(from)
	dst := charsetRepertoire(to)
	if src > dst {
		return SupportConditional, ReasonLossyPossible
	}
	if src == repertoireCJK && dst == repertoireCJK {
		return SupportConditional, ReasonLossyPossible
	}
	return SupportSupported, ""
}

// charsetHasBOM 判断字符集是否有字节序标记。
func charsetHasBOM(charset string) bool {
	switch charset {
	case codecsvc.CharsetUTF8, codecsvc.CharsetUTF16,
		codecsvc.CharsetUTF16LE, codecsvc.CharsetUTF16BE:
		return true
	default:
		return false
	}
}

// worstStatus 取两个状态中更受限的一个。
func worstStatus(a, b string) string {
	if statusRank(b) > statusRank(a) {
		return b
	}
	return a
}

// statusRank 给支持状态排序：supported 最低，unsupported 最高。
func statusRank(status string) int {
	switch status {
	case SupportUnsupported:
		return 2
	case SupportConditional:
		return 1
	default:
		return 0
	}
}

// encodingConvertSupport 计算编码转换的逐项支持说明。
//
// detected 是 `from` 为 auto 时**实际探测到的**源字符集；
// 探测失败时为空串，此时按最宽的源评估目标字符集。
func encodingConvertSupport(req *EncodingConvertRequest, detected string) SupportReport {
	from, err := codecsvc.NormalizeCharset(req.From)
	if err != nil {
		from = req.From
	}
	to, err := codecsvc.NormalizeCharset(req.To)
	if err != nil {
		to = req.To
	}
	enc, err := codecsvc.Normalize(req.outputEncoding())
	if err != nil {
		enc = req.outputEncoding()
	}

	// 源字符集为 auto 时，实际生效的源由探测结果决定。
	source := from
	if source == codecsvc.CharsetAuto && detected != "" {
		source = detected
	}

	items := make([]SupportItem, 0, 4)

	fromStatus, fromReason := SupportSupported, ""
	if from == codecsvc.CharsetAuto {
		fromStatus, fromReason = SupportConditional, ReasonAutoDetectLimited
	}
	items = append(items, SupportItem{
		Item:   "from",
		Value:  from,
		Status: fromStatus,
		Reason: fromReason,
	})

	toStatus, toReason := charsetPairStatus(source, to)
	items = append(items, SupportItem{
		Item:   "to",
		Value:  to,
		Status: toStatus,
		Reason: toReason,
	})

	bomStatus, bomReason := SupportSupported, ""
	if req.bom() && !charsetHasBOM(to) {
		bomStatus, bomReason = SupportConditional, ReasonBOMNotApplicable
	}
	items = append(items, SupportItem{
		Item:   "bom",
		Value:  strconv.FormatBool(req.bom()),
		Status: bomStatus,
		Reason: bomReason,
	})

	items = append(items, SupportItem{
		Item:   "outputEncoding",
		Value:  enc,
		Status: SupportSupported,
	})

	// 组合：当前源下每个目标字符集的可用性（只列出非 supported 的）。
	combinations := make([]SupportCombination, 0, len(codecsvc.Charsets()))
	for _, candidate := range codecsvc.Charsets() {
		if candidate == codecsvc.CharsetAuto {
			continue
		}
		status, reason := charsetPairStatus(source, candidate)
		if status == SupportSupported {
			continue
		}
		combinations = append(combinations, SupportCombination{
			Kind:   SupportKindCharset,
			From:   from,
			To:     candidate,
			Status: status,
			Reason: reason,
		})
	}

	report := SupportReport{Status: SupportSupported, Items: items, Combinations: combinations}
	for _, item := range items {
		report.Status = worstStatus(report.Status, item.Status)
	}
	return report
}

// base64Support 计算 base64 工具的逐项支持说明。
func base64Support(req *Base64Request) SupportReport {
	operation := req.Operation
	variant := req.variant()
	outputEncoding := req.outputEncoding()
	targetVariant := req.targetVariant()

	inputEncoding := req.Input.Encoding
	if inputEncoding == "" {
		inputEncoding = EncodingUTF8
	}

	items := make([]SupportItem, 0, 6)
	items = append(items, SupportItem{
		Item:   "operation",
		Value:  operation,
		Status: SupportSupported,
	})

	inputStatus, inputReason := SupportSupported, ""
	if operation == Base64Convert && inputEncoding != EncodingUTF8 {
		inputStatus, inputReason = SupportUnsupported, ReasonConvertInputUTF8Only
	}
	items = append(items, SupportItem{
		Item:   "input.encoding",
		Value:  inputEncoding,
		Status: inputStatus,
		Reason: inputReason,
	})

	variantStatus, variantReason := SupportSupported, ""
	if operation != Base64Convert && variant == Base64VariantAuto {
		variantStatus, variantReason = SupportUnsupported, ReasonAutoOnlyConvert
	}
	items = append(items, SupportItem{
		Item:   "variant",
		Value:  variant,
		Status: variantStatus,
		Reason: variantReason,
	})

	outputStatus, outputReason := SupportSupported, ""
	if operation != Base64Decode {
		outputStatus, outputReason = SupportUnsupported, ReasonOutputEncodingDecodeOnly
	}
	items = append(items, SupportItem{
		Item:   "outputEncoding",
		Value:  outputEncoding,
		Status: outputStatus,
		Reason: outputReason,
	})

	targetStatus, targetReason := SupportSupported, ""
	if operation != Base64Convert {
		targetStatus, targetReason = SupportUnsupported, ReasonTargetVariantConvertOnly
	}
	items = append(items, SupportItem{
		Item:   "targetVariant",
		Value:  targetVariant,
		Status: targetStatus,
		Reason: targetReason,
	})

	items = append(items, SupportItem{
		Item:   "padding",
		Value:  strconv.FormatBool(req.padding()),
		Status: SupportSupported,
	})

	// 组合：当前操作下**不可用**的候选取值。
	combinations := make([]SupportCombination, 0, 2)
	if operation != Base64Convert {
		combinations = append(combinations, SupportCombination{
			Kind:   SupportKindOption,
			From:   operation,
			To:     "variant:" + Base64VariantAuto,
			Status: SupportUnsupported,
			Reason: ReasonAutoOnlyConvert,
		})
	}
	if operation == Base64Convert {
		combinations = append(combinations, SupportCombination{
			Kind:   SupportKindOption,
			From:   operation,
			To:     "input.encoding:" + EncodingHex,
			Status: SupportUnsupported,
			Reason: ReasonConvertInputUTF8Only,
		})
	}

	report := SupportReport{Status: SupportSupported, Items: items, Combinations: combinations}
	for _, item := range items {
		// 「本操作用不到的字段」不影响整体状态：
		// 它们是选项**不适用**，而不是当前请求不可行。
		if item.Status == SupportUnsupported && isNotApplicable(item.Item, operation) {
			continue
		}
		report.Status = worstStatus(report.Status, item.Status)
	}
	return report
}

// isNotApplicable 判断字段在给定操作下是否「不适用」。
func isNotApplicable(item string, operation string) bool {
	switch item {
	case "outputEncoding":
		return operation != Base64Decode
	case "targetVariant":
		return operation != Base64Convert
	default:
		return false
	}
}
