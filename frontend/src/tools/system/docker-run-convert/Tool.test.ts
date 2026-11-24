/**
 * docker-run-convert 工具页的回归测试。
 *
 * **回归守卫**：未支持项的**逐项清单**必须在界面上可见——
 *  - 宽松模式：清单随响应下发（`unsupportedDetails`）；
 *  - 严格模式：转换**失败**，清单随错误参数下发
 *    （`error.params.unsupportedDetails`），界面不能只显示一个笼统错误。
 *
 * 清单展示「项 / 类别 / 原因 / 建议」四列，文案由前端按稳定码组装。
 */
import { mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { describe, expect, it } from 'vitest'
import { createRouter, createWebHistory, type Router } from 'vue-router'

import { i18n, registerToolMessages } from '@/i18n'
import dockerRunConvertEnUS from '@/locales/en-US/tools/docker-run-convert.json'
import dockerRunConvertZhCN from '@/locales/zh-CN/tools/docker-run-convert.json'
import DockerRunConvertTool from '@/tools/system/docker-run-convert/Tool.vue'

// 工具词条在真实应用里由路由容器按需登记；测试里先手动登记。
registerToolMessages('zh-CN', 'docker-run-convert', dockerRunConvertZhCN)
registerToolMessages('en-US', 'docker-run-convert', dockerRunConvertEnUS)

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

/** 组件暴露的状态。 */
interface ToolVm {
  data: unknown
  state: string
  error: unknown
}

/** 一条未支持项。 */
interface Detail {
  item: string
  kind: string
  reason: string
  suggestion: string
}

/** 逐项清单的示例。 */
const DETAILS: Detail[] = [
  {
    item: '--env-file',
    kind: 'flag',
    reason: 'no_compose_equivalent',
    suggestion: 'manual_compose',
  },
  {
    item: 'web.depends_on',
    kind: 'key',
    reason: 'no_run_equivalent',
    suggestion: 'manual_run',
  },
]

/** 挂载工具页并注入状态。 */
async function mountWith(setup: { data?: unknown; state?: string; error?: unknown }) {
  const wrapper = mount(DockerRunConvertTool, mountOptions)
  const vm = wrapper.vm as unknown as ToolVm
  if (setup.data !== undefined) {
    vm.data = setup.data
  }
  if (setup.error !== undefined) {
    vm.error = setup.error
  }
  vm.state = setup.state ?? 'success'
  await wrapper.vm.$nextTick()
  return wrapper
}

describe('docker-run-convert 的未支持项清单', () => {
  it('宽松模式按项 / 类别 / 原因 / 建议展示清单', async () => {
    const wrapper = await mountWith({
      data: {
        direction: 'runToCompose',
        output: 'services:\n  nginx:\n    image: "nginx:alpine"\n',
        image: 'nginx:alpine',
        serviceName: 'nginx',
        services: [{ name: 'nginx', image: 'nginx:alpine', exec: '', runCommand: '' }],
        unsupported: ['--env-file', 'web.depends_on'],
        unsupportedDetails: DETAILS,
      },
    })
    const text = wrapper.text()

    // 表头。
    expect(text).toContain('项')
    expect(text).toContain('类别')
    expect(text).toContain('原因')
    expect(text).toContain('建议')

    // 项名。
    expect(text).toContain('--env-file')
    expect(text).toContain('web.depends_on')

    // 类别文案。
    expect(text).toContain('命令行参数')
    expect(text).toContain('配置项')

    // 原因文案。
    expect(text).toContain('该参数在 Compose 中没有等价项')
    expect(text).toContain('该配置项在 docker run 中没有等价项')

    // 建议文案。
    expect(text).toContain('如需该能力，请在 Compose 中手动补齐')
    expect(text).toContain('如需该能力，请改用 docker compose 或手动补参数')
  })

  it('严格模式失败时清单仍然可见', async () => {
    const wrapper = await mountWith({
      state: 'error',
      error: {
        code: 'UNSUPPORTED_ITEM',
        text: '有 2 项不支持',
        params: { count: 2, unsupportedDetails: DETAILS },
        requestId: 'req-1',
      },
    })
    const text = wrapper.text()

    // 错误提示本身。
    expect(text).toContain('UNSUPPORTED_ITEM')

    // 清单照旧可见。
    expect(text).toContain('--env-file')
    expect(text).toContain('命令行参数')
    expect(text).toContain('该参数在 Compose 中没有等价项')
  })

  it('没有未支持项时不渲染清单', async () => {
    const wrapper = await mountWith({
      data: {
        direction: 'runToCompose',
        output: 'services:\n  nginx:\n    image: "nginx:alpine"\n',
        image: 'nginx:alpine',
        serviceName: 'nginx',
        services: [{ name: 'nginx', image: 'nginx:alpine', exec: '', runCommand: '' }],
        unsupported: [],
        unsupportedDetails: [],
      },
    })

    expect(wrapper.text()).not.toContain('不支持的项')
  })
})
