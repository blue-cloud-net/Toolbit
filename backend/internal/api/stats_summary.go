package api

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/blue-cloud-net/Toolbit/backend/internal/httpx"
	"github.com/blue-cloud-net/Toolbit/backend/internal/toolerr"
)

// 统计端点的缓存指令。
//
// 统计是**聚合**数据，短时缓存既降低数据库压力又不会明显过期。
// `overview` 是受保护的明细端点，**不**缓存。
const (
	statsSummaryCache = "public, max-age=15"
	statsTrendCache   = "public, max-age=15"
	statsPopularCache = "public, max-age=300"
)

// 统计端点的参数边界。
const (
	statsMinDays  = 1
	statsMaxDays  = 90
	statsMinLimit = 1
	statsMaxLimit = 50
)

// SummaryResponse 是公开统计摘要。
type SummaryResponse struct {
	// LiveVisitors 是实时在线的独立访客数（2 分钟窗口）。
	LiveVisitors int64 `json:"liveVisitors"`
	// TodayCalls 是今日调用次数。
	TodayCalls int64 `json:"todayCalls"`
	// TodayVisitors 是今日独立访客数。
	TodayVisitors int64 `json:"todayVisitors"`
	// TotalCalls 是累计调用次数。
	TotalCalls int64 `json:"totalCalls"`
	// TotalVisitors 是累计独立访客数。
	TotalVisitors int64 `json:"totalVisitors"`
	// Tools 是 catalog 中已启用的工具数。
	Tools int `json:"tools"`
	// Categories 是 catalog 中的分类数。
	Categories int `json:"categories"`
}

// handleStatsSummary 返回公开的统计摘要。
//
// 统计**未启用**时返回全零值，**不**返回错误：
// 页面据此显示「暂无数据」而不是报错。
func (s *Server) handleStatsSummary(c *gin.Context) {
	ctx := c.Request.Context()
	resp := SummaryResponse{}

	if s.statsEnabled() {
		today := s.now().UTC().Format("2006-01-02")

		calls, err := s.stats.DailyCalls(ctx, s.now().UTC().AddDate(0, 0, -1))
		if err != nil {
			s.failStats(c, err)
			return
		}
		resp.TodayCalls = calls[today]

		visitors, err := s.stats.DailyVisitors(ctx, s.now().UTC().AddDate(0, 0, -1))
		if err != nil {
			s.failStats(c, err)
			return
		}
		resp.TodayVisitors = visitors[today]

		total, err := s.stats.TotalCalls(ctx, statsMaxDays)
		if err != nil {
			s.failStats(c, err)
			return
		}
		resp.TotalCalls = total

		unique, err := s.stats.UniqueVisitors(ctx, statsMaxDays)
		if err != nil {
			s.failStats(c, err)
			return
		}
		resp.TotalVisitors = unique

		resp.LiveVisitors = int64(s.live.Count())
	}

	// 工具数与分类数取自 catalog 快照，不查统计库。
	snap := s.currentCatalog()
	if snap != nil && snap.Catalog != nil {
		resp.Tools = len(snap.Catalog.EnabledTools())
		resp.Categories = len(snap.Catalog.Categories)
	}

	c.Header("Cache-Control", statsSummaryCache)
	httpx.Success(c, resp, httpx.NewMeta())
}

// statsEnabled 判断统计是否可用。
//
// 统计库不存在（统计关闭）时返回 false。
func (s *Server) statsEnabled() bool {
	return s.stats != nil && s.cfg.StatsEnabled
}

// failStats 写出统计端点的内部错误。
//
// 统计查询的失败都是服务端问题（数据库不可用等），
// 统一映射为 INTERNAL_ERROR；错误**原文**不进入响应。
func (s *Server) failStats(c *gin.Context, err error) {
	s.logger.Error("统计查询失败", "error", err.Error())
	s.fail(c, s.now(), toolerr.Wrap(toolerr.CodeInternalError, err))
}

// intQuery 读取整数查询参数。
//
// 参数缺失或非法时返回默认值，**不**报错：
// 统计端点的参数越界应回退默认值，避免前端抖动。
func intQuery(c *gin.Context, name string, def, min, max int) int {
	raw := c.Query(name)
	if raw == "" {
		return def
	}
	n, err := strconv.Atoi(raw)
	if err != nil {
		return def
	}
	if n < min {
		return min
	}
	if n > max {
		return max
	}
	return n
}
