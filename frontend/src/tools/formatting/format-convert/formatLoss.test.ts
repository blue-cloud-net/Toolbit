import { describe, expect, it } from 'vitest'

import {
  compareLosses,
  isKnownLossDetail,
  isKnownLossKind,
  lossDetailKey,
  lossKindKey,
} from './formatLoss'

describe('formatLoss', () => {
  it('已知种类返回词条键', () => {
    expect(lossKindKey('xmlAttributes')).toBe(
      'tools.format-convert.results.lossKinds.xmlAttributes',
    )
    expect(lossKindKey('mixedContent')).toBe(
      'tools.format-convert.results.lossKinds.mixedContent',
    )
    expect(lossKindKey('nullDropped')).toBe(
      'tools.format-convert.results.lossKinds.nullDropped',
    )
  })

  it('未知种类不返回词条键', () => {
    expect(lossKindKey('somethingElse')).toBe('')
    expect(isKnownLossKind('somethingElse')).toBe(false)
    expect(isKnownLossKind('xmlAttributes')).toBe(true)
  })

  it('已知说明返回词条键', () => {
    expect(lossDetailKey('attributesDropped')).toBe(
      'tools.format-convert.results.lossDetails.attributesDropped',
    )
    expect(lossDetailKey('nullRenderedAsEmpty')).toBe(
      'tools.format-convert.results.lossDetails.nullRenderedAsEmpty',
    )
    expect(lossDetailKey('unknown')).toBe('')
    expect(isKnownLossDetail('unknown')).toBe(false)
  })

  it('按路径排序丢失条目', () => {
    const losses = [
      { path: 'b', kind: 'xmlAttributes', detail: 'attributesDropped' },
      { path: 'a', kind: 'mixedContent', detail: 'textMergedWithChildren' },
    ]
    expect([...losses].sort(compareLosses).map((l) => l.path)).toEqual(['a', 'b'])
  })
})
