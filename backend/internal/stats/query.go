package stats

import (
	"context"
	"fmt"
	"time"
)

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

// Popular 返回指定窗口内的热门工具。
//
// days 是统计窗口天数；limit 是返回条数。
// 只返回**聚合**结果，不含任何可关联到个人的信息。
func (s *Store) Popular(ctx context.Context, days int, limit int) ([]PopularItem, error) {
	since := s.now().UTC().AddDate(0, 0, -days).Format("2006-01-02")

	// 访客数必须**跨窗口去重**：同一访客在窗口内的多天只算一次。
	// 因此先在去重表上按 (slug, category) 聚合，再与调用次数连接；
	// 若按天累加去重数，同一访客的多天会被重复计数。
	rows, err := s.Reader().QueryContext(ctx, `
		SELECT d.slug, d.category, SUM(d.calls), SUM(d.errors), COALESCE(v.viewers, 0)
		FROM stats_daily d
		LEFT JOIN (
			SELECT slug, category, COUNT(DISTINCT visitor_key) AS viewers
			FROM stats_daily_visitors
			WHERE day >= ?
			GROUP BY slug, category
		) v ON v.slug = d.slug AND v.category = d.category
		WHERE d.day >= ?
		GROUP BY d.slug, d.category
		ORDER BY SUM(d.calls) DESC
		LIMIT ?`, since, since, limit)
	if err != nil {
		return nil, fmt.Errorf("查询热门工具失败: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var items []PopularItem
	for rows.Next() {
		var it PopularItem
		var calls, errors int64
		if err := rows.Scan(&it.Slug, &it.Category, &calls, &errors, &it.Viewers); err != nil {
			return nil, fmt.Errorf("读取热门工具失败: %w", err)
		}
		it.Calls = calls
		if calls > 0 {
			it.SuccessRate = float64(calls-errors) / float64(calls)
		}
		items = append(items, it)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("读取热门工具失败: %w", err)
	}
	return items, nil
}

// TotalCalls 返回窗口内的调用总数。
func (s *Store) TotalCalls(ctx context.Context, days int) (int64, error) {
	since := s.now().UTC().AddDate(0, 0, -days).Format("2006-01-02")
	var n int64
	err := s.Reader().QueryRowContext(ctx,
		"SELECT COALESCE(SUM(calls), 0) FROM stats_daily WHERE day >= ?", since).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("查询调用总数失败: %w", err)
	}
	return n, nil
}

// UniqueVisitors 返回窗口内的独立访客数。
func (s *Store) UniqueVisitors(ctx context.Context, days int) (int64, error) {
	since := s.now().UTC().AddDate(0, 0, -days).Format("2006-01-02")
	var n int64
	err := s.Reader().QueryRowContext(ctx,
		"SELECT COUNT(DISTINCT visitor_key) FROM stats_daily_visitors WHERE day >= ?", since).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("查询独立访客数失败: %w", err)
	}
	return n, nil
}

// CategoryStat 是一个分类的聚合条目。
type CategoryStat struct {
	// Category 是分类。
	Category string `json:"category"`
	// Calls 是调用次数。
	Calls int64 `json:"calls"`
	// Errors 是失败次数。
	Errors int64 `json:"errors"`
	// SuccessRate 是成功率（0–1）。
	SuccessRate float64 `json:"successRate"`
}

