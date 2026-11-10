/**
 * 统计端点的类型定义。
 *
 * 与 [docs/api/admin.md](../../docs/api/admin.md) 的契约一一对应。
 */

/** 统计摘要。 */
export interface StatsSummary {
  /** 实时在线的独立访客数（2 分钟窗口）。 */
  liveVisitors: number
  /** 今日调用次数。 */
  todayCalls: number
  /** 今日独立访客数。 */
  todayVisitors: number
  /** 累计调用次数。 */
  totalCalls: number
  /** 累计独立访客数。 */
  totalVisitors: number
  /** catalog 中已启用的工具数。 */
  tools: number
  /** catalog 中的分类数。 */
  categories: number
}

/** 趋势区间。 */
export type StatsRange = '24h' | '30d'

/** 趋势序列上的一个点。 */
export interface StatsTrendPoint {
  /** 时间标签：小时点为 `2026-11-10T15:00:00Z`，天点为 `2026-11-10`。 */
  label: string
  /** 调用次数。 */
  calls: number
  /** 独立访客数（仅天粒度有值）。 */
  visitors: number
}

/** 统计趋势。 */
export interface StatsTrend {
  /** 区间标识。 */
  range: StatsRange
  /** 趋势点；序列连续，缺失的时间段计数为 0。 */
  points: StatsTrendPoint[]
}

/** 热门工具条目。 */
export interface StatsPopularItem {
  /** 工具标识。 */
  slug: string
  /** 分类。 */
  category: string
  /** 调用次数。 */
  calls: number
  /** 独立访客数。 */
  viewers: number
  /** 成功率（0–1）。 */
  successRate: number
}

/** 热门工具聚合。 */
export interface StatsPopular {
  /** 统计窗口天数。 */
  days: number
  /** 窗口内的调用总数。 */
  totalCalls: number
  /** 热门工具条目。 */
  items: StatsPopularItem[]
}
