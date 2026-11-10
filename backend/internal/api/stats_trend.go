package api

import (
	"github.com/gin-gonic/gin"

	"github.com/blue-cloud-net/Toolbit/backend/internal/httpx"
)

// 趋势区间标识。
const (
	statsRange24h = "24h"
	statsRange30d = "30d"
)

// TrendResponse 是统计趋势。
type TrendResponse struct {
	// Range 是区间标识：`24h` 或 `30d`。
	Range string `json:"range"`
	// Points 是趋势点。
	//
	// `24h` 按小时分桶，`30d` 按天分桶。
	// 序列**连续**：没有数据的时间段也返回（计数为 0）。
	Points []TrendPoint `json:"points"`
}

// TrendPoint 是趋势序列上的一个点。
type TrendPoint struct {
	// Label 是时间标签（小时点为 `2026-11-10T15:00:00Z`，天点为 `2026-11-10`）。
	Label string `json:"label"`
	// Calls 是调用次数。
	Calls int64 `json:"calls"`
	// Visitors 是独立访客数（仅天粒度有值）。
	Visitors int64 `json:"visitors"`
}

// handleStatsTrend 返回调用与访客的时间趋势。
//
// `range` 参数取值 `24h`（近 24 小时，按小时）或 `30d`（近 30 天，按天）；
// 缺省为 `24h`，非法值回退到缺省值。
//
// 统计**未启用**时返回空序列，**不**返回错误。
func (s *Server) handleStatsTrend(c *gin.Context) {
	ctx := c.Request.Context()
	rangeKey := c.Query("range")
	if rangeKey != statsRange30d {
		rangeKey = statsRange24h
	}

	resp := TrendResponse{Range: rangeKey, Points: []TrendPoint{}}

	if s.statsEnabled() {
		switch rangeKey {
		case statsRange30d:
			series, err := s.stats.DailySeries(ctx, 30)
			if err != nil {
				s.failStats(c, err)
				return
			}
			for _, d := range series {
				resp.Points = append(resp.Points, TrendPoint{
					Label:    d.Day,
					Calls:    d.Calls,
					Visitors: d.Visitors,
				})
			}
		default:
			series, err := s.stats.HourlySeries(ctx, 24)
			if err != nil {
				s.failStats(c, err)
				return
			}
			for _, h := range series {
				resp.Points = append(resp.Points, TrendPoint{
					Label: h.Hour,
					Calls: h.Calls,
				})
			}
		}
	}

	c.Header("Cache-Control", statsTrendCache)
	httpx.Success(c, resp, httpx.NewMeta())
}
