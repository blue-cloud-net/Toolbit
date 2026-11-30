package network

import (
	"context"
	"encoding/asn1"
	"errors"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/miekg/dns"

	"github.com/blue-cloud-net/Toolbit/backend/internal/codecsvc"
	"github.com/blue-cloud-net/Toolbit/backend/internal/netguard"
	"github.com/blue-cloud-net/Toolbit/backend/internal/tools"
)

// 邮件域名诊断的限额与阈值。
const (
	// maxMailSelectors 是 DKIM selector 的数量上限。
	maxMailSelectors = 3
	// maxMailServers 是参与对比的 DNS 服务器数量上限。
	maxMailServers = 3
	// mailQueryLimit 是单台服务器的 DNS 查询预算。
	mailQueryLimit = 12
	// maxSPFIncludes 是 SPF include 展开的数量上限。
	maxSPFIncludes = 4
	// spfLookupLimit 是 RFC 7208 规定的 SPF 查询次数上限。
	spfLookupLimit = 10
	// maxDKIMKeyBytes 是 DKIM 公钥的字节上限。
	maxDKIMKeyBytes = 4096
	// dkimMinRSABits 是可接受的 RSA 公钥位数下限。
	dkimMinRSABits = 2048
)

// 结论状态。
const (
	// mailStatusOK 表示检查项有明确结果。
	mailStatusOK = "ok"
	// mailStatusMissing 表示检查项**不存在**（记录缺失）。
	mailStatusMissing = "missing"
	// mailStatusUnknown 表示检查项**无法判定**（查询失败等）。
	mailStatusUnknown = "unknown"
)

// 结论严重级别。
const (
	// mailSeverityInfo 表示仅供参考。
	mailSeverityInfo = "info"
	// mailSeverityWarn 表示值得注意。
	mailSeverityWarn = "warn"
	// mailSeverityError 表示存在明确问题。
	mailSeverityError = "error"
)

// 一致性结论。
const (
	// mailConsistent 表示各台服务器结论一致。
	mailConsistent = "consistent"
	// mailDifferent 表示各台服务器结论存在差异。
	mailDifferent = "different"
	// mailNotApplicable 表示可比对象不足两台。
	mailNotApplicable = "not-applicable"
)

// MailDomainCheckRequest 是 mail-domain-check 工具的请求。
type MailDomainCheckRequest struct {
	// Domain 是要检查的邮件域名。
	Domain string `json:"domain"`
	// Selectors 是要检查的 DKIM selector（1 ~ 3 个）。
	Selectors []string `json:"selectors"`
	// Servers 是参与对比的 DNS 服务器；为空时使用系统解析器。
	Servers []DNSServerInput `json:"servers"`
	// TimeoutMs 是单次查询的超时。
	TimeoutMs int `json:"timeoutMs"`
}

// MailDomainCheckResult 是 mail-domain-check 工具的响应。
type MailDomainCheckResult struct {
	// Domain 是被检查的域名。
	Domain string `json:"domain"`
	// Selectors 是被检查的 DKIM selector。
	Selectors []string `json:"selectors"`
	// PerServer 是逐台服务器的结论。
	PerServer []MailServerReport `json:"perServer"`
	// Consistency 是各台服务器之间的差异汇总。
	Consistency *MailConsistency `json:"consistency"`
	// Budget 是本次的查询用量。
	Budget *MailBudget `json:"budget"`
}

// MailServerReport 是一台 DNS 服务器上的检查结论。
type MailServerReport struct {
	// Server 是服务器标识。
	Server string `json:"server"`
	// Proto 是查询协议。
	Proto string `json:"proto"`
	// LatencyMs 是总耗时（毫秒）。
	LatencyMs int64 `json:"latencyMs"`
	// Queries 是实际发起的查询次数。
	Queries int `json:"queries"`
	// Error 是查询错误；成功时为 null。
	Error *DNSServerError `json:"error"`
	// MX 是 MX 检查结果。
	MX *MailMXResult `json:"mx"`
	// SPF 是 SPF 检查结果。
	SPF *MailSPFResult `json:"spf"`
	// DMARC 是 DMARC 检查结果。
	DMARC *MailDMARCResult `json:"dmarc"`
	// DKIM 是逐 selector 的 DKIM 检查结果。
	DKIM []MailDKIMResult `json:"dkim"`
	// Findings 是**服务端级**的结论（如域名本身不存在）。
	//
	// 它与各检查项自己的 findings 分开：这类结论影响**全部**检查项。
	Findings []MailFinding `json:"findings"`
}

// MailMXResult 是 MX 检查结果。
type MailMXResult struct {
	// Status 是结论状态：ok / missing / unknown。
	Status string `json:"status"`
	// Records 是 MX 记录。
	Records []MailMXRecord `json:"records"`
	// NullMX 报告是否为「显式拒收全部邮件」的 null MX（RFC 7505）。
	NullMX bool `json:"nullMx"`
	// Findings 是发现的问题。
	Findings []MailFinding `json:"findings"`
}

// MailMXRecord 是一条 MX 记录。
type MailMXRecord struct {
	// Priority 是优先级（越小越优先）。
	Priority int `json:"priority"`
	// Host 是邮件交换主机名。
	Host string `json:"host"`
}

