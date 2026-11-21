package api

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/blue-cloud-net/Toolbit/backend/internal/tools/pki"
)

// csrPresetsEnvelope 是预设端点响应的信封。
type csrPresetsEnvelope struct {
	Data csrPresetsData `json:"data"`
}

// csrPresetsData 是预设端点响应数据。
type csrPresetsData struct {
	Presets []pki.CSRPreset `json:"presets"`
}

// TestCSRPresetsEndpoint 断言预设端点返回可用数据。
func TestCSRPresetsEndpoint(t *testing.T) {
	h := newTestServer(t)
	rec := get(t, h, "/api/v1/tools/csr-gen/presets")

	if rec.Code != http.StatusOK {
		t.Fatalf("状态码 = %d，期望 200；body=%s", rec.Code, rec.Body.String())
	}
	if cc := rec.Header().Get("Cache-Control"); cc != "public, max-age=60" {
		t.Errorf("Cache-Control = %q", cc)
	}
	if rec.Header().Get("ETag") == "" {
		t.Error("缺少 ETag")
	}

	var env csrPresetsEnvelope
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("解析响应失败：%v", err)
	}
	if len(env.Data.Presets) != len(pki.CSRPresets()) {
		t.Fatalf("预设数 = %d，期望 %d", len(env.Data.Presets), len(pki.CSRPresets()))
	}

	ids := map[string]bool{}
	for _, preset := range env.Data.Presets {
		ids[preset.ID] = true
		if len(preset.KeyUsage) == 0 {
			t.Errorf("预设 %q 缺少默认密钥用途", preset.ID)
		}
	}
	for _, want := range []string{"server", "client", "email", "code-signing", "ca", "intermediate-ca"} {
		if !ids[want] {
			t.Errorf("缺少预设 %q", want)
		}
	}
}

// TestCSRPresetsEndpointRejectsOtherSlug 断言预设端点只服务 csr-gen。
func TestCSRPresetsEndpointRejectsOtherSlug(t *testing.T) {
	h := newTestServer(t)
	rec := get(t, h, "/api/v1/tools/csr-parse/presets")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("状态码 = %d，期望 404；body=%s", rec.Code, rec.Body.String())
	}
}
