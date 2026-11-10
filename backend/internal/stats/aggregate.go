package stats

import (
	"context"
	"fmt"
	"time"
)

// DailyAggregate 是一个 (日, 分类, 工具) 的聚合结果。
type DailyAggregate struct {
	// Day 是统计日（YYYY-MM-DD）。
	Day string
	// Category 是分类。
	Category string
	// Slug 是工具标识。
	Slug string
	// Calls 是调用次数。
	Calls int64
	// Errors 是失败次数。
	Errors int64
	// OKCalls 是成功次数。
	OKCalls int64
	// TotalDurationMs 是耗时合计（毫秒）。
	TotalDurationMs int64
}

// AvgDurationMs 返回平均耗时。
//
// 调用次数为零时返回 0。
func (a DailyAggregate) AvgDurationMs() int64 {
	if a.Calls == 0 {
		return 0
	}
	return a.TotalDurationMs / a.Calls
}

// Aggregate 把某一天的明细聚合进 `stats_daily` 与 `stats_daily_visitors`。
//
// **幂等**：重复调用同一日期不会重复计数——聚合表按
// (日, 分类, 工具) 主键覆盖写入，访客表按主键去重。
//
// day 为空时聚合全部历史日期。
func (s *Store) Aggregate(ctx context.Context, day string) error {
	days := []string{day}
	if day == "" {
		var err error
		days, err = s.aggregateDays(ctx)
		if err != nil {
			return err
		}
	}
	for _, d := range days {
		if err := s.aggregateDay(ctx, d); err != nil {
			return err
		}
	}
	return nil
}

