package api

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/blue-cloud-net/Toolbit/backend/internal/catalog"
	"github.com/blue-cloud-net/Toolbit/backend/internal/config"
	"github.com/blue-cloud-net/Toolbit/backend/internal/stats"
	"github.com/blue-cloud-net/Toolbit/backend/internal/tools"
	"github.com/blue-cloud-net/Toolbit/backend/internal/toolset"
)

// newStatsServer 构造一个**开启统计**的测试服务器。
//
// statsToken 为空表示不注册 `overview` 端点。
func newStatsServer(t *testing.T, statsToken string) (http.Handler, *stats.Store) {
	t.Helper()

	snap, err := catalog.LoadEmbedded()
	if err != nil {
		t.Fatalf("加载目录失败: %v", err)
	}

	store, err := stats.Open(filepath.Join(t.TempDir(), "stats.db"), stats.Options{RandomBytes: func(n int) ([]byte, error) { return make([]byte, n), nil }})
	if err != nil {
		t.Fatalf("打开统计库失败: %v", err)
	}
	t.Cleanup(func() { _ = store.Close() })

	cfg := &config.Config{
		Addr:             config.DefaultAddr,
		WebRoot:          config.DefaultWebRoot,
		DBPath:           filepath.Join(t.TempDir(), "stats.db"),
		LogLevel:         "error",
		LogFormat:        "text",
		RateLimitEnabled: false,
		StatsEnabled:     true,
		NetworkEnabled:   true,
		StatsToken:       statsToken,
		RequestTimeout:   config.DefaultRequestTimeout,
		MaxBodyBytes:     1 << 20,
		ShutdownTimeout:  config.DefaultShutdownTimeout,
	}

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	srv := New(Options{
		Config:      cfg,
		Logger:      logger,
		Catalog:     snap,
		Tools:       tools.NewRegistry(toolset.Definitions(nil, nil)),
		Stats:       store,
		StatsWriter: stats.NewWriter(store, logger),
	})
	return srv.Handler(), store
}

// getJSON 发起 GET 请求并返回状态码与响应体。
func getJSON(t *testing.T, h http.Handler, path string, headers map[string]string) (int, map[string]any) {
	t.Helper()
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, path, nil)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	var body map[string]any
	if rec.Body.Len() > 0 {
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("解析响应失败（%s）: %v", rec.Body.String(), err)
		}
	}
	return rec.Code, body
}

// TestStatsSummaryReturnsZeroWhenStatsDisabled 验证统计关闭时摘要返回零值而非错误。
func TestStatsSummaryReturnsZeroWhenStatsDisabled(t *testing.T) {
	h := newTestServer(t)

	code, body := getJSON(t, h, "/api/v1/stats/summary", nil)
	if code != http.StatusOK {
		t.Fatalf("状态码 = %d，期望 200", code)
	}
	data, ok := body["data"].(map[string]any)
	if !ok {
		t.Fatalf("响应缺少 data 段: %v", body)
	}
	if v, _ := data["todayCalls"].(float64); v != 0 {
		t.Errorf("todayCalls = %v，期望 0", v)
	}
	if v, _ := data["totalCalls"].(float64); v != 0 {
		t.Errorf("totalCalls = %v，期望 0", v)
	}
	// 工具数与分类数取自 catalog，统计关闭时仍应有值。
	if v, _ := data["tools"].(float64); v <= 0 {
		t.Errorf("tools = %v，期望大于 0", v)
	}
}

// TestStatsSummaryWithStatsEnabled 验证开启统计时摘要返回工具数与分类数。
func TestStatsSummaryWithStatsEnabled(t *testing.T) {
	h, _ := newStatsServer(t, "")

	code, body := getJSON(t, h, "/api/v1/stats/summary", nil)
	if code != http.StatusOK {
		t.Fatalf("状态码 = %d，期望 200", code)
	}
	data, ok := body["data"].(map[string]any)
	if !ok {
		t.Fatalf("响应缺少 data 段: %v", body)
	}
	if v, _ := data["tools"].(float64); v != 108 {
		t.Errorf("tools = %v，期望 108", v)
	}
	if v, _ := data["categories"].(float64); v != 11 {
		t.Errorf("categories = %v，期望 11", v)
	}
}

