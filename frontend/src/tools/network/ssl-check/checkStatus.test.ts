import { describe, expect, it } from 'vitest'

import {
  checkReasonKey,
  checkStateKey,
  checkStateLevel,
  trustSourceKey,
  trustSourceLevel,
} from './checkStatus'

describe('checkStatus', () => {
  it('信任来源映射到词条键', () => {
    expect(trustSourceKey('system')).toBe('system')
    expect(trustSourceKey('user')).toBe('user')
    expect(trustSourceKey('implicit')).toBe('implicit')
    expect(trustSourceKey('')).toBe('unknown')
  })

  it('没有信任库时用中性色而不是错误色', () => {
    expect(trustSourceLevel('system')).toBe('success')
    expect(trustSourceLevel('user')).toBe('success')
    expect(trustSourceLevel('implicit')).toBe('muted')
    expect(trustSourceLevel('unknown')).toBe('muted')
  })

  it('检查项状态映射到词条键', () => {
    expect(checkStateKey('ran')).toBe('ran')
    expect(checkStateKey('skipped')).toBe('skipped')
    expect(checkStateKey('unsupported')).toBe('unsupported')
    expect(checkStateKey('weird')).toBe('unknown')
  })

  it('没跑的检查项不用错误色', () => {
    expect(checkStateLevel('ran')).toBe('success')
    expect(checkStateLevel('skipped')).toBe('muted')
    expect(checkStateLevel('unsupported')).toBe('warning')
    expect(checkStateLevel('weird')).toBe('muted')
  })

  it('未执行原因映射到词条键', () => {
    expect(checkReasonKey('noRevocationUrl')).toBe('noRevocationUrl')
    expect(checkReasonKey('')).toBe('unknown')
    expect(checkReasonKey('other')).toBe('unknown')
  })
})
