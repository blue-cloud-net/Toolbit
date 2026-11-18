package api

import (
	"context"
	"mime"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/blue-cloud-net/Toolbit/backend/internal/cryptosvc"
	"github.com/blue-cloud-net/Toolbit/backend/internal/httpx"
	"github.com/blue-cloud-net/Toolbit/backend/internal/stats"
	"github.com/blue-cloud-net/Toolbit/backend/internal/toolerr"
	"github.com/blue-cloud-net/Toolbit/backend/internal/tools"
)

// streamOnlySlugs 是**只提供流式端点**的工具。
//
// 这些工具不提供 `POST /api/v1/tools/{slug}`：对它们发 POST
// 返回 405（方法不允许），流式端点是 `GET /api/v1/tools/{slug}/stream`。
//
// 这不是**配置项**——它描述的是工具的**实现形态**，
// 与工具注册表一样属于代码事实，因此写在代码里而不在 catalog 里。
var streamOnlySlugs = map[string]bool{
	"ssl-check": true,
}

// clientOnlySlugs 是**纯前端**的工具：后端没有对应端点。
//
// 对它们发 POST 按「不存在」处理（404 TOOL_NOT_FOUND）。
//
// 同上：这是实现形态，不是配置项。
var clientOnlySlugs = map[string]bool{
	"websocket-test": true,
}

// handleTool 是工具执行端点。
//
// 校验顺序严格按 docs/api/README.md §8，命中第一个失败即返回：
//
//  1. 路由与工具存在性 → TOOL_NOT_FOUND / TOOL_DISABLED
//  2. 本版是否已实现 → NOT_IMPLEMENTED
//  3. HTTP 方法 → METHOD_NOT_ALLOWED
//  4. Content-Type → UNSUPPORTED_MEDIA_TYPE（按工具实现能力分流）
//  5. 跨站请求 → CROSS_ORIGIN_BLOCKED（中间件）
//  6. 限流 → RATE_LIMITED（中间件）
//  7. 请求体大小 → TOO_LARGE
//  8. 语法解码 → INVALID_JSON / INVALID_FIELD
//  9. 字段语义 → INVALID_FIELD / MISSING_FIELD
//  10. 跨字段一致性 → KEY_MISMATCH 等
//  11. 算法相关 → UNSUPPORTED_ALGORITHM / KEY_SIZE_MISMATCH
func (s *Server) handleTool(c *gin.Context) {
	start := time.Now()
	slug := c.Param("slug")
	httpx.SetSlug(c, slug)

	// 1. 工具存在性与启用状态。
	tool, ok := s.currentCatalog().Catalog.Tool(slug)
	if !ok {
		s.fail(c, start, toolerr.Newf(toolerr.CodeToolNotFound, map[string]any{"slug": slug}))
		return
	}
	if !tool.Enabled {
		s.fail(c, start, toolerr.Newf(toolerr.CodeToolDisabled, map[string]any{"slug": slug}))
		return
	}

	// 1b. 按实现形态分流：纯前端工具没有后端端点；流式工具只有 /stream。
	if clientOnlySlugs[slug] {
		// 纯前端工具：后端不存在该端点，按「不存在」处理。
		s.fail(c, start, toolerr.Newf(toolerr.CodeToolNotFound, map[string]any{"slug": slug}))
		return
	}
	if streamOnlySlugs[slug] {
		s.fail(c, start, toolerr.Newf(toolerr.CodeMethodNotAllowed, map[string]any{
			"method":  c.Request.Method,
			"allowed": http.MethodGet,
		}))
		return
	}

	// 2. 本版是否已实现该工具。
	def, ok := s.tools.Lookup(slug)
	if !ok {
		s.fail(c, start, toolerr.Newf(toolerr.CodeNotImplemented, map[string]any{"slug": slug}))
		return
	}

	// 3. HTTP 方法。
	if c.Request.Method != http.MethodPost {
		s.fail(c, start, toolerr.Newf(toolerr.CodeMethodNotAllowed, map[string]any{
			"method":  c.Request.Method,
			"allowed": http.MethodPost,
		}))
		return
	}

	// 4. Content-Type：按工具**实现能力**分流。
	//
	// 支持 multipart 的工具走独立的通道（表单输入 + 二进制输出），
	// 其余走 JSON 通道。
	if def.SupportsMultipart() {
		s.handleMultipartTool(c, start, tool, def)
		return
	}

	if !hasJSONContentType(c) {
		s.fail(c, start, toolerr.Newf(toolerr.CodeUnsupportedMediaType, map[string]any{
			"contentType": c.GetHeader("Content-Type"),
			"supported":   []string{"application/json"},
		}))
		return
	}

	// 7. 请求体上限。
	httpx.LimitBody(c, tool.MaxBodyBytes)

	// 7b. 字节计数器：分块传输时 ContentLength 是 -1，
	// 实测读取字节数才是可靠口径。
	httpx.CountBody(c)

	// 8. 语法解码。
	req := def.NewRequest()
	if err := tools.DecodeJSON(c.Request, req); err != nil {
		s.fail(c, start, tools.Normalize(err))
		return
	}

	// 9 + 10. 字段语义与跨字段一致性。
	if err := tools.Validate(req); err != nil {
		s.fail(c, start, tools.Normalize(err))
		return
	}

	// 11. 执行工具，施加工具级超时。
	ctx, cancel := context.WithTimeout(c.Request.Context(), time.Duration(tool.TimeoutMs)*time.Millisecond)
	defer cancel()

	// 密码学句柄作用域：每个请求一个 Session，请求结束即释放。
	//
	// Session 通过 ctx 传给 handler（见 cryptosvc.FromContext），
	// 因此**不**改变 tools.Handler 的签名。
	sess := cryptosvc.NewSession(ctx)
	defer sess.Close()

	result, err := def.Handle(sess.Context(), req)

	// 释放句柄必须在写响应**之前**完成：释放过程可能产生告警。
	s.logOrphans(slug, sess)
	if closeErr := sess.Close(); closeErr != nil {
		s.logger.Warn("密码学句柄释放失败", "slug", slug, "error", closeErr.Error())
	}

	if err != nil {
		s.failWith(c, start, tools.Normalize(err), sess.Warnings())
		return
	}

	meta := httpx.MetaOf(c)
	meta.DurationMs = time.Since(start).Milliseconds()
	meta.InputBytes = httpx.RequestBytes(c)
	// outputBytes 是**业务数据**的字节数（不含信封）。
	//
	// 不能用 c.Writer.Size()：响应**还没写出**，那时它是 -1；
	// 而信封里含 meta 本身，响应总长在写出前无法得知。
	meta.OutputBytes = httpx.PayloadSize(result.Data)
	meta.Warnings = mergeWarnings(result.Warnings, sess.Warnings())
	httpx.SetMeta(c, meta)

	httpx.Success(c, result.Data, meta)

	// 统计在**写完响应之后**记录：此时 c.Writer.Size() 才是真实写出字节数。
	s.record(c, slug, http.StatusOK, "", time.Since(start))
}

