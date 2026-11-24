/**
 * 编码转换工具页的回归测试。
 *
 * 覆盖两件事：
 * 1. **二进制结果按原始字节下载** —— 目标字符集不是 UTF-8 时，
 *    文本视图里只是占位符，下载必须拿到 `binaryBase64` 的原始字节；
 * 2. **逐项支持说明** —— 后端只给稳定码，页面要把它渲染成可读条目。
 */
import { mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { describe, expect, it } from 'vitest'
import { createRouter, createWebHistory, type Router } from 'vue-router'

import DownloadButton from '@/components/tool/DownloadButton.vue'
import encodingConvertEnUS from '@/locales/en-US/tools/encoding-convert.json'
import encodingConvertZhCN from '@/locales/zh-CN/tools/encoding-convert.json'
import EncodingConvertTool from '@/tools/encoding/encoding-convert/Tool.vue'
import { i18n, registerToolMessages } from '@/i18n'

// 工具词条在真实应用里由路由容器按需登记；测试里先手动登记。
registerToolMessages('zh-CN', 'encoding-convert', encodingConvertZhCN)
registerToolMessages('en-US', 'encoding-convert', encodingConvertEnUS)

/** 构造带最小路由表的测试用 router（工具页用到 RouterLink）。 */
function makeRouter(): Router {
  return createRouter({
    history: createWebHistory(),
    routes: [
      { path: '/', name: 'home', component: { template: '<div />' } },
      { path: '/tools/:slug', name: 'tool', component: { template: '<div />' } },
    ],
  })
}

/** 统一的挂载选项：工具页要 Pinia（偏好 / 目录 store）与路由。 */
const mountOptions = { global: { plugins: [makeRouter(), createPinia(), i18n] } }

// jsdom 不实现 scrollIntoView：结果区在成功后要滚动到视野内。
if (typeof Element !== 'undefined' && !Element.prototype.scrollIntoView) {
  Element.prototype.scrollIntoView = () => {}
}

/**
 * 把工具页挂载出来，并注入一份伪造的响应。
 *
 * 工具页通过 `useToolRun` 发请求；测试里直接改写其内部状态，避免依赖网络。
 */
async function mountWith(response: unknown): Promise<ReturnType<typeof mount>> {
  const wrapper = mount(EncodingConvertTool, mountOptions)
  const vm = wrapper.vm as unknown as {
    data: unknown
    state: string
  }
  vm.data = response
  vm.state = 'success'
  await wrapper.vm.$nextTick()
  return wrapper
}

/** 目标字符集非 UTF-8 时的响应：文本只是占位，原始字节在 binaryBase64。 */
const BINARY_RESPONSE = {
  output: '��',
  encoding: 'utf8',
  binary: true,
  binaryBase64: '1tDOxA==',
  support: {
    status: 'conditional',
    items: [
      { item: 'from', value: 'utf-8', status: 'supported' },
      { item: 'to', value: 'gbk', status: 'conditional', reason: 'LOSSY_POSSIBLE' },
    ],
    combinations: [],
  },
}

describe('encoding-convert 下载产物', () => {
  it('二进制结果按原始字节下载为 decoded.bin', async () => {
    const wrapper = await mountWith(BINARY_RESPONSE)

    const button = wrapper.findComponent(DownloadButton)
    expect(button.exists()).toBe(true)
    expect(button.props('filename')).toBe('decoded.bin')
    expect(button.props('base64')).toBe('1tDOxA==')
    expect(button.props('mime')).toBe('application/octet-stream')
  })

  it('文本结果按输出编码下载为 decoded.txt', async () => {
    const wrapper = await mountWith({ output: '中文', encoding: 'utf8' })

    const button = wrapper.findComponent(DownloadButton)
    expect(button.exists()).toBe(true)
    expect(button.props('filename')).toBe('decoded.txt')
    expect(button.props('base64')).toBe('')
  })

  it('二进制结果给出原始字节提示', async () => {
    const wrapper = await mountWith(BINARY_RESPONSE)

    expect(wrapper.text()).toContain('原始字节')
  })
})

describe('encoding-convert 逐项支持说明', () => {
  it('按后端稳定码渲染成可读条目', async () => {
    const wrapper = await mountWith(BINARY_RESPONSE)
    const text = wrapper.text()

    expect(text).toContain('逐项支持说明')
    expect(text).toContain('「源字符集」取值 UTF-8：支持')
    expect(text).toContain('「目标字符集」取值 GBK：有条件支持（目标字符集可能无法表示源字符集的全部字符）')
  })
})