// TestStatsTrendFillsEmptyBuckets 验证趋势序列连续，缺失的时间段填 0。
func TestStatsTrendFillsEmptyBuckets(t *testing.T) {
	h, _ := newStatsServer(t, "")

	code, body := getJSON(t, h, "/api/v1/stats/trend?range=24h", nil)
	if code != http.StatusOK {
		t.Fatalf("状态码 = %d，期望 200", code)
	}
	data, ok := body["data"].(map[string]any)
	if !ok {
		t.Fatalf("响应缺少 data 段: %v", body)
	}
	points, ok := data["points"].([]any)
	if !ok {
		t.Fatalf("响应缺少 points 段: %v", data)
	}
	if len(points) != 24 {
		t.Errorf("24h 趋势点数 = %d，期望 24", len(points))
	}
	if rng, _ := data["range"].(string); rng != "24h" {
		t.Errorf("range = %q，期望 24h", rng)
	}

	// 30 天趋势同样是 30 个点。
	_, body = getJSON(t, h, "/api/v1/stats/trend?range=30d", nil)
	data, _ = body["data"].(map[string]any)
	points, _ = data["points"].([]any)
	if len(points) != 30 {
		t.Errorf("30d 趋势点数 = %d，期望 30", len(points))
	}
}

// TestStatsTrendInvalidRangeFallsBack 验证非法区间回退到缺省值。
func TestStatsTrendInvalidRangeFallsBack(t *testing.T) {
	h, _ := newStatsServer(t, "")

	_, body := getJSON(t, h, "/api/v1/stats/trend?range=bogus", nil)
	data, _ := body["data"].(map[string]any)
	if rng, _ := data["range"].(string); rng != "24h" {
		t.Errorf("非法 range 应回退到 24h，实际 %q", rng)
	}
}

// TestStatsPopularClampsParameters 验证参数越界回退到边界值。
func TestStatsPopularClampsParameters(t *testing.T) {
	h, _ := newStatsServer(t, "")

	// days 上限 90、limit 上限 50。
	_, body := getJSON(t, h, "/api/v1/stats/popular?days=9999&limit=9999", nil)
	data, _ := body["data"].(map[string]any)
	if v, _ := data["days"].(float64); v != 90 {
		t.Errorf("days = %v，期望回退到上限 90", v)
	}

	// days 下限 1、limit 下限 1。
	_, body = getJSON(t, h, "/api/v1/stats/popular?days=0&limit=0", nil)
	data, _ = body["data"].(map[string]any)
	if v, _ := data["days"].(float64); v != 1 {
		t.Errorf("days = %v，期望回退到下限 1", v)
	}

	// 非法值回退到缺省值。
	_, body = getJSON(t, h, "/api/v1/stats/popular?days=abc", nil)
	data, _ = body["data"].(map[string]any)
	if v, _ := data["days"].(float64); v != 7 {
		t.Errorf("days = %v，期望回退到缺省值 7", v)
	}
}

// TestStatsOverviewNotRegisteredWithoutToken 验证未配置 Token 时端点不存在。
func TestStatsOverviewNotRegisteredWithoutToken(t *testing.T) {
	h, _ := newStatsServer(t, "")

	code, _ := getJSON(t, h, "/api/v1/stats/overview", nil)
	if code != http.StatusNotFound {
		t.Errorf("状态码 = %d，期望 404（端点未注册）", code)
	}
}

