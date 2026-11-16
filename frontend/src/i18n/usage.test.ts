/**
 * 词条引用完整性测试。
 *
 * 工具页里 `t('tools.<slug>.<path>')` 的**字面量**引用，
 * 必须在对应语言包中真实存在——否则界面会直接显示原始键名
 * （如 `tools.keygen.views.summary`），而不是译文。
 *
 * 词条目录用 `import.meta.glob` 静态收集，
 * 工具页源码用 `import.meta.glob` 静态读取，
 * 新增工具时无需修改本文件。
 */
import { describe, expect, it } from 'vitest'

import zhCNToolCommon from '@/locales/zh-CN/toolCommon.json'
import zhCNToolMeta from '@/locales/zh-CN/toolMeta.json'

/** 工具页源码。 */
const TOOL_SOURCES = import.meta.glob<string>('/src/tools/*/*/Tool.vue', {
  eager: true,
  query: '?raw',
  import: 'default',
})

/** 工具词条：按语言分组的 slug → 词条。 */
const TOOL_MESSAGES = import.meta.glob<Record<string, unknown>>('/src/locales/*/tools/*.json', {
  eager: true,
})

/**
 * 工具名称与描述：slug → 元信息。
 *
 * 二者**单独**放在 `toolMeta.json`（静态装配），不在 per-tool 词条里。
 *
 * 这里用**直接 import**而不是 `import.meta.glob`：Vite 在开发模式下会把 JSON
 * 的顶层键转成命名导出，glob 拿到的是「模块命名空间」而非 JSON 本身
 * （含连字符的 slug 根本不会成为合法导出名）。直接 import 拿到的是 `default`，
 * 即完整的 JSON 对象。
 */
const ZH_TOOL_META = zhCNToolMeta as Record<string, { name: string; description: string }>

/**
 * 字面量键引用：`t('tools.<slug>.<path>')`。
 *
 * `tools.common.*` 是工具页通用 chrome（`toolCommon.json`），不是某个工具的词条，
 * 用负向断言排除，避免被当成 slug `common`。
 */
const LITERAL_KEY = /t\(\s*'tools\.(?!common\.)([a-z0-9-]+)\.([A-Za-z0-9_.-]+)'\s*\)/g

/** 字面量键引用：`t('tools.common.<path>')` —— 工具页通用 chrome。 */
const COMMON_KEY = /t\(\s*'tools\.common\.([A-Za-z0-9_.-]+)'\s*\)/g

/**
 * 模板字面量键引用：`t(`tools.<slug>.<prefix>.${name}`)`。
 *
 * 变量部分算不出具体 key，但**静态前缀**（`<slug>.<prefix>`）是可以求值的：
 * 只要该前缀对应的**分组**真实存在，展开后的 key 就不会落到「原始键名」上。
 * 因此这里**不**整文件跳过，而是逐个校验前缀（见下方「动态键静态前缀」测试）。
 */
