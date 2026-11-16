/**
 * Base64 工具页的**单页结果**回归测试。
 *
 * **回归守卫**：结果只有「摘要 + 产物」两个分区时**必须**平铺在同一页，
 * **禁止**渲染页签（docs/standards/01-frontend.md §10）——
 * 否则摘要与产物被拆到两个页签里，用户还要来回切页签才能看到结果。
 */
import { mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { describe, expect, it } from 'vitest'
import { createRouter, createWebHistory, type Router } from 'vue-router'

import base64EnUS from '@/locales/en-US/tools/base64.json'
import base64ZhCN from '@/locales/zh-CN/tools/base64.json'
import Base64Tool from '@/tools/encoding/base64/Tool.vue'
import { i18n, registerToolMessages } from '@/i18n'

// 工具词条在真实应用里由路由容器按需登记；测试里先手动登记。
registerToolMessages('zh-CN', 'base64', base64ZhCN)
registerToolMessages('en-US', 'base64', base64EnUS)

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
  const wrapper = mount(Base64Tool, mountOptions)
  const vm = wrapper.vm as unknown as {
    data: unknown
    state: string
  }
  vm.data = response
  vm.state = 'success'
  await wrapper.vm.$nextTick()
  return wrapper
}

describe('base64 单页结果', () => {
  it('不渲染页签', async () => {
    const wrapper = await mountWith({ output: 'SGVsbG8=', encoding: 'utf8' })

    expect(wrapper.findAll('.el-tabs__item')).toHaveLength(0)
  })

  it('摘要与产物同页展示', async () => {
    const wrapper = await mountWith({ output: 'SGVsbG8=', encoding: 'utf8' })
    const text = wrapper.text()

    // 摘要字段（编码结果）。
    expect(text).toContain('编码结果')
    // 产物文本。
    expect(text).toContain('产物')
    expect(text).toContain('SGVsbG8=')
  })
})
