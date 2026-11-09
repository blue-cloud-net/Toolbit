/**
 * 折叠态侧栏的悬浮子菜单测试。
 *
 * 核心断言：悬浮菜单里的描述与工具卡片上的描述**逐字一致**
 * —— 两者读的是同一个静态 i18n 词条 `tools.<slug>.description`。
 */
import { enableAutoUnmount, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { afterEach, describe, expect, it } from 'vitest'
import { createRouter, createWebHistory, type Router } from 'vue-router'

import AppSidebar from '@/components/layout/AppSidebar.vue'
import { i18n } from '@/i18n'
import { useCatalogStore } from '@/stores/catalog'
import type { CategoryMeta, ToolMeta } from '@/types/tools'

/** 目录里的示例数据。 */
const CATEGORIES: CategoryMeta[] = [
  { slug: 'encoding', name: '编码转换', nameEn: 'Encoding', order: 1, icon: 'code' },
]

const TOOLS: ToolMeta[] = [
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
]

/** 构造带最小路由表的测试用 router。 */
function makeRouter(): Router {
  return createRouter({
    history: createWebHistory(),
    routes: [
      { path: '/', name: 'home', component: { template: '<div />' } },
      { path: '/recent', name: 'recent', component: { template: '<div />' } },
      { path: '/favorites', name: 'favorites', component: { template: '<div />' } },
      { path: '/c/:category', name: 'category', component: { template: '<div />' } },
      { path: '/tools/:slug', name: 'tool', component: { template: '<div />' } },
    ],
  })
}

/** 挂载折叠态侧栏并打开某个分类的悬浮子菜单。 */
async function openFlyout(): Promise<ReturnType<typeof mount>> {
  const router = makeRouter()
  await router.push('/')
  await router.isReady()

  const pinia = createPinia()
  setActivePinia(pinia)
  const catalog = useCatalogStore()
  catalog.applyCatalog({ version: 1, categories: CATEGORIES, tools: TOOLS })

  const wrapper = mount(AppSidebar, {
    props: { collapsed: true },
    global: { plugins: [router, pinia, i18n] },
    attachTo: document.body,
  })
  await wrapper.vm.$nextTick()

  // 悬浮子菜单由 rail 上的分类图标触发。
  const rail = wrapper.find('a.sidebar__category--rail')
  if (!rail.exists()) {
    throw new Error('未找到折叠态的分类图标')
  }
  await rail.trigger('mouseenter')
  await wrapper.vm.$nextTick()
  return wrapper
}

// 包装器自动卸载：避免跨用例泄漏。
enableAutoUnmount(afterEach)

describe('折叠态悬浮子菜单', () => {
  it('菜单项显示工具描述', async () => {
    await openFlyout()

    const desc = document.querySelector('.nav-flyout__desc')
    expect(desc?.textContent?.trim()).toBe(
      '在文本与 Base64 之间互转，支持标准与 URL 安全变体互转。',
    )
  })

  it('描述与工具卡片上的描述逐字一致', async () => {
    await openFlyout()

    const flyoutDesc = document.querySelector('.nav-flyout__desc')?.textContent?.trim()
    expect(flyoutDesc).toBe(i18n.global.t('tools.base64.description'))
  })

  it('描述不是英文名', async () => {
    await openFlyout()

    const flyoutDesc = document.querySelector('.nav-flyout__desc')?.textContent?.trim()
    expect(flyoutDesc).not.toBe(TOOLS[0]?.nameEn)
  })
})
