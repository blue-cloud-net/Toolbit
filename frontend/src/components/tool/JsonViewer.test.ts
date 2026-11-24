/**
 * JsonViewer 组件测试：路径推导与复制事件。
 *
 * 路径必须能直接喂给 JSONPath 查询，因此对象成员用 `.key`、
 * 数组元素用 `[index]`，根节点是 `$`。
 */
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'

import JsonViewer, { type JsonNode } from '@/components/tool/JsonViewer.vue'
import { i18n } from '@/i18n'

enableAutoUnmount(afterEach)

// jsdom 没有剪贴板，复制一律按成功处理，事件才会发出。
vi.mock('@/composables/useCopy', () => ({
  useCopy: () => ({ copy: async () => true }),
}))

/** 挂载查看器。 */
function mountViewer(nodes: JsonNode[]) {
  return mount(JsonViewer, {
    props: { nodes },
    global: { plugins: [i18n] },
  })
}

/** 复制按钮：路径复制与取值复制的 aria-label 不同，据此区分。 */
function buttonsByLabel(wrapper: ReturnType<typeof mountViewer>, label: string) {
  return wrapper.findAll('.copy-button').filter((b) => b.attributes('aria-label') === label)
}

/** 取第 n 个按钮；不存在时直接失败，避免断言被静默跳过。 */
function buttonAt(wrapper: ReturnType<typeof mountViewer>, label: string, index: number) {
  const button = buttonsByLabel(wrapper, label).at(index)
  if (!button) {
    throw new Error(`找不到第 ${index} 个「${label}」按钮`)
  }
  return button
}

describe('jsonViewer 路径与复制', () => {
  it('对象成员的路径用点号连接', async () => {
    const wrapper = mountViewer([{ key: 'root', value: { store: { book: 1 } } }])

    const pathButtons = buttonsByLabel(wrapper, '复制路径')
    // 根节点与 store 成员各有一个路径复制按钮。
    expect(pathButtons.length).toBe(2)

    await buttonAt(wrapper, '复制路径', 1).trigger('click')
    await flushPromises()

    const events = wrapper.emitted('copy-path')
    expect(events).toBeTruthy()
    expect(String((events ?? [])[0]?.[0])).toBe('$.store')
  })

  it('复制标量时发出路径与值', async () => {
    const wrapper = mountViewer([{ key: 'root', value: { name: 'toolbit' } }])

    const valueButtons = buttonsByLabel(wrapper, '复制')
    expect(valueButtons.length).toBe(1)
    expect(wrapper.find('.json-viewer__scalar').text()).toBe('toolbit')

    await buttonAt(wrapper, '复制', 0).trigger('click')
    await flushPromises()

    const events = wrapper.emitted('copy-value')
    expect(events).toBeTruthy()
    expect((events ?? [])[0]?.[0]).toBe('$.name')
    expect((events ?? [])[0]?.[1]).toBe('toolbit')
  })

  it('数组元素的路径用方括号', async () => {
    const wrapper = mountViewer([{ key: 'root', value: { tags: ['a'] } }])

    await buttonAt(wrapper, '复制', 0).trigger('click')
    await flushPromises()

    const events = wrapper.emitted('copy-value')
    expect((events ?? [])[0]?.[0]).toBe('$.tags[0]')
    expect((events ?? [])[0]?.[1]).toBe('a')
  })
})
