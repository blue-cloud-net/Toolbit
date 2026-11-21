package pki

import (
	"net/netip"
	"strings"

	"github.com/blue-cloud-net/Toolbit/backend/internal/pkisvc"
	"github.com/blue-cloud-net/Toolbit/backend/internal/tools"
)

// CSR 体检结论的等级。
const (
	// CSRCheckPass 表示通过。
	CSRCheckPass = "pass"
	// CSRCheckWarn 表示有风险，需要留意。
	CSRCheckWarn = "warn"
	// CSRCheckFail 表示不合规，CA 很可能拒签。
	CSRCheckFail = "fail"
)

// CSR 体检规则标识（机器可读）。
//
// 前端按标识取本地化文案；后端只给英文兜底文案。
const (
	CSRCheckSignatureValid = "signature-valid"
	CSRCheckSubjectPresent = "subject-present"
	CSRCheckSANPresent     = "san-present"
	CSRCheckCNInSAN        = "cn-in-san"
	CSRCheckSANWildcard    = "san-wildcard"
	CSRCheckSANIP          = "san-ip"
	CSRCheckSANDuplicate   = "san-duplicate"
	CSRCheckKeyStrength    = "key-strength"
	CSRCheckEKUMatch       = "eku-match"
	CSRCheckEmailMatch     = "email-match"
	CSRCheckChallenge      = "challenge-password"
)

// csrCheckMessages 是规则的固定文案表。
//
// 文案**不拼接用户输入**（AGENTS.md §4.5）：只描述「哪一类问题」。
var csrCheckMessages = map[string]string{
	CSRCheckSignatureValid + "/" + CSRCheckPass: "the self-signature of the request verifies",
	CSRCheckSignatureValid + "/" + CSRCheckFail: "the self-signature of the request does not verify",

	CSRCheckSubjectPresent + "/" + CSRCheckPass: "the subject is present",
	CSRCheckSubjectPresent + "/" + CSRCheckFail: "the subject is empty",

	CSRCheckSANPresent + "/" + CSRCheckPass: "subject alternative names are present",
	CSRCheckSANPresent + "/" + CSRCheckWarn: "no subject alternative name is present",

	CSRCheckCNInSAN + "/" + CSRCheckPass: "the common name is covered by a subject alternative name",
	CSRCheckCNInSAN + "/" + CSRCheckWarn: "the common name is not covered by any subject alternative name",

	CSRCheckSANWildcard + "/" + CSRCheckPass: "wildcard names are well formed",
	CSRCheckSANWildcard + "/" + CSRCheckWarn: "a wildcard name is not confined to the leftmost label",

	CSRCheckSANIP + "/" + CSRCheckPass: "all ip alternative names are valid addresses",
	CSRCheckSANIP + "/" + CSRCheckFail: "an ip alternative name is not a valid address",

	CSRCheckSANDuplicate + "/" + CSRCheckPass: "no duplicated subject alternative name",
	CSRCheckSANDuplicate + "/" + CSRCheckWarn: "the subject alternative name list contains duplicates",

	CSRCheckKeyStrength + "/" + CSRCheckPass: "the key size meets the current baseline",
	CSRCheckKeyStrength + "/" + CSRCheckWarn: "the RSA key is shorter than 2048 bits",

	CSRCheckEKUMatch + "/" + CSRCheckPass: "the extended key usage matches the expected purpose",
	CSRCheckEKUMatch + "/" + CSRCheckWarn: "the extended key usage does not match the expected purpose",
	CSRCheckEKUMatch + "/" + CSRCheckFail: "the extended key usage conflicts with the expected purpose",

	CSRCheckEmailMatch + "/" + CSRCheckPass: "the email identity is consistent",
	CSRCheckEmailMatch + "/" + CSRCheckWarn: "the email identity is inconsistent between subject and alternative name",

	CSRCheckChallenge + "/" + CSRCheckPass: "no challenge password is present",
	CSRCheckChallenge + "/" + CSRCheckWarn: "a challenge password is present and may need to be disclosed to the CA",
}

// CSRCheckRequest 是 CSR 体检工具的请求。
type CSRCheckRequest struct {
	// Input 是待体检的 CSR。
	Input PemBundle `json:"input"`
	// ExpectedType 是预期用途预设标识；为空表示不按用途比对扩展密钥用途。
	ExpectedType string `json:"expectedType"`
}