// aggregateDays 返回已有明细但尚未聚合的日期（升序）。
func (s *Store) aggregateDays(ctx context.Context) ([]string, error) {
	rows, err := s.Reader().QueryContext(ctx, `
		SELECT DISTINCT tc.day
		FROM tool_calls tc
		LEFT JOIN stats_daily sd ON sd.day = tc.day
		WHERE sd.day IS NULL
		ORDER BY tc.day`)
	if err != nil {
		return nil, fmt.Errorf("查询待聚合日期失败: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var days []string
	for rows.Next() {
		var d string
		if err := rows.Scan(&d); err != nil {
			return nil, fmt.Errorf("读取待聚合日期失败: %w", err)
		}
		days = append(days, d)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("读取待聚合日期失败: %w", err)
	}
	return days, nil
}

// aggregateDay 聚合单日。
func (s *Store) aggregateDay(ctx context.Context, day string) error {
	rows, err := s.Reader().QueryContext(ctx, `
		SELECT category, slug,
		       COUNT(*),
		       SUM(CASE WHEN ok = 0 THEN 1 ELSE 0 END),
		       SUM(CASE WHEN ok = 1 THEN 1 ELSE 0 END),
		       COALESCE(SUM(duration_ms), 0)
		FROM tool_calls
		WHERE day = ?
		GROUP BY category, slug`, day)
	if err != nil {
		return fmt.Errorf("查询日聚合失败: %w", err)
	}

	type agg struct {
		category, slug                     string
		calls, errors, okCalls, totalDurMs int64
	}
	var list []agg
	for rows.Next() {
		var a agg
		if err := rows.Scan(&a.category, &a.slug, &a.calls, &a.errors, &a.okCalls, &a.totalDurMs); err != nil {
			_ = rows.Close()
			return fmt.Errorf("读取日聚合失败: %w", err)
		}
		list = append(list, a)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return fmt.Errorf("读取日聚合失败: %w", err)
	}
	_ = rows.Close()

	if len(list) == 0 {
		return nil
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("开启聚合事务失败: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	upsert, err := tx.PrepareContext(ctx, `
		INSERT INTO stats_daily (day, category, slug, calls, errors, ok_calls, total_duration_ms)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (day, category, slug) DO UPDATE SET
			calls = excluded.calls,
			errors = excluded.errors,
			ok_calls = excluded.ok_calls,
			total_duration_ms = excluded.total_duration_ms`)
	if err != nil {
		return fmt.Errorf("准备日聚合写入失败: %w", err)
	}
	defer func() { _ = upsert.Close() }()

	for _, a := range list {
		if _, err := upsert.ExecContext(ctx, day, a.category, a.slug,
			a.calls, a.errors, a.okCalls, a.totalDurMs); err != nil {
			return fmt.Errorf("写入日聚合失败: %w", err)
		}
	}

	// 访客去重：浏览器标识缺失时回退到日盐 IP 哈希。
	// 两者都是伪匿名值；两者都缺失的行不参与访客去重。
	if _, err := tx.ExecContext(ctx, `
		INSERT OR IGNORE INTO stats_daily_visitors (day, category, slug, visitor_key)
		SELECT ?, category, slug, COALESCE(visitor_key, ip_day_hash)
		FROM tool_calls
		WHERE day = ? AND COALESCE(visitor_key, ip_day_hash) IS NOT NULL`, day, day); err != nil {
		return fmt.Errorf("写入日访客去重失败: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("提交聚合事务失败: %w", err)
	}
	return nil
}

// Backfill 补齐历史日期的聚合。
//
// 统计采集自 v0.2.0，而聚合自 v0.9.0 起，
// 因此首次上线时需要把已有明细回填成日聚合。
//
// 按天分批处理，避免单个大事务长时间占用写锁。
func (s *Store) Backfill(ctx context.Context) error {
	days, err := s.aggregateDays(ctx)
	if err != nil {
		return err
	}
	for _, d := range days {
		if err := s.aggregateDay(ctx, d); err != nil {
			return fmt.Errorf("回填 %s 聚合失败: %w", d, err)
		}
	}
	return nil
}

// AggregateInterval 是日聚合的执行间隔。
//
// 聚合是**覆盖写**（幂等），因此频繁执行不会重复计数；
// 一分钟一次足以让「今日浏览」保持在分钟级新鲜度。
const AggregateInterval = time.Minute

// StartAggregateLoop 启动日聚合任务。
//
// 启动时先回填历史日期，再立即聚合当天与昨天；
// 之后每 AggregateInterval 聚合一次当天与昨天。
//
// 昨天也要聚合：跨过零点后，前一天的明细不会再增长，
// 但**当天**的统计会先被清空重算。
func (s *Store) StartAggregateLoop(ctx context.Context, logger interface {
	Error(msg string, args ...any)
}) {
	go func() {
		if err := s.Backfill(ctx); err != nil && ctx.Err() == nil {
			logger.Error("统计回填失败", "error", err)
		}
		s.aggregateRecent(ctx, logger)

		ticker := time.NewTicker(AggregateInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				s.aggregateRecent(ctx, logger)
			}
		}
	}()
}

// aggregateRecent 聚合当天与昨天。
func (s *Store) aggregateRecent(ctx context.Context, logger interface {
	Error(msg string, args ...any)
}) {
	now := s.now().UTC()
	for _, day := range []string{
		now.Format("2006-01-02"),
		now.AddDate(0, 0, -1).Format("2006-01-02"),
	} {
		if err := s.aggregateDay(ctx, day); err != nil && ctx.Err() == nil {
			logger.Error("统计聚合失败", "day", day, "error", err)
		}
	}
}

// Daily 调用总数（按日）。
func (s *Store) DailyCalls(ctx context.Context, since time.Time) (map[string]int64, error) {
	rows, err := s.Reader().QueryContext(ctx, `
		SELECT day, SUM(calls)
		FROM stats_daily
		WHERE day >= ?
		GROUP BY day
		ORDER BY day`, since.UTC().Format("2006-01-02"))
	if err != nil {
		return nil, fmt.Errorf("查询日调用数失败: %w", err)
	}
	defer func() { _ = rows.Close() }()

	out := make(map[string]int64)
	for rows.Next() {
		var day string
		var n int64
		if err := rows.Scan(&day, &n); err != nil {
			return nil, fmt.Errorf("读取日调用数失败: %w", err)
		}
		out[day] = n
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("读取日调用数失败: %w", err)
	}
	return out, nil
}

// DailyVisitors 日访客去重数（按日）。
func (s *Store) DailyVisitors(ctx context.Context, since time.Time) (map[string]int64, error) {
	rows, err := s.Reader().QueryContext(ctx, `
		SELECT day, COUNT(DISTINCT visitor_key)
		FROM stats_daily_visitors
		WHERE day >= ?
		GROUP BY day
		ORDER BY day`, since.UTC().Format("2006-01-02"))
	if err != nil {
		return nil, fmt.Errorf("查询日访客数失败: %w", err)
	}
	defer func() { _ = rows.Close() }()

	out := make(map[string]int64)
	for rows.Next() {
		var day string
		var n int64
		if err := rows.Scan(&day, &n); err != nil {
			return nil, fmt.Errorf("读取日访客数失败: %w", err)
		}
		out[day] = n
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("读取日访客数失败: %w", err)
	}
	return out, nil
}
