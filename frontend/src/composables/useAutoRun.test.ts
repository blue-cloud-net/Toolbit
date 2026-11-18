/** 防抖任务在重置、清空、手动运行与卸载后的行为。 */
import { mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { defineComponent, ref } from 'vue'

import { useAutoRun } from '@/composables/useAutoRun'
import { useToolRun } from '@/composables/useToolRun'
import { useCatalogStore } from '@/stores/catalog'

function setup() {
  vi.useFakeTimers()
  const pinia = createPinia()
  setActivePinia(pinia)
  const catalog = useCatalogStore()
  catalog.tools = [{ slug: 'base64', category: 'encoding', order: 1, enabled: true,
    autoRun: true, sensitive: false, wide: false, maxBodyBytes: 1024 }]
  const run = vi.fn()
  let input = ref('')
  let reset = () => {}
  const wrapper = mount(defineComponent({
    setup() {
      const runner = useToolRun({ slug: 'base64' })
      input = ref('')
      reset = runner.reset
      useAutoRun({ slug: 'base64', run, watch: [input], enabled: () => input.value !== '' })
      return () => null
    },
  }), { global: { plugins: [pinia] } })
  return { wrapper, input, reset, run, catalog }
}

afterEach(() => vi.useRealTimers())

describe('useAutoRun', () => {
  it('仅防抖结束后运行最新输入', async () => {
    const test = setup()
    test.input.value = 'a'
    await vi.advanceTimersByTimeAsync(300)
    test.input.value = 'b'
    await vi.advanceTimersByTimeAsync(399)
    expect(test.run).not.toHaveBeenCalled()
    await vi.advanceTimersByTimeAsync(1)
    expect(test.run).toHaveBeenCalledOnce()
    test.wrapper.unmount()
  })

  it.each(['reset', 'clear', 'disable', 'unmount'])('%s 作废已排队的任务', async (action) => {
    const test = setup()
    test.input.value = 'a'
    await vi.advanceTimersByTimeAsync(200)
    if (action === 'reset') {
      test.input.value = 'default'
      test.reset()
    } else if (action === 'clear') {
      test.input.value = ''
    } else if (action === 'disable') {
      test.catalog.tools[0]!.autoRun = false
    } else {
      test.wrapper.unmount()
    }
    await vi.advanceTimersByTimeAsync(500)
    expect(test.run).not.toHaveBeenCalled()
    if (action !== 'unmount') { test.wrapper.unmount() }
  })
})