// MailSPFResult 是 SPF 检查结果。
type MailSPFResult struct {
	// Status 是结论状态：ok / missing / unknown。
	Status string `json:"status"`
	// Record 是原始 SPF 记录。
	Record string `json:"record"`
	// Mechanisms 是机制列表（不含限定符）。
	Mechanisms []string `json:"mechanisms"`
	// Includes 是 include 的目标域名。
	Includes []string `json:"includes"`
	// Redirect 是 redirect 目标；为空表示没有。
	Redirect string `json:"redirect"`
	// All 是 all 机制的限定符：`-` / `~` / `?` / `+`。
	//
	// 为空表示记录里没有 all 机制。
	All string `json:"all"`
	// LookupCount 是会触发 DNS 查询的机制数。
	LookupCount int `json:"lookupCount"`
	// LookupLimit 是 SPF 的查询次数上限。
	LookupLimit int `json:"lookupLimit"`
	// Findings 是发现的问题。
	Findings []MailFinding `json:"findings"`
}

// MailDMARCResult 是 DMARC 检查结果。
type MailDMARCResult struct {
	// Status 是结论状态：ok / missing / unknown。
	Status string `json:"status"`
	// Record 是原始 DMARC 记录。
	Record string `json:"record"`
	// Policy 是 p 标签的值。
	Policy string `json:"policy"`
	// SubdomainPolicy 是 sp 标签的值；为空表示未设置。
	SubdomainPolicy string `json:"subdomainPolicy"`
	// Alignment 是 adkim / aspf 要求的对齐方式。
	Alignment string `json:"alignment"`
	// Pct 是 pct 标签的值（百分比）。
	Pct int `json:"pct"`
	// ReportURIs 是 rua 里的报告接收地址。
	ReportURIs []string `json:"reportUris"`
	// Findings 是发现的问题。
	Findings []MailFinding `json:"findings"`
}

// MailDKIMResult 是单个 selector 的 DKIM 检查结果。
type MailDKIMResult struct {
	// Selector 是 DKIM selector。
	Selector string `json:"selector"`
	// Status 是结论状态：ok / missing / unknown。
	Status string `json:"status"`
	// Record 是原始 DKIM 记录。
	Record string `json:"record"`
	// KeyType 是公钥类型：rsa / ed25519。
	KeyType string `json:"keyType"`
	// KeyBits 是公钥位数；无法解析时为 0。
	KeyBits int `json:"keyBits"`
	// Hashes 是允许的哈希算法（h 标签）。
	Hashes []string `json:"hashes"`
	// Revoked 报告公钥是否已撤销（p 为空）。
	Revoked bool `json:"revoked"`
	// Findings 是发现的问题。
	Findings []MailFinding `json:"findings"`
}

// MailFinding 是一个结论明细。
//
// 只给**稳定代码**与严重级别，文案由前端按代码本地化。
type MailFinding struct {
	// Code 是问题的稳定标识。
	Code string `json:"code"`
	// Severity 是严重级别：ok / info / warn / error。
	Severity string `json:"severity"`
	// Target 是相关对象（如 selector、include 域名）；没有时为空串。
	Target string `json:"target"`
}

// MailConsistency 是各台服务器之间的差异汇总。
type MailConsistency struct {
	// Status 是结论：consistent / different / not-applicable。
	Status string `json:"status"`
	// Fields 是存在差异的检查项。
	Fields []string `json:"fields"`
	// Notes 是补充说明。
	Notes []string `json:"notes"`
}

// MailBudget 是本次的查询用量。
type MailBudget struct {
	// QueriesUsed 是全部服务器合计的查询次数。
	QueriesUsed int `json:"queriesUsed"`
	// QueryLimit 是单台服务器的查询预算。
	QueryLimit int `json:"queryLimit"`
	// ServerCount 是参与检查的服务器数量。
	ServerCount int `json:"serverCount"`
	// Exhausted 报告是否有服务器用完预算。
	Exhausted bool `json:"exhausted"`
}

// Validate 做字段级校验。
func (r *MailDomainCheckRequest) Validate() error {
	if strings.TrimSpace(r.Domain) == "" {
		return tools.MissingField("domain")
	}
	if _, err := normalizeHost(r.Domain); err != nil {
		return err
	}
	if len(r.Selectors) == 0 {
		return tools.MissingField("selectors")
	}
	if len(r.Selectors) > maxMailSelectors {
		return toolerrTooMany("selectors", len(r.Selectors), maxMailSelectors)
	}
	for _, selector := range r.Selectors {
		if err := validateMailSelector(selector); err != nil {
			return err
		}
	}
	if len(r.Servers) > maxMailServers {
		return toolerrTooMany("servers", len(r.Servers), maxMailServers)
	}
	for _, srv := range r.Servers {
		if err := validateDNSServer(srv); err != nil {
			return err
		}
	}
	return nil
}

// validateMailSelector 校验一个 DKIM selector。
func validateMailSelector(selector string) error {
	s := strings.TrimSpace(selector)
	if s == "" {
		return tools.MissingField("selectors")
	}
	if len(s) > 63 {
		return tools.InvalidField("selectors", "1..63 个字符", len(s))
	}
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z':
		case r >= 'A' && r <= 'Z':
		case r >= '0' && r <= '9':
		case r == '-':
		default:
			return tools.InvalidField("selectors", "字母、数字与连字符", "非法字符")
		}
	}
	if strings.HasPrefix(s, "-") || strings.HasSuffix(s, "-") {
		return tools.InvalidField("selectors", "不以连字符开头或结尾", "非法位置")
	}
	return nil
}

