/**
 * 工具图标一致性测试。
 *
 * 三条断言：
 *
 *   1. **覆盖**：每个工具都必须在 `TOOL_ICONS` 里登记专属图标。
 *      缺登记时 `toolIcon()` 会回落到分类图标，首页与侧栏里整片工具
 *      会共用同一个图形 —— 正是「图标重复」的根因。
 *   2. **互不相同**：不同工具的图标**渲染结果**必须不同。
 *      Iconify 的 alias 只是父图标的别名（如 `lucide:fingerprint` 是
 *      `lucide:fingerprint-pattern` 的别名），两个名字渲染出的是同一个图形，
 *      因此比较的是**图形**而不是名字。
 *   3. **已收录**：工具用到的图标必须存在于离线集合
 *      （`frontend/src/icons/icon-data.json`）里，否则界面渲染空白。
 *
 * 离线集合由 `scripts/gen-icon-data.mjs` 在构建前裁剪；
 * `frontend/vite.config.ts` 的 `iconDataPlugin` 会自动执行它，
 * 因此 `pnpm test` 读到的集合与源码同步。
 */
import { describe, expect, it } from 'vitest'

import iconData from '@/icons/icon-data.json'
import zhCNToolMeta from '@/locales/zh-CN/toolMeta.json'
import { TOOL_ICONS } from '@/tools/toolIcons'

/** 离线集合里的图标条目。 */
interface IconEntry {
  body: string
  attributes?: Record<string, unknown>
}

/** 离线集合里的 alias 条目。 */
interface IconAlias {
  parent: string
  props?: Record<string, unknown>
}

/** 图标集：图标名 → 条目；alias 名 → 别名条目。 */
interface IconCollection {
  icons: Record<string, IconEntry>
  aliases: Record<string, IconAlias>
}

const collections = iconData as unknown as Record<string, IconCollection>

/**
 * 取图标名对应的**渲染结果**指纹。
 *
 * 指纹 = 路径 + 渲染属性 + 变换；alias 解析到父图标后与父图标同指纹，
 * 因此两个名字只要指纹相同，界面上看起来就是同一个图标。
 *
 * @param name 图标名（`图标集:图标名`）
 * @returns 指纹；图标名不在离线集合里时返回 null
 */
function glyphFingerprint(name: string): string | null {
  // 按第一个冒号切分，避免解构下标在 noUncheckedIndexedAccess 下变成 undefined。
  const sep = name.indexOf(':')
  if (sep <= 0) {
    return null
  }
  const prefix = name.slice(0, sep)
  const icon = name.slice(sep + 1)
  const collection = collections[prefix]
  if (!collection) {
    return null
  }
  const direct = collection.icons[icon]
  if (direct) {
    return JSON.stringify([direct.body, direct.attributes ?? {}, {}])
  }
  const alias = collection.aliases[icon]
  if (!alias) {
    return null
  }
  const parent = collection.icons[alias.parent]
  if (!parent) {
    return null
  }
  return JSON.stringify([parent.body, parent.attributes ?? {}, alias.props ?? {}])
}

/** 全部工具 slug（`toolMeta.json` 与 catalog 双向覆盖，见 `scripts/check-docs.mjs`）。 */
const toolSlugs = Object.keys(zhCNToolMeta as Record<string, unknown>)

describe('toolIcons', () => {
  it('每个工具都登记了专属图标', () => {
    const missing = toolSlugs.filter((slug) => !(slug in TOOL_ICONS))
    expect(missing).toEqual([])
  })

  it('图标登记表没有多余的条目', () => {
    const extra = Object.keys(TOOL_ICONS).filter((slug) => !toolSlugs.includes(slug))
    expect(extra).toEqual([])
  })

  it('工具图标都已收录进离线集合', () => {
    const missing = Object.entries(TOOL_ICONS)
      .filter(([, name]) => glyphFingerprint(name) === null)
      .map(([slug, name]) => `${slug} → ${name}`)
    expect(missing).toEqual([])
  })

  it('不同工具的图标渲染结果互不相同', () => {
    const byGlyph = new Map<string, string[]>()
    for (const [slug, name] of Object.entries(TOOL_ICONS)) {
      const fingerprint = glyphFingerprint(name)
      if (fingerprint === null) {
        continue
      }
      const bucket = byGlyph.get(fingerprint) ?? []
      bucket.push(`${slug} → ${name}`)
      byGlyph.set(fingerprint, bucket)
    }
    const collisions = [...byGlyph.values()].filter((names) => names.length > 1)
    expect(collisions).toEqual([])
  })
})
