package credentials

import (
	"context"
	"strings"

	"github.com/blue-cloud-net/Toolbit/backend/internal/codecsvc"
	"github.com/blue-cloud-net/Toolbit/backend/internal/cryptosvc"
	"github.com/blue-cloud-net/Toolbit/backend/internal/tools"
)

// 生成模式。
//
// 「模式」决定**按什么规则造出材料**；策略模板只调整**字符池模式**内的
// 参数（字符集与「每类至少一个」），不跨模式生效。
const (
	// SecretModeCharset 是字符池模式：按字符集随机挑选字符。
	SecretModeCharset = "charset"
	// SecretModePassphrase 是可发音口令模式：由内置单词表拼装。
	SecretModePassphrase = "passphrase"
	// SecretModeBytes 是随机字节模式：生成随机字节并做表示层编码。
	SecretModeBytes = "bytes"
)

// SecretModes 返回受支持的生成模式（顺序稳定）。
func SecretModes() []string {
	return []string{
		SecretModeCharset,
		SecretModePassphrase,
		SecretModeBytes,
	}
}

// 口令策略模板：只作用于字符池模式。
const (
	// SecretTemplateSimple 是简单口令模板。
	SecretTemplateSimple = "simple"
	// SecretTemplateStrong 是强口令模板。
	SecretTemplateStrong = "strong"
	// SecretTemplatePin 是数字口令模板。
	SecretTemplatePin = "pin"
)

// SecretTemplates 返回受支持的策略模板（顺序稳定）。
func SecretTemplates() []string {
	return []string{
		SecretTemplateSimple,
		SecretTemplateStrong,
		SecretTemplatePin,
	}
}

// 用途标签。
//
// 用途**只作提示**：它不改变生成过程，也不代表任何服务商的令牌已在
// 对应平台生效。
const (
	// SecretPurposeAPIKey 表示「用作 API 密钥」。
	SecretPurposeAPIKey = "api_key"
	// SecretPurposeNonce 表示「用作一次性随机数」。
	SecretPurposeNonce = "nonce"
	// SecretPurposeSession 表示「用作会话密钥」。
	SecretPurposeSession = "session_secret"
	// SecretPurposeCustom 表示「未指定用途」。
	SecretPurposeCustom = "custom"
)

// SecretPurposes 返回受支持的用途标签（顺序稳定）。
func SecretPurposes() []string {
	return []string{
		SecretPurposeAPIKey,
		SecretPurposeNonce,
		SecretPurposeSession,
		SecretPurposeCustom,
	}
}

// 参数边界。
const (
	// MinCharsetLength 是字符池模式的最短长度。
	MinCharsetLength = 4
	// MaxCharsetLength 是字符池模式的最长长度。
	MaxCharsetLength = 128
	// MinPassphraseLength 是可发音口令模式的最短长度。
	MinPassphraseLength = 8
	// MaxPassphraseLength 是可发音口令模式的最长长度。
	MaxPassphraseLength = 64
	// MinSecretBytes 是随机字节模式的最小字节数。
	MinSecretBytes = 1
	// MaxSecretBytes 是随机字节模式的最大字节数。
	MaxSecretBytes = 512
	// MaxSecretCount 是字符池与口令模式的单次最大份数。
	MaxSecretCount = 100
	// MaxByteSecretCount 是随机字节模式的单次最大份数。
	MaxByteSecretCount = 64
	// MaxSecretTotalBytes 是随机字节模式单次生成的总字节数上限。
	MaxSecretTotalBytes = 8192
	// MaxSecretSeparatorLength 是多份结果之间分隔符的长度上限。
	MaxSecretSeparatorLength = 8
	// MaxWordSeparatorLength 是单词之间分隔符的长度上限。
	MaxWordSeparatorLength = 16
	// MaxExcludeCharsLength 是额外排除字符的长度上限。
	MaxExcludeCharsLength = 64
	// MaxCustomCharsetRunes 是自定义字符集的**字符数**上限。
	//
	// 按字符数（而不是字节数）计：多字节字符同样只算一个。
	MaxCustomCharsetRunes = 1024
	// MaxWordCount 是可发音口令模式的最大单词数。
	MaxWordCount = 12
	// DefaultSecretBytes 是随机字节模式的默认字节数。
	DefaultSecretBytes = 32
	// DefaultWordCount 是可发音口令模式的默认单词数。
	DefaultWordCount = 3
)

