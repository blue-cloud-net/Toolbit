/** 自动运行的同步调用上下文；每次请求在发出前捕获来源。 */
import type { ComponentInternalInstance, InjectionKey, Ref } from 'vue'

export const automaticRunKey: InjectionKey<Ref<boolean>> = Symbol('automaticRun')
let automatic = false

export function isAutomaticRun(): boolean {
  return automatic
}

export function withAutomaticRun(run: () => void): void {
  const previous = automatic
  automatic = true
  try {
    run()
  } finally {
    automatic = previous
  }
}

/** 同一工具页的自动运行定时器；重置和手动运行会清理。 */
const pendingRuns = new WeakMap<ComponentInternalInstance, Set<() => void>>()

export function registerPendingRun(instance: ComponentInternalInstance, cancel: () => void): () => void {
  let callbacks = pendingRuns.get(instance)
  if (!callbacks) {
    callbacks = new Set()
    pendingRuns.set(instance, callbacks)
  }
  callbacks.add(cancel)
  return () => callbacks.delete(cancel)
}

export function cancelPendingRuns(instance: ComponentInternalInstance | null): void {
  if (instance) {
    pendingRuns.get(instance)?.forEach((cancel) => cancel())
  }
}
