package credentials

import (
	"regexp"
	"strings"
)

// secret-scan 的检测类别。
const (
	// ScanCategoryPrivateKey 表示私钥材料。
	ScanCategoryPrivateKey = "private_key"
	// ScanCategoryToken 表示令牌。
	ScanCategoryToken = "token"
	// ScanCategoryPassword 表示疑似明文口令。
	ScanCategoryPassword = "password"
	// ScanCategoryURLCredential 表示 URL 中内嵌的凭据。
	ScanCategoryURLCredential = "url_credential"
	// ScanCategoryHighEntropy 表示高熵随机串（仅在显式开启时检查）。
	ScanCategoryHighEntropy = "high_entropy"
)

// secret-scan 的严重程度。
const (
	// SeverityHigh 表示高：几乎可以确定是凭据材料。
	SeverityHigh = "high"
	// SeverityMedium 表示中：形似凭据，需要人工确认。
	SeverityMedium = "medium"
	// SeverityLow 表示低：可能性较低。
	SeverityLow = "low"
	// SeverityInfo 表示提示：仅供参考，不构成结论。
	SeverityInfo = "info"
)

// scanRule 是一条检测规则。
type scanRule struct {
	// ID 是规则标识；出现在响应里，便于用户定位规则来源。
	ID string
	// Category 是检测类别。
	Category string
	// Severity 是严重程度。
	Severity string
	// Hint 是建议的稳定码；前端据此渲染文案，服务端**不**输出文案。
	Hint string
	// Pattern 是匹配用的正则。
	Pattern *regexp.Regexp
	// Group 是取值所在的捕获组序号；0 表示整段匹配。
	Group int
	// Priority 是规则的优先级（数值越小越优先）。
	//
	// 同一段材料命中多条规则时，保留**最具体**的那条：
	// 私钥 > 令牌 > URL 凭据 > 配置赋值 > 高熵启发式。
	Priority int
	// PrefixVisible 表示遮罩时是否保留前缀。
	//
	// 令牌类保留前缀是为了**识别服务商**（如 `AKIA…`）；
	// 口令与私钥类不保留任何片段。
	PrefixVisible bool
	// Filter 是可选的取值过滤器；返回 false 表示该匹配应被忽略。
	Filter func(value string) bool
}

// 规则优先级。
const (
	// PriorityPrivateKey 是私钥规则的优先级。
	PriorityPrivateKey = 0
	// PriorityToken 是令牌规则的优先级。
	PriorityToken = 1
	// PriorityURLCredential 是 URL 凭据规则的优先级。
	PriorityURLCredential = 2
	// PriorityAssignment 是配置赋值规则的优先级。
	PriorityAssignment = 3
	// PriorityHighEntropy 是高熵启发式的优先级。
	PriorityHighEntropy = 4
)