// SecretGenRequest 是随机秘密生成工具的请求。
type SecretGenRequest struct {
	// Mode 是生成模式：charset | passphrase | bytes；默认 charset。
	Mode string `json:"mode"`
	// Length 是长度；**单位随模式而变**：
	// charset 与 passphrase 为字符数，bytes 为字节数。
	Length int `json:"length"`
	// Count 是生成份数；默认 1。
	Count int `json:"count"`
	// Charsets 是字符集集合；仅 charset 模式有效。
	Charsets []string `json:"charsets"`
	// ExcludeAmbiguous 是否排除易混字符。
	ExcludeAmbiguous bool `json:"excludeAmbiguous"`
	// RequireEachClass 是否要求每类字符至少出现一次；仅 charset 模式有效。
	RequireEachClass bool `json:"requireEachClass"`
	// CustomCharset 是自定义字符集；非空时覆盖 Charsets；仅 charset 模式有效。
	CustomCharset string `json:"customCharset"`
	// Template 是策略模板；仅 charset 模式有效。
	Template string `json:"template"`
	// Separator 是多份结果之间的分隔符；留空用换行。
	Separator string `json:"separator"`
	// WordSeparator 是可发音口令的单词分隔符；仅 passphrase 模式有效。
	WordSeparator string `json:"wordSeparator"`
	// ExcludeChars 是要额外排除的字符。
	ExcludeChars string `json:"excludeChars"`
	// WordCount 是可发音口令的单词数；仅 passphrase 模式有效。
	WordCount int `json:"wordCount"`
	// Encoding 是随机字节的输出编码：hex | base64 | base64url；仅 bytes 模式有效。
	Encoding string `json:"encoding"`
	// Purpose 是用途标签；仅 bytes 模式有效。
	Purpose string `json:"purpose"`
}

// SecretGenResult 是随机秘密生成工具的响应。
type SecretGenResult struct {
	// Secrets 是生成的秘密列表。
	Secrets []string `json:"secrets"`
	// Text 是按 Separator 拼接后的文本；便于直接复制或下载。
	Text string `json:"text"`
	// Mode 是实际使用的生成模式。
	Mode string `json:"mode"`
	// EntropyBits 是单个秘密的位数（bit）。
	EntropyBits float64 `json:"entropyBits"`
	// EntropyMethod 是熵的计算方式：charset | passphrase | bytes。
	//
	// 它说明这个数**怎么算出来的**，避免调用方把它当成
	// 「任意用户口令的真实熵」。
	EntropyMethod string `json:"entropyMethod"`
	// Template 是实际套用的策略模板；未套用时为空串。
	Template string `json:"template"`
	// Charsets 是实际生效的字符集；仅 charset 模式有意义，其它模式为空数组。
	//
	// 它让调用方能确认**实际生效的策略**，而不必反推。
	Charsets []string `json:"charsets"`
	// RequireEachClass 是实际生效的「每类字符至少一个」。
	RequireEachClass bool `json:"requireEachClass"`
	// PoolSize 是字符池大小；仅 charset 模式有意义。
	PoolSize int `json:"poolSize"`
	// Length 是实际使用的长度（单位随模式而变）。
	Length int `json:"length"`
	// Count 是实际生成的份数。
	Count int `json:"count"`
	// Encoding 是实际使用的输出编码；仅 bytes 模式有意义。
	Encoding string `json:"encoding"`
	// EncodedLength 是单份秘密编码后的字符数；仅 bytes 模式有意义。
	EncodedLength int `json:"encodedLength"`
	// Purpose 是用途标签；仅 bytes 模式有意义。
	Purpose string `json:"purpose"`
}

// Validate 做字段级校验。
//
// 校验按**模式**分流：每个模式只校验自己用得到的字段，
// 其它模式的字段一律忽略（不会因此报错）。
func (r *SecretGenRequest) Validate() error {
	if r.Mode == "" {
		r.Mode = SecretModeCharset
	}
	if !containsString(SecretModes(), r.Mode) {
		return tools.InvalidField("mode", SecretModes(), r.Mode)
	}
	if r.Count == 0 {
		r.Count = 1
	}
	if len(r.Separator) > MaxSecretSeparatorLength {
		return tools.InvalidField("separator",
			[]int{0, MaxSecretSeparatorLength}, len(r.Separator))
	}
	if len(r.ExcludeChars) > MaxExcludeCharsLength {
		return tools.InvalidField("excludeChars",
			[]int{0, MaxExcludeCharsLength}, len(r.ExcludeChars))
	}
	// 策略模板只作用于字符池模式：别的模式带模板是误用。
	if r.Template != "" && r.Mode != SecretModeCharset {
		return tools.InvalidField("template", SecretModeCharset, r.Mode)
	}

	switch r.Mode {
	case SecretModePassphrase:
		return r.validatePassphrase()
	case SecretModeBytes:
		return r.validateBytes()
	default:
		return r.validateCharset()
	}
}

