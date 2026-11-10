package api

import (
	"github.com/gin-gonic/gin"

	"github.com/blue-cloud-net/Toolbit/backend/internal/httpx"
)

// PopularResponse 是公开的热门工具聚合。
type PopularResponse struct {
	// Days 是统计窗口天数。
	Days int `json:"days"`
	// TotalCalls 是窗口内的调用总数。
	TotalCalls int64 `json:"totalCalls"`
	// Items 是热门工具条目。
	Items []PopularItem `json:"items"`
}

// PopularItem 是热门工具的聚合条目。
type PopularItem struct {
	// Slug 是工具标识。
	Slug string `json:"slug"`
	// Category 是分类。
	Category string `json:"category"`
	// Calls 是调用次数。
	Calls int64 `json:"calls"`
	// Viewers 是独立访客数。
	Viewers int64 `json:"viewers"`
	// SuccessRate 是成功率（0–1）。
	SuccessRate float64 `json:"successRate"`
}

// handleStatsPopular 返回热门工具排行。
//
// 参数越界**回退**到默认值，不报错：
// `days` 取 1–90（缺省 7），`limit` 取 1–50（缺省 10）。
//
// 统计**未启用**时返回空列表与零总数，**不**返回错误。
func (s *Server) handleStatsPopular(c *gin.Context) {
	ctx := c.Request.Context()
	days := intQuery(c, "days", 7, statsMinDays, statsMaxDays)
	limit := intQuery(c, "limit", 10, statsMinLimit, statsMaxLimit)

	resp := PopularResponse{Days: days, Items: []PopularItem{}}

	if s.statsEnabled() {
		items, err := s.stats.Popular(ctx, days, limit)
		if err != nil {
			s.failStats(c, err)
			return
		}
		total, err := s.stats.TotalCalls(ctx, days)
		if err != nil {
			s.failStats(c, err)
			return
		}
		resp.TotalCalls = total

		for _, it := range items {
			resp.Items = append(resp.Items, PopularItem{
				Slug:        it.Slug,
				Category:    it.Category,
				Calls:       it.Calls,
				Viewers:     it.Viewers,
				SuccessRate: it.SuccessRate,
			})
		}
	}

	c.Header("Cache-Control", statsPopularCache)
	httpx.Success(c, resp, httpx.NewMeta())
}
