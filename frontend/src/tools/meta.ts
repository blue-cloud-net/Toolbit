/**
 * 工具元信息（名称与描述）的**唯一来源**。
 *
 * 数据来自 `locales/<lang>/toolMeta.json`（静态装配，见 `src/i18n/index.ts`）：
 * 每个 slug 一条 `{ name, description }`。
 *
 * 为什么不用 `t()`：
 *   - 命令面板与全局搜索需要**同时**拿到中英两种语言（`label` / `labelEn`），
 *     `t()` 一次只返回当前语言；
 *   - 名称与描述要在**进入工具页之前**就可用（侧栏、卡片、搜索），
 *     per-tool 词条那时尚未登记。
 *
 * 缺失时回落到 slug 本身，保证界面不出现空串。
 */
import enHome from '@/locales/en-US/home.json'
import enToolMeta from '@/locales/en-US/toolMeta.json'
import zhHome from '@/locales/zh-CN/home.json'
import zhToolMeta from '@/locales/zh-CN/toolMeta.json'

/** 单个工具的元信息。 */
export interface ToolMetaEntry {
  /** 工具名称。 */
  name: string
  /** 一句话描述。 */
  description: string
}

/** 界面语言。 */
export type MetaLocale = string

/**
 * 归一化语言代码。
 *
 * `vue-i18n` 的 `locale` 是 `string`（可含任意 BCP 47 标签），
 * 而本项目只支持两种语言。未知语言按 `en-US` 处理——
 * 与 `i18n/index.ts` 的 `fallbackLocale` 保持一致。
 */
function normalize(locale: MetaLocale): 'zh-CN' | 'en-US' {
  return locale === 'zh-CN' ? 'zh-CN' : 'en-US'
}

/** 中文元信息表：slug → 元信息。 */
const ZH: Record<string, ToolMetaEntry> = zhToolMeta as Record<string, ToolMetaEntry>

/** 英文元信息表：slug → 元信息。 */
const EN: Record<string, ToolMetaEntry> = enToolMeta as Record<string, ToolMetaEntry>

/** 中文分类名表。 */
const CATEGORY_ZH: Record<string, string> = zhHome.categories as Record<string, string>

/** 英文分类名表。 */
const CATEGORY_EN: Record<string, string> = enHome.categories as Record<string, string>

/**
 * 取工具名称。
 *
 * 缺失时回落到 slug 本身。
 */
export function toolName(slug: string, locale: MetaLocale = 'zh-CN'): string {
  const entry = normalize(locale) === 'en-US' ? EN[slug] : ZH[slug]
  return entry?.name ?? slug
}

/**
 * 同时取中英两个名称。
 *
 * 供命令面板与全局搜索使用：它们要一次拿到两种语言做匹配。
 */
export function toolNames(slug: string): { zh: string; en: string } {
  return {
    zh: ZH[slug]?.name ?? slug,
    en: EN[slug]?.name ?? slug,
  }
}

/**
 * 取工具描述。
 *
 * 缺失时返回空串（描述是可选的补充信息，不可用时留空比显示 slug 更合适）。
 */
export function toolDescription(slug: string, locale: MetaLocale = 'zh-CN'): string {
  const entry = normalize(locale) === 'en-US' ? EN[slug] : ZH[slug]
  return entry?.description ?? ''
}

/**
 * 取分类名称。
 *
 * 分类名由 `home.json` 的 `home.categories.<slug>` 提供，
 * 与工具元信息分属不同命名空间（分类是站点结构，不是工具属性）。
 */
export function categoryName(slug: string, locale: MetaLocale = 'zh-CN'): string {
  const table = normalize(locale) === 'en-US' ? CATEGORY_EN : CATEGORY_ZH
  return table[slug] ?? slug
}