// MailDomainCheck 检查邮件域名的 SPF、DKIM、DMARC 与 MX 部署情况。
//
// 本工具**只看 DNS 层**：记录**存在**不等于配置**有效**。
// 首版不探测 SMTP 端口，也不抓取 HTTP 策略报告。
//
// 出网一律经 netguard；用户指定的 DNS 服务器同样要做私网校验。
func MailDomainCheck(ctx context.Context, g *netguard.Guard, req *MailDomainCheckRequest) (tools.Result, error) {
	if err := req.Validate(); err != nil {
		return tools.Result{}, err
	}
	if err := requireNetwork(g); err != nil {
		return tools.Result{}, err
	}
	timeout, err := resolveTimeout(req.TimeoutMs, 20000)
	if err != nil {
		return tools.Result{}, err
	}
	domain, err := normalizeHost(req.Domain)
	if err != nil {
		return tools.Result{}, err
	}

	servers := make([]dnsTarget, 0, len(req.Servers))
	for _, srv := range req.Servers {
		// 用户显式指定的服务器：走严格路径，**不得**绕过私网校验。
		servers = append(servers, userDNSTarget(srv))
	}
	if len(servers) == 0 {
		system, sysErr := systemDNSServers()
		if sysErr != nil {
			return tools.Result{}, sysErr
		}
		servers = system
	}
	if len(servers) > maxMailServers {
		servers = servers[:maxMailServers]
	}

	selectors := make([]string, 0, len(req.Selectors))
	for _, selector := range req.Selectors {
		selectors = append(selectors, strings.TrimSpace(selector))
	}

	// 各台服务器**并行**检查：每台内部按查询预算顺序执行。
	reports := make([]MailServerReport, len(servers))
	var wg sync.WaitGroup
	for index, srv := range servers {
		wg.Add(1)
		go func(index int, srv dnsTarget) {
			defer wg.Done()
			reports[index] = runMailServerCheck(ctx, g, srv, domain, selectors, timeout)
		}(index, srv)
	}
	wg.Wait()

	budget := &MailBudget{
		QueryLimit:  mailQueryLimit,
		ServerCount: len(servers),
	}
	for _, report := range reports {
		budget.QueriesUsed += report.Queries
		if report.Queries >= mailQueryLimit {
			budget.Exhausted = true
		}
	}

	return tools.Result{Data: MailDomainCheckResult{
		Domain:      domain,
		Selectors:   selectors,
		PerServer:   reports,
		Consistency: compareMailServers(reports, selectors),
		Budget:      budget,
	}}, nil
}

// mailQueryState 是单次 DNS 查询的结果状态。
//
// 状态区分「确实没有记录」与「查不出来」：前者是**确定的否定**，
// 后者是**无法判定**。两者混为一谈会把 DNS 故障说成「未配置」。
type mailQueryState int

const (
	// mailQueryOK 表示查询成功；应答里可能没有记录。
	mailQueryOK mailQueryState = iota
	// mailQueryNotFound 表示域名不存在（NXDOMAIN）。
	//
	// 这是**确定的否定**：该名字下没有记录。
	mailQueryNotFound
	// mailQueryFailed 表示查询失败（超时、SERVFAIL、连接错误等）。
	//
	// 此时**无法判定**记录是否存在。
	mailQueryFailed
	// mailQueryBudget 表示查询预算用完，请求**未发起**。
	mailQueryBudget
)

// mailQuerier 封装一台 DNS 服务器的查询与预算。
type mailQuerier struct {
	// ctx 是本次请求的上下文。
	ctx context.Context
	// guard 是出网守卫。
	guard *netguard.Guard
	// server 是目标服务器（含来源标记）。
	server dnsTarget
	// timeout 是单次查询超时。
	timeout time.Duration
	// queries 是已发起的查询次数。
	queries int
	// limit 是查询预算。
	limit int
	// exhausted 报告预算是否用完。
	exhausted bool
	// subjectNotFound 报告**主体域名**本身不存在。
	//
	// 只由 querySubject 置位：`_dmarc.`、`sel._domainkey.` 等
	// **子名字**不存在是常态（对应记录没配），不能据此说域名不存在。
	subjectNotFound bool
}

// query 查询一条记录。
//
// 返回记录与查询状态。预算用完时**不再**发起请求。
func (q *mailQuerier) query(host string, qtype uint16, typ string) ([]DNSAnswer, mailQueryState) {
	if q.queries >= q.limit {
		q.exhausted = true
		return nil, mailQueryBudget
	}
	q.queries++
	result := queryOneServer(q.ctx, q.guard, q.server, host, qtype, typ, q.timeout)
	if result.Error != nil {
		if result.Error.rcode == int(dns.RcodeNameError) {
			return nil, mailQueryNotFound
		}
		return nil, mailQueryFailed
	}
	return result.Answers, mailQueryOK
}

