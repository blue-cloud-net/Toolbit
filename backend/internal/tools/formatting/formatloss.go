package formatting

import "strconv"

// 格式转换中的信息丢失种类。
//
// 这些是**稳定码**：前端按码组文案，切换语言时重新翻译。
const (
	// FormatLossXMLAttributes 表示 XML 属性在中间表示里无处安放。
	FormatLossXMLAttributes = "xmlAttributes"
	// FormatLossMixedContent 表示 XML 的混合内容（文本与子元素并存）被压平。
	FormatLossMixedContent = "mixedContent"
	// FormatLossNullDropped 表示空值在目标格式里没有对应表示。
	FormatLossNullDropped = "nullDropped"
)

// 丢失的补充说明（稳定码）。
const (
	// FormatLossDetailAttributesDropped 说明属性被丢弃。
	FormatLossDetailAttributesDropped = "attributesDropped"
	// FormatLossDetailTextMerged 说明文本与子元素被合并。
	FormatLossDetailTextMerged = "textMergedWithChildren"
	// FormatLossDetailNullEmpty 说明空值被渲染成空内容。
	FormatLossDetailNullEmpty = "nullRenderedAsEmpty"
)

// FormatLoss 是一次信息丢失。
//
// 只报「有损」不足以让用户判断影响面：同一个 XML 文档可能既有属性丢失
// 又有混合内容丢失，位置也不同。因此每条丢失都带自己的位置与种类。
type FormatLoss struct {
	// Path 是丢失发生的位置（点号路径，数组下标写作 `name[0]`）。
	Path string `json:"path"`
	// Kind 是丢失的种类（稳定码）。
	Kind string `json:"kind"`
	// Detail 是补充说明（稳定码）。
	Detail string `json:"detail"`
}

// formatLossPath 拼出对象成员的路径。
func formatLossPath(parent, key string) string {
	if parent == "" {
		return key
	}
	return parent + "." + key
}

// formatLossItemPath 拼出数组元素的路径。
func formatLossItemPath(parent string, index int) string {
	return parent + "[" + strconv.Itoa(index) + "]"
}

// collectFormatNullLosses 收集中间表示里的空值。
//
// 空值在 TOML 与 XML 里都没有对应表示：TOML 直接丢掉该键，
// XML 把它渲染成空元素。两种情况都是**有损**的。
func collectFormatNullLosses(value *dataValue, path string, losses *[]FormatLoss) {
	if value == nil {
		return
	}
	switch value.kind {
	case dataNull:
		*losses = append(*losses, FormatLoss{
			Path:   path,
			Kind:   FormatLossNullDropped,
			Detail: FormatLossDetailNullEmpty,
		})
	case dataObject:
		for _, m := range value.members {
			collectFormatNullLosses(m.Value, formatLossPath(path, m.Key), losses)
		}
	case dataArray:
		for i, item := range value.items {
			collectFormatNullLosses(item, formatLossItemPath(path, i), losses)
		}
	}
}
