/** P2039 / P2049：从控件操作到请求参数的回归覆盖。 */
import { mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { nextTick } from 'vue'

import { i18n, registerToolMessages } from '@/i18n'
import OCSPTool from '@/tools/certificates/ocsp-response/Tool.vue'
import ocspMessages from '@/locales/zh-CN/tools/ocsp-response.json'
import { DEFAULT_EXAMPLE as OCSP_EXAMPLE } from '@/tools/certificates/ocsp-response/example'
import FileAnalyzeTool from '@/tools/data/file-analyze/Tool.vue'
import ArchiveTool from '@/tools/data/archive-inspect/Tool.vue'
import ProtobufTool from '@/tools/encoding/protobuf-decoder/Tool.vue'
import ChmodTool from '@/tools/system/chmod-calc/Tool.vue'
import SymmetricTool from '@/tools/crypto/symmetric-crypt/Tool.vue'
import chmodMessages from '@/locales/zh-CN/tools/chmod-calc.json'
import symmetricMessages from '@/locales/zh-CN/tools/symmetric-crypt.json'

registerToolMessages('zh-CN', 'ocsp-response', ocspMessages)
registerToolMessages('zh-CN', 'chmod-calc', chmodMessages)
registerToolMessages('zh-CN', 'symmetric-crypt', symmetricMessages)

const options = {
  global: {
    plugins: [createPinia(), i18n],
    stubs: {
      ToolPageLayout: { template: '<div><slot name="panel" /></div>' },
    },
  },
}

afterEach(() => vi.unstubAllGlobals())

describe('权限编辑', () => {
  it('默认复选框对应 755，取消权限后可继续输入数值', async () => {
    const wrapper = mount(ChmodTool, options)
    const vm = wrapper.vm as unknown as {
      mode: string; user: string[]; group: string[]; other: string[]
      toggleBit: (group: string, bit: string) => void
    }
    expect(vm.user).toEqual(['read', 'write', 'execute'])
    expect(vm.group).toEqual(['read', 'execute'])
    vm.toggleBit('user', 'write')
    expect(vm.mode).toBe('555')
    vm.mode = '640'
    await nextTick()
    expect(vm.user).toEqual(['read', 'write'])
    expect(vm.group).toEqual(['read'])
    expect(vm.other).toEqual([])
    vm.toggleBit('group', 'read')
    expect(vm.mode).toBe('600')
    wrapper.unmount()
  })
})

describe('对称加密回填', () => {
  it('使用响应密文、标签、nonce 和原请求参数构造解密请求', async () => {
    const fetch = vi.fn().mockResolvedValue(new Response(JSON.stringify({
      code: 0, data: { output: 'Y2lwaGVy', tag: 'dGFn', iv: 'bm9uY2U=' },
      meta: { durationMs: 1, inputBytes: 1, outputBytes: 1, warnings: [] },
      error: null, requestId: 'test',
    }), { status: 200 }))
    vi.stubGlobal('fetch', fetch)
    const wrapper = mount(SymmetricTool, options)
    const vm = wrapper.vm as unknown as {
      run: () => void; state: string; useAsInput: (text: string) => boolean
      mode: string; key: string; input: string; inputEncoding: string; outputEncoding: string
      resultText: string
    }
    vm.mode = 'GCM'
    vm.key = '0123456789ABCDEFFEDCBA9876543210'
    vm.input = 'hello'
    vm.run()
    await vi.waitFor(() => expect(vm.state).toBe('success'))
    vm.key = 'edited'
    vm.outputEncoding = 'hex'
    vm.useAsInput(vm.resultText)
    vm.run()
    const request = JSON.parse(fetch.mock.calls[1]![1].body as string)
    expect(request).toMatchObject({
      operation: 'decrypt', mode: 'GCM', outputEncoding: 'utf8',
      input: { data: 'Y2lwaGVy', encoding: 'base64' },
      key: { data: '0123456789ABCDEFFEDCBA9876543210', encoding: 'hex' },
      iv: { data: 'bm9uY2U=', encoding: 'base64' },
      tag: { data: 'dGFn', encoding: 'base64' },
    })
    wrapper.unmount()
  })
})

/** 允许读取完成晚于重置、换文件和卸载。 */
class DelayedFileReader {
  static readers: DelayedFileReader[] = []
  result: string | null = null
  onload: (() => void) | null = null
  onabort: (() => void) | null = null
  readAsDataURL(): void { DelayedFileReader.readers.push(this) }
  abort(): void { this.onabort?.() }
  finish(): void { this.result = 'data:;base64,YQ=='; this.onload?.() }
}

describe('文件预处理与工具生命周期', () => {
  it.each([FileAnalyzeTool, ArchiveTool])('重置与卸载后不会发出旧请求', async (Tool) => {
    for (const action of ['reset', 'unmount']) {
      DelayedFileReader.readers = []
      vi.stubGlobal('FileReader', DelayedFileReader)
      const fetch = vi.fn()
      vi.stubGlobal('fetch', fetch)
      const wrapper = mount(Tool, options)
      const vm = wrapper.vm as unknown as {
        file: File | null; run: () => Promise<void>; reset: () => void; running: boolean
      }
      vm.file = new File(['a'], 'a.txt')
      const pending = vm.run()
      expect(vm.running).toBe(true)
      if (action === 'reset') { vm.reset() } else { wrapper.unmount() }
      DelayedFileReader.readers[0]!.finish()
      await pending
      expect(fetch).not.toHaveBeenCalled()
      if (action === 'reset') { wrapper.unmount() }
    }
  })

  it('Protobuf 清空选择与重置后不会回写旧文件', async () => {
    vi.stubGlobal('FileReader', DelayedFileReader)
    DelayedFileReader.readers = []
    const wrapper = mount(ProtobufTool, options)
    const vm = wrapper.vm as unknown as { file: File | null; input: string; reset: () => void }
    vm.file = new File(['a'], 'a.pb')
    vm.file = null
    DelayedFileReader.readers[0]!.finish()
    await nextTick()
    expect(vm.input).toBe('')
    vm.file = new File(['b'], 'b.pb')
    vm.reset()
    DelayedFileReader.readers[1]!.finish()
    await nextTick()
    expect(vm.input).toBe('')
    wrapper.unmount()
  })
})

it('OCSP 示例填齐响应及证书，可立即提交解析请求', () => {
  const fetch = vi.fn().mockReturnValue(new Promise(() => {}))
  vi.stubGlobal('fetch', fetch)
  const wrapper = mount(OCSPTool, options)
  const vm = wrapper.vm as unknown as { fillExample: () => void; run: () => void }
  vm.fillExample()
  vm.run()
  expect(JSON.parse(fetch.mock.calls[0]![1].body as string)).toMatchObject({
    response: { data: OCSP_EXAMPLE.response, format: 'base64' },
    cert: { data: OCSP_EXAMPLE.cert }, issuer: { data: OCSP_EXAMPLE.issuer },
    trustedRoots: [{ data: OCSP_EXAMPLE.trustedRoots }],
  })
  wrapper.unmount()
})
