/**
 * CSR 生成 / 体检页的回归测试。
 *
 * **回归守卫**：
 *
 * 1. csr-gen 有私钥与文本视图时渲染 4 个页签，默认停在摘要；
 *    使用已有私钥（无返回私钥）时不得渲染「私钥」页签。
 * 2. csr-gen 默认是**基础模式**：只显示常用字段，**不**提交高级字段
 *    （完整 DN、用途扩展、挑战口令、私钥加密）；切到高级模式才提交。
 * 3. csr-check 固定 3 个页签，明细页签渲染逐条结论。
 * 4. 后端把「没有该项」编码成空串 / 空数组时，页面不得抛错。
 */
import { mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { createRouter, createWebHistory, type Router } from 'vue-router'

import checkEnUS from '@/locales/en-US/tools/csr-check.json'
import checkZhCN from '@/locales/zh-CN/tools/csr-check.json'
import genEnUS from '@/locales/en-US/tools/csr-gen.json'
import genZhCN from '@/locales/zh-CN/tools/csr-gen.json'
import CSRCheckTool from '@/tools/certificates/csr-check/Tool.vue'
import CSRGenTool from '@/tools/certificates/csr-gen/Tool.vue'
import { i18n, registerToolMessages } from '@/i18n'

// 工具词条在真实应用里由路由容器按需登记；测试里先手动登记。
registerToolMessages('zh-CN', 'csr-gen', genZhCN)
registerToolMessages('en-US', 'csr-gen', genEnUS)
registerToolMessages('zh-CN', 'csr-check', checkZhCN)
registerToolMessages('en-US', 'csr-check', checkEnUS)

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

/** 后端 `csr-gen` 的响应（字段名与 DTO 逐字一致）。 */
const genResult = {
  mode: 'new',
  csrPem: '-----BEGIN CERTIFICATE REQUEST-----\nAA\n-----END CERTIFICATE REQUEST-----\n',
  privateKeyPem: '-----BEGIN PRIVATE KEY-----\nAA\n-----END PRIVATE KEY-----\n',
  privateKeyFormat: 'pkcs8',
  keyType: 'EC',
  keyBits: 0,
  keyCurve: 'P-256',
  info: {
    subjectText: '/C=CN/O=Toolbit Test/CN=csr.example.com',
    sans: [{ type: 'dns', value: 'csr.example.com' }],
    keyUsage: ['critical', 'digitalSignature', 'keyEncipherment'],
    extendedKeyUsage: ['serverAuth'],
    basicConstraints: null,
    publicKey: { algorithm: 'EC', bits: 0, curve: 'P-256' },
    signatureAlgorithm: 'ECDSA-SHA256',
    challengePasswordPresent: false,
    signatureValid: true,
    fingerprintSha256: 'a'.repeat(64),
  },
  textView: 'Certificate Request:\n    Data:\n',
  publicKeyFingerprint: 'b'.repeat(64),
  digest: '',
}

/** 后端 `csr-check` 的响应。 */
const checkResult = {
  checks: [
    { id: 'signature-valid', level: 'pass', message: 'ok', index: -1 },
    { id: 'san-present', level: 'warn', message: 'missing san', index: -1 },
  ],
  summary: { pass: 1, warn: 1, fail: 0 },
  subject: [{ field: 'CN', value: 'leaf.example.com' }],
  subjectText: '/C=CN/O=Toolbit Test/CN=leaf.example.com',
  sans: [{ type: 'dns', value: 'leaf.example.com' }],
  publicKey: { algorithm: 'RSA', bits: 2048, curve: '' },
  signatureAlgorithm: 'RSA-SHA256',
  fingerprintSha256: 'a'.repeat(64),
}

/**
 * 把工具页挂载出来，并注入一份伪造的响应。
 *
 * 工具页通过 `useToolRun` 发请求；测试里直接改写其内部状态，
 * 避免依赖网络。
 */
async function mountWith(
  component: typeof CSRGenTool | typeof CSRCheckTool,
  response: unknown,
): Promise<ReturnType<typeof mount>> {
  const wrapper = mount(component, mountOptions)
  const vm = wrapper.vm as unknown as { data: unknown; state: string }
  vm.data = response
  vm.state = 'success'
  await wrapper.vm.$nextTick()
  return wrapper
}

describe('csr-gen 页签', () => {
  it('有私钥与文本视图时渲染 4 个页签且默认停在摘要', async () => {
    const wrapper = await mountWith(CSRGenTool, genResult)
    const tabs = wrapper.findAll('.el-tabs__item')
    expect(tabs).toHaveLength(4)
    expect(tabs.map((t) => t.text())).toEqual(['摘要', 'CSR', '私钥', '文本视图'])
    expect(tabs[0]!.classes()).toContain('is-active')
    expect(wrapper.text()).toContain('csr.example.com')
  })

  it('使用已有私钥（无返回私钥）时不渲染私钥页签', async () => {
    const wrapper = await mountWith(CSRGenTool, {
      ...genResult,
      privateKeyPem: '',
      privateKeyFormat: '',
    })
    const labels = wrapper.findAll('.el-tabs__item').map((t) => t.text())
    expect(labels).toContain('摘要')
    expect(labels).not.toContain('私钥')
  })

  it('文本视图页签渲染 CLI 输出', async () => {
    const wrapper = await mountWith(CSRGenTool, genResult)
    const vm = wrapper.vm as unknown as { activeView: string }
    vm.activeView = 'text'
    await wrapper.vm.$nextTick()
    expect(wrapper.text()).toContain('Certificate Request:')
  })
})

describe('csr-gen 基础 / 高级模式', () => {
  /** 组件实例上可写的字段（`<script setup>` 暴露到实例时已解包）。 */
  interface CSRGenVM {
    detail: 'basic' | 'advanced'
    run: () => void
    dn: Record<string, string>
  }

  /** 页面里所有字段标签（只看可见的字段，不含提示文案）。 */
  function fieldLabels(wrapper: ReturnType<typeof mount>): string[] {
    return wrapper.findAll('.field__label').map((node) => node.text())
  }

  /** 页面里所有分组标题。 */
  function groupTitles(wrapper: ReturnType<typeof mount>): string[] {
    return wrapper.findAll('.group__title').map((node) => node.text())
  }

  /** 打桩 fetch 并返回请求体读取器。 */
  function stubFetch(): { calls: () => Record<string, unknown>[] } {
    const fetchMock = vi.fn().mockResolvedValue(new Response(JSON.stringify({
      code: 0,
      data: genResult,
      meta: { durationMs: 1, inputBytes: 1, outputBytes: 1, warnings: [] },
      error: null,
      requestId: 'test',
    }), { status: 200 }))
    vi.stubGlobal('fetch', fetchMock)
    return {
      calls: () => fetchMock.mock.calls
        .filter((call) => (call[1] as RequestInit | undefined)?.method === 'POST')
        .map((call) => JSON.parse((call[1] as RequestInit).body as string) as Record<string, unknown>),
    }
  }


  afterEach(() => vi.unstubAllGlobals())

  it('默认是基础模式：只显示常用字段', async () => {
    const wrapper = mount(CSRGenTool, mountOptions)
    const vm = wrapper.vm as unknown as CSRGenVM

    expect(vm.detail).toBe('basic')
    const labels = fieldLabels(wrapper)
    const groups = groupTitles(wrapper)
    // 基础模式保留：用途预设、CN / O / 国家、备用名、算法。
    expect(labels).toContain('用途预设')
    expect(labels).toContain('通用名（CN）')
    expect(groups).toContain('主体备用名')
    expect(labels).toContain('算法')
    // 基础模式不渲染：完整 DN 的其余字段与扩展 / 私钥加密分区。
    expect(labels).not.toContain('域组件（DC）')
    expect(labels).not.toContain('挑战口令')
    expect(labels).not.toContain('加密口令')
    expect(labels).not.toContain('扩展密钥用途')
    wrapper.unmount()
  })

  it('基础模式提交的主体只含 CN / O / 国家代码', async () => {
    const fetchStub = stubFetch()
    const wrapper = mount(CSRGenTool, mountOptions)
    const vm = wrapper.vm as unknown as CSRGenVM

    vm.dn = { ...vm.dn, emailAddress: 'a@example.com', dc: 'example' }
    await wrapper.vm.$nextTick()
    vm.run()
    await wrapper.vm.$nextTick()

    const payload = fetchStub.calls().at(-1) as { subject: Record<string, string> }
    expect(payload.subject).toEqual({
      CN: 'csr.example.com',
      O: 'Toolbit Test',
      C: 'CN',
    })
    wrapper.unmount()
  })

  it('基础模式不提交用途扩展与私钥加密', async () => {
    const fetchStub = stubFetch()
    const wrapper = mount(CSRGenTool, mountOptions)
    const vm = wrapper.vm as unknown as CSRGenVM

    vm.run()
    await wrapper.vm.$nextTick()

    const payload = fetchStub.calls().at(-1) as Record<string, unknown>
    expect(payload.keyUsages).toBeUndefined()
    expect(payload.extKeyUsages).toBeUndefined()
    expect(payload.basicConstraints).toBeUndefined()
    expect(payload.challengePassword).toBeUndefined()
    expect(payload.privateKeyPassphrase).toBeUndefined()
    wrapper.unmount()
  })

  it('切到高级模式后开放全部字段与分区', async () => {
    const wrapper = mount(CSRGenTool, mountOptions)
    const vm = wrapper.vm as unknown as CSRGenVM
    vm.detail = 'advanced'
    await wrapper.vm.$nextTick()

    const labels = fieldLabels(wrapper)
    const groups = groupTitles(wrapper)
    expect(labels).toContain('域组件（DC）')
    expect(labels).toContain('挑战口令')
    expect(labels).toContain('加密口令')
    expect(labels).toContain('密钥用途')
    expect(labels).toContain('扩展密钥用途')
    expect(groups).toContain('用途扩展')
    expect(groups).toContain('私钥输出')
    wrapper.unmount()
  })

  it('短字段并排：主体核心字段在同一行内', async () => {
    const wrapper = mount(CSRGenTool, mountOptions)
    // CN / O / 国家代码 三个字段应落在同一个 `.field-row` 里。
    const rows = wrapper.findAll('.field-row')
    const subjectRow = rows.find((row) => row.findAll('.field').length === 3)
    expect(subjectRow).toBeDefined()
    // 窄字段（国家代码）用 `.field--narrow`，避免拉成 240px 的长条。
    expect(subjectRow!.findAll('.field--narrow')).toHaveLength(1)
    wrapper.unmount()
  })
})

describe('csr-gen 签名摘要', () => {
  /** 组件实例上可写的字段。 */
  interface DigestVM {
    detail: 'basic' | 'advanced'
    digest: string
    keyAlgorithm: string
    useExisting: boolean
    digestOptions: string[]
    run: () => void
  }

  /** 打桩 fetch（预设端点 + 工具调用）。 */
  function stubAll(): { calls: () => Record<string, unknown>[] } {
    const fetchMock = vi.fn().mockImplementation((url: string) => {
      if (url.includes('/presets')) {
        return Promise.resolve(new Response(JSON.stringify({
          code: 0,
          data: {
            presets: [
              {
                id: 'server',
                keyUsage: ['critical', 'digitalSignature', 'keyEncipherment'],
                extKeyUsage: ['serverAuth'],
                isCa: false,
                pathLen: -1,
                keyAlgorithm: 'EC',
                keyBits: 0,
                keyCurve: 'P-256',
                sanFromCn: true,
              },
            ],
            digests: {
              all: ['SHA-256', 'SHA-384', 'SHA-512', 'SM3'],
              byAlgorithm: {
                RSA: ['SHA-256', 'SHA-384', 'SHA-512'],
                EC: ['SHA-256', 'SHA-384', 'SHA-512'],
                SM2: ['SM3'],
                Ed25519: [],
                Ed448: [],
              },
            },
          },
          meta: { durationMs: 1, inputBytes: 0, outputBytes: 1, warnings: [] },
          error: null,
          requestId: 'test',
        }), { status: 200 }))
      }
      return Promise.resolve(new Response(JSON.stringify({
        code: 0,
        data: genResult,
        meta: { durationMs: 1, inputBytes: 1, outputBytes: 1, warnings: [] },
        error: null,
        requestId: 'test',
      }), { status: 200 }))
    })
    vi.stubGlobal('fetch', fetchMock)
    return {
      calls: () => fetchMock.mock.calls
        .filter((call) => (call[1] as RequestInit | undefined)?.method === 'POST')
        .map((call) => JSON.parse((call[1] as RequestInit).body as string) as Record<string, unknown>),
    }
  }

  afterEach(() => vi.unstubAllGlobals())

  it('摘要选项按密钥算法过滤：EC 不含 SM3，SM2 只含 SM3', async () => {
    stubAll()
    const wrapper = mount(CSRGenTool, mountOptions)
    const vm = wrapper.vm as unknown as DigestVM
    // 等待预设端点返回。
    await vi.waitFor(() => {
      expect(vm.digestOptions.length).toBeGreaterThan(0)
    })

    vm.keyAlgorithm = 'EC'
    await wrapper.vm.$nextTick()
    expect(vm.digestOptions).toEqual(['SHA-256', 'SHA-384', 'SHA-512'])
    expect(vm.digestOptions).not.toContain('SM3')

    vm.keyAlgorithm = 'SM2'
    await wrapper.vm.$nextTick()
    expect(vm.digestOptions).toEqual(['SM3'])
    expect(vm.digestOptions).not.toContain('SHA-256')

    // Ed25519 / Ed448 没有摘要概念。
    vm.keyAlgorithm = 'Ed25519'
    await wrapper.vm.$nextTick()
    expect(vm.digestOptions).toEqual([])
    wrapper.unmount()
  })

  it('切换密钥算法后清掉不再可用的摘要', async () => {
    stubAll()
    const wrapper = mount(CSRGenTool, mountOptions)
    const vm = wrapper.vm as unknown as DigestVM
    await new Promise((resolve) => setTimeout(resolve, 0))
    await wrapper.vm.$nextTick()

    vm.keyAlgorithm = 'EC'
    vm.digest = 'SHA-384'
    await wrapper.vm.$nextTick()
    expect(vm.digest).toBe('SHA-384')

    // SM2 只接受 SM3：原摘要失效，应被清空。
    vm.keyAlgorithm = 'SM2'
    await wrapper.vm.$nextTick()
    expect(vm.digest).toBe('')
    wrapper.unmount()
  })

  it('选了摘要时提交 digest 字段', async () => {
    const fetchStub = stubAll()
    const wrapper = mount(CSRGenTool, mountOptions)
    const vm = wrapper.vm as unknown as DigestVM
    await new Promise((resolve) => setTimeout(resolve, 0))
    await wrapper.vm.$nextTick()

    vm.digest = 'SHA-384'
    await wrapper.vm.$nextTick()
    vm.run()
    await wrapper.vm.$nextTick()

    const payload = fetchStub.calls().at(-1) as Record<string, unknown>
    expect(payload.digest).toBe('SHA-384')
    wrapper.unmount()
  })

  it('未选摘要时不提交 digest 字段', async () => {
    const fetchStub = stubAll()
    const wrapper = mount(CSRGenTool, mountOptions)
    const vm = wrapper.vm as unknown as DigestVM
    await new Promise((resolve) => setTimeout(resolve, 0))
    await wrapper.vm.$nextTick()

    vm.run()
    await wrapper.vm.$nextTick()

    const payload = fetchStub.calls().at(-1) as Record<string, unknown>
    expect(payload.digest).toBeUndefined()
    wrapper.unmount()
  })
})

describe('csr-check 页签', () => {
  it('固定 3 个页签且默认停在摘要', async () => {
    const wrapper = await mountWith(CSRCheckTool, checkResult)
    const tabs = wrapper.findAll('.el-tabs__item')
    expect(tabs).toHaveLength(3)
    expect(tabs.map((t) => t.text())).toEqual(['摘要', '体检明细', '请求信息'])
    expect(tabs[0]!.classes()).toContain('is-active')
  })

  it('明细页签渲染逐条结论与本地化文案', async () => {
    const wrapper = await mountWith(CSRCheckTool, checkResult)
    const vm = wrapper.vm as unknown as { activeView: string }
    vm.activeView = 'checks'
    await wrapper.vm.$nextTick()
    const text = wrapper.text()
    expect(text).toContain('自签名校验')
    expect(text).toContain('存在 SAN')
    expect(text).toContain('缺少主体备用名')
  })

  it('结论为空时不抛错', async () => {
    const wrapper = await mountWith(CSRCheckTool, {
      ...checkResult,
      checks: [],
      summary: { pass: 0, warn: 0, fail: 0 },
    })
    expect(wrapper.findAll('.el-tabs__item')).toHaveLength(3)
  })
})