// querySubject 查询**主体域名**的记录。
//
// 主体域名返回 NXDOMAIN 说明域名本身不存在，
// 与「子名字不存在」必须区分：后者只说明那条记录没配。
func (q *mailQuerier) querySubject(host string, qtype uint16, typ string) ([]DNSAnswer, mailQueryState) {
	answers, state := q.query(host, qtype, typ)
	if state == mailQueryNotFound {
		q.subjectNotFound = true
	}
	return answers, state
}

// runMailServerCheck 在一台服务器上完成全部检查。
func runMailServerCheck(
	ctx context.Context,
	g *netguard.Guard,
	srv dnsTarget,
	domain string,
	selectors []string,
	timeout time.Duration,
) MailServerReport {
	start := time.Now()
	report := MailServerReport{
		Server:   srv.Addr,
		Proto:    srv.Proto,
		DKIM:     []MailDKIMResult{},
		Findings: []MailFinding{},
	}
	q := &mailQuerier{ctx: ctx, guard: g, server: srv, timeout: timeout, limit: mailQueryLimit}

	report.MX = checkMailMX(q, domain)
	report.SPF = checkMailSPF(q, domain)
	report.DMARC = checkMailDMARC(q, domain)
	for _, selector := range selectors {
		report.DKIM = append(report.DKIM, checkMailDKIM(q, domain, selector))
	}

	// 域名本身不存在时，各检查项都会落到「未配置」；
	// 这里补一条服务端级结论，避免把域名写错误读成「什么都没配」。
	if q.subjectNotFound {
		report.Findings = append(report.Findings, MailFinding{
			Code:     "domain-not-found",
			Severity: mailSeverityError,
			Target:   domain,
		})
	}

	report.Queries = q.queries
	report.LatencyMs = time.Since(start).Milliseconds()
	if q.exhausted {
		report.Error = &DNSServerError{
			Code:    "DNS_ERROR",
			Message: "query budget exhausted",
		}
	}
	return report
}

// checkMailMX 检查 MX 记录。
func checkMailMX(q *mailQuerier, domain string) *MailMXResult {
	result := &MailMXResult{
		Status:   mailStatusMissing,
		Records:  []MailMXRecord{},
		Findings: []MailFinding{},
	}
	answers, state := q.querySubject(domain, dns.TypeMX, "MX")
	if state == mailQueryBudget || state == mailQueryFailed {
		// 查不出来不等于没有记录：结论只能是「无法判定」。
		result.Status = mailStatusUnknown
		result.Findings = append(result.Findings, MailFinding{
			Code:     "mx-unknown",
			Severity: mailSeverityWarn,
		})
		return result
	}
	records := parseMailMXRecords(answers)
	result.Records = records
	if len(records) == 0 {
		result.Status = mailStatusMissing
		result.Findings = append(result.Findings, MailFinding{
			Code:     "mx-missing",
			Severity: mailSeverityWarn,
		})
		return result
	}
	result.Status = mailStatusOK
	// null MX（RFC 7505）：唯一的 MX 指向根域且优先级为 0。
	if len(records) == 1 && records[0].Host == "." && records[0].Priority == 0 {
		result.NullMX = true
		result.Findings = append(result.Findings, MailFinding{
			Code:     "mx-null",
			Severity: mailSeverityInfo,
		})
		return result
	}
	worst := records[0].Priority
	for _, record := range records {
		if record.Priority < worst {
			worst = record.Priority
		}
	}
	if worst > 10 {
		result.Findings = append(result.Findings, MailFinding{
			Code:     "mx-low-preference",
			Severity: mailSeverityWarn,
		})
	}
	return result
}

