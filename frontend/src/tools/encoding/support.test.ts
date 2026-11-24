/**
 * 「逐项支持说明」的前端渲染：单元测试。
 */
import { describe, expect, it } from 'vitest'

import {
  buildSupportNotes,
  type SupportReport,
  type Translate,
} from '@/tools/encoding/support'

/** 假的词条表。 */
const MESSAGES: Record<string, string> = {
  'tools.base64.options.operation.decode': '解码',
  'tools.base64.support.items.operation': '操作',
  'tools.base64.support.items.inputEncoding': '输入编码',
  'tools.base64.support.items.variant': '变体',
  'tools.base64.support.items.outputEncoding': '输出编码',
  'tools.base64.support.items.targetVariant': '目标变体',
  'tools.base64.support.items.padding': '填充',
  'tools.base64.support.status.supported': '支持',
  'tools.base64.support.status.conditional': '有条件',
  'tools.base64.support.status.unsupported': '不支持',
  'tools.base64.support.reasons.TARGET_VARIANT_CONVERT_ONLY': '仅变体互转可用',
  'tools.base64.support.reasons.AUTO_ONLY_CONVERT': '仅变体互转可用自动识别',
  'tools.base64.support.kinds.option': '选项组合',
  'tools.base64.support.note': '「{label}」取值 {value}：{status}（{reason}）',
  'tools.base64.support.noteNoReason': '「{label}」取值 {value}：{status}',
}

/** 假的翻译函数：查表 + 插值。 */
const translate: Translate = (key, named) => {
  const template = MESSAGES[key] ?? key
  return Object.entries(named ?? {}).reduce(
    (text, [name, value]) => text.replace(`{${name}}`, String(value)),
    template,
  )
}

/** 构造一份支持报告。 */
function report(overrides: Partial<SupportReport> = {}): SupportReport {
  return {
    status: 'supported',
    items: [
      { item: 'operation', value: 'decode', status: 'supported' },
      { item: 'input.encoding', value: 'utf8', status: 'supported' },
    ],
    combinations: [],
    ...overrides,
  }
}

describe('buildSupportNotes', () => {
  it('没有报告时不产生说明', () => {
    expect(buildSupportNotes(undefined, translate, 'tools.base64')).toEqual([])
    expect(buildSupportNotes(null, translate, 'tools.base64')).toEqual([])
  })

  it('逐项给出字段、取值与状态', () => {
    const notes = buildSupportNotes(report(), translate, 'tools.base64')
    expect(notes).toEqual([
      '「操作」取值 decode：支持',
      '「输入编码」取值 utf8：支持',
    ])
  })

  it('有原因码时附上原因', () => {
    const notes = buildSupportNotes(
      report({
        items: [
          {
            item: 'targetVariant',
            value: 'url',
            status: 'unsupported',
            reason: 'TARGET_VARIANT_CONVERT_ONLY',
          },
        ],
      }),
      translate,
      'tools.base64',
    )
    expect(notes).toEqual(['「目标变体」取值 url：不支持（仅变体互转可用）'])
  })

  it('未知字段名原样显示', () => {
    const notes = buildSupportNotes(
      report({ items: [{ item: 'unknownField', value: 'x', status: 'supported' }] }),
      translate,
      'tools.base64',
    )
    expect(notes).toEqual(['「unknownField」取值 x：支持'])
  })

  it('未知原因码原样显示', () => {
    const notes = buildSupportNotes(
      report({
        items: [{ item: 'variant', value: 'auto', status: 'unsupported', reason: 'NEW_REASON' }],
      }),
      translate,
      'tools.base64',
    )
    expect(notes).toEqual(['「变体」取值 auto：不支持（NEW_REASON）'])
  })

  it('选项组合说明源操作与目标字段', () => {
    const notes = buildSupportNotes(
      report({
        items: [],
        combinations: [
          {
            kind: 'option',
            from: 'decode',
            to: 'variant:auto',
            status: 'unsupported',
            reason: 'AUTO_ONLY_CONVERT',
          },
        ],
      }),
      translate,
      'tools.base64',
    )
    expect(notes).toEqual(['「选项组合」取值 decode · 变体 = auto：不支持（仅变体互转可用自动识别）'])
  })
})
