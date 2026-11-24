/**
 * 受限 JSONPath 预检的单元测试。
 *
 * 只测**形态**：与后端 `parseJSONPath` 接受/拒绝的集合一致。
 */
import { describe, expect, it } from 'vitest'

import { validateJsonPath } from '@/tools/formatting/json-format/jsonPath'

describe('validateJsonPath', () => {
  it('接受受限子集的各种形态', () => {
    const paths = ['$', '$.a', "$['a b']", '$["a b"]', '$.items[0]', '$.items[*]', '$.a[2].b', '$.中文']

    for (const path of paths) {
      expect(validateJsonPath(path), path).toEqual({ ok: true })
    }
  })

  it('拒绝空路径与非 $ 开头', () => {
    expect(validateJsonPath('')).toEqual({ ok: false, reason: 'empty' })
    expect(validateJsonPath('a.b')).toEqual({ ok: false, reason: 'prefix' })
  })

  it('拒绝递归下降与通配成员', () => {
    expect(validateJsonPath('$..a')).toEqual({ ok: false, reason: 'recursive' })
    expect(validateJsonPath('$.*')).toEqual({ ok: false, reason: 'wildcardMember' })
  })

  it('拒绝过滤器与脚本表达式', () => {
    expect(validateJsonPath('$.a[?(@.x)]')).toEqual({ ok: false, reason: 'filterOrScript' })
    expect(validateJsonPath('$.a[(@.x)]')).toEqual({ ok: false, reason: 'filterOrScript' })
  })

  it('拒绝不完整的方括号与片段', () => {
    expect(validateJsonPath('$.a[')).toEqual({ ok: false, reason: 'bracket' })
    expect(validateJsonPath("$['a")).toEqual({ ok: false, reason: 'bracket' })
    expect(validateJsonPath('$.a[abc]')).toEqual({ ok: false, reason: 'bracket' })
    expect(validateJsonPath('$.')).toEqual({ ok: false, reason: 'segment' })
    expect(validateJsonPath('$.a b')).toEqual({ ok: false, reason: 'segment' })
    expect(validateJsonPath('$.a]')).toEqual({ ok: false, reason: 'segment' })
  })
})