// checkMailSPF 检查 SPF 记录。
//
// include 目标只展开**一层**：更深的嵌套需要额外查询，
// 且容易超出查询预算，因此只提示不展开。
func checkMailSPF(q *mailQuerier, domain string) *MailSPFResult {
	result := &MailSPFResult{
		Status:      mailStatusMissing,
		Mechanisms:  []string{},
		Includes:    []string{},
		LookupLimit: spfLookupLimit,
		Findings:    []MailFinding{},
	}
	answers, state := q.querySubject(domain, dns.TypeTXT, "TXT")
	if state == mailQueryBudget || state == mailQueryFailed {
		result.Status = mailStatusUnknown
		result.Findings = append(result.Findings, MailFinding{
			Code:     "spf-unknown",
			Severity: mailSeverityWarn,
		})
		return result
	}
	records := filterMailTXT(answers, "v=spf1")
	if len(records) == 0 {
		result.Status = mailStatusMissing
		result.Findings = append(result.Findings, MailFinding{
			Code:     "spf-missing",
			Severity: mailSeverityError,
		})
		return result
	}
	if len(records) > 1 {
		result.Findings = append(result.Findings, MailFinding{
			Code:     "spf-multiple",
			Severity: mailSeverityError,
		})
	}
	result.Record = records[0]
	result.Status = mailStatusOK

	parsed, parseErr := parseMailSPF(records[0])
	if parseErr != nil {
		result.Findings = append(result.Findings, MailFinding{
			Code:     "spf-invalid",
			Severity: mailSeverityError,
		})
		return result
	}
	result.Mechanisms = parsed.Mechanisms
	result.Includes = parsed.Includes
	result.Redirect = parsed.Redirect
	result.All = parsed.All
	result.LookupCount = parsed.LookupCount

	switch parsed.All {
	case "-all":
		// 硬失败：符合预期。
	case "~all":
		result.Findings = append(result.Findings, MailFinding{
			Code:     "spf-softfail",
			Severity: mailSeverityWarn,
		})
	case "?all":
		result.Findings = append(result.Findings, MailFinding{
			Code:     "spf-neutral",
			Severity: mailSeverityWarn,
		})
	default:
		result.Findings = append(result.Findings, MailFinding{
			Code:     "spf-no-all",
			Severity: mailSeverityWarn,
		})
	}
	if parsed.LookupCount > spfLookupLimit {
		result.Findings = append(result.Findings, MailFinding{
			Code:     "spf-lookup-limit",
			Severity: mailSeverityWarn,
		})
	}
	if parsed.Redirect != "" {
		result.Findings = append(result.Findings, MailFinding{
			Code:     "spf-redirect",
			Severity: mailSeverityInfo,
			Target:   parsed.Redirect,
		})
	}

	// include 目标只展开一层。
	expanded := 0
	for _, include := range parsed.Includes {
		if expanded >= maxSPFIncludes {
			result.Findings = append(result.Findings, MailFinding{
				Code:     "spf-include-truncated",
				Severity: mailSeverityWarn,
			})
			break
		}
		expanded++
		includeAnswers, includeState := q.query(include, dns.TypeTXT, "TXT")
		if includeState == mailQueryBudget || includeState == mailQueryFailed {
			result.Findings = append(result.Findings, MailFinding{
				Code:     "spf-include-unknown",
				Severity: mailSeverityWarn,
				Target:   include,
			})
			continue
		}
		includeRecords := filterMailTXT(includeAnswers, "v=spf1")
		if len(includeRecords) == 0 {
			result.Findings = append(result.Findings, MailFinding{
				Code:     "spf-include-missing",
				Severity: mailSeverityWarn,
				Target:   include,
			})
			continue
		}
		if _, includeErr := parseMailSPF(includeRecords[0]); includeErr != nil {
			result.Findings = append(result.Findings, MailFinding{
				Code:     "spf-include-invalid",
				Severity: mailSeverityWarn,
				Target:   include,
			})
			continue
		}
		if len(includeRecords) > 1 {
			result.Findings = append(result.Findings, MailFinding{
				Code:     "spf-include-multiple",
				Severity: mailSeverityWarn,
				Target:   include,
			})
		}
	}

	return result
}

// checkMailDMARC 检查 DMARC 记录。
func checkMailDMARC(q *mailQuerier, domain string) *MailDMARCResult {
	result := &MailDMARCResult{
		Status:     mailStatusMissing,
		Alignment:  "relaxed",
		ReportURIs: []string{},
		Findings:   []MailFinding{},
	}
	// `_dmarc.` 是**子名字**：它不存在只说明没配 DMARC 记录，
	// 不代表域名不存在，因此这里用普通 query。
	answers, state := q.query("_dmarc."+domain, dns.TypeTXT, "TXT")
	if state == mailQueryBudget || state == mailQueryFailed {
		result.Status = mailStatusUnknown
		result.Findings = append(result.Findings, MailFinding{
			Code:     "dmarc-unknown",
			Severity: mailSeverityWarn,
		})
		return result
	}
	records := filterMailTXT(answers, "v=DMARC1")
	if len(records) == 0 {
		result.Status = mailStatusMissing
		result.Findings = append(result.Findings, MailFinding{
			Code:     "dmarc-missing",
			Severity: mailSeverityError,
		})
		return result
	}
	if len(records) > 1 {
		result.Findings = append(result.Findings, MailFinding{
			Code:     "dmarc-multiple",
			Severity: mailSeverityError,
		})
	}
	result.Record = records[0]
	result.Status = mailStatusOK

	parsed, parseErr := parseMailDMARC(records[0])
	if parseErr != nil {
		result.Findings = append(result.Findings, MailFinding{
			Code:     "dmarc-invalid",
			Severity: mailSeverityError,
		})
		return result
	}
	result.Policy = parsed.Policy
	result.SubdomainPolicy = parsed.SubdomainPolicy
	result.Pct = parsed.Pct
	result.ReportURIs = parsed.ReportURIs
	result.Alignment = parsed.Alignment

	switch parsed.Policy {
	case "reject":
		result.Findings = append(result.Findings, MailFinding{
			Code:     "dmarc-policy-reject",
			Severity: mailSeverityInfo,
		})
	case "quarantine":
		result.Findings = append(result.Findings, MailFinding{
			Code:     "dmarc-policy-quarantine",
			Severity: mailSeverityInfo,
		})
	default:
		result.Findings = append(result.Findings, MailFinding{
			Code:     "dmarc-policy-none",
			Severity: mailSeverityWarn,
		})
	}
	if len(parsed.ReportURIs) == 0 {
		result.Findings = append(result.Findings, MailFinding{
			Code:     "dmarc-no-report",
			Severity: mailSeverityWarn,
		})
	}
	if parsed.SubdomainPolicy == "" {
		result.Findings = append(result.Findings, MailFinding{
			Code:     "dmarc-no-subdomain-policy",
			Severity: mailSeverityInfo,
		})
	}
	if parsed.Pct > 0 && parsed.Pct < 100 {
		result.Findings = append(result.Findings, MailFinding{
			Code:     "dmarc-partial-pct",
			Severity: mailSeverityInfo,
		})
	}
	// 对齐要求要结合**实际发信域**与 DKIM 域判断，本工具拿不到这些信息。
	result.Findings = append(result.Findings, MailFinding{
		Code:     "dmarc-alignment-unverifiable",
		Severity: mailSeverityInfo,
	})

	return result
}

