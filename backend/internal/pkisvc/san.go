package pkisvc

import (
	"net/netip"
	"net/url"
	"strconv"
	"strings"

	"github.com/blue-cloud-net/tongsuo-go/asn1"
	"github.com/blue-cloud-net/tongsuo-go/x509"

	"github.com/blue-cloud-net/Toolbit/backend/internal/toolerr"
)

// 主体备用名的类型标识（对外友好名）。
//
// 取值与 OpenSSL 的 SAN 前缀一一对应，便于双向转换。
const (
	// SANTypeDNS 是 DNS 名（dNSName）。
	SANTypeDNS = "dns"
	// SANTypeIP 是 IP 地址（iPAddress）。
	SANTypeIP = "ip"
	// SANTypeEmail 是电子邮件地址（rfc822Name）。
	SANTypeEmail = "email"
	// SANTypeURI 是统一资源标识符（uniformResourceIdentifier）。
	SANTypeURI = "uri"
	// SANTypeRegisteredID 是已注册标识符（registeredID）。
	SANTypeRegisteredID = "registeredId"
)

// SANTypes 返回受支持的主体备用名类型（顺序稳定）。
//
// 该列表是**对外取值域**（接口里的 type 字段），与 OpenSSL 的前缀写法
// （`DNS:` / `IP:` / …）不是一回事。
func SANTypes() []string {
	return []string{
		SANTypeDNS,
		SANTypeIP,
		SANTypeEmail,
		SANTypeURI,
		SANTypeRegisteredID,
	}
}

// SANEntry 是一个主体备用名条目。
//
// 结构化表示取代了裸字符串：`DNS:a.example.com` 拆成
// `{Type: "dns", Value: "a.example.com"}`，避免调用方各自解析前缀。
type SANEntry struct {
	// Type 是条目类型，取值见 SANTypes。
	Type string `json:"type"`
	// Value 是条目值。
	Value string `json:"value"`
}

// sanPrefix 把对外类型映射为 OpenSSL 的 SAN 前缀。
//
// 前缀与上游 `Certificate.SAN()` 的输出保持一致（`RID:` 而非
// `RegisteredID:`），因此同一份条目既能写进 CSR，也能被上游读回。
func sanPrefix(entryType string) (string, bool) {
	switch entryType {
	case SANTypeDNS:
		return "DNS", true
	case SANTypeIP:
		return "IP", true
	case SANTypeEmail:
		return "email", true
	case SANTypeURI:
		return "URI", true
	case SANTypeRegisteredID:
		return "RID", true
	default:
		return "", false
	}
}

// sanTypeFromPrefix 把 OpenSSL 的 SAN 前缀映射为对外类型。
//
// 前缀大小写不敏感；未登记的前缀返回 false。
func sanTypeFromPrefix(prefix string) (string, bool) {
	switch strings.ToLower(prefix) {
	case "dns":
		return SANTypeDNS, true
	case "ip":
		return SANTypeIP, true
	case "email":
		return SANTypeEmail, true
	case "uri":
		return SANTypeURI, true
	case "rid":
		return SANTypeRegisteredID, true
	default:
		return "", false
	}
}

// FormatSANEntries 把条目渲染成 OpenSSL 的逗号分隔形式。
//
// 形如 `DNS:a.example.com,IP:10.0.0.1`；未知类型被跳过
// （调用方应先经 ValidateSANEntries 校验）。
func FormatSANEntries(entries []SANEntry) string {
	parts := make([]string, 0, len(entries))
	for _, entry := range entries {
		prefix, ok := sanPrefix(entry.Type)
		if !ok {
			continue
		}
		parts = append(parts, prefix+":"+entry.Value)
	}
	return strings.Join(parts, ",")
}

// ParseSANEntries 解析 OpenSSL 风格的 SAN 字符串数组。
//
// 每项形如 `DNS:a.example.com`；前缀大小写不敏感。
// 缺少前缀或前缀未登记时返回 SAN_INVALID 错误，**不回显**原始值。
func ParseSANEntries(values []string) ([]SANEntry, error) {
	out := make([]SANEntry, 0, len(values))
	for i, raw := range values {
		prefix, value, ok := strings.Cut(raw, ":")
		if !ok {
			return nil, toolerr.Newf(toolerr.CodeSANInvalid, map[string]any{
				"field":  "sans[" + strconv.Itoa(i) + "]",
				"reason": "missing type prefix",
			})
		}
		entryType, ok := sanTypeFromPrefix(prefix)
		if !ok {
			return nil, toolerr.Newf(toolerr.CodeSANInvalid, map[string]any{
				"field":     "sans[" + strconv.Itoa(i) + "].type",
				"reason":    "unknown type prefix",
				"supported": SANTypes(),
			})
		}
		out = append(out, SANEntry{Type: entryType, Value: strings.TrimSpace(value)})
	}
	return out, nil
}

// SANEntriesFromExtensions 从扩展列表里提取结构化的主体备用名条目。
//
// 上游只给 Certificate 提供了 SAN() 方法，CSR 只能自己从扩展的
// DER 值里解析（扩展值是 GeneralNames 的 DER 编码）。
//
// 找不到 subjectAltName 扩展时返回空切片。
func SANEntriesFromExtensions(extensions []x509.Extension) []SANEntry {
	for _, ext := range extensions {
		if ext.Field != subjectAltNameName && ext.OID != subjectAltNameOID {
			continue
		}
		return sanEntriesFromDER(ext.Data)
	}
	return []SANEntry{}
}

