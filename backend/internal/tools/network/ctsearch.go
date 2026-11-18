package network

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/blue-cloud-net/Toolbit/backend/internal/netguard"
	"github.com/blue-cloud-net/Toolbit/backend/internal/toolerr"
	"github.com/blue-cloud-net/Toolbit/backend/internal/tools"
)

// CT 匹配方式。
const (
	// CTMatchExact 是精确匹配：证书名必须等于查询域名。
	CTMatchExact = "exact"
	// CTMatchContains 是包含匹配：证书名包含查询域名。
	CTMatchContains = "contains"
	// CTMatchWildcard 是子域通配：只匹配子域。
	CTMatchWildcard = "wildcard"
)

// CTMatchTypes 返回受支持的匹配方式（顺序稳定）。
func CTMatchTypes() []string {
	return []string{CTMatchExact, CTMatchContains, CTMatchWildcard}
}

// ctSearchEndpoint 是 CT 日志查询服务。
//
// 主机**固定**：用户只提供域名，不提供 URL，
// 因此不存在把请求指向内网的路径（SSRF）。
//
// 变量而非常量：测试需要指向本地服务器。
var ctSearchEndpoint = "https://crt.sh/"

// CT 查询的边界。
const (
	// maxCTResponseBytes 是上游响应体的字节上限。
	//
	// CT 查询的结果可能非常大（热门域名有几十万条），
	// 必须限制读取量，否则一次请求就能吃光内存。
	maxCTResponseBytes = 8 << 20
	// defaultCTLimit 是默认返回条数。
	defaultCTLimit = 20
	// maxCTLimit 是最大返回条数。
	maxCTLimit = 100
)

// CTSearchRequest 是 ct-search 工具的请求。
type CTSearchRequest struct {
	// Domain 是要查询的域名。
	Domain string `json:"domain"`
	// MatchType 是匹配方式；默认 exact。
	MatchType string `json:"matchType"`
	// Limit 是返回条数；默认 20（1–100）。
	Limit int `json:"limit"`
	// TimeoutMs 是超时。
	TimeoutMs int `json:"timeoutMs"`
}

// CTEntry 是一条 CT 日志记录。
type CTEntry struct {
	// ID 是上游的记录编号。
	ID int64 `json:"id"`
	// IssuerName 是签发 CA 名称。
	IssuerName string `json:"issuerName"`
	// CommonName 是证书的 CN。
	CommonName string `json:"commonName"`
	// NameValue 是证书的全部名称（SAN 展开）。
	NameValue string `json:"nameValue"`
	// NotBefore 是证书生效时间。
	NotBefore string `json:"notBefore"`
	// NotAfter 是证书失效时间。
	NotAfter string `json:"notAfter"`
	// EntryTimestamp 是日志写入时间。
	EntryTimestamp string `json:"entryTimestamp"`
}

// CTSearchResult 是 ct-search 工具的响应。
type CTSearchResult struct {
	// Domain 是被查询的域名。
	Domain string `json:"domain"`
	// MatchType 是实际使用的匹配方式。
	MatchType string `json:"matchType"`
	// Count 是返回的条目数。
	Count int `json:"count"`
	// TotalCount 是上游返回的条目总数（可能大于 Count）。
	TotalCount int `json:"totalCount"`
	// Truncated 为真表示结果被条数上限截断。
	Truncated bool `json:"truncated"`
	// Entries 是证书条目。
	Entries []CTEntry `json:"entries"`
	// IssuerNames 是出现过的签发 CA（去重后按字典序）。
	IssuerNames []string `json:"issuerNames"`
	// EarliestNotBefore 是最早的生效时间。
	EarliestNotBefore string `json:"earliestNotBefore"`
	// LatestNotAfter 是最晚的失效时间。
	LatestNotAfter string `json:"latestNotAfter"`
}

// Validate 做字段级校验。
func (r *CTSearchRequest) Validate() error {
	if strings.TrimSpace(r.Domain) == "" {
		return tools.MissingField("domain")
	}
	if _, err := normalizeHost(r.Domain); err != nil {
		return err
	}
	matchType := r.MatchType
	if matchType == "" {
		matchType = CTMatchExact
	}
	if !containsString(CTMatchTypes(), matchType) {
		return tools.InvalidField("matchType", CTMatchTypes(), matchType)
	}
	if r.Limit == 0 {
		r.Limit = defaultCTLimit
	}
	if r.Limit < 1 || r.Limit > maxCTLimit {
		return tools.InvalidField("limit", []int{1, maxCTLimit}, r.Limit)
	}
	if r.TimeoutMs < 0 || r.TimeoutMs > maxTimeoutMs {
		return tools.InvalidField("timeoutMs", []int{0, maxTimeoutMs}, r.TimeoutMs)
	}
	return nil
}

// CTSearch 查询证书透明度日志。
//
// 出网经 **netguard** 守卫：固定主机 crt.sh + 固定端口 443，
// 用户输入只影响查询参数。
func CTSearch(ctx context.Context, g *netguard.Guard, req *CTSearchRequest) (tools.Result, error) {
	if err := req.Validate(); err != nil {
		return tools.Result{}, err
	}
	if err := requireNetwork(g); err != nil {
		return tools.Result{}, err
	}
	timeout, err := resolveTimeout(req.TimeoutMs, defaultTimeoutMs)
	if err != nil {
		return tools.Result{}, err
	}

	domain := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(req.Domain), "."))
	query := ctQuery(domain, req.MatchType)

	raw, err := fetchCT(ctx, g, query, timeout)
	if err != nil {
		return tools.Result{}, err
	}

	records, err := decodeCTRecords(raw)
	if err != nil {
		return tools.Result{}, err
	}

	result := buildCTResult(domain, req.MatchType, records, req.Limit)
	return tools.Result{Data: result}, nil
}

