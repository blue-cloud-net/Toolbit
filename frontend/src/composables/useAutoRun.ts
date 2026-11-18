/**
 * 自动运行（`autoRun`）。
 *
 * `backend/catalog/tools.yaml` 的 `autoRun` 字段声明某个工具是否
 * 「在参数变更后自动触发」。此前该字段无人消费，本模块把它接通：
 *
 *   - 只有 catalog 标记 `autoRun: true` 的工具才会自动运行；
 *   - 输入变化后**防抖**再触发，避免逐字输入时打满限流；
 *   - 敏感工具、需出网的工具、超时较长的工具一律不开启（catalog 侧把关）。
 *
 * 「一次取回全量、之后纯本地筛选」的工具**不用**本模块，
 * 改用 [`useLiveFilter`](./useLiveFilter.ts)。
 *
 * 用法（在工具页中）：
 *
 * ```ts
 * const { state, run } = useToolRun<Result>({ slug: 'hash-calc' })
 *
 * useAutoRun({
 *   slug: 'hash-calc',
 *   run: () => run({ ... }),
 *   watch: [input, algorithms, inputEncoding],
 * })
 * ```
 */
import { getCurrentInstance, onScopeDispose, watch, type WatchSource } from 'vue'

import { registerPendingRun, withAutomaticRun } from '@/composables/runOrigin'
import { useCatalogStore } from '@/stores/catalog'

/** 自动运行的防抖间隔（毫秒）。 */
export const AUTO_RUN_DEBOUNCE_MS = 400

export interface UseAutoRunOptions {
  /** 工具 slug；用于查 catalog 的 `autoRun` 标记。 */
  slug: string
  /** 触发运行的函数。 */
  run: () => void
  /** 监听的输入源；任一变化即触发防抖运行。 */
  watch: WatchSource[]
  /** 防抖间隔（毫秒），默认 `AUTO_RUN_DEBOUNCE_MS`。 */
  debounceMs?: number
  /** 额外的启用条件；返回 false 时不自动运行。 */
  enabled?: () => boolean
}

export function useAutoRun(options: UseAutoRunOptions): void {
  const catalog = useCatalogStore()
  const debounceMs = options.debounceMs ?? AUTO_RUN_DEBOUNCE_MS

  let timer: ReturnType<typeof setTimeout> | null = null

  function clearTimer(): void {
    if (timer !== null) {
      clearTimeout(timer)
      timer = null
    }
  }

  /** 当前是否允许自动运行。 */
  function autoRunEnabled(): boolean {
    // catalog 未加载或该工具未开启 autoRun 时不自动运行。
    const meta = catalog.getTool(options.slug)
    if (!meta?.autoRun) {
      return false
    }
    return !(options.enabled && !options.enabled())
  }

  const instance = getCurrentInstance()
  const unregister = instance ? registerPendingRun(instance, clearTimer) : () => {}

  const stop = watch(
    options.watch,
    () => {
      // ⚠️ **先**清理旧定时器，再判断条件：
      // 此前先判断 enabled 再清理，导致「输入后 400ms 内清空输入」时
      // enabled 变成 false，旧定时器**没被清理**，到点后仍会发请求。
      clearTimer()
      if (!autoRunEnabled()) {
        return
      }
      timer = setTimeout(() => {
        timer = null
        // 定时器触发时**重新**检查条件：期间可能已清空输入或重置。
        if (!autoRunEnabled()) {
          return
        }
        withAutomaticRun(options.run)
      }, debounceMs)
    },
    { deep: true, flush: 'sync' },
  )

  onScopeDispose(() => {
    clearTimer()
    unregister()
    stop()
  })
}