// checkMailDKIM 检查单个 selector 的 DKIM 记录。
func checkMailDKIM(q *mailQuerier, domain, selector string) MailDKIMResult {
	result := MailDKIMResult{
		Selector: selector,
		Status:   mailStatusMissing,
		Hashes:   []string{},
		Findings: []MailFinding{},
	}
	// `sel._domainkey.` 是**子名字**：它不存在只说明该 selector 没配记录。
	answers, state := q.query(selector+"._domainkey."+domain, dns.TypeTXT, "TXT")
	if state == mailQueryBudget || state == mailQueryFailed {
		result.Status = mailStatusUnknown
		result.Findings = append(result.Findings, MailFinding{
			Code:     "dkim-unknown",
			Severity: mailSeverityWarn,
			Target:   selector,
		})
		return result
	}
	records := filterMailTXT(answers, "v=DKIM1")
	if len(records) == 0 {
		result.Status = mailStatusMissing
		result.Findings = append(result.Findings, MailFinding{
			Code:     "dkim-missing",
			Severity: mailSeverityError,
			Target:   selector,
		})
		return result
	}
	result.Record = records[0]
	result.Status = mailStatusOK

	parsed, parseErr := parseMailDKIM(records[0])
	if parseErr != nil {
		result.Findings = append(result.Findings, MailFinding{
			Code:     "dkim-invalid",
			Severity: mailSeverityError,
			Target:   selector,
		})
		return result
	}
	result.KeyType = parsed.KeyType
	result.Hashes = parsed.Hashes
	result.Revoked = parsed.PublicKey == ""
	if result.Revoked {
		result.Findings = append(result.Findings, MailFinding{
			Code:     "dkim-key-revoked",
			Severity: mailSeverityError,
			Target:   selector,
		})
		return result
	}

	bits, keyErr := mailDKIMKeyBits(parsed.KeyType, parsed.PublicKey)
	if keyErr != nil {
		result.Findings = append(result.Findings, MailFinding{
			Code:     "dkim-key-unparsable",
			Severity: mailSeverityWarn,
			Target:   selector,
		})
	} else {
		result.KeyBits = bits
		if parsed.KeyType == "rsa" && bits > 0 && bits < dkimMinRSABits {
			result.Findings = append(result.Findings, MailFinding{
				Code:     "dkim-key-weak",
				Severity: mailSeverityWarn,
				Target:   selector,
			})
		}
	}
	if parsed.KeyType != "rsa" && parsed.KeyType != "ed25519" {
		result.Findings = append(result.Findings, MailFinding{
			Code:     "dkim-key-type",
			Severity: mailSeverityWarn,
			Target:   selector,
		})
	}
	for _, hash := range parsed.Hashes {
		if strings.EqualFold(hash, "sha1") {
			result.Findings = append(result.Findings, MailFinding{
				Code:     "dkim-hash-weak",
				Severity: mailSeverityWarn,
				Target:   selector,
			})
		}
	}

	return result
}

// compareMailServers 比较各台服务器的结论。
func compareMailServers(reports []MailServerReport, selectors []string) *MailConsistency {
	out := &MailConsistency{
		Status: mailConsistent,
		Fields: []string{},
		Notes:  []string{},
	}
	usable := make([]MailServerReport, 0, len(reports))
	for _, report := range reports {
		if report.Error != nil {
			continue
		}
		usable = append(usable, report)
	}
	if len(usable) < 2 {
		out.Status = mailNotApplicable
		out.Notes = append(out.Notes, "comparable-servers-too-few")
		return out
	}

	base := usable[0]
	differs := map[string]bool{}
	for _, report := range usable[1:] {
		if mailMXSignature(base) != mailMXSignature(report) {
			differs["mx"] = true
		}
		if mailSPFSignature(base) != mailSPFSignature(report) {
			differs["spf"] = true
		}
		if mailDMARCSignature(base) != mailDMARCSignature(report) {
			differs["dmarc"] = true
		}
		for _, selector := range selectors {
			if mailDKIMSignature(base, selector) != mailDKIMSignature(report, selector) {
				differs["dkim:"+selector] = true
			}
		}
	}
	for field := range differs {
		out.Fields = append(out.Fields, field)
	}
	sort.Strings(out.Fields)
	if len(out.Fields) > 0 {
		out.Status = mailDifferent
	}
	return out
}

// mailMXSignature 给出 MX 结论的对比签名。
func mailMXSignature(report MailServerReport) string {
	if report.MX == nil {
		return ""
	}
	parts := make([]string, 0, len(report.MX.Records))
	for _, record := range report.MX.Records {
		parts = append(parts, record.Host)
	}
	sort.Strings(parts)
	return report.MX.Status + "|" + strings.Join(parts, ",")
}

