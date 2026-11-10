/**
 * 统计端点的 API 客户端。
 *
 * 复用 [client.ts](client.ts) 的信封拆解与错误本地化，
 * **不**自行 `fetch`。
 */
import { request, type RequestOptions, type ToolCallResult } from '@/api/client'
import type { StatsPopular, StatsRange, StatsSummary, StatsTrend } from '@/types/stats'

/** 拉取统计摘要。 */
export function fetchStatsSummary(
  options: RequestOptions = {},
): Promise<ToolCallResult<StatsSummary>> {
  return request<StatsSummary>('/api/v1/stats/summary', { method: 'GET' }, options)
}

/** 拉取统计趋势。 */
export function fetchStatsTrend(
  range: StatsRange = '24h',
  options: RequestOptions = {},
): Promise<ToolCallResult<StatsTrend>> {
  return request<StatsTrend>(
    `/api/v1/stats/trend?range=${encodeURIComponent(range)}`,
    { method: 'GET' },
    options,
  )
}

/** 拉取热门工具聚合。 */
export function fetchStatsPopular(
  days = 7,
  limit = 10,
  options: RequestOptions = {},
): Promise<ToolCallResult<StatsPopular>> {
  return request<StatsPopular>(
    `/api/v1/stats/popular?days=${encodeURIComponent(days)}&limit=${encodeURIComponent(limit)}`,
    { method: 'GET' },
    options,
  )
}