const DYNAMIC_KEY = /t\(\s*`tools\.(?!common\.)([a-z0-9-]+)\.([A-Za-z0-9_.-]+?)\.\$\{/g

/** 读取词条中的叶子路径集合。 */
function leafPaths(value: unknown, prefix = ''): Set<string> {
  if (value === null || typeof value !== 'object' || Array.isArray(value)) {
    return new Set([prefix])
  }
  const paths = new Set<string>()
  for (const [key, child] of Object.entries(value as Record<string, unknown>)) {
    for (const path of leafPaths(child, prefix === '' ? key : `${prefix}.${key}`)) {
      paths.add(path)
    }
  }
  return paths
}

/**
 * 收集工具页里所有字面量键引用：slug + 路径。
 *
 * **不再**因为文件里出现模板字面量键就整文件跳过 —— 那会让同一文件里
 * 几十条**可以静态求出**的字面量引用失去校验（曾有 34 个文件 / 857 条引用
 * 因此无人看管，导致 12 个工具的 `views` 词条缺失却无人发现）。
 * 动态键本身另由「动态键静态前缀」测试兜底。
 */
function literalUsages(): Array<{ slug: string; path: string; file: string }> {
  const usages: Array<{ slug: string; path: string; file: string }> = []
  for (const [file, source] of Object.entries(TOOL_SOURCES)) {
    for (const match of source.matchAll(LITERAL_KEY)) {
      const slug = match[1]
      const path = match[2]
      if (slug !== undefined && path !== undefined) {
        usages.push({ slug, path, file })
      }
    }
  }
  return usages
}

describe('工具词条引用', () => {
  const usages = literalUsages()

  it('工具页存在字面量键引用', () => {
    expect(usages.length).toBeGreaterThan(500)
  })

  it.each(
    (() => {
      const seen = new Map<string, { slug: string; path: string; file: string }>()
      for (const usage of usages) {
        seen.set(`${usage.slug}.${usage.path}`, usage)
      }
      return [...seen.entries()].map(([key, usage]) => ({ key, ...usage }))
    })(),
  )('$key 在语言包中存在', ({ slug, path }) => {
    // `name` 与 `description` 单独存放在 `toolMeta.json`，其余字段在 per-tool 词条里。
    if (path === 'description' || path === 'name') {
      expect(
        ZH_TOOL_META[slug]?.[path],
        `zh-CN/toolMeta.json 缺少工具 ${slug} 的 ${path}，界面会显示原始键名`,
      ).toBeTruthy()
      return
    }
    const messages = TOOL_MESSAGES[`/src/locales/zh-CN/tools/${slug}.json`]
    expect(messages, `工具 ${slug} 缺少 zh-CN 词条`).toBeDefined()
    const paths = leafPaths(messages)
    expect(
      paths.has(path),
      `zh-CN/tools/${slug}.json 缺少键 "${path}"，界面会显示原始键名`,
    ).toBe(true)
  })

  it('每个工具都有对应词条', () => {
    const slugs = new Set(usages.map((usage) => usage.slug))
    for (const slug of slugs) {
      expect(
        TOOL_MESSAGES[`/src/locales/zh-CN/tools/${slug}.json`],
        `工具 ${slug} 缺少 zh-CN 词条`,
      ).toBeDefined()
    }
  })
})

/**
 * 动态键的**静态前缀**引用：`t(`tools.<slug>.<prefix>.${name}`)`。
 *
 * 变量部分无法静态求值，但前缀必须是一个真实存在的**对象分组**——
 * 否则展开后的 key 一定落空、界面显示原始键名。
 * 这条校验是「不整文件跳过」的配套：动态键与字面量键各有各的兜底。
 */
describe('工具页动态键静态前缀', () => {
  /** slug + 前缀（去重）。 */
  const prefixes = (() => {
    const seen = new Map<string, { slug: string; prefix: string; file: string }>()
    for (const [file, source] of Object.entries(TOOL_SOURCES)) {
      for (const match of source.matchAll(DYNAMIC_KEY)) {
        const slug = match[1]
        const prefix = match[2]
        if (slug !== undefined && prefix !== undefined) {
          seen.set(`${slug}.${prefix}`, { slug, prefix, file })
        }
      }
    }
    return [...seen.entries()].map(([key, value]) => ({ key, ...value }))
  })()

  it('存在动态键引用', () => {
    expect(prefixes.length).toBeGreaterThan(0)
  })

  it.each(prefixes)('$key 的分组在语言包中存在', ({ slug, prefix }) => {
    const messages = TOOL_MESSAGES[`/src/locales/zh-CN/tools/${slug}.json`]
    expect(messages, `工具 ${slug} 缺少 zh-CN 词条`).toBeDefined()

    // 逐段下钻，前缀的**每一段**都必须是对象分组（而不是叶子字符串）。
    let node: unknown = messages
    for (const part of prefix.split('.')) {
      expect(
        node !== null && typeof node === 'object' && part in (node as Record<string, unknown>),
        `zh-CN/tools/${slug}.json 缺少分组 "${prefix}"（下钻到 "${part}" 时失败），界面会显示原始键名`,
      ).toBe(true)
      node = (node as Record<string, unknown>)[part]
    }
    expect(
      node !== null && typeof node === 'object',
      `zh-CN/tools/${slug}.json 的 "${prefix}" 必须是对象分组，展开后的键才能存在`,
    ).toBe(true)
  })
})

describe('工具页通用 chrome 引用', () => {
  /** `tools.common.*` 的字面量引用路径（去重）。 */
  const paths = (() => {
    const seen = new Set<string>()
    for (const source of Object.values(TOOL_SOURCES)) {
      for (const match of source.matchAll(COMMON_KEY)) {
        const path = match[1]
        if (path !== undefined) {
          seen.add(path)
        }
      }
    }
    return [...seen].sort()
  })()

  it('存在字面量键引用', () => {
    expect(paths.length).toBeGreaterThan(0)
  })

  it.each(paths)('tools.common.%s 在语言包中存在', (path) => {
    expect(
      leafPaths(zhCNToolCommon).has(path),
      `zh-CN/toolCommon.json 缺少键 "common.${path}"，界面会显示原始键名`,
    ).toBe(true)
  })
})
