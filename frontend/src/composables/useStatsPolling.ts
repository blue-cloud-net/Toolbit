/**
 * 统计轮询。
 *
 * 统计页每 15 秒刷新一次；**页面隐藏时暂停**——
 * 后台标签页不该继续打服务端。
 *
 * 也提供「是否需要动画」的判定：系统开启「减少动态效果」时不动画。
 */
import { onBeforeUnmount, onMounted, ref } from 'vue'

/** 默认轮询间隔（毫秒）。 */
export const DEFAULT_POLL_INTERVAL_MS = 15_000

/**
 * 判断系统是否要求减少动态效果。
 *
 * 返回 true 时应禁用图表动画。
 */
export function prefersReducedMotion(): boolean {
  if (typeof window === 'undefined' || typeof window.matchMedia !== 'function') {
    return false
  }
  return window.matchMedia('(prefers-reduced-motion: reduce)').matches
}

/**
 * 启动轮询。
 *
 * @param task 每轮要执行的异步任务；抛错由调用方处理。
 * @param intervalMs 轮询间隔；默认 15 秒。
 * @returns 停止函数与「页面可见」状态。
 */
export function useStatsPolling(
  task: () => Promise<void>,
  intervalMs: number = DEFAULT_POLL_INTERVAL_MS,
): { stop: () => void; visible: ReturnType<typeof ref<boolean>> } {
  const visible = ref(true)
  let timer: ReturnType<typeof setInterval> | null = null
  let stopped = false

  const tick = (): void => {
    // 页面不可见时跳过本轮，但不停止定时器——
    // 页面重新可见后要能自动恢复。
    if (!visible.value || stopped) {
      return
    }
    void task().catch(() => {
      // 单轮失败不影响后续轮询：错误由调用方在 task 内部记录。
    })
  }

  const start = (): void => {
    if (timer !== null || stopped) {
      return
    }
    timer = setInterval(tick, intervalMs)
  }

  const stop = (): void => {
    stopped = true
    if (timer !== null) {
      clearInterval(timer)
      timer = null
    }
  }

  const onVisibilityChange = (): void => {
    visible.value = typeof document === 'undefined' ? true : !document.hidden
    if (visible.value) {
      // 重新可见时立刻补一轮，不必等下一个间隔。
      tick()
    }
  }

  onMounted(() => {
    if (typeof document !== 'undefined') {
      visible.value = !document.hidden
      document.addEventListener('visibilitychange', onVisibilityChange)
    }
    start()
  })

  onBeforeUnmount(() => {
    if (typeof document !== 'undefined') {
      document.removeEventListener('visibilitychange', onVisibilityChange)
    }
    stop()
  })

  return { stop, visible }
}
