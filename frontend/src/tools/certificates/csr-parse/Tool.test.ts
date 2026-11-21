/**
 * 证书 / 密钥解析页的**多页签**回归测试。
 *
 * **回归守卫**：
 *
 * 1. 结果区必须是**多页签**形态，且第一个页签是「摘要」——
 *    产物（文本视图、PEM）不得挤进摘要区（docs/standards/01-frontend.md §10）。
 * 2. 页签数量与顺序固定：CSR 6 个、CRL 4 个、密钥 4 个。
 * 3. 每个页签的内容都能正常渲染：
 *    文本视图与 PEM 走 `ProductText`，吊销条目与扩展走 `DataTable`。
 * 4. 后端把「没有该项」编码成 `null` / 空数组时，页面**不得**抛错
 *    （否则整页白屏）。
 */
import { mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { describe, expect, it } from 'vitest'
import { createRouter, createWebHistory, type Router } from 'vue-router'

import crlEnUS from '@/locales/en-US/tools/crl-parse.json'
import crlZhCN from '@/locales/zh-CN/tools/crl-parse.json'
import csrEnUS from '@/locales/en-US/tools/csr-parse.json'
import csrZhCN from '@/locales/zh-CN/tools/csr-parse.json'
import keyEnUS from '@/locales/en-US/tools/key-parse.json'
import keyZhCN from '@/locales/zh-CN/tools/key-parse.json'
import CRLParseTool from '@/tools/certificates/crl-parse/Tool.vue'
import CSRParseTool from '@/tools/certificates/csr-parse/Tool.vue'
import KeyParseTool from '@/tools/keys/key-parse/Tool.vue'
import { i18n, registerToolMessages } from '@/i18n'

// 工具词条在真实应用里由路由容器按需登记；测试里先手动登记。
registerToolMessages('zh-CN', 'csr-parse', csrZhCN)
registerToolMessages('en-US', 'csr-parse', csrEnUS)
registerToolMessages('zh-CN', 'crl-parse', crlZhCN)
registerToolMessages('en-US', 'crl-parse', crlEnUS)
registerToolMessages('zh-CN', 'key-parse', keyZhCN)
registerToolMessages('en-US', 'key-parse', keyEnUS)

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

/** 后端 `csr-parse` 的响应（字段名与 DTO 逐字一致）。 */
const csrResult = {
  subject: [{ field: 'CN', value: 'leaf.example.com' }],
  subjectText: '/C=CN/O=Toolbit Test/CN=leaf.example.com',
  sans: [{ type: 'dns', value: 'leaf.example.com' }],
  publicKey: { algorithm: 'RSA', bits: 2048, curve: '' },
  signatureAlgorithm: 'RSA-SHA256',
  signatureAlgorithmOid: '1.2.840.113549.1.1.11',
  extensions: [
    { nid: 85, oid: '2.5.29.17', name: 'subjectAltName', critical: false, value: '300A' },
  ],
  fingerprintSha256: 'a'.repeat(64),
  challengePasswordPresent: false,
  signatureValid: true,
  pem: '-----BEGIN CERTIFICATE REQUEST-----\nAA\n-----END CERTIFICATE REQUEST-----\n',
  textView: 'Certificate Request:\n    Data:\n',
}

/** 后端 `crl-parse` 的响应。 */
const crlResult = {
  issuer: [{ field: 'CN', value: 'Toolbit Test Root CA' }],
  issuerText: '/C=CN/O=Toolbit Test/CN=Toolbit Test Root CA',
  thisUpdate: '2026-10-29T01:56:15Z',
  nextUpdate: '2026-11-28T01:56:15Z',
  signatureAlgorithm: 'RSA-SHA256',
  signatureAlgorithmOid: '1.2.840.113549.1.1.11',
  number: 42,
  version: 2,
  revoked: [
    {
      serial: '6C0F392E385ECCD549901CC10A6D0ABB7923D38C',
      revokedAt: '2026-10-29T01:56:15Z',
      reasonCode: 1,
      reasonText: 'keyCompromise',
    },
  ],
  pem: '-----BEGIN X509 CRL-----\nAA\n-----END X509 CRL-----\n',
  textView: 'Certificate Revocation List (CRL):\n',
}

/** 后端 `key-parse` 的响应。 */
const keyResult = {
  algorithm: 'RSA',
  keyType: 'private' as const,
  format: 'pkcs8',
  encrypted: false,
  bits: 2048,
  curve: '',
  fingerprintSha256: 'b'.repeat(64),
  params: {
    type: 'rsa' as const,
    rsa: {
      n: '00c1'.padEnd(8, '0'),
      e: '10001',
      d: '0f0e0d'.padEnd(8, '0'),
      p: '0a0b'.padEnd(8, '0'),
      q: '0c0d'.padEnd(8, '0'),
      dp: '0102'.padEnd(8, '0'),
      dq: '0304'.padEnd(8, '0'),
      qi: '0506'.padEnd(8, '0'),
    },
  },
  normalizedPem: '-----BEGIN PRIVATE KEY-----\nAA\n-----END PRIVATE KEY-----\n',
  textView: 'Private-Key: (2048 bit, 2 primes)\n',
}

/**
 * 把工具页挂载出来，并注入一份伪造的响应。
 *
 * 工具页通过 `useToolRun` 发请求；测试里直接改写其内部状态，
 * 避免依赖网络。
 */
async function mountWith(
  component: typeof CSRParseTool,
  response: unknown,
): Promise<ReturnType<typeof mount>> {
  const wrapper = mount(component, mountOptions)
  // `useToolRun` 的返回值在 `<script setup>` 里是 **ref**；
  // 暴露到组件实例时会被**自动解包**，因此这里直接赋���解包后的值。
  const vm = wrapper.vm as unknown as {
    data: unknown
    state: string
  }
  vm.data = response
  vm.state = 'success'
  await wrapper.vm.$nextTick()
  return wrapper
}

describe('csr-parse 多页签', () => {
  it('页签为 6 个且默认停在摘要', async () => {
    const wrapper = await mountWith(CSRParseTool, csrResult)
    const tabs = wrapper.findAll('.el-tabs__item')
    expect(tabs).toHaveLength(6)
    expect(tabs.map((t) => t.text())).toEqual([
      '摘要',
      '名称',
      '公钥',
      '扩展',
      '文本视图',
      'CSR PEM',
    ])
    void 0
    // 第一个页签必须是「摘要」。
    expect(tabs[0]!.classes()).toContain('is-active')
  })

  it('摘要页签渲染主体与公钥', async () => {
    const wrapper = await mountWith(CSRParseTool, csrResult)
    const text = wrapper.text()
    expect(text).toContain('leaf.example.com')
    expect(text).toContain('RSA')
  })

  it('扩展页签渲染请求扩展表格', async () => {
    const wrapper = await mountWith(CSRParseTool, csrResult)
    // 切到「扩展」页签（结果区只渲染当前页签的内容）。
    const vm = wrapper.vm as unknown as { activeView: string }
    vm.activeView = 'extensions'
    await wrapper.vm.$nextTick()

    const rows = wrapper.findAll('tbody tr')
    expect(rows.length).toBeGreaterThan(0)
    expect(wrapper.text()).toContain('2.5.29.17')
  })

  it('文本视图与 CSR PEM 各自成页签', async () => {
    const wrapper = await mountWith(CSRParseTool, csrResult)
    const vm = wrapper.vm as unknown as { activeView: string }

    vm.activeView = 'text'
    await wrapper.vm.$nextTick()
    expect(wrapper.text()).toContain('Certificate Request:')

    vm.activeView = 'pem'
    await wrapper.vm.$nextTick()
    expect(wrapper.text()).toContain('BEGIN CERTIFICATE REQUEST')
  })
})

describe('crl-parse 多页签', () => {
  it('页签为 4 个且默认停在摘要', async () => {
    const wrapper = await mountWith(CRLParseTool, crlResult)
    const tabs = wrapper.findAll('.el-tabs__item')
    expect(tabs).toHaveLength(4)
    expect(tabs.map((t) => t.text())).toEqual(['摘要', '吊销条目', '文本视图', 'CRL PEM'])
    expect(tabs[0]!.classes()).toContain('is-active')
  })

  it('吊销条目为空时不抛错', async () => {
    const wrapper = await mountWith(CRLParseTool, { ...crlResult, revoked: [] })
    expect(wrapper.findAll('.el-tabs__item')).toHaveLength(4)
  })

  it('文本视图页签渲染 CLI 输出', async () => {
    const wrapper = await mountWith(CRLParseTool, crlResult)
    const vm = wrapper.vm as unknown as { activeView: string }
    vm.activeView = 'text'
    await wrapper.vm.$nextTick()
    expect(wrapper.text()).toContain('Certificate Revocation List (CRL):')
  })
})

describe('key-parse 多页签', () => {
  it('页签为 4 个且默认停在摘要', async () => {
    const wrapper = await mountWith(KeyParseTool, keyResult)
    const tabs = wrapper.findAll('.el-tabs__item')
    expect(tabs).toHaveLength(4)
    expect(tabs.map((t) => t.text())).toEqual(['摘要', '参数', '文本视图', '规范化密钥'])
    expect(tabs[0]!.classes()).toContain('is-active')
  })

  it('公钥（无 params）时不抛错', async () => {
    const wrapper = await mountWith(KeyParseTool, { ...keyResult, params: undefined })
    expect(wrapper.findAll('.el-tabs__item')).toHaveLength(4)
  })

  it('参数页签展示 RSA 参数', async () => {
    const wrapper = await mountWith(KeyParseTool, keyResult)
    const vm = wrapper.vm as unknown as { activeView: string }
    vm.activeView = 'params'
    await wrapper.vm.$nextTick()
    expect(wrapper.text()).toContain('10001')
  })

  it('参数页签展示椭圆曲线参数', async () => {
    const wrapper = await mountWith(KeyParseTool, {
      ...keyResult,
      algorithm: 'EC',
      curve: 'P-256',
      params: {
        type: 'ec' as const,
        ec: { curve: 'P-256', x: 'aa'.repeat(32), y: 'bb'.repeat(32), d: 'cc'.repeat(32) },
      },
    })
    const vm = wrapper.vm as unknown as { activeView: string }
    vm.activeView = 'params'
    await wrapper.vm.$nextTick()
    expect(wrapper.text()).toContain('aa'.repeat(32))
    expect(wrapper.text()).toContain('bb'.repeat(32))
  })

  it('参数页签展示原始字节参数', async () => {
    const wrapper = await mountWith(KeyParseTool, {
      ...keyResult,
      algorithm: 'Ed25519',
      params: {
        type: 'raw' as const,
        raw: { private: '11'.repeat(32), public: '22'.repeat(32) },
      },
    })
    const vm = wrapper.vm as unknown as { activeView: string }
    vm.activeView = 'params'
    await wrapper.vm.$nextTick()
    expect(wrapper.text()).toContain('11'.repeat(32))
    expect(wrapper.text()).toContain('22'.repeat(32))
  })

  it('文本视图页签渲染 CLI 输出（含私钥材料）', async () => {
    const wrapper = await mountWith(KeyParseTool, keyResult)
    const vm = wrapper.vm as unknown as { activeView: string }
    vm.activeView = 'text'
    await wrapper.vm.$nextTick()
    expect(wrapper.text()).toContain('Private-Key: (2048 bit, 2 primes)')
  })
})
