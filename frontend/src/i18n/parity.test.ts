/**
 * 词条一致性测试。
 *
 * `zh-CN` 与 `en-US` 的 key 集合**必须**完全一致；
 * 工具词条**必须**覆盖 i18n.md §4 规定的必备字段。
 *
 * 工具名称与描述单独放在 `toolMeta.json`（静态装配），
 * 与 per-tool 词条（运行期登记）分开校验。
 *
 * 工具词条目录用 `import.meta.glob` 静态收集，
 * 新增工具时无需修改本文件。
 */
import { describe, expect, it } from 'vitest'

import enUSCommon from '@/locales/en-US/common.json'
import enUSErrors from '@/locales/en-US/errors.json'
import enUSHome from '@/locales/en-US/home.json'
import enUSToolCommon from '@/locales/en-US/toolCommon.json'
import enUSToolMeta from '@/locales/en-US/toolMeta.json'
import zhCNCommon from '@/locales/zh-CN/common.json'
import zhCNErrors from '@/locales/zh-CN/errors.json'
import zhCNHome from '@/locales/zh-CN/home.json'
import zhCNToolCommon from '@/locales/zh-CN/toolCommon.json'
import zhCNToolMeta from '@/locales/zh-CN/toolMeta.json'

/** 工具词条：按语言分组的 slug → 词条。 */
const TOOL_MESSAGES = import.meta.glob<Record<string, unknown>>('/src/locales/*/tools/*.json', {
  eager: true,
})

/** 收集某个 slug 在两种语言下的词条。 */
function toolMessages(slug: string): { zh: unknown; en: unknown } {
  const zh = TOOL_MESSAGES[`/src/locales/zh-CN/tools/${slug}.json`]
  const en = TOOL_MESSAGES[`/src/locales/en-US/tools/${slug}.json`]
  if (!zh || !en) {
    throw new Error(`工具 ${slug} 的词条缺失（zh 或 en）`)
  }
  return { zh, en }
}

/** 已实现的工具 slug（由词条目录推导）。 */
const TOOL_SLUGS = [...new Set(
  Object.keys(TOOL_MESSAGES)
    .map((path) => path.match(/^\/src\/locales\/zh-CN\/tools\/(.+)\.json$/)?.[1])
    .filter((slug): slug is string => Boolean(slug)),
)].sort()

/** 递归收集叶子 key 路径。 */
function leafKeys(value: unknown, prefix = ''): string[] {
  if (value === null || typeof value !== 'object') {
    return [prefix]
  }
  if (Array.isArray(value)) {
    return [prefix]
  }
  return Object.entries(value as Record<string, unknown>).flatMap(([key, child]) =>
    leafKeys(child, prefix === '' ? key : `${prefix}.${key}`),
  )
}

/** 命名空间对照表。 */
const NAMESPACES: { name: string; zh: unknown; en: unknown }[] = [
  { name: 'common', zh: zhCNCommon, en: enUSCommon },
  { name: 'home', zh: zhCNHome, en: enUSHome },
  { name: 'tools.common', zh: zhCNToolCommon, en: enUSToolCommon },
  { name: 'tools（元信息）', zh: zhCNToolMeta, en: enUSToolMeta },
  { name: 'errors', zh: zhCNErrors, en: enUSErrors },
]

/** 工具词条必备字段（`name` 与 `description` 单独放在 `toolMeta.json`）。 */
const TOOL_FIELDS = [
  'actions',
  'fields',
  'options',
  'results',
  'examples',
  'hints',
  'faq',
]

describe.each(NAMESPACES)('$name', ({ zh, en }) => {
  it('双语 key 集合一致', () => {
    expect(leafKeys(zh).sort()).toEqual(leafKeys(en).sort())
  })
})

describe('工具词条', () => {
  it('zh-CN 与 en-US 的工具 slug 集合一致', () => {
    const zhSlugs = Object.keys(TOOL_MESSAGES)
      .filter((path) => path.includes('/zh-CN/'))
      .map((path) => path.split('/').pop()!.replace(/\.json$/, ''))
      .sort()
    const enSlugs = Object.keys(TOOL_MESSAGES)
      .filter((path) => path.includes('/en-US/'))
      .map((path) => path.split('/').pop()!.replace(/\.json$/, ''))
      .sort()
    expect(zhSlugs).toEqual(enSlugs)
  })

  it.each(TOOL_SLUGS)('%s 覆盖必备字段', (slug) => {
    const { zh, en } = toolMessages(slug)
    for (const field of TOOL_FIELDS) {
      expect(Object.keys(zh as Record<string, unknown>)).toContain(field)
      expect(Object.keys(en as Record<string, unknown>)).toContain(field)
    }
  })

  it.each(TOOL_SLUGS)('%s 的示例与 FAQ 非空', (slug) => {
    const { zh, en } = toolMessages(slug)
    for (const messages of [zh, en] as { examples: unknown[]; faq: unknown[] }[]) {
      expect(messages.examples.length).toBeGreaterThan(0)
      expect(messages.faq.length).toBeGreaterThan(0)
    }
  })

  it.each(TOOL_SLUGS)('%s 的双语 key 集合一致', (slug) => {
    const { zh, en } = toolMessages(slug)
    expect(leafKeys(zh).sort()).toEqual(leafKeys(en).sort())
  })
})