// ByCategory 返回窗口内按分类聚合的调用情况。
func (s *Store) ByCategory(ctx context.Context, days int) ([]CategoryStat, error) {
	since := s.now().UTC().AddDate(0, 0, -days).Format("2006-01-02")
	rows, err := s.Reader().QueryContext(ctx, `
		SELECT category, SUM(calls), SUM(errors)
		FROM stats_daily WHERE day >= ?
		GROUP BY category ORDER BY SUM(calls) DESC`, since)
	if err != nil {
		return nil, fmt.Errorf("查询分类统计失败: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var out []CategoryStat
	for rows.Next() {
		var it CategoryStat
		if err := rows.Scan(&it.Category, &it.Calls, &it.Errors); err != nil {
			return nil, fmt.Errorf("读取分类统计失败: %w", err)
		}
		if it.Calls > 0 {
			it.SuccessRate = float64(it.Calls-it.Errors) / float64(it.Calls)
		}
		out = append(out, it)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("读取分类统计失败: %w", err)
	}
	return out, nil
}

// ToolStat 是一个工具的聚合条目。
type ToolStat struct {
	// Slug 是工具标识。
	Slug string `json:"slug"`
	// Calls 是调用次数。
	Calls int64 `json:"calls"`
	// Errors 是失败次数。
	Errors int64 `json:"errors"`
	// AvgDurationMs 是平均耗时。
	AvgDurationMs int64 `json:"avgDurationMs"`
}

// ByTool 返回窗口内按工具聚合的调用情况。
func (s *Store) ByTool(ctx context.Context, days int) ([]ToolStat, error) {
	since := s.now().UTC().AddDate(0, 0, -days).Format("2006-01-02")
	rows, err := s.Reader().QueryContext(ctx, `
		SELECT slug, SUM(calls), SUM(errors),
		       CASE WHEN SUM(calls) > 0 THEN SUM(total_duration_ms) / SUM(calls) ELSE 0 END
		FROM stats_daily WHERE day >= ?
		GROUP BY slug ORDER BY SUM(calls) DESC`, since)
	if err != nil {
		return nil, fmt.Errorf("查询工具统计失败: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var out []ToolStat
	for rows.Next() {
		var it ToolStat
		if err := rows.Scan(&it.Slug, &it.Calls, &it.Errors, &it.AvgDurationMs); err != nil {
			return nil, fmt.Errorf("读取工具统计失败: %w", err)
		}
		out = append(out, it)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("读取工具统计失败: %w", err)
	}
	return out, nil
}

// ErrorCodeStat 是一个错误码的聚合条目。
type ErrorCodeStat struct {
	// Code 是错误码。
	Code string `json:"code"`
	// Count 是出现次数。
	Count int64 `json:"count"`
}

// ByErrorCode 返回窗口内的错误码分布。
func (s *Store) ByErrorCode(ctx context.Context, days int, limit int) ([]ErrorCodeStat, error) {
	since := s.now().UTC().AddDate(0, 0, -days).Format("2006-01-02")
	rows, err := s.Reader().QueryContext(ctx, `
		SELECT error_code, COUNT(*)
		FROM tool_calls
		WHERE day >= ? AND error_code != ''
		GROUP BY error_code ORDER BY COUNT(*) DESC
		LIMIT ?`, since, limit)
	if err != nil {
		return nil, fmt.Errorf("查询错误码分布失败: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var out []ErrorCodeStat
	for rows.Next() {
		var it ErrorCodeStat
		if err := rows.Scan(&it.Code, &it.Count); err != nil {
			return nil, fmt.Errorf("读取错误码分布失败: %w", err)
		}
		out = append(out, it)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("读取错误码分布失败: %w", err)
	}
	return out, nil
}

// DayStat 是某一天的调用与失败次数。
type DayStat struct {
	// Day 是日期（YYYY-MM-DD）。
	Day string `json:"day"`
	// Calls 是调用次数。
	Calls int64 `json:"calls"`
	// Errors 是失败次数。
	Errors int64 `json:"errors"`
}

// ByDay 返回窗口内按天的调用与失败次数。
//
// 结果**按日期升序**，与日聚合表的顺序一致。
func (s *Store) ByDay(ctx context.Context, days int) ([]DayStat, error) {
	since := s.now().UTC().AddDate(0, 0, -days).Format("2006-01-02")
	rows, err := s.Reader().QueryContext(ctx, `
		SELECT day, SUM(calls), SUM(errors)
		FROM stats_daily WHERE day >= ?
		GROUP BY day ORDER BY day`, since)
	if err != nil {
		return nil, fmt.Errorf("查询按天统计失败: %w", err)
	}
	defer func() { _ = rows.Close() }()

	out := []DayStat{}
	for rows.Next() {
		var it DayStat
		if err := rows.Scan(&it.Day, &it.Calls, &it.Errors); err != nil {
			return nil, fmt.Errorf("读取按天统计失败: %w", err)
		}
		out = append(out, it)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("读取按天统计失败: %w", err)
	}
	return out, nil
}

// DailyCount 是某一天的调用与访客数。
type DailyCount struct {
	// Day 是日期（YYYY-MM-DD）。
	Day string `json:"day"`
	// Calls 是调用次数。
	Calls int64 `json:"calls"`
	// Visitors 是独立访客数。
	Visitors int64 `json:"visitors"`
}

// DailySeries 返回按天的调用与访客序列。
//
// 返回**连续**的日期序列：没有数据的日子也返回（计数为 0），
// 前端可以直接画图，不需要补空档。
func (s *Store) DailySeries(ctx context.Context, days int) ([]DailyCount, error) {
	end := s.now().UTC()
	start := end.AddDate(0, 0, -(days - 1))

	calls, err := s.DailyCalls(ctx, start)
	if err != nil {
		return nil, err
	}
	visitors, err := s.DailyVisitors(ctx, start)
	if err != nil {
		return nil, err
	}

	out := make([]DailyCount, 0, days)
	for d := 0; d < days; d++ {
		day := start.AddDate(0, 0, d).Format("2006-01-02")
		out = append(out, DailyCount{
			Day:      day,
			Calls:    calls[day],
			Visitors: visitors[day],
		})
	}
	return out, nil
}

// HourlyCount 是某一小时的调用数。
type HourlyCount struct {
	// Hour 是小时起点（RFC 3339）。
	Hour string `json:"hour"`
	// Calls 是调用次数。
	Calls int64 `json:"calls"`
}

// HourlySeries 返回按小时的调用序列。
//
// 返回**连续**的小时序列（最近 hours 个），缺失的小时填 0。
func (s *Store) HourlySeries(ctx context.Context, hours int) ([]HourlyCount, error) {
	end := s.now().UTC().Truncate(time.Hour)
	start := end.Add(-time.Duration(hours-1) * time.Hour)
	sinceMS := start.UnixMilli()

	rows, err := s.Reader().QueryContext(ctx, `
		SELECT ts / 3600000 * 3600000, COUNT(*)
		FROM tool_calls
		WHERE ts >= ?
		GROUP BY ts / 3600000
		ORDER BY ts / 3600000`, sinceMS)
	if err != nil {
		return nil, fmt.Errorf("查询小时趋势失败: %w", err)
	}
	defer func() { _ = rows.Close() }()

	buckets := make(map[int64]int64)
	for rows.Next() {
		var bucket, n int64
		if err := rows.Scan(&bucket, &n); err != nil {
			return nil, fmt.Errorf("读取小时趋势失败: %w", err)
		}
		buckets[bucket] = n
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("读取小时趋势失败: %w", err)
	}

	out := make([]HourlyCount, 0, hours)
	for i := 0; i < hours; i++ {
		h := start.Add(time.Duration(i) * time.Hour)
		out = append(out, HourlyCount{
			Hour:  h.Format("2006-01-02T15:00:00Z"),
			Calls: buckets[h.UnixMilli()],
		})
	}
	return out, nil
}