// mailSPFSignature 给出 SPF 结论的对比签名。
func mailSPFSignature(report MailServerReport) string {
	if report.SPF == nil {
		return ""
	}
	return report.SPF.Status + "|" + report.SPF.Record
}

// mailDMARCSignature 给出 DMARC 结论的对比签名。
func mailDMARCSignature(report MailServerReport) string {
	if report.DMARC == nil {
		return ""
	}
	return report.DMARC.Status + "|" + report.DMARC.Record
}

// mailDKIMSignature 给出某个 selector 的 DKIM 结论对比签名。
func mailDKIMSignature(report MailServerReport, selector string) string {
	for _, item := range report.DKIM {
		if item.Selector == selector {
			return item.Status + "|" + item.Record
		}
	}
	return ""
}

// filterMailTXT 从 TXT 记录里挑出指定前缀的记录。
func filterMailTXT(answers []DNSAnswer, prefix string) []string {
	out := []string{}
	for _, answer := range answers {
		value := strings.TrimSpace(answer.Value)
		if strings.HasPrefix(strings.ToLower(value), strings.ToLower(prefix)) {
			out = append(out, value)
		}
	}
	return out
}

// parseMailMXRecords 解析 MX 记录。
func parseMailMXRecords(answers []DNSAnswer) []MailMXRecord {
	out := []MailMXRecord{}
	for _, answer := range answers {
		parts := strings.SplitN(strings.TrimSpace(answer.Value), " ", 2)
		if len(parts) != 2 {
			continue
		}
		priority, err := strconv.Atoi(parts[0])
		if err != nil {
			continue
		}
		out = append(out, MailMXRecord{Priority: priority, Host: parts[1]})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Priority != out[j].Priority {
			return out[i].Priority < out[j].Priority
		}
		return out[i].Host < out[j].Host
	})
	return out
}

// mailSPFParsed 是 SPF 记录的解析结果。
type mailSPFParsed struct {
	// Mechanisms 是机制列表（不含限定符）。
	Mechanisms []string
	// Includes 是 include 目标。
	Includes []string
	// Redirect 是 redirect 目标。
	Redirect string
	// All 是 all 机制前的限定符。
	All string
	// LookupCount 是会触发 DNS 查询的机制数。
	LookupCount int
}

// parseMailSPF 解析 SPF 记录。
//
// 只做**语法**解析：记录能否真正生效还取决于 DNS 的解析结果。
func parseMailSPF(record string) (mailSPFParsed, error) {
	out := mailSPFParsed{Mechanisms: []string{}, Includes: []string{}}
	fields := strings.Fields(record)
	if len(fields) == 0 || !strings.EqualFold(fields[0], "v=spf1") {
		return out, errInvalidMailSPF
	}
	for _, field := range fields[1:] {
		term := field
		qualifier := "+"
		if len(term) > 0 {
			switch term[0] {
			case '+', '-', '~', '?':
				qualifier = string(term[0])
				term = term[1:]
			}
		}
		if term == "" {
			continue
		}
		// `redirect=` 与 `exp=` 是**修饰符**而不是机制：
		// 它们用 `=` 而不是 `:` 分隔，必须在切分前识别。
		if name, value, isModifier := strings.Cut(term, "="); isModifier {
			switch strings.ToLower(name) {
			case "redirect":
				out.Redirect = strings.ToLower(value)
				out.LookupCount++
				out.Mechanisms = append(out.Mechanisms, qualifier+"redirect")
				continue
			case "exp":
				out.Mechanisms = append(out.Mechanisms, qualifier+"exp")
				continue
			}
			return out, errInvalidMailSPF
		}
		mechanism, argument, _ := strings.Cut(term, ":")
		mechanism = strings.ToLower(mechanism)
		switch mechanism {
		case "all":
			out.All = qualifier
		case "include":
			if argument == "" {
				return out, errInvalidMailSPF
			}
			out.Includes = append(out.Includes, strings.ToLower(argument))
			out.LookupCount++
		case "a", "mx", "ptr", "exists":
			out.LookupCount++
		case "ip4", "ip6":
			if argument == "" {
				return out, errInvalidMailSPF
			}
		default:
			return out, errInvalidMailSPF
		}
		out.Mechanisms = append(out.Mechanisms, qualifier+mechanism)
	}
	if out.All == "" {
		// 缺 all 机制不是语法错误，交由结论层提示。
		out.All = ""
	}
	return out, nil
}

// errInvalidMailSPF 表示 SPF 记录语法非法。
var errInvalidMailSPF = errors.New("invalid spf record")

// errInvalidMailDMARC 表示 DMARC 记录语法非法。
var errInvalidMailDMARC = errors.New("invalid dmarc record")

// errInvalidMailDKIM 表示 DKIM 记录语法非法。
var errInvalidMailDKIM = errors.New("invalid dkim record")

// mailDMARCParsed 是 DMARC 记录的解析结果。
type mailDMARCParsed struct {
	// Policy 是 p 标签。
	Policy string
	// SubdomainPolicy 是 sp 标签。
	SubdomainPolicy string
	// Pct 是 pct 标签。
	Pct int
	// Alignment 是 adkim / aspf 要求的对齐方式。
	Alignment string
	// ReportURIs 是 rua 里的报告地址。
	ReportURIs []string
}

