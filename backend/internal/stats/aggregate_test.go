package stats

import (
	"context"
	"testing"
	"time"
)

// seedEvents 写入一批统计事件，全部落在指定日期。
func seedEvents(t *testing.T, store *Store, day string, events ...Event) {
	t.Helper()
	at, err := time.Parse("2006-01-02", day)
	if err != nil {
		t.Fatalf("解析日期失败: %v", err)
	}
	at = at.Add(12 * time.Hour)
	for i := range events {
		events[i].At = at
	}
	if err := store.insertEvents(context.Background(), events); err != nil {
		t.Fatalf("写入统计事件失败: %v", err)
	}
}

// TestAggregateIsIdempotent 验证日聚合重复执行不重复计数。
func TestAggregateIsIdempotent(t *testing.T) {
	store := newTestStore(t)
	day := "2026-08-12"

	seedEvents(t, store, day,
		Event{Slug: "base64", Category: "encoding", Status: 200, OK: true, DurationMs: 2, VisitorKey: "vk-a"},
		Event{Slug: "base64", Category: "encoding", Status: 200, OK: true, DurationMs: 4, VisitorKey: "vk-b"},
		Event{Slug: "base64", Category: "encoding", Status: 400, OK: false, DurationMs: 6, VisitorKey: "vk-a"},
	)

	ctx := context.Background()
	for i := 0; i < 3; i++ {
		if err := store.Aggregate(ctx, day); err != nil {
			t.Fatalf("第 %d 次聚合失败: %v", i+1, err)
		}
	}

	var calls, errors, okCalls, totalDur int64
	err := store.Reader().QueryRowContext(ctx, `
		SELECT calls, errors, ok_calls, total_duration_ms
		FROM stats_daily WHERE day = ? AND category = ? AND slug = ?`,
		day, "encoding", "base64").Scan(&calls, &errors, &okCalls, &totalDur)
	if err != nil {
		t.Fatalf("读取日聚合失败: %v", err)
	}
	if calls != 3 {
		t.Errorf("调用次数 = %d，期望 3（聚合必须幂等）", calls)
	}
	if errors != 1 {
		t.Errorf("失败次数 = %d，期望 1", errors)
	}
	if okCalls != 2 {
		t.Errorf("成功次数 = %d，期望 2", okCalls)
	}
	if totalDur != 12 {
		t.Errorf("耗时合计 = %d，期望 12", totalDur)
	}
}

// TestAggregateCountsDistinctVisitors 验证日访客去重。
func TestAggregateCountsDistinctVisitors(t *testing.T) {
	store := newTestStore(t)
	day := "2026-08-12"

	seedEvents(t, store, day,
		Event{Slug: "base64", Category: "encoding", Status: 200, OK: true, VisitorKey: "vk-a"},
		Event{Slug: "base64", Category: "encoding", Status: 200, OK: true, VisitorKey: "vk-a"},
		Event{Slug: "base64", Category: "encoding", Status: 200, OK: true, VisitorKey: "vk-b"},
	)

	ctx := context.Background()
	if err := store.Aggregate(ctx, day); err != nil {
		t.Fatalf("聚合失败: %v", err)
	}

	var visitors int64
	err := store.Reader().QueryRowContext(ctx, `
		SELECT COUNT(DISTINCT visitor_key) FROM stats_daily_visitors
		WHERE day = ? AND slug = ?`, day, "base64").Scan(&visitors)
	if err != nil {
		t.Fatalf("读取日访客去重数失败: %v", err)
	}
	if visitors != 2 {
		t.Errorf("独立访客数 = %d，期望 2", visitors)
	}
}

// TestAggregateFallsBackToIPDayHash 验证访客键缺失时回退到日盐 IP 哈希。
func TestAggregateFallsBackToIPDayHash(t *testing.T) {
	store := newTestStore(t)
	day := "2026-08-12"

	seedEvents(t, store, day,
		Event{Slug: "base64", Category: "encoding", Status: 200, OK: true, IPDayHash: "iph-1"},
		Event{Slug: "base64", Category: "encoding", Status: 200, OK: true, IPDayHash: "iph-1"},
		Event{Slug: "base64", Category: "encoding", Status: 200, OK: true, IPDayHash: "iph-2"},
	)

	ctx := context.Background()
	if err := store.Aggregate(ctx, day); err != nil {
		t.Fatalf("聚合失败: %v", err)
	}

	var visitors int64
	err := store.Reader().QueryRowContext(ctx, `
		SELECT COUNT(DISTINCT visitor_key) FROM stats_daily_visitors
		WHERE day = ? AND slug = ?`, day, "base64").Scan(&visitors)
	if err != nil {
		t.Fatalf("读取日访客去重数失败: %v", err)
	}
	if visitors != 2 {
		t.Errorf("回退后的独立访客数 = %d，期望 2", visitors)
	}
}

// TestAggregateSkipsRowsWithoutVisitor 验证两个标识都缺失的行不参与访客去重。
func TestAggregateSkipsRowsWithoutVisitor(t *testing.T) {
	store := newTestStore(t)
	day := "2026-08-12"

	seedEvents(t, store, day,
		Event{Slug: "base64", Category: "encoding", Status: 200, OK: true},
	)

	ctx := context.Background()
	if err := store.Aggregate(ctx, day); err != nil {
		t.Fatalf("聚合失败: %v", err)
	}

	var visitors int64
	err := store.Reader().QueryRowContext(ctx, `
		SELECT COUNT(*) FROM stats_daily_visitors WHERE day = ?`, day).Scan(&visitors)
	if err != nil {
		t.Fatalf("读取日访客去重数失败: %v", err)
	}
	if visitors != 0 {
		t.Errorf("无访客标识的行不应参与去重，实际计入 %d", visitors)
	}
}

// TestBackfillAggregatesHistoricalDays 验证回填把历史明细聚合进来。
func TestBackfillAggregatesHistoricalDays(t *testing.T) {
	store := newTestStore(t)

	seedEvents(t, store, "2026-08-12",
		Event{Slug: "base64", Category: "encoding", Status: 200, OK: true, VisitorKey: "vk-a"},
	)
	seedEvents(t, store, "2026-08-13",
		Event{Slug: "base64", Category: "encoding", Status: 200, OK: true, VisitorKey: "vk-a"},
	)

	ctx := context.Background()
	if err := store.Backfill(ctx); err != nil {
		t.Fatalf("回填失败: %v", err)
	}

	var days int64
	if err := store.Reader().QueryRowContext(ctx, "SELECT COUNT(*) FROM stats_daily").Scan(&days); err != nil {
		t.Fatalf("读取聚合天数失败: %v", err)
	}
	if days != 2 {
		t.Errorf("聚合天数 = %d，期望 2", days)
	}

	// 再次回填不应产生新的天数（幂等）。
	if err := store.Backfill(ctx); err != nil {
		t.Fatalf("二次回填失败: %v", err)
	}
	if err := store.Reader().QueryRowContext(ctx, "SELECT COUNT(*) FROM stats_daily").Scan(&days); err != nil {
		t.Fatalf("读取聚合天数失败: %v", err)
	}
	if days != 2 {
		t.Errorf("二次回填后天数 = %d，期望 2", days)
	}
}