// CSRCheckResult 是 CSR 体检工具的响应。
type CSRCheckResult struct {
	// Checks 是逐条检查结论。
	Checks []CSRCheckOutput `json:"checks"`
	// Summary 是各等级的计数。
	Summary CSRCheckSummary `json:"summary"`
	// Subject 是主体的 RDN 条目。
	Subject []NameEntryOutput `json:"subject"`
	// SubjectText 是主体的单行文本。
	SubjectText string `json:"subjectText"`
	// Sans 是主体备用名条目（结构化）。
	Sans []pkisvc.SANEntry `json:"sans"`
	// PublicKey 是公钥元信息。
	PublicKey PublicKeyOutput `json:"publicKey"`
	// SignatureAlgorithm 是签名算法短名。
	SignatureAlgorithm string `json:"signatureAlgorithm"`
	// FingerprintSha256 是 CSR 的 SHA-256 指纹。
	FingerprintSha256 string `json:"fingerprintSha256"`
}

// CSRCheckOutput 是一条体检结论。
type CSRCheckOutput struct {
	// ID 是规则标识（机器可读）；前端据此取本地化文案。
	ID string `json:"id"`
	// Level 是等级（pass / warn / fail）。
	Level string `json:"level"`
	// Message 是英文兜底文案。
	Message string `json:"message"`
	// Index 是该结论针对的主体备用名条目下标；-1 表示不针对具体条目。
	Index int `json:"index"`
}

// CSRCheckSummary 是体检结果的计数汇总。
type CSRCheckSummary struct {
	// Pass 是通过的条数。
	Pass int `json:"pass"`
	// Warn 是有风险的条数。
	Warn int `json:"warn"`
	// Fail 是不合规的条数。
	Fail int `json:"fail"`
}

// Validate 做字段级校验。
func (r *CSRCheckRequest) Validate() error {
	if err := r.Input.Validate("input"); err != nil {
		return err
	}
	if r.ExpectedType != "" && csrPreset(r.ExpectedType) == nil {
		return tools.InvalidField("expectedType", CSRPresetIDs(), r.ExpectedType)
	}
	return nil
}

// CSRCheck 对一张证书签名请求做合规体检。
//
// 体检只**报告**问题，不修改请求：结论里的每一条都能对应到一条规则。
func CSRCheck(req *CSRCheckRequest) (tools.Result, error) {
	if err := req.Validate(); err != nil {
		return tools.Result{}, err
	}

	source, isPEM, err := req.Input.Resolve()
	if err != nil {
		return tools.Result{}, err
	}

	info, err := pkisvc.ParseCSR(source, isPEM)
	if err != nil {
		return tools.Result{}, err
	}

	checks := runCSRChecks(info, req.ExpectedType)
	summary := summarizeChecks(checks)

	result := &CSRCheckResult{
		Checks:             checks,
		Summary:            summary,
		Subject:            nameEntriesOutput(info.Subject),
		SubjectText:        info.SubjectText,
		Sans:               info.SAN,
		PublicKey:          publicKeyOutput(info.PublicKey),
		SignatureAlgorithm: info.SignatureAlgorithm,
		FingerprintSha256:  info.FingerprintSHA256,
	}

	return tools.Result{Data: result}, nil
}

// runCSRChecks 跑完整套体检规则。
//
// 规则顺序固定，便于前端按顺序展示与测试比对。
func runCSRChecks(info *pkisvc.CSRInfo, expectedType string) []CSRCheckOutput {
	if info == nil {
		return []CSRCheckOutput{}
	}

	checks := []CSRCheckOutput{
		csrCheckSignature(info),
		csrCheckSubject(info),
		csrCheckSANPresent(info),
	}
	checks = append(checks, csrCheckCNInSAN(info)...)
	checks = append(checks, csrCheckSANWildcard(info)...)
	checks = append(checks, csrCheckSANIP(info)...)
	checks = append(checks, csrCheckSANDuplicate(info)...)
	checks = append(checks, csrCheckKeyStrength(info))
	if expectedType != "" {
		checks = append(checks, csrCheckEKU(info, expectedType))
	}
	checks = append(checks, csrCheckEmail(info)...)
	checks = append(checks, csrCheckChallenge(info))

	return checks
}

// csrCheckSignature 检查自签名是否可校验。
func csrCheckSignature(info *pkisvc.CSRInfo) CSRCheckOutput {
	level := CSRCheckPass
	if !info.SignatureValid {
		level = CSRCheckFail
	}
	return newCSRCheck(CSRCheckSignatureValid, level, -1)
}

