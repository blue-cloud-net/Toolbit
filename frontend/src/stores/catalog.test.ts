/**
 * 工具目录 store 测试。
 *
 * 核心断言：**禁用的工具不进入任何列表**——
 * 侧栏、首页、分类页、搜索与命令面板都由 `visibleTools` 派生，
 * 因此前端与后端（`TOOL_DISABLED`）构成双重拦截。
 */
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it } from 'vitest'

import { useCatalogStore } from '@/stores/catalog'
import type { CatalogResponse } from '@/types/tools'

/** 目录里的示例数据：一个启用、一个禁用。 */
const CATALOG: CatalogResponse = {
  version: 1,
  categories: [{ slug: 'encoding', name: '编码转换', nameEn: 'Encoding', order: 1, icon: 'code' }],
  tools: [
    {
      slug: 'base64',
      category: 'encoding',
      order: 1,
      name: 'Base64 编解码',
      nameEn: 'Base64 Codec',
      enabled: true,
      transport: 'json',
      rateClass: 'light',
      maxBodyBytes: 1024,
      timeoutMs: 5000,
      sensitive: false,
      requiresNetwork: false,
      autoRun: true,
      wide: false,
      i18nKey: 'tools.base64',
    },
    {
      slug: 'legacy-codec',
      category: 'encoding',
      order: 2,
      name: '旧版编解码',
      nameEn: 'Legacy Codec',
      enabled: false,
      transport: 'json',
      rateClass: 'light',
      maxBodyBytes: 1024,
      timeoutMs: 5000,
      sensitive: false,
      requiresNetwork: false,
      autoRun: false,
      wide: false,
      i18nKey: 'tools.legacy-codec',
    },
  ],
}

describe('工具目录 store', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
  })

  it('visibleTools 排除已禁用的工具', () => {
    const catalog = useCatalogStore()
    catalog.applyCatalog(CATALOG)
    expect(catalog.visibleTools.map((tool) => tool.slug)).toEqual(['base64'])
  })

  it('按分类取工具时排除已禁用的工具', () => {
    const catalog = useCatalogStore()
    catalog.applyCatalog(CATALOG)
    expect(catalog.getToolsByCategory('encoding').map((tool) => tool.slug)).toEqual(['base64'])
  })

  it('isDisabled 判定单个工具的启用状态', () => {
    const catalog = useCatalogStore()
    catalog.applyCatalog(CATALOG)
    expect(catalog.isDisabled('legacy-codec')).toBe(true)
    expect(catalog.isDisabled('base64')).toBe(false)
    expect(catalog.isDisabled('not-in-catalog')).toBe(false)
  })

  it('getTool 仍能取到已禁用的工具（用于展示「已下线」状态）', () => {
    const catalog = useCatalogStore()
    catalog.applyCatalog(CATALOG)
    expect(catalog.getTool('legacy-codec')).toBeDefined()
  })
})