// validateCharset 校验字符池模式的字段。
func (r *SecretGenRequest) validateCharset() error {
	if r.Length == 0 {
		r.Length = 16
	}
	if r.Length < MinCharsetLength || r.Length > MaxCharsetLength {
		return tools.InvalidField("length",
			[]int{MinCharsetLength, MaxCharsetLength}, r.Length)
	}
	if r.Count < 1 || r.Count > MaxSecretCount {
		return tools.InvalidField("count", []int{1, MaxSecretCount}, r.Count)
	}
	if r.Template != "" {
		if !containsString(SecretTemplates(), r.Template) {
			return tools.InvalidField("template", SecretTemplates(), r.Template)
		}
		charsets, requireEachClass := templatePreset(r.Template)
		r.applyTemplate(charsets, requireEachClass)
	}
	if len(r.Charsets) == 0 && r.CustomCharset == "" {
		r.Charsets = []string{CharsetLower, CharsetUpper, CharsetDigit, CharsetSymbol}
	}
	for _, cs := range r.Charsets {
		switch cs {
		case CharsetLower, CharsetUpper, CharsetDigit, CharsetSymbol:
		default:
			return tools.InvalidField("charsets", charsetNames(), cs)
		}
	}
	if r.CustomCharset != "" && r.RequireEachClass {
		return tools.InvalidField("requireEachClass", false, true)
	}
	return nil
}

// validatePassphrase 校验可发音口令模式的字段。
func (r *SecretGenRequest) validatePassphrase() error {
	if r.Length == 0 {
		r.Length = 16
	}
	if r.Length < MinPassphraseLength || r.Length > MaxPassphraseLength {
		return tools.InvalidField("length",
			[]int{MinPassphraseLength, MaxPassphraseLength}, r.Length)
	}
	if r.Count < 1 || r.Count > MaxSecretCount {
		return tools.InvalidField("count", []int{1, MaxSecretCount}, r.Count)
	}
	if r.WordCount == 0 {
		r.WordCount = DefaultWordCount
	}
	if r.WordCount < 1 || r.WordCount > MaxWordCount {
		return tools.InvalidField("wordCount", []int{1, MaxWordCount}, r.WordCount)
	}
	if len(r.WordSeparator) > MaxWordSeparatorLength {
		return tools.InvalidField("wordSeparator",
			[]int{0, MaxWordSeparatorLength}, len(r.WordSeparator))
	}
	return nil
}

// validateBytes 校验随机字节模式的字段。
func (r *SecretGenRequest) validateBytes() error {
	if r.Length == 0 {
		r.Length = DefaultSecretBytes
	}
	if r.Length < MinSecretBytes || r.Length > MaxSecretBytes {
		return tools.InvalidField("length",
			[]int{MinSecretBytes, MaxSecretBytes}, r.Length)
	}
	if r.Count < 1 || r.Count > MaxByteSecretCount {
		return tools.InvalidField("count", []int{1, MaxByteSecretCount}, r.Count)
	}
	if r.Length*r.Count > MaxSecretTotalBytes {
		return tools.InvalidField("length", MaxSecretTotalBytes, r.Length*r.Count)
	}
	if r.Encoding == "" {
		r.Encoding = codecsvc.EncodingBase64
	}
	normalized, err := codecsvc.Normalize(r.Encoding)
	if err != nil {
		return tools.InvalidField("encoding", secretGenEncodings(), r.Encoding)
	}
	if normalized == codecsvc.EncodingUTF8 {
		return tools.InvalidField("encoding", secretGenEncodings(), r.Encoding)
	}
	r.Encoding = normalized
	if r.Purpose == "" {
		r.Purpose = SecretPurposeCustom
	}
	if !containsString(SecretPurposes(), r.Purpose) {
		return tools.InvalidField("purpose", SecretPurposes(), r.Purpose)
	}
	return nil
}

// templatePreset 返回策略模板的默认参数。
//
// 它是**字符集与「每类至少一个」**的唯一真源：前端界面的模板预设
// 与这里的默认值必须一致。
func templatePreset(template string) (charsets []string, requireEachClass bool) {
	switch template {
	case SecretTemplateSimple:
		return []string{CharsetLower, CharsetUpper, CharsetDigit}, false
	case SecretTemplateStrong:
		return []string{CharsetLower, CharsetUpper, CharsetDigit, CharsetSymbol}, true
	case SecretTemplatePin:
		return []string{CharsetDigit}, false
	}
	return nil, false
}

// applyTemplate 套用策略模板的默认参数。
//
// 模板只填充**未显式指定**的字段，用户显式给出的值优先。
func (r *SecretGenRequest) applyTemplate(charsets []string, requireEachClass bool) {
	if len(r.Charsets) == 0 && r.CustomCharset == "" {
		r.Charsets = charsets
	}
	if !r.RequireEachClass {
		r.RequireEachClass = requireEachClass
	}
}

