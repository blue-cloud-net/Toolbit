/**
 * 跨工具内存交接（handoff）。
 *
 * 用途：把一个工具的结果**在内存里**交给另一个工具预填，
 * 例如把 DNS 查询结果交给 PTR 查询。
 *
 * 硬性约束（见 `docs/standards/01-frontend.md` §5）：
 *
 * 1. **只落内存**：不写 `localStorage` / `sessionStorage` / IndexedDB，
 *    也不把数据塞进 URL —— 交接内容可能含域名等用户数据。
 * 2. **字段白名单**：每个目标工具只能接收登记过的字段，
 *    未登记字段一律丢弃。
 * 3. **TTL 60 秒**：过期即失效，避免「很久以前的结果被误用」。
 * 4. **一次性**：命中即清（消费后不可重复使用）。
 * 5. **只服务于一次跳转**：暂存只对目标工具的路由有效，
 *    去了别处就作废（见 `src/router/index.ts` 的 `beforeEach`）。
 * 6. **不自动运行**：目标工具只做预填，是否运行由用户决定。
 */
import { defineStore } from 'pinia'
import { computed, ref } from 'vue'

import { isImplemented } from '@/tools'

/** 交接数据的有效期（毫秒）。 */
export const HANDOFF_TTL_MS = 60_000

/**
 * 目标 slug → 允许交接的字段白名单。
 *
 * 白名单是**逐字段**的：即使调用方多传了字段，也会被裁掉。
 *
 * `dns-lookup` 除了域名与记录类型，还接受 `proto` / `addr` ——
 * 「DNS 服务器大全」要把选中的服务器带过去实测，
 * 这两个字段对应「DNS 查询」页的**自定义服务器**。
 */
export const HANDOFF_FIELD_WHITELIST: Record<string, readonly string[]> = {
  'dns-lookup': ['host', 'type', 'proto', 'addr'],
  'dns-ptr': ['ip', 'domain'],
  'dns-whois': ['domain', 'ip'],
  'dnssec-check': ['domain'],
  'domain-verify': ['domain', 'type', 'expected'],
  'ssl-check': ['host', 'port'],
  'cert-chain-parse': ['pem'],
}

/** 一次待消费的交接记录。 */
export interface HandoffPayload {
  /** 目标工具 slug。 */
  target: string
  /** 交接字段（已按白名单裁剪）。 */
  fields: Record<string, string>
  /** 目标工具的路由路径（`/tools/<slug>`）。 */
  targetPath: string
  /** 进入时间戳（毫秒）。 */
  createdAt: number
}

/** 目标工具的路由路径。 */
export function handoffTargetPath(target: string): string {
  return `/tools/${target}`
}

export const useHandoffStore = defineStore('handoff', () => {
  const pending = ref<HandoffPayload | null>(null)

  /** 是否存在可用的待消费交接。 */
  const hasPending = computed(() => {
    const current = pending.value
    return current !== null && !isExpired(current)
  })

  /**
   * 暂存一次交接。
   *
   * 返回是否受理：目标未实现、目标无白名单或没有可交接字段时拒绝。
   */
  function stage(target: string, fields: Record<string, unknown>): boolean {
    if (!target || !isImplemented(target)) {
      return false
    }
    const allowed = HANDOFF_FIELD_WHITELIST[target]
    if (!allowed || allowed.length === 0) {
      return false
    }
    const picked: Record<string, string> = {}
    for (const key of allowed) {
      const raw = fields?.[key]
      if (raw === undefined || raw === null) {
        continue
      }
      const text = typeof raw === 'string' ? raw : String(raw)
      if (text === '') {
        continue
      }
      picked[key] = text
    }
    if (Object.keys(picked).length === 0) {
      return false
    }
    pending.value = {
      target,
      fields: picked,
      targetPath: handoffTargetPath(target),
      createdAt: Date.now(),
    }
    return true
  }

  /**
   * 查看待消费交接（不消费）。
   *
   * 过期即返回 undefined 并顺手清空。
   */
  function peek(target?: string): HandoffPayload | undefined {
    const current = pending.value
    if (!current) {
      return undefined
    }
    if (isExpired(current)) {
      pending.value = null
      return undefined
    }
    if (target && current.target !== target) {
      return undefined
    }
    return current
  }

  /**
   * 消费交接：命中即清。
   *
   * 目标不匹配、已过期或没有交接时返回 undefined，
   * 且**不**清空暂存（只有命中才清）。
   */
  function consume(target: string): Record<string, string> | undefined {
    const current = peek(target)
    if (!current) {
      return undefined
    }
    pending.value = null
    return { ...current.fields }
  }

  /** 清空待消费交接。 */
  function clear(): void {
    pending.value = null
  }

  /** 判断记录是否过期。 */
  function isExpired(payload: HandoffPayload): boolean {
    return Date.now() - payload.createdAt > HANDOFF_TTL_MS
  }

  return {
    pending,
    hasPending,
    stage,
    peek,
    consume,
    clear,
  }
})
