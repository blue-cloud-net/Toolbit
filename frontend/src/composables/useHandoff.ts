/**
 * 跨工具交接的消费端。
 *
 * 目标工具在 `setup` 期调用一次本组合式函数：
 * 命中暂存时把字段填进表单，**不自动运行** —— 是否发起请求由用户决定。
 *
 * 交接数据只在内存里（见 `src/tools/handoff.ts`），
 * 既不落存储，也不进 URL 查询串。
 */
import { useHandoffStore } from '@/tools/handoff'

/** 交接消费的参数。 */
export interface UseHandoffOptions {
  /** 目标工具 slug；与暂存记录的目标一致才会命中。 */
  slug: string
  /** 把交接字段填进表单的回调。 */
  applyTo: (fields: Record<string, string>) => void
}

/**
 * 在 `setup` 期消费一次交接。
 *
 * @returns 是否命中了交接（命中时字段已通过 `applyTo` 填入）。
 *
 * 注意：`applyTo` 会**立即**被调用，
 * 因此本函数要在表单字段声明之后调用。
 */
export function useHandoff(options: UseHandoffOptions): boolean {
  const handoff = useHandoffStore()
  const fields = handoff.consume(options.slug)
  if (!fields) {
    return false
  }
  options.applyTo(fields)
  return true
}
