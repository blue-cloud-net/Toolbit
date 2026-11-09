package api

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/blue-cloud-net/Toolbit/backend/internal/catalog"
	"github.com/blue-cloud-net/Toolbit/backend/internal/httpx"
	"github.com/blue-cloud-net/Toolbit/backend/internal/toolerr"
)

// CatalogResponse 是 GET /api/v1/tools 的响应数据。
type CatalogResponse struct {
	// Version 是目录结构版本。
	Version int `json:"version"`
	// Categories 是全部分类。
	Categories []CategoryResponse `json:"categories"`
	// Tools 是全部工具。
	Tools []ToolResponse `json:"tools"`
}

// CategoryResponse 是分类的展示元信息。
type CategoryResponse struct {
	// Slug 是分类标识。
	Slug string `json:"slug"`
	// Order 是分类内排序。
	Order int `json:"order"`
	// Icon 是图标名。
	Icon string `json:"icon"`
}

// ToolResponse 是工具的展示元信息。
//
// 只包含前端**实际消费**的字段：名称与描述属于前端 i18n 词条
// （`frontend/src/locales/<lang>/toolMeta.json`），不随目录下发；
// `rateClass` 与 `timeoutMs` 是纯服务端参数，也不下发。
type ToolResponse struct {
	// Slug 是工具标识。
	Slug string `json:"slug"`
	// Category 是所属分类。
	Category string `json:"category"`
	// Order 是分类内排序。
	Order int `json:"order"`
	// Enabled 是否启用。
	Enabled bool `json:"enabled"`
	// MaxBodyBytes 是请求体上限。
	MaxBodyBytes int64 `json:"maxBodyBytes"`
	// Sensitive 是否涉及敏感材料。
	Sensitive bool `json:"sensitive"`
	// AutoRun 是否在参数变更后自动触发。
	AutoRun bool `json:"autoRun"`
	// Wide 是否在宽屏下双栏布局。
	Wide bool `json:"wide"`
}

// buildCatalogResponse 把目录转换为响应 DTO。
func buildCatalogResponse(c *catalog.Catalog) CatalogResponse {
	resp := CatalogResponse{
		Version:    c.Version,
		Categories: make([]CategoryResponse, 0, len(c.Categories)),
		Tools:      make([]ToolResponse, 0, len(c.Tools)),
	}
	for _, cat := range c.Categories {
		resp.Categories = append(resp.Categories, CategoryResponse{
			Slug:  cat.Slug,
			Order: cat.Order,
			Icon:  cat.Icon,
		})
	}
	for _, t := range c.Tools {
		resp.Tools = append(resp.Tools, ToolResponse{
			Slug:         t.Slug,
			Category:     t.Category,
			Order:        t.Order,
			Enabled:      t.Enabled,
			MaxBodyBytes: t.MaxBodyBytes,
			Sensitive:    t.Sensitive,
			AutoRun:      t.AutoRun,
			Wide:         t.Wide,
		})
	}
	return resp
}

// handleCatalog 返回工具目录。
//
// 带 ETag（内容哈希），客户端**应当**用 If-None-Match 协商。
//
// 缓存策略按目录来源而定：
//   - 内嵌目录：内容编译进二进制，不可能在运行期变化 → 可缓存；
//   - 外部文件：内容可在运行期被改 → **不缓存**，否则禁用一个工具后
//     入口仍会在客户端缓存里停留到过期为止。
func (s *Server) handleCatalog(c *gin.Context) {
	if c.Request.Method != http.MethodGet && c.Request.Method != http.MethodHead {
		httpx.Fail(c, methodNotAllowed(c.Request.Method))
		return
	}

	snap := s.currentCatalog()
	resp := buildCatalogResponse(snap.Catalog)
	etag := catalogETag(resp)
	cacheControl := catalogCacheControl(snap)

	if match := c.GetHeader("If-None-Match"); match != "" && etagMatches(match, etag) {
		c.Header("ETag", etag)
		c.Header("Cache-Control", cacheControl)
		c.Status(http.StatusNotModified)
		return
	}

	c.Header("ETag", etag)
	c.Header("Cache-Control", cacheControl)
	httpx.Success(c, resp, httpx.Meta{
		DurationMs: 0,
		Warnings:   []toolerr.Warning{},
	})
}

// catalogCacheControl 返回目录响应的缓存指令。
func catalogCacheControl(snap *catalog.Snapshot) string {
	if snap.Source == catalog.SourceFile {
		// 外部文件：内容可变，必须回源校验。
		return "no-cache"
	}
	return "public, max-age=60"
}

// catalogETag 计算目录内容哈希。
func catalogETag(resp CatalogResponse) string {
	sum := sha256.Sum256(catalogBytes(resp))
	return `"` + hex.EncodeToString(sum[:]) + `"`
}

// etagMatches 判断 If-None-Match 是否命中。
func etagMatches(header, etag string) bool {
	for _, candidate := range splitETags(header) {
		if candidate == "*" || candidate == etag {
			return true
		}
	}
	return false
}

// splitETags 拆分 If-None-Match 头。
func splitETags(header string) []string {
	var out []string
	start := 0
	for i := 0; i <= len(header); i++ {
		if i == len(header) || header[i] == ',' {
			tag := trimASCII(header[start:i])
			if tag != "" {
				out = append(out, tag)
			}
			start = i + 1
		}
	}
	return out
}

// trimASCII 去除首尾空白。
func trimASCII(s string) string {
	for len(s) > 0 && (s[0] == ' ' || s[0] == '\t') {
		s = s[1:]
	}
	for len(s) > 0 && (s[len(s)-1] == ' ' || s[len(s)-1] == '\t') {
		s = s[:len(s)-1]
	}
	return s
}

// catalogBytes 返回目录的规范化字节表示，用于计算 ETag。
func catalogBytes(resp CatalogResponse) []byte {
	// 目录内容稳定，用 JSON 序列化即可得到确定的哈希输入。
	b, err := json.Marshal(resp)
	if err != nil {
		return nil
	}
	return b
}