// mergeWarnings 合并工具自身与 Session 累积的警告。
//
// 重复的警告码只保留一条，避免响应里出现重复提示。
func mergeWarnings(lists ...[]toolerr.Warning) []toolerr.Warning {
	seen := make(map[toolerr.WarningCode]bool)
	out := make([]toolerr.Warning, 0, 8)
	for _, list := range lists {
		for _, w := range list {
			if w.Code == "" || seen[w.Code] {
				continue
			}
			seen[w.Code] = true
			out = append(out, w)
		}
	}
	return out
}

// logOrphans 记录「请求已超时但底层运算仍在跑」的重操作。
//
// 只记录 slug、操作名与耗时，**不**记录任何输入。
func (s *Server) logOrphans(slug string, sess *cryptosvc.Session) {
	for _, o := range sess.Orphans() {
		s.logger.Warn("密码学操作在请求超时后继续运行",
			"slug", slug,
			"operation", o.Operation,
			"durationMs", o.DurationMs,
		)
	}
}

// fail 写出失败信封并记录统计事件。
func (s *Server) fail(c *gin.Context, start time.Time, err *toolerr.Error) {
	s.failWith(c, start, err, nil)
}

// failWith 写出失败信封，并附带警告。
func (s *Server) failWith(c *gin.Context, start time.Time, err *toolerr.Error, warnings []toolerr.Warning) {
	httpx.SetErrorCode(c, string(err.Code))
	meta := httpx.MetaOf(c)
	meta.DurationMs = time.Since(start).Milliseconds()
	meta.InputBytes = httpx.RequestBytes(c)
	// 错误响应的业务数据为空：outputBytes 记 0。
	meta.OutputBytes = 0
	meta.Warnings = mergeWarnings(meta.Warnings, warnings)
	httpx.SetMeta(c, meta)

	httpx.Failure(c, err, meta)

	// 统计在写完响应之后记录（与成功路径一致）。
	s.record(c, c.Param("slug"), err.HTTPStatus(), string(err.Code), time.Since(start))
}

// record 记录调用事件。
func (s *Server) record(c *gin.Context, slug string, status int, errCode string, duration time.Duration) {
	if s.writer == nil || !s.cfg.StatsEnabled {
		return
	}
	// 爬虫请求**不**计入任何指标：UA 原文既不入库也不入日志。
	if stats.IsCrawler(c.Request.UserAgent()) {
		return
	}
	event := statsEvent(slug, s.categoryOf(slug), status, errCode, duration, c)
	visitor := s.resolveVisitor(c.Request.Context(), c)
	event.VisitorKey = visitor.VisitorKey
	event.IPDayHash = visitor.IPDayHash
	s.writer.Write(event)

	// 实时活跃窗口：优先用访客键，缺失时回退到日盐 IP 哈希。
	// 两者都缺失时无法去重，直接跳过。
	key := visitor.VisitorKey
	if key == "" {
		key = visitor.IPDayHash
	}
	s.live.Observe(key)
}

// hasJSONContentType 判断 Content-Type 是否为 JSON。
//
// 允许 application/json 及其带 charset 参数的变体；
// 空的 Content-Type 视为不支持（客户端必须显式声明）。
func hasJSONContentType(c *gin.Context) bool {
	ct := c.GetHeader("Content-Type")
	if ct == "" {
		return false
	}
	mediaType, _, err := mime.ParseMediaType(ct)
	if err != nil {
		return false
	}
	return strings.EqualFold(mediaType, "application/json")
}

// statsEvent 构造一条统计事件。
//
// 字节数是**实测值**：
//   - ReqBytes 是从请求体实际读取的字节数（分块传输同样准确）；
//   - RespBytes 是实际写出的响应体字节数（**含**信封），
//     因此调用方**必须**在响应写出后再构造事件。
func statsEvent(slug, category string, status int, errCode string, duration time.Duration, c *gin.Context) stats.Event {
	respBytes := int64(0)
	if size := c.Writer.Size(); size > 0 {
		respBytes = int64(size)
	}
	return stats.Event{
		Slug:       slug,
		Category:   category,
		Status:     status,
		OK:         status < http.StatusBadRequest,
		ErrorCode:  errCode,
		DurationMs: duration.Milliseconds(),
		ReqBytes:   httpx.RequestBytes(c),
		RespBytes:  respBytes,
	}
}