// tokenRules 是令牌与密钥前缀规则表（顺序稳定）。
//
// 这些是**公开的令牌格式**，不是任何参考项目的实现：
// 前缀本身就说明了材料的来源类型。
var tokenRules = []scanRule{
	{
		ID: "jwt", Category: ScanCategoryToken, Severity: SeverityHigh,
		Hint: "jwt_token", PrefixVisible: true, Priority: PriorityToken,
		Pattern: regexp.MustCompile(`eyJ[A-Za-z0-9_-]{6,}\.eyJ[A-Za-z0-9_-]{6,}\.[A-Za-z0-9_-]{6,}`),
	},
	{
		ID: "aws_access_key_id", Category: ScanCategoryToken, Severity: SeverityHigh,
		Hint: "cloud_access_key", PrefixVisible: true, Priority: PriorityToken,
		Pattern: regexp.MustCompile(`AKIA[0-9A-Z]{16}`),
	},
	{
		ID: "aws_session_key_id", Category: ScanCategoryToken, Severity: SeverityHigh,
		Hint: "cloud_access_key", PrefixVisible: true, Priority: PriorityToken,
		Pattern: regexp.MustCompile(`ASIA[0-9A-Z]{16}`),
	},
	{
		ID: "github_token", Category: ScanCategoryToken, Severity: SeverityHigh,
		Hint: "provider_token", PrefixVisible: true, Priority: PriorityToken,
		Pattern: regexp.MustCompile(`gh[pousr]_[A-Za-z0-9]{20,}`),
	},
	{
		ID: "github_pat", Category: ScanCategoryToken, Severity: SeverityHigh,
		Hint: "provider_token", PrefixVisible: true, Priority: PriorityToken,
		Pattern: regexp.MustCompile(`github_pat_[A-Za-z0-9_]{20,}`),
	},
	{
		ID: "gitlab_token", Category: ScanCategoryToken, Severity: SeverityHigh,
		Hint: "provider_token", PrefixVisible: true, Priority: PriorityToken,
		Pattern: regexp.MustCompile(`glpat-[A-Za-z0-9_-]{16,}`),
	},
	{
		ID: "vendor_api_key", Category: ScanCategoryToken, Severity: SeverityHigh,
		Hint: "provider_token", PrefixVisible: true, Priority: PriorityToken,
		Pattern: regexp.MustCompile(`sk-(?:ant-)?[A-Za-z0-9_-]{20,}`),
	},
	{
		ID: "slack_token", Category: ScanCategoryToken, Severity: SeverityHigh,
		Hint: "provider_token", PrefixVisible: true, Priority: PriorityToken,
		Pattern: regexp.MustCompile(`xox[baprs]-[A-Za-z0-9-]{10,}`),
	},
	{
		ID: "google_api_key", Category: ScanCategoryToken, Severity: SeverityHigh,
		Hint: "provider_token", PrefixVisible: true, Priority: PriorityToken,
		Pattern: regexp.MustCompile(`AIza[0-9A-Za-z_-]{35}`),
	},
	{
		ID: "sendgrid_api_key", Category: ScanCategoryToken, Severity: SeverityHigh,
		Hint: "provider_token", PrefixVisible: true, Priority: PriorityToken,
		Pattern: regexp.MustCompile(`SG\.[A-Za-z0-9_-]{16,}\.[A-Za-z0-9_-]{16,}`),
	},
	{
		ID: "npm_token", Category: ScanCategoryToken, Severity: SeverityHigh,
		Hint: "provider_token", PrefixVisible: true, Priority: PriorityToken,
		Pattern: regexp.MustCompile(`npm_[A-Za-z0-9]{30,}`),
	},
	{
		ID: "digitalocean_token", Category: ScanCategoryToken, Severity: SeverityHigh,
		Hint: "provider_token", PrefixVisible: true, Priority: PriorityToken,
		Pattern: regexp.MustCompile(`dop_v1_[a-f0-9]{60,}`),
	},
	{
		ID: "stripe_key", Category: ScanCategoryToken, Severity: SeverityHigh,
		Hint: "provider_token", PrefixVisible: true, Priority: PriorityToken,
		Pattern: regexp.MustCompile(`[sprk]k_(?:live|test)_[A-Za-z0-9]{16,}`),
	},
	{
		ID: "shopify_token", Category: ScanCategoryToken, Severity: SeverityHigh,
		Hint: "provider_token", PrefixVisible: true, Priority: PriorityToken,
		Pattern: regexp.MustCompile(`shp(?:at|ca|pa|ss)_[a-fA-F0-9]{32}`),
	},
	{
		ID: "google_oauth_token", Category: ScanCategoryToken, Severity: SeverityHigh,
		Hint: "provider_token", PrefixVisible: true, Priority: PriorityToken,
		Pattern: regexp.MustCompile(`ya29\.[A-Za-z0-9_-]{20,}`),
	},
}

// urlCredentialRule 是 URL 内嵌凭据规则。
//
// 口令里允许出现 `@`（这是合法字符）：靠**最后一个** `@` 之前的部分
// 作为口令，因此正则里的口令段是贪婪的。
// 捕获组 2 是口令本身。
var urlCredentialRule = scanRule{
	ID: "url_credential", Category: ScanCategoryURLCredential, Severity: SeverityHigh,
	Hint:     "url_credential",
	Group:    2,
	Priority: PriorityURLCredential,
	Pattern:  regexp.MustCompile(`[a-zA-Z][a-zA-Z0-9+.\-]{1,31}://([^\s:/?#@]+):([^\s/?#]+)@`),
}