// csrCheckSubject 检查主体是否非空。
func csrCheckSubject(info *pkisvc.CSRInfo) CSRCheckOutput {
	level := CSRCheckPass
	if len(info.Subject) == 0 {
		level = CSRCheckFail
	}
	return newCSRCheck(CSRCheckSubjectPresent, level, -1)
}

// csrCheckSANPresent 检查是否有主体备用名。
func csrCheckSANPresent(info *pkisvc.CSRInfo) CSRCheckOutput {
	level := CSRCheckPass
	if len(info.SAN) == 0 {
		level = CSRCheckWarn
	}
	return newCSRCheck(CSRCheckSANPresent, level, -1)
}

// csrCheckCNInSAN 检查通用名是否被主体备用名覆盖。
//
// 通用名**不像域名**时不做判断（那是主体名，不是主机名）。
func csrCheckCNInSAN(info *pkisvc.CSRInfo) []CSRCheckOutput {
	cn := subjectValue(info.Subject, "CN")
	if cn == "" || !looksLikeHostname(cn) {
		return nil
	}

	for _, entry := range info.SAN {
		if entry.Type != pkisvc.SANTypeDNS {
			continue
		}
		if dnsMatches(entry.Value, cn) {
			return []CSRCheckOutput{newCSRCheck(CSRCheckCNInSAN, CSRCheckPass, -1)}
		}
	}
	return []CSRCheckOutput{newCSRCheck(CSRCheckCNInSAN, CSRCheckWarn, -1)}
}

// csrCheckSANWildcard 检查通配符名是否只出现在最左标签。
func csrCheckSANWildcard(info *pkisvc.CSRInfo) []CSRCheckOutput {
	bad := -1
	for i, entry := range info.SAN {
		if entry.Type != pkisvc.SANTypeDNS {
			continue
		}
		if !isWellFormedWildcard(entry.Value) {
			bad = i
			break
		}
	}
	if bad < 0 {
		return []CSRCheckOutput{newCSRCheck(CSRCheckSANWildcard, CSRCheckPass, -1)}
	}
	return []CSRCheckOutput{newCSRCheck(CSRCheckSANWildcard, CSRCheckWarn, bad)}
}

// csrCheckSANIP 检查 IP 类型的备用名是否是合法地址。
func csrCheckSANIP(info *pkisvc.CSRInfo) []CSRCheckOutput {
	bad := -1
	for i, entry := range info.SAN {
		if entry.Type != pkisvc.SANTypeIP {
			continue
		}
		if !isValidIPAddress(entry.Value) {
			bad = i
			break
		}
	}
	if bad < 0 {
		return []CSRCheckOutput{newCSRCheck(CSRCheckSANIP, CSRCheckPass, -1)}
	}
	return []CSRCheckOutput{newCSRCheck(CSRCheckSANIP, CSRCheckFail, bad)}
}

// csrCheckSANDuplicate 检查是否有重复条目。
func csrCheckSANDuplicate(info *pkisvc.CSRInfo) []CSRCheckOutput {
	seen := make(map[string]bool, len(info.SAN))
	duplicated := -1
	for i, entry := range info.SAN {
		key := entry.Type + "\x00" + entry.Value
		if seen[key] {
			duplicated = i
			break
		}
		seen[key] = true
	}
	if duplicated < 0 {
		return []CSRCheckOutput{newCSRCheck(CSRCheckSANDuplicate, CSRCheckPass, -1)}
	}
	return []CSRCheckOutput{newCSRCheck(CSRCheckSANDuplicate, CSRCheckWarn, duplicated)}
}

// csrCheckKeyStrength 检查密钥强度。
func csrCheckKeyStrength(info *pkisvc.CSRInfo) CSRCheckOutput {
	level := CSRCheckPass
	if info.PublicKey.Algorithm == pkisvc.AlgRSA && info.PublicKey.Bits > 0 && info.PublicKey.Bits < 2048 {
		level = CSRCheckWarn
	}
	return newCSRCheck(CSRCheckKeyStrength, level, -1)
}

