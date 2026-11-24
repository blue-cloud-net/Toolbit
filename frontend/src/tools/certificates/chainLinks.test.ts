import { describe, expect, it } from 'vitest'

import {
  hostnameErrorKey,
  hostnameStatusKey,
  hostnameStatusLevel,
  linkBasisKey,
  linkState,
  linkStateLevel,
  linkVerifyReasonKey,
} from './chainLinks'

describe('chainLinks', () => {
  it('判定依据映射到词条键', () => {
    expect(linkBasisKey('name+signature')).toBe('name_signature')
    expect(linkBasisKey('name')).toBe('name')
    expect(linkBasisKey('signature')).toBe('signature')
    expect(linkBasisKey('none')).toBe('none')
    expect(linkBasisKey('')).toBe('none')
  })

  it('判定未通过的原因映射到词条键', () => {
    expect(linkVerifyReasonKey('name_mismatch')).toBe('name_mismatch')
    expect(linkVerifyReasonKey('signature_invalid')).toBe('signature_invalid')
    expect(linkVerifyReasonKey('')).toBe('none')
    expect(linkVerifyReasonKey('whatever')).toBe('none')
  })

  it('没有可判定连接时是未检测而不是不通过', () => {
    expect(linkState('', false)).toBe('notChecked')
    expect(linkState('', true)).toBe('notChecked')
    expect(linkStateLevel(linkState('', false))).toBe('muted')
  })

  it('有判定时按结果给出通过或不通过', () => {
    expect(linkState('name+signature', true)).toBe('verified')
    expect(linkState('name+signature', false)).toBe('failed')
    expect(linkStateLevel(linkState('name+signature', true))).toBe('success')
    expect(linkStateLevel(linkState('name', false))).toBe('danger')
  })

  it('主机名结论有三态', () => {
    expect(hostnameStatusKey('match')).toBe('match')
    expect(hostnameStatusKey('mismatch')).toBe('mismatch')
    expect(hostnameStatusKey('notChecked')).toBe('notChecked')
    expect(hostnameStatusKey('weird')).toBe('unknown')
  })

  it('主机名未检测用中性色', () => {
    expect(hostnameStatusLevel('match')).toBe('success')
    expect(hostnameStatusLevel('mismatch')).toBe('danger')
    expect(hostnameStatusLevel('notChecked')).toBe('muted')
  })

  it('主机名错误码映射到词条键', () => {
    expect(hostnameErrorKey('hostnameMismatch')).toBe('hostnameMismatch')
    expect(hostnameErrorKey('invalidCertificate')).toBe('invalidCertificate')
    expect(hostnameErrorKey('')).toBe('hostnameUnknown')
    expect(hostnameErrorKey('other')).toBe('hostnameUnknown')
  })
})
