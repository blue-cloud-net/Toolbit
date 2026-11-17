package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestMetaOutputBytesMatchesPayload 覆盖「JSON 成功调用在写响应前记录输出
// 字节数」：信封里的 outputBytes 必须是**业务数据**的真实字节数，
// 不能是未写响应时的 -1。
func TestMetaOutputBytesMatchesPayload(t *testing.T) {
	h := newTestServer(t)
	const body = `{"operation":"encode","input":{"data":"Hello","encoding":"utf8"}}`

	rec := postJSON(t, h, "/api/v1/tools/base64", body)
	if rec.Code != http.StatusOK {
		t.Fatalf("状态码 = %d，期望 200", rec.Code)
	}
	env := decode(t, rec)

	if env.Meta.OutputBytes < 0 {
		t.Errorf("outputBytes = %d，应为非负值", env.Meta.OutputBytes)
	}
	if env.Meta.InputBytes != int64(len(body)) {
		t.Errorf("inputBytes = %d，期望 %d", env.Meta.InputBytes, len(body))
	}

	// outputBytes 记的是业务数据的字节数（不含信封）。
	var payload any
	if err := json.Unmarshal(env.Data, &payload); err != nil {
		t.Fatalf("data 不是合法 JSON: %v", err)
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("序列化 data 失败: %v", err)
	}
	if env.Meta.OutputBytes != int64(len(raw)) {
		t.Errorf("outputBytes = %d，期望 %d（业务数据字节数）",
			env.Meta.OutputBytes, len(raw))
	}
}

// TestMetaOutputBytesOnError 覆盖错误路径：outputBytes 为 0（错误响应没有
// 业务数据），inputBytes 是真实请求长度。
func TestMetaOutputBytesOnError(t *testing.T) {
	h := newTestServer(t)
	const body = `{"operation":"encode","input":{"data":"!!!not-base64!!!","encoding":"base64"}}`

	rec := postJSON(t, h, "/api/v1/tools/base64", body)
	if rec.Code == http.StatusOK {
		t.Fatal("非法输入应返回错误")
	}
	env := decode(t, rec)

	if env.Meta.OutputBytes != 0 {
		t.Errorf("outputBytes = %d，期望 0（错误响应无业务数据）", env.Meta.OutputBytes)
	}
	if env.Meta.InputBytes != int64(len(body)) {
		t.Errorf("inputBytes = %d，期望 %d", env.Meta.InputBytes, len(body))
	}
}

// TestRequestBytesCountsChunkedBody 覆盖「chunked 输入大小口径」：
// 分块传输时 ContentLength 是 -1，实测读取字节数才是可靠口径。
func TestRequestBytesCountsChunkedBody(t *testing.T) {
	h := newTestServer(t)
	const body = `{"operation":"encode","input":{"data":"Hello","encoding":"utf8"}}`

	req := httptest.NewRequestWithContext(
		context.Background(), http.MethodPost, "/api/v1/tools/base64",
		strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	// 模拟分块传输：长度未知。
	req.ContentLength = -1
	req.TransferEncoding = []string{"chunked"}

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("状态码 = %d，期望 200", rec.Code)
	}
	env := decode(t, rec)
	if env.Meta.InputBytes != int64(len(body)) {
		t.Errorf("inputBytes = %d，期望 %d", env.Meta.InputBytes, len(body))
	}
}
