/**
 * NextStepCard 组件测试：确认对话框与内存交接。
 */
import { mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import NextStepCard from '@/components/tool/NextStepCard.vue'
import { i18n } from '@/i18n'
import { useHandoffStore } from '@/tools/handoff'

const push = vi.fn()

vi.mock('vue-router', () => ({
  useRouter: () => ({ push }),
}))

/** 统一的挂载选项。 */
const mountOptions = { global: { plugins: [i18n] } }

beforeEach(() => {
  setActivePinia(createPinia())
  push.mockReset()
})

describe('NextStepCard', () => {
  it('显示目标工具名、推荐原因与待交接字段', () => {
    const wrapper = mount(NextStepCard, {
      ...mountOptions,
      props: {
        target: 'dns-ptr',
        title: 'PTR 查询',
        reason: '已拿到 IP，可继续查反解记录。',
        fields: [{ key: 'ip', label: 'IP 地址', value: '203.0.113.10' }],
      },
    })

    expect(wrapper.text()).toContain('PTR 查询')
    expect(wrapper.text()).toContain('已拿到 IP')
    expect(wrapper.text()).toContain('203.0.113.10')
  })

  it('点击后先弹确认对话框，确认才跳转并暂存字段', async () => {
    const wrapper = mount(NextStepCard, {
      ...mountOptions,
      props: {
        target: 'dns-ptr',
        title: 'PTR 查询',
        reason: '已拿到 IP，可继续查反解记录。',
        fields: [{ key: 'ip', label: 'IP 地址', value: '203.0.113.10' }],
      },
    })

    await wrapper.get('.next-step__action').trigger('click')
    expect(document.body.textContent).toContain('确认交接参数')

    const confirm = document.body.querySelector<HTMLButtonElement>('.next-step__action:not(.next-step__action--ghost)')
    confirm?.click()
    await vi.waitFor(() => {
      expect(push).toHaveBeenCalledWith('/tools/dns-ptr')
    })

    const handoff = useHandoffStore()
    expect(handoff.peek('dns-ptr')?.fields).toEqual({ ip: '203.0.113.10' })
  })

  it('取消时既不跳转也不暂存', async () => {
    const wrapper = mount(NextStepCard, {
      ...mountOptions,
      props: {
        target: 'dns-ptr',
        title: 'PTR 查询',
        reason: '已拿到 IP，可继续查反解记录。',
        fields: [{ key: 'ip', label: 'IP 地址', value: '203.0.113.10' }],
      },
    })

    await wrapper.get('.next-step__action').trigger('click')
    const cancel = document.body.querySelector<HTMLButtonElement>('.next-step__action--ghost')
    cancel?.click()

    expect(push).not.toHaveBeenCalled()
    expect(useHandoffStore().peek()).toBeUndefined()
  })
})