// ctQuery 生成上游查询参数。
//
// 上游的 `q` 参数默认是**子串**匹配：
//   - 精确匹配仍用同样的 q，再在本地按名字过滤；
//   - 通配用 `%.` 前缀（上游的子域通配语法）。
func ctQuery(domain, matchType string) string {
	if matchType == CTMatchWildcard {
		return "%." + domain
	}
	return domain
}

// fetchCT 拉取上游响应。
func fetchCT(ctx context.Context, g *netguard.Guard, query string, timeout time.Duration) ([]byte, error) {
	endpoint, err := url.Parse(ctSearchEndpoint)
	if err != nil {
		return nil, toolerr.New(toolerr.CodeInternalError)
	}
	params := url.Values{}
	params.Set("q", query)
	params.Set("output", "json")
	endpoint.RawQuery = params.Encode()

	client := g.HTTPClient(netguard.HTTPOptions{Timeout: timeout})
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return nil, toolerr.New(toolerr.CodeInternalError)
	}
	httpReq.Header.Set("Accept", "application/json")
	httpReq.Header.Set("User-Agent", "Toolbit/ct-search")

	resp, err := client.Do(httpReq)
	if err != nil {
		return nil, mapNetError(err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return nil, toolerr.Newf(toolerr.CodeUpstreamError, map[string]any{
			"status": resp.StatusCode,
		})
	}

	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxCTResponseBytes))
	if err != nil {
		return nil, mapNetError(err)
	}
	return raw, nil
}

// ctRawRecord 是上游返回的原始记录。
//
// 只声明需要的字段：上游字段更多，忽略即可。
type ctRawRecord struct {
	ID             int64  `json:"id"`
	IssuerName     string `json:"issuer_name"`
	CommonName     string `json:"common_name"`
	NameValue      string `json:"name_value"`
	NotBefore      string `json:"not_before"`
	NotAfter       string `json:"not_after"`
	EntryTimestamp string `json:"entry_timestamp"`
}

// decodeCTRecords 解析上游响应。
func decodeCTRecords(raw []byte) ([]ctRawRecord, error) {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" {
		return []ctRawRecord{}, nil
	}
	var records []ctRawRecord
	if err := json.Unmarshal([]byte(trimmed), &records); err != nil {
		// 上游偶尔返回 HTML 错误页：给出可解释的错误而不是内部错误。
		return nil, toolerr.Newf(toolerr.CodeUpstreamError, map[string]any{
			"reason": "unexpected response format",
		})
	}
	return records, nil
}

// buildCTResult 组装响应。
func buildCTResult(domain, matchType string, records []ctRawRecord, limit int) CTSearchResult {
	entries := []CTEntry{}
	issuers := map[string]bool{}
	issuerNames := []string{}
	earliest := ""
	latest := ""
	matched := 0

	for _, record := range records {
		if !ctNameMatches(record, domain, matchType) {
			continue
		}
		matched++
		if issuer := strings.TrimSpace(record.IssuerName); issuer != "" && !issuers[issuer] {
			issuers[issuer] = true
			issuerNames = append(issuerNames, issuer)
		}
		if earliest == "" || record.NotBefore < earliest {
			earliest = record.NotBefore
		}
		if record.NotAfter > latest {
			latest = record.NotAfter
		}
		if len(entries) >= limit {
			continue
		}
		//nolint:staticcheck // S1016：ctRawRecord 与 CTEntry 的 JSON 标签不同（上游是 snake_case），无法直接转换。
		entries = append(entries, CTEntry{
			ID:             record.ID,
			IssuerName:     record.IssuerName,
			CommonName:     record.CommonName,
			NameValue:      record.NameValue,
			NotBefore:      record.NotBefore,
			NotAfter:       record.NotAfter,
			EntryTimestamp: record.EntryTimestamp,
		})
	}

	sort.Strings(issuerNames)

	return CTSearchResult{
		Domain:            domain,
		MatchType:         matchType,
		Count:             len(entries),
		TotalCount:        matched,
		Truncated:         matched > len(entries),
		Entries:           entries,
		IssuerNames:       issuerNames,
		EarliestNotBefore: earliest,
		LatestNotAfter:    latest,
	}
}

// ctNameMatches 判断记录是否符合匹配方式。
func ctNameMatches(record ctRawRecord, domain, matchType string) bool {
	switch matchType {
	case CTMatchExact:
		return ctNamesEqual(record.CommonName, domain) ||
			ctNamesEqual(record.NameValue, domain)
	case CTMatchWildcard:
		return ctNamesContain(record.NameValue, domain) ||
			ctNamesEqual(record.CommonName, domain)
	default:
		return ctNamesContain(record.NameValue, domain) ||
			ctNamesContain(record.CommonName, domain)
	}
}

// ctNamesEqual 按 DNS 域名规则比较两个名字（忽略大小写与末尾点）。
func ctNamesEqual(left, right string) bool {
	return strings.EqualFold(strings.TrimSuffix(strings.TrimSpace(left), "."),
		strings.TrimSuffix(strings.TrimSpace(right), "."))
}

// ctNamesContain 判断名字里是否包含查询域名（按标签边界）。
//
// 包含匹配不能只看子串：`notexample.com` 不应匹配 `example.com`。
func ctNamesContain(name, domain string) bool {
	items := strings.Split(strings.TrimSuffix(strings.TrimSpace(name), "."), "\n")
	for _, item := range items {
		candidate := strings.TrimSpace(item)
		if candidate == "" {
			continue
		}
		if ctNamesEqual(candidate, domain) {
			return true
		}
		if strings.HasSuffix(strings.ToLower(candidate), "."+strings.ToLower(domain)) {
			return true
		}
	}
	return false
}
