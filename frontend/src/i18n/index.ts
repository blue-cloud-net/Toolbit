/**
 * i18n 装配。
 *
 * 词条按 [docs/i18n.md](docs/i18n.md) §2 的目录结构落地：
 * `common.json` / `home.json` / `toolCommon.json` / `toolMeta.json` /
 * `errors.json` / `tools/<slug>.json`。
 *
 * `tools` 命名空间由三部分组成：
 *   - `tools.common.*` —— 工具页通用 chrome（`toolCommon.json`，静态装配）
 *   - `tools.<slug>.name` / `tools.<slug>.description` —— 工具名称与描述
 *     （`toolMeta.json`，静态装配）
 *   - `tools.<slug>.*` 其余字段 —— per-tool 词条（运行期随工具 chunk 登记）
 *
 * 名称与描述刻意放在**静态**文件里：工具卡片与折叠侧栏的悬浮菜单都要在
 * **进入工具页之前**就能读到它们，而 per-tool 词条那时尚未登记。
 * 静态装配让侧栏、卡片、搜索、工具页共用同一个 key，文案逐字一致。
 */
import { createI18n } from 'vue-i18n'

import enUS from '@/locales/en-US/common.json'
import enUSErrors from '@/locales/en-US/errors.json'
import enUSHome from '@/locales/en-US/home.json'
import enUSStats from '@/locales/en-US/stats.json'
import enUSToolCommon from '@/locales/en-US/toolCommon.json'
import enUSToolMeta from '@/locales/en-US/toolMeta.json'
import zhCN from '@/locales/zh-CN/common.json'
import zhCNErrors from '@/locales/zh-CN/errors.json'
import zhCNHome from '@/locales/zh-CN/home.json'
import zhCNStats from '@/locales/zh-CN/stats.json'
import zhCNToolCommon from '@/locales/zh-CN/toolCommon.json'
import zhCNToolMeta from '@/locales/zh-CN/toolMeta.json'

/** 支持的语言。 */
export const SUPPORTED_LOCALES = ['zh-CN', 'en-US'] as const

/** 界面语言类型。 */
export type Locale = (typeof SUPPORTED_LOCALES)[number]

/** 默认语言。 */
export const DEFAULT_LOCALE: Locale = 'zh-CN'

/** 语言在 localStorage 中的键。 */
export const LOCALE_STORAGE_KEY = 'toolbit.locale'

/** 读取存储的语言；无效值回退到默认语言。 */
export function readStoredLocale(): Locale {
  if (typeof localStorage === 'undefined') {
    return DEFAULT_LOCALE
  }
  const stored = localStorage.getItem(LOCALE_STORAGE_KEY)
  return isLocale(stored) ? stored : DEFAULT_LOCALE
}

/** 判断是否为受支持的语言。 */
export function isLocale(value: unknown): value is Locale {
  return typeof value === 'string' && (SUPPORTED_LOCALES as readonly string[]).includes(value)
}

const messages = {
  'zh-CN': {
    common: zhCN,
    home: zhCNHome,
    stats: zhCNStats,
    tools: { common: zhCNToolCommon, ...zhCNToolMeta },
    errors: zhCNErrors,
  },
  'en-US': {
    common: enUS,
    home: enUSHome,
    stats: enUSStats,
    tools: { common: enUSToolCommon, ...enUSToolMeta },
    errors: enUSErrors,
  },
}

export const i18n = createI18n({
  legacy: false,
  globalInjection: true,
  locale: DEFAULT_LOCALE,
  fallbackLocale: 'en-US',
  missingWarn: false,
  fallbackWarn: false,
  messages,
})

/**
 * 登记单个工具的词条。
 *
 * 工具词条是运行期按需加载的（配合路由懒加载）。
 *
 * 这里**合并**而不是覆盖：`toolMeta.json` 已静态预置了
 * `tools.<slug>.name` 与 `tools.<slug>.description`，本函数只补上
 * per-tool 词条的其余字段（`actions` / `fields` / `results` …）。
 */
export function registerToolMessages(locale: Locale, slug: string, messages_: Record<string, unknown>): void {
  const target = i18n.global.messages.value[locale] as Record<string, Record<string, unknown>>
  if (!target.tools) {
    target.tools = {}
  }
  const existing = (target.tools[slug] ?? {}) as Record<string, unknown>
  target.tools[slug] = { ...existing, ...messages_ }
}
