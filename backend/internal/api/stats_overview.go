package api

import (
	"crypto/subtle"

	"github.com/gin-gonic/gin"

	"github.com/blue-cloud-net/Toolbit/backend/internal/httpx"
	"github.com/blue-cloud-net/Toolbit/backend/internal/stats"
	"github.com/blue-cloud-net/Toolbit/backend/internal/toolerr"
)

// StatsTokenHeader 是统计详情端点的鉴权请求头。
const StatsTokenHeader = "X-Stats-Token"

// OverviewResponse 是统计详情。
type OverviewResponse struct {
	// Days 是统计窗口天数。
	Days int `json:"days"`
	// TotalCalls 是窗口内的调用总数。
	TotalCalls int64 `json:"totalCalls"`
	// ByCategory 是按分类聚合的调用情况。
	ByCategory []stats.CategoryStat `json:"byCategory"`
	// ByDay 是按天的调用情况。
	ByDay []stats.DayStat `json:"byDay"`
	// ByErrorCode 是错误码分布。
	ByErrorCode []stats.ErrorCodeStat `json:"byErrorCode"`
	// ByTool 是按工具聚合的调用情况。
	ByTool []stats.ToolStat `json:"byTool"`
	// Slowest 是平均耗时最长的工具。
	Slowest []SlowTool `json:"slowest"`
}

// SlowTool 是平均耗时最长的工具。
type SlowTool struct {
	// Slug 是工具标识。
	Slug string `json:"slug"`
	// AvgDurationMs 是平均耗时（毫秒）。
	AvgDurationMs int64 `json:"avgDurationMs"`
}

// handleStatsOverview 返回详细的统计信息。
//
// 该端点**必须**配置 `TOOLBIT_STATS_TOKEN` 才会注册：
// 未配置时端点**不存在**（404），而不是「无 Token 也放行」。
//
// Token 通过**常数时间**比较，防止时序侧信道。
func (s *Server) handleStatsOverview(c *gin.Context) {
	// Token 校验失败时直接返回 401，不做任何查询。
	if !s.requireStatsToken(c) {
		return
	}

	ctx := c.Request.Context()
	days := intQuery(c, "days", 30, statsMinDays, statsMaxDays)

	resp := OverviewResponse{
		Days:        days,
		ByCategory:  []stats.CategoryStat{},
		ByDay:       []stats.DayStat{},
		ByErrorCode: []stats.ErrorCodeStat{},
		ByTool:      []stats.ToolStat{},
		Slowest:     []SlowTool{},
	}

	if s.statsEnabled() {
		total, err := s.stats.TotalCalls(ctx, days)
		if err != nil {
			s.failStats(c, err)
			return
		}
		resp.TotalCalls = total

		categories, err := s.stats.ByCategory(ctx, days)
		if err != nil {
			s.failStats(c, err)
			return
		}
		resp.ByCategory = categories

		byDay, err := s.stats.ByDay(ctx, days)
		if err != nil {
			s.failStats(c, err)
			return
		}
		resp.ByDay = byDay

		byError, err := s.stats.ByErrorCode(ctx, days, 20)
		if err != nil {
			s.failStats(c, err)
			return
		}
		resp.ByErrorCode = byError

		byTool, err := s.stats.ByTool(ctx, days)
		if err != nil {
			s.failStats(c, err)
			return
		}
		resp.ByTool = byTool

		resp.Slowest = slowestTools(byTool, 10)
	}

	// 详情端点**不**写缓存。
	c.Header("Cache-Control", "no-store")
	httpx.Success(c, resp, httpx.NewMeta())
}

// slowestTools 挑出平均耗时最长的若干工具。
//
// 只统计**有调用**的工具；平均耗时为 0 的（没有耗时数据）不参与。
func slowestTools(tools []stats.ToolStat, limit int) []SlowTool {
	out := make([]SlowTool, 0, limit)
	for _, t := range tools {
		if t.Calls == 0 || t.AvgDurationMs <= 0 {
			continue
		}
		out = append(out, SlowTool{Slug: t.Slug, AvgDurationMs: t.AvgDurationMs})
	}
	// 按平均耗时降序取前 limit 个。
	for i := 0; i < len(out); i++ {
		for j := i + 1; j < len(out); j++ {
			if out[j].AvgDurationMs > out[i].AvgDurationMs {
				out[i], out[j] = out[j], out[i]
			}
		}
	}
	if len(out) > limit {
		out = out[:limit]
	}
	return out
}

// statsTokenMatches 比较请求头中的 Token 与配置值。
//
// 比较使用**常数时间**算法：耗时与内容无关。
//
// 长度不同时直接返回 false——Token 的长度不是秘密。
func statsTokenMatches(provided, expected string) bool {
	if provided == "" || expected == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(provided), []byte(expected)) == 1
}

// requireStatsToken 校验统计详情端点的 Token。
//
// 校验失败时写出 401 并返回 false。
func (s *Server) requireStatsToken(c *gin.Context) bool {
	if statsTokenMatches(c.GetHeader(StatsTokenHeader), s.cfg.StatsToken) {
		return true
	}
	httpx.Fail(c, toolerr.New(toolerr.CodeStatsUnauthorized))
	return false
}
