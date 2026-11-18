/**
 * 「关于」弹窗组件测试。
 *
 * 核心断言：
 *   - 打开后拉取 `/api/v1/meta` 并展示目录的状态（来源、哈希、更新时间）；
 *   - 后端不可用时**降级**：不报错、不空白，只提示「服务信息不可用」。
 */
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'

import AboutDialog from '@/components/layout/AboutDialog.vue'
import { i18n } from '@/i18n'
import type { MetaResponse } from '@/types/api'

enableAutoUnmount(afterEach)

/** meta 接口的示例响应。 */
const META: MetaResponse = {
  name: 'Toolbit',
  version: '1.2.3',
  commit: 'abc1234',
  builtAt: '2026-11-09T10:00:00Z',
  goVersion: 'go1.27.2',
  locales: ['zh-CN', 'en-US'],
  defaultLocale: 'zh-CN',
  features: { network: true, stats: false, rateLimit: true },
  apiVersion: 'v1',
  catalog: {
    schemaVersion: 1,
    total: 108,
    enabled: 108,
    source: 'file',
    path: '/etc/toolbit/tools.yaml',
    hash: '2cd9503b',
    updatedAt: '2026-11-09T13:59:02+08:00',
  },
}

/** mock fetch：按路径返回不同响应。 */
function mockFetch(handler: (path: string) => { status: number; body: unknown }): void {
  vi.stubGlobal(
    'fetch',
    vi.fn(async (input: RequestInfo | URL) => {
      const path = String(input)
      const { status, body } = handler(path)
      return {
        ok: status >= 200 && status < 300,
        status,
        headers: new Headers(),
        json: async () => body,
      } as Response
    }),
  )
}

/** 构造信封格式的成功响应。 */
function ok(data: unknown): { status: number; body: unknown } {
  return {
    status: 200,
    body: { code: 0, message: 'ok', data, error: null, meta: { warnings: [] } },
  }
}

describe('AboutDialog', () => {
  it('展示服务版本与目录状态', async () => {
    mockFetch(() => ok(META))

    const wrapper = mount(AboutDialog, {
      props: { modelValue: true },
      global: { plugins: [i18n] },
      attachTo: document.body,
    })
    await flushPromises()
    await wrapper.vm.$nextTick()

    const text = wrapper.text()
    expect(text).toContain('1.2.3')
    expect(text).toContain('2cd9503b')
    expect(text).toContain('/etc/toolbit/tools.yaml')
    expect(text).toContain('108')
    expect(text).toContain('108')
  })

  it('后端不可用时降级而不报错', async () => {
    mockFetch(() => ({ status: 500, body: {} }))

    const wrapper = mount(AboutDialog, {
      props: { modelValue: true },
      global: { plugins: [i18n] },
      attachTo: document.body,
    })
    await flushPromises()
    await wrapper.vm.$nextTick()

    // 不显示目录信息，但页面仍可读。
    expect(wrapper.text()).not.toContain('2cd9503b')
    expect(wrapper.text()).toContain('无法获取服务信息')
  })

  it('关闭时向父组件发出事件', async () => {
    mockFetch(() => ok(META))

    const wrapper = mount(AboutDialog, {
      props: { modelValue: true },
      global: { plugins: [i18n] },
      attachTo: document.body,
    })
    await flushPromises()

    // 弹窗的关闭由 ElDialog 内部处理，但 v-model 的契约必须成立：
    // visible 的 setter 会向父组件发 update:modelValue。
    const visible = wrapper.vm as unknown as { visible: boolean }
    expect(visible.visible).toBe(true)
    visible.visible = false
    await wrapper.vm.$nextTick()

    expect(wrapper.emitted('update:modelValue')).toEqual([[false]])
  })
})