// TestStatsOverviewRequiresToken 验证 overview 的鉴权行为。
func TestStatsOverviewRequiresToken(t *testing.T) {
	h, _ := newStatsServer(t, "secret-token")

	// 缺失 Token。
	code, body := getJSON(t, h, "/api/v1/stats/overview", nil)
	if code != http.StatusUnauthorized {
		t.Errorf("缺失 Token 状态码 = %d，期望 401", code)
	}
	assertErrorCode(t, body, "STATS_UNAUTHORIZED")

	// 错误 Token。
	code, body = getJSON(t, h, "/api/v1/stats/overview", map[string]string{
		StatsTokenHeader: "wrong-token",
	})
	if code != http.StatusUnauthorized {
		t.Errorf("错误 Token 状态码 = %d，期望 401", code)
	}
	assertErrorCode(t, body, "STATS_UNAUTHORIZED")

	// 正确 Token。
	code, _ = getJSON(t, h, "/api/v1/stats/overview", map[string]string{
		StatsTokenHeader: "secret-token",
	})
	if code != http.StatusOK {
		t.Errorf("正确 Token 状态码 = %d，期望 200", code)
	}
}

// TestStatsOverviewSetsNoStore 验证详情端点不写缓存。
func TestStatsOverviewSetsNoStore(t *testing.T) {
	h, _ := newStatsServer(t, "secret-token")

	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/api/v1/stats/overview", nil)
	req.Header.Set(StatsTokenHeader, "secret-token")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if got := rec.Header().Get("Cache-Control"); got != "no-store" {
		t.Errorf("Cache-Control = %q，期望 no-store", got)
	}
}

// TestStatsPublicEndpointsAreCacheable 验证公开端点的缓存头。
func TestStatsPublicEndpointsAreCacheable(t *testing.T) {
	h, _ := newStatsServer(t, "")

	cases := map[string]string{
		"/api/v1/stats/summary": "public, max-age=15",
		"/api/v1/stats/trend":   "public, max-age=15",
		"/api/v1/stats/popular": "public, max-age=300",
	}
	for path, want := range cases {
		req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if got := rec.Header().Get("Cache-Control"); got != want {
			t.Errorf("%s 的 Cache-Control = %q，期望 %q", path, got, want)
		}
	}
}

// assertErrorCode 断言错误信封中的错误码。
func assertErrorCode(t *testing.T, body map[string]any, want string) {
	t.Helper()
	errObj, ok := body["error"].(map[string]any)
	if !ok {
		t.Fatalf("响应缺少 error 段: %v", body)
	}
	if got, _ := errObj["code"].(string); got != want {
		t.Errorf("错误码 = %q，期望 %q", got, want)
	}
}

// TestStatsTokenCompare 验证 Token 的常数时间比较。
func TestStatsTokenCompare(t *testing.T) {
	if statsTokenMatches("", "secret") {
		t.Error("空 Token 不应通过")
	}
	if statsTokenMatches("secret", "") {
		t.Error("期望为空时不应通过")
	}
	if !statsTokenMatches("secret", "secret") {
		t.Error("相同 Token 应通过")
	}
	if statsTokenMatches("secret", "secreT") {
		t.Error("不同 Token 不应通过")
	}
}

// TestLiveWindowIsObserved 验证工具调用会更新实时窗口。
func TestLiveWindowIsObserved(t *testing.T) {
	h, _ := newStatsServer(t, "")

	// 发起一次工具调用。
	req := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/api/v1/tools/base64", nil)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(VisitorHeader, "visitor-abc")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	_, body := getJSON(t, h, "/api/v1/stats/summary", nil)
	data, _ := body["data"].(map[string]any)
	if v, _ := data["liveVisitors"].(float64); v < 1 {
		t.Errorf("liveVisitors = %v，期望至少 1", v)
	}
}

// TestStatsDisabledDoesNotWrite 验证统计关闭时不写库。
func TestStatsDisabledDoesNotWrite(t *testing.T) {
	h := newTestServer(t)

	req := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/api/v1/tools/base64", nil)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	_, body := getJSON(t, h, "/api/v1/stats/summary", nil)
	data, _ := body["data"].(map[string]any)
	if v, _ := data["totalCalls"].(float64); v != 0 {
		t.Errorf("统计关闭时 totalCalls = %v，期望 0", v)
	}
}