// parseMailDMARC 解析 DMARC 记录。
func parseMailDMARC(record string) (mailDMARCParsed, error) {
	out := mailDMARCParsed{Pct: 100, Alignment: "relaxed", ReportURIs: []string{}}
	tags := parseMailTags(record)
	if !strings.EqualFold(tags["v"], "DMARC1") {
		return out, errInvalidMailDMARC
	}
	policy := strings.ToLower(tags["p"])
	switch policy {
	case "none", "quarantine", "reject":
	default:
		return out, errInvalidMailDMARC
	}
	out.Policy = policy
	out.SubdomainPolicy = strings.ToLower(tags["sp"])
	if out.SubdomainPolicy != "" {
		switch out.SubdomainPolicy {
		case "none", "quarantine", "reject":
		default:
			return out, errInvalidMailDMARC
		}
	}
	if pct, ok := tags["pct"]; ok {
		value, err := strconv.Atoi(pct)
		if err != nil || value < 0 || value > 100 {
			return out, errInvalidMailDMARC
		}
		out.Pct = value
	}
	// 对齐方式：adkim 与 aspf 必须一致，不一致时取更严格的一方。
	adkim := strings.ToLower(tags["adkim"])
	aspf := strings.ToLower(tags["aspf"])
	if adkim == "" {
		adkim = "r"
	}
	if aspf == "" {
		aspf = "r"
	}
	switch {
	case adkim == "s" || aspf == "s":
		out.Alignment = "strict"
	default:
		out.Alignment = "relaxed"
	}
	for _, uri := range strings.Split(tags["rua"], ",") {
		uri = strings.TrimSpace(uri)
		if uri != "" {
			out.ReportURIs = append(out.ReportURIs, uri)
		}
	}
	return out, nil
}

// mailDKIMParsed 是 DKIM 记录的解析结果。
type mailDKIMParsed struct {
	// KeyType 是公钥类型。
	KeyType string
	// PublicKey 是 base64 公钥。
	PublicKey string
	// Hashes 是 h 标签里的哈希算法。
	Hashes []string
}

// parseMailDKIM 解析 DKIM 记录。
func parseMailDKIM(record string) (mailDKIMParsed, error) {
	out := mailDKIMParsed{KeyType: "rsa", Hashes: []string{}}
	tags := parseMailTags(record)
	if !strings.EqualFold(tags["v"], "DKIM1") {
		return out, errInvalidMailDKIM
	}
	if keyType := strings.ToLower(tags["k"]); keyType != "" {
		out.KeyType = keyType
	}
	out.PublicKey = strings.Join(strings.Fields(tags["p"]), "")
	if len(out.PublicKey) > maxDKIMKeyBytes {
		return out, errInvalidMailDKIM
	}
	for _, hash := range strings.Split(tags["h"], ":") {
		hash = strings.TrimSpace(hash)
		if hash != "" {
			out.Hashes = append(out.Hashes, strings.ToLower(hash))
		}
	}
	return out, nil
}

// parseMailTags 解析 `标签=值;` 形式的记录。
func parseMailTags(record string) map[string]string {
	tags := map[string]string{}
	for _, part := range strings.Split(record, ";") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		name, value, found := strings.Cut(part, "=")
		if !found {
			continue
		}
		tags[strings.TrimSpace(name)] = strings.TrimSpace(value)
	}
	return tags
}

// mailDKIMKeyBits 推断 DKIM 公钥的位数。
//
// 只做**结构解析**（encoding/asn1），不涉及任何密钥运算。
func mailDKIMKeyBits(keyType, publicKey string) (int, error) {
	if publicKey == "" {
		return 0, errInvalidMailDKIM
	}
	der, err := codecsvc.Decode(publicKey, codecsvc.EncodingBase64)
	if err != nil {
		return 0, err
	}
	var spki dkimSubjectPublicKeyInfo
	if _, err := asn1.Unmarshal(der, &spki); err != nil {
		return 0, err
	}
	switch keyType {
	case "ed25519":
		return len(spki.PublicKey.Bytes) * 8, nil
	default:
		var pub dkimRSAPublicKey
		if _, err := asn1.Unmarshal(spki.PublicKey.Bytes, &pub); err != nil {
			return 0, err
		}
		return mailBigIntBits(pub.Modulus.Bytes), nil
	}
}

// dkimSubjectPublicKeyInfo 是 DKIM 公钥（SubjectPublicKeyInfo）的最小结构。
type dkimSubjectPublicKeyInfo struct {
	// Algorithm 是算法标识；本工具只解析结构，不使用它。
	Algorithm asn1.RawValue
	// PublicKey 是公钥位串。
	PublicKey asn1.BitString
}

// dkimRSAPublicKey 是 RSA 公钥的最小结构。
type dkimRSAPublicKey struct {
	// Modulus 是模数。
	Modulus asn1.RawValue
	// Exponent 是指数；本工具只解析结构，不使用它。
	Exponent asn1.RawValue
}

// mailBigIntBits 计算大整数的二进制位数。
func mailBigIntBits(b []byte) int {
	if len(b) == 0 {
		return 0
	}
	index := 0
	for index < len(b)-1 && b[index] == 0 {
		index++
	}
	bits := (len(b) - index - 1) * 8
	for value := b[index]; value > 0; value >>= 1 {
		bits++
	}
	return bits
}
