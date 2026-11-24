/**
 * 「不支持项」清单纯函数的单元测试。
 *
 * 覆盖三件事：**码 → 文案** 的映射（含未知码回落）、
 * 响应形状的校验（不合法的条目必须被丢弃）、
 * 以及表格行的拼装。
 */
import { describe, expect, it } from 'vitest'

import {
  detailsFromErrorParams,
  kindText,
  parseUnsupportedDetails,
  reasonText,
  suggestionText,
  unsupportedDetailRows,
  type Translate,
} from '@/tools/system/docker-run-convert/unsupportedDetails'

/** 测试用翻译函数：直接把 i18n 键回显出来。 */
const translate: Translate = (key) => `T(${key})`

describe('不支持项的类别文案', () => {
  it('把 flag / key 映射到各自的 i18n 键', () => {
    expect(kindText('flag', translate)).toBe('T(tools.docker-run-convert.results.unsupported.kinds.flag)')
    expect(kindText('key', translate)).toBe('T(tools.docker-run-convert.results.unsupported.kinds.key)')
  })

  it('未知类别回落为原始值', () => {
    expect(kindText('whatever', translate)).toBe('whatever')
  })
})

describe('不支持项的原因文案', () => {
  it('把已知原因码映射到 i18n 键', () => {
    expect(reasonText('no_compose_equivalent', translate)).toBe(
      'T(tools.docker-run-convert.results.unsupported.reasons.noComposeEquivalent)',
    )
    expect(reasonText('unknown_flag', translate)).toBe(
      'T(tools.docker-run-convert.results.unsupported.reasons.unknownFlag)',
    )
    expect(reasonText('no_run_equivalent', translate)).toBe(
      'T(tools.docker-run-convert.results.unsupported.reasons.noRunEquivalent)',
    )
    expect(reasonText('multiple_networks', translate)).toBe(
      'T(tools.docker-run-convert.results.unsupported.reasons.multipleNetworks)',
    )
  })

  it('未知原因码回落为原始值', () => {
    expect(reasonText('brand_new_reason', translate)).toBe('brand_new_reason')
  })
})

describe('不支持项的建议文案', () => {
  it('把已知建议码映射到 i18n 键', () => {
    expect(suggestionText('manual_compose', translate)).toBe(
      'T(tools.docker-run-convert.results.unsupported.suggestions.manualCompose)',
    )
    expect(suggestionText('manual_run', translate)).toBe(
      'T(tools.docker-run-convert.results.unsupported.suggestions.manualRun)',
    )
    expect(suggestionText('check_flag', translate)).toBe(
      'T(tools.docker-run-convert.results.unsupported.suggestions.checkFlag)',
    )
    expect(suggestionText('split_services', translate)).toBe(
      'T(tools.docker-run-convert.results.unsupported.suggestions.splitServices)',
    )
  })

  it('未知建议码回落为原始值', () => {
    expect(suggestionText('brand_new_suggestion', translate)).toBe('brand_new_suggestion')
  })
})

describe('逐项说明的解析', () => {
  it('保留形状合法的条目', () => {
    const details = parseUnsupportedDetails([
      { item: '--env-file', kind: 'flag', reason: 'no_compose_equivalent', suggestion: 'manual_compose' },
      { item: 'web.depends_on', kind: 'key', reason: 'no_run_equivalent', suggestion: 'manual_run' },
    ])

    expect(details).toHaveLength(2)
    expect(details[0]?.item).toBe('--env-file')
    expect(details[0]?.kind).toBe('flag')
    expect(details[1]?.kind).toBe('key')
  })

  it('丢弃形状不合法的条目', () => {
    const details = parseUnsupportedDetails([
      { item: '', kind: 'flag', reason: 'unknown_flag', suggestion: 'check_flag' },
      { item: '--rm', kind: 'unknown', reason: 'unknown_flag', suggestion: 'check_flag' },
      { item: '--rm', kind: 'flag' },
      null,
      'not-an-object',
    ])

    expect(details).toEqual([
      { item: '--rm', kind: 'flag', reason: '', suggestion: '' },
    ])
  })

  it('非数组输入返回空清单', () => {
    expect(parseUnsupportedDetails(undefined)).toEqual([])
    expect(parseUnsupportedDetails(null)).toEqual([])
    expect(parseUnsupportedDetails({ item: '--rm' })).toEqual([])
    expect(parseUnsupportedDetails('--rm')).toEqual([])
  })
})

describe('从错误参数取逐项说明', () => {
  it('取到清单', () => {
    const details = detailsFromErrorParams({
      count: 1,
      unsupportedDetails: [
        { item: '--rm', kind: 'flag', reason: 'no_compose_equivalent', suggestion: 'manual_compose' },
      ],
    })

    expect(details).toHaveLength(1)
    expect(details[0]?.item).toBe('--rm')
  })

  it('没有清单或参数非法时返回空清单', () => {
    expect(detailsFromErrorParams({ count: 0 })).toEqual([])
    expect(detailsFromErrorParams(undefined)).toEqual([])
    expect(detailsFromErrorParams('nope')).toEqual([])
  })
})

describe('表格行拼装', () => {
  it('每行给出项 / 类别 / 原因 / 建议四列', () => {
    const rows = unsupportedDetailRows(
      [
        { item: '--env-file', kind: 'flag', reason: 'no_compose_equivalent', suggestion: 'manual_compose' },
        { item: 'web.networks', kind: 'key', reason: 'multiple_networks', suggestion: 'split_services' },
      ],
      translate,
    )

    expect(rows).toHaveLength(2)
    expect(rows[0]?.cells.item).toBe('--env-file')
    expect(rows[0]?.cells.kind).toBe('T(tools.docker-run-convert.results.unsupported.kinds.flag)')
    expect(rows[0]?.cells.reason).toBe(
      'T(tools.docker-run-convert.results.unsupported.reasons.noComposeEquivalent)',
    )
    expect(rows[0]?.cells.suggestion).toBe(
      'T(tools.docker-run-convert.results.unsupported.suggestions.manualCompose)',
    )
    expect(rows[1]?.cells.kind).toBe('T(tools.docker-run-convert.results.unsupported.kinds.key)')
    expect(rows[1]?.cells.suggestion).toBe(
      'T(tools.docker-run-convert.results.unsupported.suggestions.splitServices)',
    )
  })

  it('空清单得到空行集', () => {
    expect(unsupportedDetailRows([], translate)).toEqual([])
  })
})
