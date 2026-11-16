/**
 * 图标组件测试。
 *
 * 核心断言：图标**离线**渲染 —— 图标数据来自本地裁剪集合
 * （`frontend/src/icons/icon-data.json`），不联网也能画出 path。
 */
import { enableAutoUnmount, mount } from '@vue/test-utils'
import { afterEach, describe, expect, it } from 'vitest'

import AppIcon from '@/components/common/AppIcon.vue'
import { loadIconSets } from '@/icons/sets'

enableAutoUnmount(afterEach)

describe('AppIcon', () => {
  it('按图标名渲染本地集合里的图标', async () => {
    loadIconSets()
    const wrapper = mount(AppIcon, { props: { name: 'lucide:key', size: 20 } })
    await wrapper.vm.$nextTick()

    const svg = wrapper.find('svg')
    expect(svg.exists()).toBe(true)
    expect(svg.attributes('width')).toBe('20')
    expect(svg.attributes('height')).toBe('20')
    // 有 path 才算真的画出来了
    expect(wrapper.find('path').exists()).toBe(true)
  })

  it('默认边长是 18', async () => {
    loadIconSets()
    const wrapper = mount(AppIcon, { props: { name: 'lucide:clock' } })
    await wrapper.vm.$nextTick()

    expect(wrapper.find('svg').attributes('width')).toBe('18')
  })
})
