/**
 * secret-gen 的回归覆盖。
 *
 * 重点是**策略模板的可编辑预设语义**：
 *  - 选中模板 → 把字符集与「每类至少一个」填进表单；
 *  - 改任何一个参数 → 模板回落为「不使用模板」，但参数保持用户改后的值。
 */
import { mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { nextTick } from 'vue'

import { i18n, registerToolMessages } from '@/i18n'
import secretGenMessages from '@/locales/zh-CN/tools/secret-gen.json'
import SecretGenTool from '@/tools/credentials/secret-gen/Tool.vue'

registerToolMessages('zh-CN', 'secret-gen', secretGenMessages)

const options = {
  global: {
    plugins: [createPinia(), i18n],
    stubs: {
      ToolPageLayout: { template: '<div><slot name="panel" /></div>' },
    },
  },
}

/** 组件暴露的状态与动作。 */
interface SecretGenVm {
  mode: string
  template: string
  length: number
  count: number
  charsets: string[]
  requireEachClass: boolean
  customCharset: string
  wordCount: number
  wordSeparator: string
  encoding: string
  purpose: string
  onTemplateChange: (value: string) => void
  onModeChange: (value: string) => void
  onCustomCharsetInput: (value: string) => void
  toggleCharset: (name: string) => void
  markCustom: () => void
  run: () => void
}

/** 打桩 fetch 并返回请求体读取器。 */
function stubFetch(): { calls: () => Record<string, unknown>[] } {
  const fetchMock = vi.fn().mockResolvedValue(new Response(JSON.stringify({
    code: 0,
    data: { secrets: ['x'], text: 'x', mode: 'charset', entropyBits: 100, entropyMethod: 'charset' },
    meta: { durationMs: 1, inputBytes: 1, outputBytes: 1, warnings: [] },
    error: null,
    requestId: 'test',
  }), { status: 200 }))
  vi.stubGlobal('fetch', fetchMock)
  return {
    calls: () => fetchMock.mock.calls.map(
      (call) => JSON.parse((call[1] as RequestInit).body as string) as Record<string, unknown>,
    ),
  }
}

afterEach(() => vi.unstubAllGlobals())

describe('secret-gen 策略模板', () => {
  it('选中模板会把字符集与「每类至少一个」填进表单', async () => {
    const wrapper = mount(SecretGenTool, options)
    const vm = wrapper.vm as unknown as SecretGenVm

    vm.onTemplateChange('strong')
    await nextTick()
    expect(vm.template).toBe('strong')
    expect(vm.charsets).toEqual(['lower', 'upper', 'digit', 'symbol'])
    expect(vm.requireEachClass).toBe(true)

    vm.onTemplateChange('pin')
    await nextTick()
    expect(vm.charsets).toEqual(['digit'])
    expect(vm.requireEachClass).toBe(false)

    vm.onTemplateChange('simple')
    await nextTick()
    expect(vm.charsets).toEqual(['lower', 'upper', 'digit'])
    expect(vm.requireEachClass).toBe(false)
    wrapper.unmount()
  })

  it('改参数后模板回落为「不使用模板」，参数保持改后的值', async () => {
    const wrapper = mount(SecretGenTool, options)
    const vm = wrapper.vm as unknown as SecretGenVm

    vm.onTemplateChange('strong')
    await nextTick()
    vm.toggleCharset('symbol')
    await nextTick()
    expect(vm.template).toBe('')
    expect(vm.charsets).toEqual(['lower', 'upper', 'digit'])
    expect(vm.requireEachClass).toBe(true)

    // 再次选中模板后改长度：模板同样回落。
    vm.onTemplateChange('strong')
    await nextTick()
    vm.length = 24
    vm.markCustom()
    await nextTick()
    expect(vm.template).toBe('')
    expect(vm.length).toBe(24)
    wrapper.unmount()
  })

  it('填自定义字符集会重置模板并取消「每类至少一个」', async () => {
    const wrapper = mount(SecretGenTool, options)
    const vm = wrapper.vm as unknown as SecretGenVm

    vm.onTemplateChange('strong')
    await nextTick()
    vm.onCustomCharsetInput('abc')
    await nextTick()
    expect(vm.template).toBe('')
    expect(vm.customCharset).toBe('abc')
    expect(vm.requireEachClass).toBe(false)
    wrapper.unmount()
  })

  it('至少保留一类字符：取消最后一类不会清空', async () => {
    const wrapper = mount(SecretGenTool, options)
    const vm = wrapper.vm as unknown as SecretGenVm

    vm.charsets = ['digit']
    vm.toggleCharset('digit')
    await nextTick()
    expect(vm.charsets).toEqual(['digit'])
    wrapper.unmount()
  })
})

describe('secret-gen 请求负载', () => {
  it('字符池模式带上显式字符集与模板', async () => {
    const fetchStub = stubFetch()
    const wrapper = mount(SecretGenTool, options)
    const vm = wrapper.vm as unknown as SecretGenVm

    vm.onTemplateChange('strong')
    await nextTick()
    vm.run()
    await vi.waitFor(() => expect(fetchStub.calls()).toHaveLength(1))

    const body = fetchStub.calls()[0]!
    expect(body.mode).toBe('charset')
    expect(body.template).toBe('strong')
    expect(body.charsets).toEqual(['lower', 'upper', 'digit', 'symbol'])
    expect(body.requireEachClass).toBe(true)
    wrapper.unmount()
  })

  it('可发音口令模式不带字符集与模板', async () => {
    const fetchStub = stubFetch()
    const wrapper = mount(SecretGenTool, options)
    const vm = wrapper.vm as unknown as SecretGenVm

    vm.onModeChange('passphrase')
    await nextTick()
    vm.run()
    await vi.waitFor(() => expect(fetchStub.calls()).toHaveLength(1))

    const body = fetchStub.calls()[0]!
    expect(body.mode).toBe('passphrase')
    expect(body.template).toBe('')
    expect(body.charsets).toEqual([])
    expect(body.wordCount).toBe(3)
    expect(body.wordSeparator).toBe('-')
    wrapper.unmount()
  })

  it('随机字节模式带上编码与用途', async () => {
    const fetchStub = stubFetch()
    const wrapper = mount(SecretGenTool, options)
    const vm = wrapper.vm as unknown as SecretGenVm

    vm.onModeChange('bytes')
    await nextTick()
    vm.run()
    await vi.waitFor(() => expect(fetchStub.calls()).toHaveLength(1))

    const body = fetchStub.calls()[0]!
    expect(body.mode).toBe('bytes')
    expect(body.encoding).toBe('base64')
    expect(body.purpose).toBe('custom')
    expect(body.length).toBe(32)
    expect(body.charsets).toEqual([])
    wrapper.unmount()
  })

  it('填了自定义字符集时不再要求「每类至少一个」', async () => {
    const fetchStub = stubFetch()
    const wrapper = mount(SecretGenTool, options)
    const vm = wrapper.vm as unknown as SecretGenVm

    vm.onCustomCharsetInput('abc')
    await nextTick()
    vm.run()
    await vi.waitFor(() => expect(fetchStub.calls()).toHaveLength(1))

    const body = fetchStub.calls()[0]!
    expect(body.customCharset).toBe('abc')
    expect(body.requireEachClass).toBe(false)
    wrapper.unmount()
  })
})
