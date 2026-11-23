/**
 * useHandoff 单测：命中即填入表单，且不自动运行。
 */
import { mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { defineComponent, h, ref } from 'vue'

import { useHandoff } from '@/composables/useHandoff'
import { useHandoffStore } from '@/tools/handoff'

/** 承载 useHandoff 的宿主组件：字段值渲染到文本，便于断言。 */
const Host = defineComponent({
  props: {
    slug: { type: String, required: true },
    applyTo: { type: Function, required: true },
  },
  setup(props) {
    const host = ref('')
    useHandoff({
      slug: props.slug,
      applyTo: (fields) => {
        props.applyTo(fields)
        host.value = fields.host ?? ''
      },
    })
    return () => h('span', host.value)
  },
})

beforeEach(() => {
  setActivePinia(createPinia())
})

describe('useHandoff', () => {
  it('命中时把字段填进表单', () => {
    const handoff = useHandoffStore()
    handoff.stage('dns-lookup', { host: 'example.com', type: 'A' })

    const applied: Record<string, string>[] = []
    const wrapper = mount(Host, {
      props: {
        slug: 'dns-lookup',
        applyTo: (fields: Record<string, string>) => {
          applied.push(fields)
        },
      },
    })

    expect(wrapper.text()).toBe('example.com')
    expect(applied).toHaveLength(1)
  })

  it('未命中时不调用 applyTo', () => {
    const applyTo = vi.fn()
    mount(Host, { props: { slug: 'dns-lookup', applyTo } })

    expect(applyTo).not.toHaveBeenCalled()
  })

  it('消费后交接即清空（一次性）', () => {
    const handoff = useHandoffStore()
    handoff.stage('dns-lookup', { host: 'example.com' })

    mount(Host, { props: { slug: 'dns-lookup', applyTo: () => undefined } })

    expect(handoff.hasPending).toBe(false)
    expect(handoff.consume('dns-lookup')).toBeUndefined()
  })
})