describe('错误码词条', () => {
  it('覆盖全部错误码与警告码', () => {
    // 与 backend/internal/toolerr 的注册表条目数量保持一致（70 + 19）。
    expect(Object.keys(zhCNErrors)).toHaveLength(89)
    expect(Object.keys(enUSErrors)).toHaveLength(89)
  })
})

/**
 * 工具名称与描述。
 *
 * 二者是**唯一**来源（`toolMeta.json`），由工具卡片、折叠侧栏的悬浮菜单、
 * 搜索与工具页共用 → 四处文案必然逐字一致。
 */
describe('工具元信息', () => {
  /** 元信息词条：slug → { name, description }。 */
  const zhMeta = zhCNToolMeta as Record<string, { name: string; description: string }>
  const enMeta = enUSToolMeta as Record<string, { name: string; description: string }>

  it('zh-CN 与 en-US 的 slug 集合一致', () => {
    expect(Object.keys(zhMeta).sort()).toEqual(Object.keys(enMeta).sort())
  })

  it('slug 集合与 per-tool 词条目录一致', () => {
    expect(Object.keys(zhMeta).sort()).toEqual([...TOOL_SLUGS].sort())
  })

  it.each(TOOL_SLUGS)('%s 有非空名称与描述', (slug) => {
    expect(zhMeta[slug]?.name?.trim(), `zh-CN 缺少 ${slug} 的名称`).toBeTruthy()
    expect(enMeta[slug]?.name?.trim(), `en-US 缺少 ${slug} 的名称`).toBeTruthy()
    expect(zhMeta[slug]?.description?.trim(), `zh-CN 缺少 ${slug} 的描述`).toBeTruthy()
    expect(enMeta[slug]?.description?.trim(), `en-US 缺少 ${slug} 的描述`).toBeTruthy()
  })

  it('名称与描述不在 per-tool 词条里重复存放', () => {
    for (const slug of TOOL_SLUGS) {
      const { zh } = toolMessages(slug)
      const keys = Object.keys(zh as Record<string, unknown>)
      expect(keys).not.toContain('description')
      expect(keys).not.toContain('name')
      expect(keys).not.toContain('category')
    }
  })
})

/**
 * 顶层重复键检测。
 *
 * JSON 允许重复键，但解析器**只保留最后一个**：
 * 后写的分组会**静默遮蔽**先写的同名分组，界面于是显示原始键名
 * （如 `tools.common.cert.blocks`）而没有任何编译期报错。
 *
 * 这里按「顶层键只出现一次」来兜底：语言包的顶层都是固定分组，
 * 重复只可能是事故。
 */
/** 语言包原文：用于检测重复键（JSON 解析会丢掉重复项）。 */
const LOCALE_RAW = import.meta.glob<string>('/src/locales/*/*.json', {
  eager: true,
  query: '?raw',
  import: 'default',
})

describe('语言包顶层键', () => {
  const NAMESPACE_FILES = [
    'common',
    'home',
    'toolCommon',
    'toolMeta',
    'errors',
  ] as const

  it.each(NAMESPACE_FILES)('%s 没有重复的顶层键', (name) => {
    const seen = new Set<string>()
    const duplicates: string[] = []
    for (const lang of ['zh-CN', 'en-US']) {
      const text = LOCALE_RAW[`/src/locales/${lang}/${name}.json`]
      if (!text) {
        throw new Error(`语言包 ${lang}/${name}.json 缺失`)
      }
      for (const match of text.matchAll(/^ {2}"([^"]+)":/gm)) {
        const key = match[1]
        if (key === undefined) {
          continue
        }
        if (seen.has(`${lang}.${key}`)) {
          duplicates.push(`${lang}.${key}`)
        }
        seen.add(`${lang}.${key}`)
      }
    }
    expect(duplicates).toEqual([])
  })
})