// csrCheckEKU 按预期用途比对扩展密钥用途。
//
// 缺失扩展用途时**不**判失败（不少公开 CA 并不要求 CSR 写扩展用途）；
// 写了但与预期不符才提示。
func csrCheckEKU(info *pkisvc.CSRInfo, expectedType string) CSRCheckOutput {
	preset := csrPreset(expectedType)
	if preset == nil || len(preset.ExtKeyUsage) == 0 {
		return newCSRCheck(CSRCheckEKUMatch, CSRCheckPass, -1)
	}
	if len(info.ExtendedKeyUsage) == 0 {
		return newCSRCheck(CSRCheckEKUMatch, CSRCheckPass, -1)
	}

	for _, want := range preset.ExtKeyUsage {
		if containsString(info.ExtendedKeyUsage, want) {
			return newCSRCheck(CSRCheckEKUMatch, CSRCheckPass, -1)
		}
	}
	return newCSRCheck(CSRCheckEKUMatch, CSRCheckWarn, -1)
}

// csrCheckEmail 检查邮件身份在主体与备用名之间是否一致。
func csrCheckEmail(info *pkisvc.CSRInfo) []CSRCheckOutput {
	subjectEmail := subjectValue(info.Subject, "emailAddress")
	if subjectEmail == "" {
		return nil
	}

	for _, entry := range info.SAN {
		if entry.Type != pkisvc.SANTypeEmail {
			continue
		}
		if strings.EqualFold(entry.Value, subjectEmail) {
			return []CSRCheckOutput{newCSRCheck(CSRCheckEmailMatch, CSRCheckPass, -1)}
		}
	}
	return []CSRCheckOutput{newCSRCheck(CSRCheckEmailMatch, CSRCheckWarn, -1)}
}

// csrCheckChallenge 提示挑战口令的存在。
func csrCheckChallenge(info *pkisvc.CSRInfo) CSRCheckOutput {
	level := CSRCheckPass
	if info.ChallengePasswordPresent {
		level = CSRCheckWarn
	}
	return newCSRCheck(CSRCheckChallenge, level, -1)
}

// newCSRCheck 构造一条体检结论。
func newCSRCheck(id, level string, index int) CSRCheckOutput {
	message, ok := csrCheckMessages[id+"/"+level]
	if !ok {
		message = id
	}
	return CSRCheckOutput{ID: id, Level: level, Message: message, Index: index}
}

// summarizeChecks 统计各等级的条数。
func summarizeChecks(checks []CSRCheckOutput) CSRCheckSummary {
	var summary CSRCheckSummary
	for _, check := range checks {
		switch check.Level {
		case CSRCheckPass:
			summary.Pass++
		case CSRCheckWarn:
			summary.Warn++
		case CSRCheckFail:
			summary.Fail++
		}
	}
	return summary
}

// subjectValue 取主体里某个字段的值；不存在返回空串。
func subjectValue(entries []pkisvc.NameEntryInfo, field string) string {
	for _, entry := range entries {
		if entry.Field == field {
			return entry.Value
		}
	}
	return ""
}

// looksLikeHostname 判断文本是否像一个主机名。
//
// 粗判：至少含一个点，且不含空白与路径分隔符。
func looksLikeHostname(text string) bool {
	if !strings.Contains(text, ".") {
		return false
	}
	if strings.ContainsAny(text, " /\\") {
		return false
	}
	return true
}

// dnsMatches 判断主机名是否被 SAN 条目覆盖。
//
// 支持最左标签的通配符（`*.example.com` 覆盖 `a.example.com`）。
func dnsMatches(pattern, host string) bool {
	pattern = strings.ToLower(strings.TrimSuffix(pattern, "."))
	host = strings.ToLower(strings.TrimSuffix(host, "."))
	if pattern == host {
		return true
	}
	if !strings.HasPrefix(pattern, "*.") {
		return false
	}
	suffix := pattern[1:]
	return strings.HasSuffix(host, suffix) && !strings.Contains(host[:len(host)-len(suffix)], ".")
}

// isWellFormedWildcard 判断通配符名是否合规。
//
// 合规形态：通配符**整体**占据最左标签（如 `*.example.com`）。
func isWellFormedWildcard(name string) bool {
	if !strings.Contains(name, "*") {
		return true
	}
	labels := strings.Split(strings.TrimSuffix(name, "."), ".")
	for i, label := range labels {
		if !strings.Contains(label, "*") {
			continue
		}
		if i != 0 || label != "*" {
			return false
		}
	}
	return true
}

// isValidIPAddress 判断文本是否是合法 IP 地址。
//
// 供体检规则复用：SAN 的 IP 条目在生成端已校验，这里做二次确认。
func isValidIPAddress(text string) bool {
	_, err := netip.ParseAddr(text)
	return err == nil
}
