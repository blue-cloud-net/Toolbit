/**
 * diffModel 纯函数测试：忽略规则映射、区块标签与变更标记。
 */
import { describe, expect, it } from 'vitest'

import {
  DIFF_IGNORE_CODES,
  diffMarker,
  hunkLabel,
  ignoreLabelKeys,
} from '@/tools/text/text-diff/diffModel'

describe('diffModel', () => {
  it('忽略规则码覆盖服务端的三条回执', () => {
    expect([...DIFF_IGNORE_CODES]).toEqual([
      'ignoreWhitespace',
      'ignoreCase',
      'ignoreBlankLines',
    ])
  })

  it('把规则码映射成 i18n 词条键', () => {
    expect(ignoreLabelKeys(['ignoreWhitespace', 'ignoreCase'])).toEqual([
      'tools.text-diff.results.ignore.ignoreWhitespace',
      'tools.text-diff.results.ignore.ignoreCase',
    ])
  })

  it('未知规则码被丢弃', () => {
    expect(ignoreLabelKeys(['ignoreUnknown'])).toEqual([])
    expect(ignoreLabelKeys([])).toEqual([])
  })

  it('区块标签按起止行拼装', () => {
    expect(hunkLabel(12, 4)).toBe('12-15')
    expect(hunkLabel(3, 1)).toBe('3-3')
    expect(hunkLabel(0, 3)).toBe('0-2')
    expect(hunkLabel(5, 0)).toBe('5')
  })

  it('变更标记区分新增、删除与修改', () => {
    expect(diffMarker('insert')).toBe('+')
    expect(diffMarker('delete')).toBe('-')
    expect(diffMarker('update')).toBe('~')
    expect(diffMarker('equal')).toBe(' ')
  })
})