// SecretGen 生成随机秘密。
//
// 三种模式：
//   - charset：按字符集随机挑选字符（策略模板只在这里生效）；
//   - passphrase：由内置单词表拼装可发音口令；
//   - bytes：生成随机字节并做表示层编码（Hex / Base64 / Base64url）。
//
// 随机源一律是 Tongsuo 的 CSPRNG（经 cryptosvc 转调）。
func SecretGen(ctx context.Context, req *SecretGenRequest) (tools.Result, error) {
	if err := req.Validate(); err != nil {
		return tools.Result{}, err
	}

	switch req.Mode {
	case SecretModePassphrase:
		return generatePassphrases(ctx, req)
	case SecretModeBytes:
		return generateByteSecrets(req)
	default:
		return generateCharsetSecrets(ctx, req)
	}
}

// generateByteSecrets 生成随机字节并按指定编码输出。
//
// 熵是**精确值**（字节数 × 8）：随机字节没有取值空间上的约束，
// 不像字符池模式那样需要保守估计。
func generateByteSecrets(req *SecretGenRequest) (tools.Result, error) {
	secrets := make([]string, 0, req.Count)
	for i := 0; i < req.Count; i++ {
		raw, err := cryptosvc.RandomBytes(req.Length)
		if err != nil {
			return tools.Result{}, err
		}
		encoded, err := codecsvc.Encode(raw, req.Encoding)
		if err != nil {
			return tools.Result{}, err
		}
		secrets = append(secrets, encoded)
	}

	return tools.Result{Data: SecretGenResult{
		Secrets:          secrets,
		Text:             joinSecrets(secrets, req.Separator),
		Mode:             SecretModeBytes,
		EntropyBits:      float64(req.Length * 8),
		EntropyMethod:    EntropyMethodBytes,
		Template:         "",
		Charsets:         []string{},
		RequireEachClass: false,
		PoolSize:         0,
		Length:           req.Length,
		Count:            req.Count,
		Encoding:         req.Encoding,
		EncodedLength:    encodedLength(req.Length, req.Encoding),
		Purpose:          req.Purpose,
	}}, nil
}

// generateCharsetSecrets 按字符池生成随机字符串。
func generateCharsetSecrets(ctx context.Context, req *SecretGenRequest) (tools.Result, error) {
	pool, classes, err := buildPool(req)
	if err != nil {
		return tools.Result{}, err
	}

	secrets := make([]string, 0, req.Count)
	for i := 0; i < req.Count; i++ {
		secret, err := generatePassword(ctx, req, pool, classes)
		if err != nil {
			return tools.Result{}, err
		}
		secrets = append(secrets, secret)
	}

	// 熵按**取值空间**计算：启用「每类至少一个」时取值空间被约束，
	// 报告值因此**低于**字符池 × 长度的朴素公式（保守，不夸大）。
	entropy := estimateCharsetEntropy(req.Length, pool, classes, req.RequireEachClass)

	// 回显**实际生效**的字符集：自定义字符集会整体覆盖字符集选择，
	// 这时字符集分类不适用（池里只有自定义的那些字符）。
	effectiveCharsets := []string{}
	if req.CustomCharset == "" {
		effectiveCharsets = append(effectiveCharsets, req.Charsets...)
	}

	return tools.Result{Data: SecretGenResult{
		Secrets:          secrets,
		Text:             joinSecrets(secrets, req.Separator),
		Mode:             SecretModeCharset,
		EntropyBits:      entropy,
		EntropyMethod:    EntropyMethodCharset,
		Template:         req.Template,
		Charsets:         effectiveCharsets,
		RequireEachClass: req.RequireEachClass,
		PoolSize:         len(pool),
		Length:           req.Length,
		Count:            req.Count,
		Encoding:         "",
		EncodedLength:    0,
		Purpose:          "",
	}}, nil
}

// joinSecrets 用分隔符拼接秘密列表；留空时用换行。
func joinSecrets(secrets []string, separator string) string {
	if separator == "" {
		separator = "\n"
	}
	return strings.Join(secrets, separator)
}

// encodedLength 返回 n 字节按指定编码后的字符数。
//
// 它**不含**分隔符：编码后的长度只取决于字节数与编码方式。
func encodedLength(n int, encoding string) int {
	switch encoding {
	case codecsvc.EncodingHex:
		return n * 2
	case codecsvc.EncodingBase64, codecsvc.EncodingBase64URL:
		return ((n + 2) / 3) * 4
	default:
		return n
	}
}

// secretGenEncodings 返回随机字节模式支持的输出编码（顺序稳定）。
func secretGenEncodings() []string {
	return []string{
		codecsvc.EncodingHex,
		codecsvc.EncodingBase64,
		codecsvc.EncodingBase64URL,
	}
}

// charsetNames 返回受支持的字符集名（顺序稳定）。
func charsetNames() []string {
	return []string{
		CharsetLower, CharsetUpper, CharsetDigit, CharsetSymbol,
	}
}