// sanEntriesFromDER 从 subjectAltName 扩展的 DER 值中提取条目。
//
// GeneralName 的上下文标签：1=email、2=DNS、6=URI、7=IP、8=registeredID。
func sanEntriesFromDER(der []byte) []SANEntry {
	if len(der) == 0 {
		return []SANEntry{}
	}
	root, err := asn1.Parse(der)
	if err != nil {
		return []SANEntry{}
	}

	out := make([]SANEntry, 0, len(root.Children))
	for _, child := range root.Children {
		if child.Class != asn1.ClassContextSpecific {
			continue
		}
		switch child.Number {
		case 1:
			out = append(out, SANEntry{Type: SANTypeEmail, Value: string(child.Value)})
		case 2:
			out = append(out, SANEntry{Type: SANTypeDNS, Value: string(child.Value)})
		case 6:
			out = append(out, SANEntry{Type: SANTypeURI, Value: string(child.Value)})
		case 7:
			out = append(out, SANEntry{Type: SANTypeIP, Value: formatIP(child.Value)})
		case 8:
			out = append(out, SANEntry{Type: SANTypeRegisteredID, Value: formatOID(child.Value)})
		default:
			continue
		}
	}
	return out
}

// ValidateSANEntries 校验主体备用名条目。
//
// field 是出错时回填的字段名前缀（形如 `sans`）。
// 校验失败返回 SAN_INVALID 错误，**不回显**条目内容（AGENTS.md §4.5）。
//
// 校验分两层：
//
//   - **硬错误**：类型未知、值为空、值与类型不匹配（IP 不是地址、URI 不绝对、
//     DNS 名结构非法）——直接拒绝；
//   - **软提示**：通配符位置等由 csr-check 之类的体检工具报告，不在此拦截。
func ValidateSANEntries(entries []SANEntry, field string) error {
	for i, entry := range entries {
		if _, ok := sanPrefix(entry.Type); !ok {
			return toolerr.Newf(toolerr.CodeSANInvalid, map[string]any{
				"field":     field + "[" + strconv.Itoa(i) + "].type",
				"reason":    "unknown type",
				"supported": SANTypes(),
			})
		}
		value := strings.TrimSpace(entry.Value)
		if value == "" {
			return toolerr.Newf(toolerr.CodeSANInvalid, map[string]any{
				"field":  field + "[" + strconv.Itoa(i) + "].value",
				"reason": "empty value",
			})
		}
		if reason, ok := validateSANValue(entry.Type, value); !ok {
			return toolerr.Newf(toolerr.CodeSANInvalid, map[string]any{
				"field":  field + "[" + strconv.Itoa(i) + "].value",
				"reason": reason,
			})
		}
	}
	return nil
}

// validateSANValue 校验单个条目的值。
//
// 返回 (失败原因, 是否通过)；失败原因是**枚举化**的短串，不含用户输入。
func validateSANValue(entryType, value string) (string, bool) {
	switch entryType {
	case SANTypeIP:
		if _, err := netip.ParseAddr(value); err != nil {
			return "invalid ip address", false
		}
	case SANTypeURI:
		parsed, err := url.Parse(value)
		if err != nil || !parsed.IsAbs() || parsed.Host == "" {
			return "invalid uri", false
		}
	case SANTypeEmail:
		at := strings.LastIndex(value, "@")
		if at <= 0 || at == len(value)-1 {
			return "invalid email address", false
		}
	case SANTypeRegisteredID:
		if !isDottedOID(value) {
			return "invalid registered id", false
		}
	case SANTypeDNS:
		if !isValidDNSName(value) {
			return "invalid dns name", false
		}
	}
	return "", true
}

// isValidDNSName 校验 DNS 名的标签结构。
//
// 只做**结构性**校验（总长 ≤ 253、标签非空且 ≤ 63、字符集合法），
// 不判断它是不是可注册域名。最左标签允许整体为 `*`（通配符）。
func isValidDNSName(name string) bool {
	if len(name) > 253 {
		return false
	}
	trimmed := strings.TrimSuffix(name, ".")
	if trimmed == "" {
		return false
	}
	labels := strings.Split(trimmed, ".")
	for i, label := range labels {
		if label == "" || len(label) > 63 {
			return false
		}
		if i == 0 && label == "*" {
			continue
		}
		for j := 0; j < len(label); j++ {
			c := label[j]
			switch {
			case c >= 'a' && c <= 'z':
			case c >= 'A' && c <= 'Z':
			case c >= '0' && c <= '9':
			case c == '-' || c == '_':
			default:
				return false
			}
		}
	}
	return true
}

// isDottedOID 校验点分十进制 OID 文本。
//
// 要求至少两段、每段为十进制数字且无前导零（`0` 本身允许）。
func isDottedOID(text string) bool {
	parts := strings.Split(text, ".")
	if len(parts) < 2 {
		return false
	}
	for _, part := range parts {
		if part == "" {
			return false
		}
		for i := 0; i < len(part); i++ {
			if part[i] < '0' || part[i] > '9' {
				return false
			}
		}
		if len(part) > 1 && part[0] == '0' {
			return false
		}
	}
	return true
}
