/**
 * 工具页路由容器的**懒加载竞态**回归测试。
 *
 * **回归守卫**：
 *
 * 1. 快速从 A 切换到 B 时，A 的 import 晚于 B 完成，
 *    也不能把 A 的组件写进 B 的页面（用户会看到 B 的地址却在操作 A）。
 * 2. 词条登记必须用**发起时**的 slug：A 的词条不能登记到 B 名下。
 *
 * 竞态用「可控 Promise」复现：先 resolve B，再 resolve A。
 */
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { defineComponent, h } from 'vue'

import { i18n } from '@/i18n'
import ToolView from '@/views/ToolView.vue'

const { loaders, registrations } = vi.hoisted(() => ({
  /** 工具 slug → 加载器。 */
  loaders: new Map<string, () => Promise<unknown>>(),
  /** 已登记的词条（lang, slug）。 */
  registrations: [] as Array<{ lang: string; slug: string }>,
}))

vi.mock('@/tools', () => ({
  isImplemented: (slug: string) => loaders.has(slug),
  getToolLoader: (slug: string) => loaders.get(slug),
}))

vi.mock('@/i18n', async () => {
  const actual = await vi.importActual<Record<string, unknown>>('@/i18n')
  return {
    ...actual,
    registerToolMessages: (lang: string, slug: string) => {
      registrations.push({ lang, slug })
    },
  }
})

/** 构造一个带标记的组件。 */
function markedComponent(marker: string) {
  return defineComponent({
    name: marker,
    setup() {
      return () => h('div', { class: 'tool-marker' }, marker)
    },
  })
}

/** 构造可控的加载器。 */
function deferredLoader(marker: string) {
  let resolveFn: ((value: unknown) => void) | null = null
  const promise = new Promise((resolve) => {
    resolveFn = resolve
  })
  const loader = () =>
    promise.then(() => ({
      default: markedComponent(marker),
      messages: { 'zh-CN': { marker } },
    }))
  return {
    loader,
    resolve: () => {
      resolveFn?.(null)
    },
  }
}

/** 挂载工具页。 */
function mountView(slug: string) {
  const pinia = createPinia()
  return mount(ToolView, {
    props: { slug },
    global: { plugins: [pinia, i18n] },
  })
}

describe('ToolView 懒加载竞态', () => {
  beforeEach(() => {
    loaders.clear()
    registrations.length = 0
  })

  it('A 慢 B 快时只渲染 B 的组件', async () => {
    const a = deferredLoader('tool-a')
    const b = deferredLoader('tool-b')
    loaders.set('tool-a', a.loader)
    loaders.set('tool-b', b.loader)

    const wrapper = mountView('tool-a')
    await flushPromises()

    // 切换到 B。
    await wrapper.setProps({ slug: 'tool-b' })
    await flushPromises()

    // B 先完成。
    b.resolve()
    await flushPromises()

    // A 后完成（逆序）。
    a.resolve()
    await flushPromises()

    const marker = wrapper.find('.tool-marker')
    expect(marker.exists()).toBe(true)
    expect(marker.text()).toBe('tool-b')
  })

  it('词条登记使用发起时的 slug', async () => {
    const a = deferredLoader('tool-a')
    const b = deferredLoader('tool-b')
    loaders.set('tool-a', a.loader)
    loaders.set('tool-b', b.loader)

    const wrapper = mountView('tool-a')
    await flushPromises()
    await wrapper.setProps({ slug: 'tool-b' })
    await flushPromises()

    b.resolve()
    await flushPromises()
    a.resolve()
    await flushPromises()

    // 只有 B 的词条被登记，且登记在 B 名下：
    // A 的结果被丢弃，不能把 A 的词条登记到 B 名下。
    expect(registrations).toEqual([{ lang: 'zh-CN', slug: 'tool-b' }])
  })
})
