/**
 * 访客标识。
 *
 * 浏览器本地生成一个随机 UUID，作为「这个浏览器」的匿名标识。
 *
 * **隐私约定**：
 * - 该标识**只**留在浏览器（localStorage），**不**含任何个人信息；
 * - 它随工具调用以 `X-Visitor-Id` 头发给服务端；
 * - 服务端**只**把它哈希成伪匿名键后入库，原值不保留；
 * - 用户的「清理缓存」会删除它，删除后与既有统计**不再关联**。
 *
 * 它**不是**工具输入，因此不违反「工具输入不写浏览器存储」的约束
 * （见 [docs/standards/01-frontend.md](../../docs/standards/01-frontend.md)）。
 */
import { readonly, ref } from 'vue'

/** 访客标识的存储键。 */
export const VISITOR_STORAGE_KEY = 'toolbit.visitor'

/** 访客标识的请求头名。 */
export const VISITOR_HEADER = 'X-Visitor-Id'

/** 当前访客标识；模块级单例，刷新页面后从存储恢复。 */
const visitorId = ref<string>(readVisitorId())

/**
 * 读取访客标识；不存在时生成一个。
 *
 * 生成失败（无 crypto 或存储不可用）时返回空串：
 * 此时服务端会回退到按 IP 的日盐哈希去重，功能不受影响。
 */
function readVisitorId(): string {
  if (typeof localStorage === 'undefined') {
    return ''
  }
  const stored = localStorage.getItem(VISITOR_STORAGE_KEY)
  if (stored && /^[A-Za-z0-9_-]{1,64}$/.test(stored)) {
    return stored
  }
  const created = createVisitorId()
  if (created) {
    try {
      localStorage.setItem(VISITOR_STORAGE_KEY, created)
    } catch {
      // 存储不可写（隐私模式等）：标识只在本次会话内有效。
    }
  }
  return created
}

/** 生成一个随机 UUID。 */
function createVisitorId(): string {
  if (typeof crypto === 'undefined' || typeof crypto.randomUUID !== 'function') {
    return ''
  }
  return crypto.randomUUID()
}

/** 返回当前访客标识。 */
export function useVisitorId(): { visitorId: Readonly<typeof visitorId> } {
  return { visitorId: readonly(visitorId) }
}

/**
 * 返回带访客标识的请求头。
 *
 * 标识缺失时返回空对象：服务端会回退到 IP 日盐哈希。
 */
export function visitorHeaders(): Record<string, string> {
  if (!visitorId.value) {
    return {}
  }
  return { [VISITOR_HEADER]: visitorId.value }
}
