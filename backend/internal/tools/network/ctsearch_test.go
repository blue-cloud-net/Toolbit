package network

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"testing"

	"github.com/blue-cloud-net/Toolbit/backend/internal/netguard"
	"github.com/blue-cloud-net/Toolbit/backend/internal/toolerr"
)

// ctFixture 是上游返回的样例记录。
const ctFixture = `[
  {"id":1,"issuer_name":"Test CA","common_name":"example.com",
   "name_value":"example.com","not_before":"2024-01-01T00:00:00",
   "not_after":"2025-01-01T00:00:00","entry_timestamp":"2024-01-01T00:00:00"},
  {"id":2,"issuer_name":"Test CA","common_name":"www.example.com",
   "name_value":"www.example.com","not_before":"2023-06-01T00:00:00",
   "not_after":"2024-06-01T00:00:00","entry_timestamp":"2023-06-01T00:00:00"},
  {"id":3,"issuer_name":"Other CA","common_name":"notexample.com",
   "name_value":"notexample.com","not_before":"2022-01-01T00:00:00",
   "not_after":"2023-01-01T00:00:00","entry_timestamp":"2022-01-01T00:00:00"}
]`

// newCTServer 构造本地的 CT 上游替身。
func newCTServer(t *testing.T, body string, status int) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(server.Close)
	return server
}

// ctGuard 构造只放行本地测试服务器的出网守卫。
func ctGuard(t *testing.T, server *httptest.Server) *netguard.Guard {
	t.Helper()
	host, port := splitHostPort(t, server.URL)
	return netguard.New(netguard.Config{
		Enabled:    true,
		Allowlist:  []string{host},
		ExtraPorts: []int{port},
	})
}

// TestCTSearchReturnsEntries 覆盖「启用工具有真实可执行后端」：
// 查询成功并返回条目。
func TestCTSearchReturnsEntries(t *testing.T) {
	server := newCTServer(t, ctFixture, http.StatusOK)
	guard := ctGuard(t, server)

	original := ctSearchEndpoint
	ctSearchEndpoint = server.URL + "/"
	defer func() { ctSearchEndpoint = original }()

	result, err := CTSearch(context.Background(), guard, &CTSearchRequest{
		Domain:    "example.com",
		MatchType: CTMatchContains,
		Limit:     10,
	})
	if err != nil {
		t.Fatalf("CT 查询失败：%v", err)
	}
	data := result.Data.(CTSearchResult)
	if data.Count != 2 {
		t.Errorf("条目数 = %d，期望 2（notexample.com 不应匹配）", data.Count)
	}
	if len(data.IssuerNames) != 1 {
		t.Errorf("签发 CA 数 = %d，期望 1（匹配的两条都出自 Test CA）", len(data.IssuerNames))
	}
	if data.EarliestNotBefore != "2023-06-01T00:00:00" {
		t.Errorf("最早生效时间 = %q", data.EarliestNotBefore)
	}
}

// TestCTSearchExactMatch 覆盖精确匹配。
func TestCTSearchExactMatch(t *testing.T) {
	server := newCTServer(t, ctFixture, http.StatusOK)
	guard := ctGuard(t, server)

	original := ctSearchEndpoint
	ctSearchEndpoint = server.URL + "/"
	defer func() { ctSearchEndpoint = original }()

	result, err := CTSearch(context.Background(), guard, &CTSearchRequest{
		Domain:    "example.com",
		MatchType: CTMatchExact,
		Limit:     10,
	})
	if err != nil {
		t.Fatalf("CT 查询失败：%v", err)
	}
	data := result.Data.(CTSearchResult)
	if data.Count != 1 {
		t.Errorf("精确匹配的条目数 = %d，期望 1", data.Count)
	}
}

// TestCTSearchLimitTruncates 覆盖条数上限与截断标记。
func TestCTSearchLimitTruncates(t *testing.T) {
	server := newCTServer(t, ctFixture, http.StatusOK)
	guard := ctGuard(t, server)

	original := ctSearchEndpoint
	ctSearchEndpoint = server.URL + "/"
	defer func() { ctSearchEndpoint = original }()

	result, err := CTSearch(context.Background(), guard, &CTSearchRequest{
		Domain:    "example.com",
		MatchType: CTMatchContains,
		Limit:     1,
	})
	if err != nil {
		t.Fatalf("CT 查询失败：%v", err)
	}
	data := result.Data.(CTSearchResult)
	if data.Count != 1 {
		t.Errorf("返回条目数 = %d，期望 1", data.Count)
	}
	if !data.Truncated {
		t.Error("被截断时应标记 Truncated")
	}
	if data.TotalCount != 2 {
		t.Errorf("匹配总数 = %d，期望 2", data.TotalCount)
	}
}

// TestCTSearchUpstreamError 覆盖失败路径：上游返回非 200 时给出可解释错误。
func TestCTSearchUpstreamError(t *testing.T) {
	server := newCTServer(t, "boom", http.StatusInternalServerError)
	guard := ctGuard(t, server)

	original := ctSearchEndpoint
	ctSearchEndpoint = server.URL + "/"
	defer func() { ctSearchEndpoint = original }()

	_, err := CTSearch(context.Background(), guard, &CTSearchRequest{
		Domain: "example.com",
	})
	if err == nil {
		t.Fatal("上游异常时应报错")
	}
	toolErr, ok := err.(*toolerr.Error)
	if !ok {
		t.Fatalf("期望 *toolerr.Error，实际 %T", err)
	}
	if toolErr.Code != toolerr.CodeUpstreamError {
		t.Errorf("错误码 = %s，期望 %s", toolErr.Code, toolerr.CodeUpstreamError)
	}
}

// TestCTSearchRejectsBadInput 覆盖失败路径：非法域名与匹配方式被拒绝。
func TestCTSearchRejectsBadInput(t *testing.T) {
	if _, err := CTSearch(context.Background(), nil, &CTSearchRequest{
		Domain: "example.com:443",
	}); err == nil {
		t.Error("带端口的域名应被拒绝")
	}
	if _, err := CTSearch(context.Background(), nil, &CTSearchRequest{
		Domain:    "example.com",
		MatchType: "nope",
	}); err == nil {
		t.Error("未知匹配方式应被拒绝")
	}
	if _, err := CTSearch(context.Background(), nil, &CTSearchRequest{
		Domain: "example.com",
		Limit:  1000,
	}); err == nil {
		t.Error("超限的 limit 应被拒绝")
	}
}

// splitHostPort 拆出 URL 的主机与端口。
func splitHostPort(t *testing.T, rawURL string) (string, int) {
	t.Helper()
	parsed, err := url.Parse(rawURL)
	if err != nil {
		t.Fatalf("解析 URL 失败：%v", err)
	}
	port, err := strconv.Atoi(parsed.Port())
	if err != nil {
		t.Fatalf("解析端口失败：%v", err)
	}
	return parsed.Hostname(), port
}
