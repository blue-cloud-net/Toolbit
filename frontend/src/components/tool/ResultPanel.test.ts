/**
 * ResultPanel 组件测试：四态渲染。
 */
import { mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import { h, ref, nextTick } from 'vue'

import { automaticRunKey } from '@/composables/runOrigin'
import DownloadButton from '@/components/tool/DownloadButton.vue'
import ResultPanel from '@/components/tool/ResultPanel.vue'
import { i18n } from '@/i18n'

/** 统一的挂载选项。 */
const mountOptions = { global: { plugins: [i18n] } }

describe('ResultPanel', () => {
  it('idle 显示占位提示', () => {
    const wrapper = mount(ResultPanel, { ...mountOptions, props: { state: 'idle' } })

    expect(wrapper.text()).toContain('尚未运行')
    expect(wrapper.find('pre').exists()).toBe(false)
  })

  it('loading 显示运行中', () => {
    const wrapper = mount(ResultPanel, { ...mountOptions, props: { state: 'loading' } })

    expect(wrapper.text()).toContain('运行中')
  })

  it('success 渲染结果并提供复制按钮', () => {
    const wrapper = mount(ResultPanel, {
      ...mountOptions,
      props: {
        state: 'success',
        text: 'SGVsbG8=',
        meta: { durationMs: 4, inputBytes: 5, outputBytes: 8, warnings: [] },
      },
    })

    expect(wrapper.find('pre').text()).toBe('SGVsbG8=')
    expect(wrapper.find('button[aria-label="复制"]').exists()).toBe(true)
    expect(wrapper.text()).toContain('耗时 4 毫秒')
  })

  it('error 渲染错误码 chip 并派发重试事件', async () => {
    const wrapper = mount(ResultPanel, {
      ...mountOptions,
      props: {
        state: 'error',
        error: {
          code: 'INVALID_BASE64',
          text: 'Base64 串非法。',
          params: {},
          requestId: 'req-9',
        },
      },
    })

    expect(wrapper.text()).toContain('INVALID_BASE64')
    expect(wrapper.text()).toContain('Base64 串非法。')

    await wrapper.get('button').trigger('click')
    expect(wrapper.emitted('retry')).toHaveLength(1)
  })

  it('hideText 时不渲染原始文本，但保留复制按钮与结构化内容', () => {
    const wrapper = mount(ResultPanel, {
      ...mountOptions,
      props: { state: 'success', text: '404\tNot Found', hideText: true },
      slots: {
        extra: '<table><tbody><tr><td>404</td></tr></tbody></table>',
      },
    })

    expect(wrapper.find('pre').exists()).toBe(false)
    expect(wrapper.find('button[aria-label="复制"]').exists()).toBe(true)
    expect(wrapper.find('table').exists()).toBe(true)
  })

  it('hideText 且文本为空时不显示「（空结果）」占位', () => {
    const wrapper = mount(ResultPanel, {
      ...mountOptions,
      props: { state: 'success', text: '', hideText: true },
      slots: { extra: '<p class="structured">表格空态</p>' },
    })

    expect(wrapper.text()).not.toContain('空结果')
    expect(wrapper.text()).toContain('表格空态')
  })

  it('success 时展示警告词条', () => {
    const wrapper = mount(ResultPanel, {
      ...mountOptions,
      props: {
        state: 'success',
        text: 'x',
        meta: {
          durationMs: 1,
          inputBytes: 1,
          outputBytes: 1,
          warnings: [{ code: 'LARGE_INPUT' }],
        },
      },
    })

    expect(wrapper.text()).toContain('输入较大')
  })

  it('两个视图时同页平铺，不渲染页签', () => {
    const wrapper = mount(ResultPanel, {
      ...mountOptions,
      props: {
        state: 'success',
        text: 'x',
        views: [
          { id: 'summary', label: '摘要' },
          { id: 'output', label: '产物' },
        ],
      },
      slots: {
        view: (params: { viewId: string }) => h('div', { class: 'view' }, params.viewId),
      },
    })

    expect(wrapper.find('.el-tabs').exists()).toBe(false)
    expect(wrapper.findAll('.view').map((node) => node.text())).toEqual(['summary', 'output'])
  })

  it('单个视图时同样平铺，不渲染页签', () => {
    const wrapper = mount(ResultPanel, {
      ...mountOptions,
      props: {
        state: 'success',
        text: 'x',
        views: [{ id: 'summary', label: '摘要' }],
      },
      slots: {
        view: (params: { viewId: string }) => h('div', { class: 'view' }, params.viewId),
      },
    })

    expect(wrapper.find('.el-tabs').exists()).toBe(false)
    expect(wrapper.findAll('.view').map((node) => node.text())).toEqual(['summary'])
  })

  it('三个及以上视图时渲染页签', () => {
    const wrapper = mount(ResultPanel, {
      ...mountOptions,
      props: {
        state: 'success',
        text: 'x',
        views: [
          { id: 'summary', label: '摘要' },
          { id: 'chain', label: '证书链' },
          { id: 'pem', label: 'PEM' },
        ],
      },
      slots: {
        view: (params: { viewId: string }) => h('div', { class: 'view' }, params.viewId),
      },
    })

    expect(wrapper.find('.el-tabs').exists()).toBe(true)
  })

  it('无视图时直接给文本结果', () => {
    const wrapper = mount(ResultPanel, {
      ...mountOptions,
      props: { state: 'success', text: 'SGVsbG8=' },
    })

    expect(wrapper.find('.el-tabs').exists()).toBe(false)
    expect(wrapper.find('pre').text()).toBe('SGVsbG8=')
  })

  it('给出 downloadBase64 时按二进制落盘，文本为空也保留下载按钮', () => {
    const wrapper = mount(ResultPanel, {
      ...mountOptions,
      props: {
        state: 'success',
        text: '',
        downloadFilename: 'decoded.bin',
        downloadMime: 'application/octet-stream',
        downloadBase64: 'AP8=',
      },
    })

    const button = wrapper.findComponent(DownloadButton)
    expect(button.exists()).toBe(true)
    expect(button.props('filename')).toBe('decoded.bin')
    expect(button.props('base64')).toBe('AP8=')
    expect(button.props('mime')).toBe('application/octet-stream')
  })

  it('给出 downloadContent 时下载的是产物而不是正文', () => {
    const wrapper = mount(ResultPanel, {
      ...mountOptions,
      props: {
        state: 'success',
        text: '这是摘要，不是产物。',
        downloadFilename: 'report.json',
        downloadMime: 'application/json;charset=utf-8',
        downloadContent: '{"ok":true}',
      },
    })

    const button = wrapper.findComponent(DownloadButton)
    expect(button.exists()).toBe(true)
    expect(button.props('filename')).toBe('report.json')
    expect(button.props('content')).toBe('{"ok":true}')
    expect(button.props('mime')).toBe('application/json;charset=utf-8')
  })

  it('未给出 downloadContent 时下载的仍是正文', () => {
    const wrapper = mount(ResultPanel, {
      ...mountOptions,
      props: {
        state: 'success',
        text: '正文内容',
        downloadFilename: 'result.txt',
      },
    })

    expect(wrapper.findComponent(DownloadButton).props('content')).toBe('正文内容')
  })

  it('文本与二进制都为空时不渲染下载按钮', () => {
    const wrapper = mount(ResultPanel, {
      ...mountOptions,
      props: {
        state: 'success',
        text: '',
        downloadFilename: 'decoded.bin',
        downloadBase64: '',
      },
    })

    expect(wrapper.findComponent(DownloadButton).exists()).toBe(false)
  })
})

describe('结果滚动', () => {
  it.each([
    { automatic: true, top: 1000, bottom: 1200, reduce: false, expected: null },
    { automatic: false, top: 100, bottom: 1200, reduce: false, expected: null },
    { automatic: false, top: 1000, bottom: 1200, reduce: false, expected: 'smooth' },
    { automatic: false, top: -200, bottom: -1, reduce: true, expected: 'auto' },
  ])('运行来源与视口：%j', async ({ automatic, top, bottom, reduce, expected }) => {
    const scroll = vi.fn()
    const wrapper = mount(ResultPanel, {
      props: { state: 'loading' },
      global: { plugins: [i18n], provide: { [automaticRunKey as symbol]: ref(automatic) } },
    })
    const el = wrapper.element as HTMLElement
    el.scrollIntoView = scroll
    vi.spyOn(el, 'getBoundingClientRect').mockReturnValue({ top, bottom } as DOMRect)
    const media = vi.spyOn(window, 'matchMedia').mockReturnValue({ matches: reduce } as MediaQueryList)
    await wrapper.setProps({ state: 'success' })
    await nextTick()
    if (expected) {
      expect(scroll).toHaveBeenCalledWith({ behavior: expected, block: 'nearest' })
    } else {
      expect(scroll).not.toHaveBeenCalled()
    }
    wrapper.unmount()
    media.mockRestore()
  })
})
