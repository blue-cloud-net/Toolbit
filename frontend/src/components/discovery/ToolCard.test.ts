/**
 * 工具卡片组件测试。
 *
 * 核心断言：卡片第二行显示的是**当前语言的描述**，
 * 而不是英文名（`nameEn`）—— 描述是静态 i18n 词条，
 * 首帧即可读到，卡片 / 折叠侧栏的悬浮菜单 / 工具页共用同一个 key。
 */
import { enableAutoUnmount, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { afterEach, describe, expect, it } from 'vitest'
import { createRouter, createWebHistory, type Router } from 'vue-router'

import ToolCard from '@/components/discovery/ToolCard.vue'
import { i18n } from '@/i18n'
import { useCatalogStore } from '@/stores/catalog'
import type { ToolMeta } from '@/types/tools'

/** 目录里的示例数据。 */
const CATEGORIES = [
  { slug: 'encoding', name: '编码转换', nameEn: 'Encoding', order: 1, icon: 'code' },
]

const TOOL: ToolMeta = {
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
}

/** 构造带最小路由表的测试用 router。 */
function makeRouter(): Router {
  return createRouter({
    history: createWebHistory(),
    routes: [
      { path: '/', name: 'home', component: { template: '<div />' } },
      { path: '/tools/:slug', name: 'tool', component: { template: '<div />' } },
    ],
  })
}

/** 挂载工具卡片。 */
async function mountCard(): Promise<ReturnType<typeof mount>> {
  const router = makeRouter()
  await router.push('/')
  await router.isReady()

  const pinia = createPinia()
  setActivePinia(pinia)
  const catalog = useCatalogStore()
  catalog.applyCatalog({ version: 1, categories: CATEGORIES, tools: [TOOL] })

  const wrapper = mount(ToolCard, {
    props: { tool: TOOL },
    global: { plugins: [router, pinia, i18n] },
  })
  await wrapper.vm.$nextTick()
  return wrapper
}

// 包装器自动卸载：避免跨用例泄漏。
enableAutoUnmount(afterEach)

describe('ToolCard', () => {
  it('第二行显示中文描述，而不是英文名', async () => {
    const wrapper = await mountCard()

    const desc = wrapper.find('.tool-card__desc')
    expect(desc.exists()).toBe(true)
    expect(desc.text()).toBe('在文本与 Base64 之间互转，支持标准与 URL 安全变体互转。')
    expect(desc.text()).not.toBe(TOOL.nameEn)
  })

  it('标题显示当前语言的工具名', async () => {
    const wrapper = await mountCard()

    expect(wrapper.find('.tool-card__title').text()).toBe(TOOL.name)
  })

  it('描述与语言包中的词条逐字一致', async () => {
    const wrapper = await mountCard()

    // 直接读 i18n 实例：卡片、悬浮菜单、工具页读的是同一个 key。
    expect(wrapper.find('.tool-card__desc').text()).toBe(
      i18n.global.t('tools.base64.description'),
    )
  })

  it('切换到 en-US 后显示英文描述', async () => {
    const before = i18n.global.locale.value
    i18n.global.locale.value = 'en-US'
    try {
      const wrapper = await mountCard()

      expect(wrapper.find('.tool-card__desc').text()).toBe(
        'Convert between text and Base64, and switch between the standard and URL-safe variants.',
      )
    } finally {
      i18n.global.locale.value = before
    }
  })
})
