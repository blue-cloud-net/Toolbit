package api

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/blue-cloud-net/Toolbit/backend/internal/httpx"
	"github.com/blue-cloud-net/Toolbit/backend/internal/toolerr"
	"github.com/blue-cloud-net/Toolbit/backend/internal/tools/pki"
)

// csrPresetsSlug 是提供 CSR 预设目录的工具。
const csrPresetsSlug = "csr-gen"

// CSRPresetsResponse 是 CSR 预设目录的响应数据。
type CSRPresetsResponse struct {
	// Presets 是全部预设（顺序稳定）。
	Presets []pki.CSRPreset `json:"presets"`
	// Digests 是签名摘要的取值目录。
	Digests pki.CSRDigestCatalog `json:"digests"`
}

// handleCSRPresets 返回 CSR 用途预设目录。
//
// 预设是**只读**的静态数据：不含用户数据，可缓存，
// 因此与工具目录端点一样使用 ETag 与 Cache-Control。
func (s *Server) handleCSRPresets(c *gin.Context) {
	start := time.Now()

	if c.Request.Method != http.MethodGet && c.Request.Method != http.MethodHead {
		httpx.Fail(c, methodNotAllowed(c.Request.Method))
		return
	}

	slug := c.Param("slug")
	if slug != csrPresetsSlug {
		s.fail(c, start, toolerr.Newf(toolerr.CodeToolNotFound, map[string]any{"slug": slug}))
		return
	}

	// 已禁用的工具不提供任何端点（与工具执行端点一致）。
	if tool, ok := s.currentCatalog().Catalog.Tool(slug); ok && !tool.Enabled {
		s.fail(c, start, toolerr.Newf(toolerr.CodeToolDisabled, map[string]any{"slug": slug}))
		return
	}

	resp := buildCSRPresetsResponse()
	etag := csrPresetsETag(resp)

	if match := c.GetHeader("If-None-Match"); match != "" && etagMatches(match, etag) {
		c.Header("ETag", etag)
		c.Header("Cache-Control", "public, max-age=60")
		c.Status(http.StatusNotModified)
		return
	}

	c.Header("ETag", etag)
	c.Header("Cache-Control", "public, max-age=60")
	httpx.Success(c, resp, httpx.Meta{
		DurationMs: 0,
		Warnings:   []toolerr.Warning{},
	})
}

// buildCSRPresetsResponse 把预设常量转换为响应 DTO。
func buildCSRPresetsResponse() CSRPresetsResponse {
	return CSRPresetsResponse{
		Presets: pki.CSRPresets(),
		Digests: pki.CSRDigests(),
	}
}

// csrPresetsETag 计算预设目录内容哈希。
func csrPresetsETag(resp CSRPresetsResponse) string {
	raw, err := json.Marshal(resp)
	if err != nil {
		return `""`
	}
	sum := sha256.Sum256(raw)
	return `"` + hex.EncodeToString(sum[:]) + `"`
}