// assignmentRule 是「配置键 = 值」形式的凭据规则。
//
// 它覆盖 `.env`、YAML、JSON、TOML、INI 与 Shell 风格的常见写法：
// 键名可带前缀与后缀（`db_password`、`client_secret`），
// 值可加引号也可不加。
var assignmentRule = scanRule{
	ID: "assigned_secret", Category: ScanCategoryPassword, Severity: SeverityMedium,
	Hint: "assigned_secret", Priority: PriorityAssignment,
	Pattern: regexp.MustCompile(
		`(?i)[A-Za-z0-9_.\-]*` +
			`(?:password|passwd|pwd|secret|token|api[_-]?key|apikey|` +
			`access[_-]?key|client[_-]?secret|credential)` +
			`[A-Za-z0-9_.\-]*\s*[:=]\s*["']?([^\s"',}\]]{1,256})["']?`),
	Group:  1,
	Filter: func(value string) bool { return !isPlaceholderValue(value) },
}

// sshPrivateKeyRule 是 OpenSSH 私钥规则。
var sshPrivateKeyRule = scanRule{
	ID: "ssh_private_key", Category: ScanCategoryPrivateKey, Severity: SeverityHigh,
	Hint: "ssh_private_key", Priority: PriorityPrivateKey,
	Pattern: regexp.MustCompile(`ssh-(?:rsa|dss|ed25519|ecdsa) [A-Za-z0-9+/=]{32,}`),
}

// pemPrivateKeyPattern 匹配 PEM / OpenSSH / PGP 私钥块的开头标记。
var pemPrivateKeyPattern = regexp.MustCompile(
	`-----BEGIN ([A-Z0-9 ]*PRIVATE KEY(?: BLOCK)?)-----`)

// pemPrivateKeyEndPattern 匹配私钥块的结尾标记。
var pemPrivateKeyEndPattern = regexp.MustCompile(
	`-----END ([A-Z0-9 ]*PRIVATE KEY(?: BLOCK)?)-----`)

// highEntropyPattern 匹配疑似随机串的连续片段。
//
// 字符集**不含** `=`：否则会把 `KEY=value` 整段当成一个随机串。
var highEntropyPattern = regexp.MustCompile(`[A-Za-z0-9+/_\-]{20,}`)

// 高熵启发式的阈值。
const (
	// MinHighEntropyLength 是参与高熵判断的最短长度。
	MinHighEntropyLength = 20
	// MinHighEntropyBitsPerChar 是每字符的最小香农熵（bit）。
	MinHighEntropyBitsPerChar = 3.5
)

// isPlaceholderValue 报告该取值是否只是占位符。
//
// 占位符不构成「疑似明文凭据」：把它们报出来只会淹没真正的发现。
func isPlaceholderValue(value string) bool {
	lower := strings.ToLower(value)
	if len(value) < 4 {
		return true
	}
	switch lower {
	case "changeme", "change_me", "example", "placeholder", "todo", "none", "null",
		"true", "false", "empty", "bearer", "basic", "jwt", "oauth", "password",
		"secret", "test", "demo", "dummy", "yourpassword", "your_password":
		return true
	}
	if strings.HasPrefix(lower, "your_") || strings.HasPrefix(lower, "your-") {
		return true
	}
	// 全部由同一种字符重复组成（xxx / *** / ---）。
	if len(value) >= 3 {
		first := value[0]
		same := true
		for i := 0; i < len(value); i++ {
			if value[i] != first {
				same = false
				break
			}
		}
		if same {
			return true
		}
	}
	// 模板与引用：${VAR}、{{ var }}、<value>、$VAR。
	if strings.Contains(value, "${") || strings.Contains(value, "{{") ||
		strings.HasPrefix(value, "<") || strings.HasPrefix(value, "$") {
		return true
	}
	return false
}
