/**
 * 摘要选项解析的单元测试。
 *
 * 重点：无摘要概念的算法（Ed25519 / Ed448 / 后量子签名）**不得**回退成全部摘要。
 */
import { describe, expect, it } from 'vitest'

import type { CSRDigestCatalog } from '@/types/csr'
import { resolveDigestOptions } from '@/tools/certificates/csr-gen/digestOptions'

/** 构造一份摘要目录。 */
function catalog(byAlgorithm: Record<string, string[]>): CSRDigestCatalog {
  return { all: ['SHA-256', 'SHA-384', 'SHA-512', 'SM3'], byAlgorithm }
}

describe('摘要选项解析', () => {
  it('映射里有该算法时返回它的取值', () => {
    const options = resolveDigestOptions(
      catalog({ RSA: ['SHA-256', 'SHA-384', 'SHA-512'] }),
      'RSA',
    )
    expect(options).toEqual(['SHA-256', 'SHA-384', 'SHA-512'])
  })

  it('没有摘要概念的算法返回空数组，不回退成全部摘要', () => {
    expect(resolveDigestOptions(catalog({ 'ML-DSA-44': [] }), 'ML-DSA-44')).toEqual([])
    expect(resolveDigestOptions(catalog({ Ed25519: [] }), 'Ed25519')).toEqual([])
    expect(resolveDigestOptions(catalog({ 'SLH-DSA-SHA2-128S': [] }), 'SLH-DSA-SHA2-128S')).toEqual([])
  })

  it('映射里没有该算法时回退到全部摘要', () => {
    const options = resolveDigestOptions(catalog({ RSA: ['SHA-256'] }), 'EC')
    expect(options).toEqual(['SHA-256', 'SHA-384', 'SHA-512', 'SM3'])
  })
})
