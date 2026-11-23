/**
 * DiffView 组件测试：统一 / 并排视图、差异导航与单侧为空标注。
 */
import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import DiffView, { type DiffLine } from '@/components/tool/DiffView.vue'
import { i18n } from '@/i18n'

/** 统一的挂载选项。 */
const mountOptions = { global: { plugins: [i18n] } }

/** 左空右有两行的差异。 */
const lines: DiffLine[] = [
  { op: 'insert', leftLineNum: 0, rightLineNum: 1, text: '新增行' },
  { op: 'insert', leftLineNum: 0, rightLineNum: 2, text: '再新增一行' },
]

describe('DiffView', () => {
  it('统一视图显示左右行号与变更标记', () => {
    const wrapper = mount(DiffView, { ...mountOptions, props: { lines } })

    const rows = wrapper.findAll('.diff-view__row')
    expect(rows).toHaveLength(2)
    expect(rows[0]?.attributes('data-op')).toBe('insert')
    expect(rows[0]?.find('.diff-view__marker').text()).toBe('+')
  })

  it('并排视图在单侧为空时显式标注', async () => {
    const wrapper = mount(DiffView, { ...mountOptions, props: { lines } })

    await wrapper.findAll('button.diff-view__mode')[1]?.trigger('click')

    const sides = wrapper.findAll('.diff-view__side')
    expect(sides.length).toBeGreaterThan(0)
    expect(wrapper.findAll('.diff-view__side--empty').length).toBeGreaterThan(0)
    expect(wrapper.text()).toContain('（空）')
  })

  it('两侧完全一致时给出提示且不渲染差异行', () => {
    const wrapper = mount(DiffView, {
      ...mountOptions,
      props: { lines: [{ op: 'equal', leftLineNum: 1, rightLineNum: 1, text: 'same' }] },
    })

    expect(wrapper.text()).toContain('两侧内容一致')
    expect(wrapper.findAll('.diff-view__row')).toHaveLength(0)
  })

  it('下一处差异在变更块之间循环', async () => {
    const wrapper = mount(DiffView, {
      ...mountOptions,
      props: {
        lines: [
          { op: 'equal', leftLineNum: 1, rightLineNum: 1, text: 'same' },
          { op: 'insert', leftLineNum: 0, rightLineNum: 2, text: 'a' },
          { op: 'equal', leftLineNum: 2, rightLineNum: 3, text: 'same' },
          { op: 'delete', leftLineNum: 3, rightLineNum: 0, text: 'b' },
        ],
      },
    })

    const next = wrapper.get('button[aria-label="下一处差异"]')
    await next.trigger('click')
    expect(wrapper.get('.diff-view__position').text()).toContain('1 / 2')

    await next.trigger('click')
    expect(wrapper.get('.diff-view__position').text()).toContain('2 / 2')

    await next.trigger('click')
    expect(wrapper.get('.diff-view__position').text()).toContain('1 / 2')
  })

  it('有 hunk 时列出区块标签', () => {
    const wrapper = mount(DiffView, {
      ...mountOptions,
      props: {
        lines: [{ op: 'insert', leftLineNum: 0, rightLineNum: 5, text: 'a' }],
        hunks: [
          {
            leftStart: 1,
            rightStart: 5,
            lines: [{ op: 'insert', leftLineNum: 0, rightLineNum: 5, text: 'a' }],
          },
        ],
      },
    })

    expect(wrapper.findAll('.diff-view__hunk')).toHaveLength(1)
    expect(wrapper.get('.diff-view__hunk').text()).toBe('1-1')
  })

  it('给出 hunk 时只展示区块内的行', () => {
    const wrapper = mount(DiffView, {
      ...mountOptions,
      props: {
        lines: [
          { op: 'equal', leftLineNum: 1, rightLineNum: 1, text: 'same' },
          { op: 'insert', leftLineNum: 0, rightLineNum: 2, text: 'a' },
          { op: 'equal', leftLineNum: 2, rightLineNum: 3, text: 'same' },
        ],
        hunks: [
          {
            leftStart: 2,
            rightStart: 2,
            lines: [{ op: 'insert', leftLineNum: 0, rightLineNum: 2, text: 'a' }],
          },
        ],
      },
    })

    const rows = wrapper.findAll('.diff-view__row')
    expect(rows).toHaveLength(1)
    expect(rows[0]?.attributes('data-op')).toBe('insert')
  })
})
