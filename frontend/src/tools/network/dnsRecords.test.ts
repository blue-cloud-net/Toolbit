/**
 * DNS 记录类型定义的单元测试。
 *
 * 关注三件事：
 *
 * 1. 下拉清单**含** DNSSEC 的三类记录（DS / DNSKEY / RRSIG）；
 * 2. 只有 DNSSEC 记录有关键字段，常规记录没有；
 * 3. 词条键的形状稳定（界面按这些键取文案）。
 */
import { describe, expect, it } from 'vitest'

import {
  DNS_RECORD_TYPES,
  DNSSEC_DETAIL_FIELDS,
  DNSSEC_RECORD_TYPES,
  dnssecDetailFields,
  dnssecRecordI18n,
  isDNSSECRecordType,
  normalizeRecordType,
} from './dnsRecords'

describe('DNS_RECORD_TYPES', () => {
  it('含 DNSSEC 的三类记录', () => {
    expect(DNS_RECORD_TYPES).toContain('DS')
    expect(DNS_RECORD_TYPES).toContain('DNSKEY')
    expect(DNS_RECORD_TYPES).toContain('RRSIG')
  })

  it('保留原有的常规记录类型', () => {
    for (const type of ['A', 'AAAA', 'CNAME', 'MX', 'TXT', 'NS', 'SOA', 'SRV', 'CAA', 'PTR']) {
      expect(DNS_RECORD_TYPES).toContain(type)
    }
  })

  it('ANY 在最后（含义是「任意类型」）', () => {
    expect(DNS_RECORD_TYPES[DNS_RECORD_TYPES.length - 1]).toBe('ANY')
  })

  it('没有重复项', () => {
    expect(new Set(DNS_RECORD_TYPES).size).toBe(DNS_RECORD_TYPES.length)
  })
})

describe('normalizeRecordType', () => {
  it('去空白并转大写', () => {
    expect(normalizeRecordType('  dnskey ')).toBe('DNSKEY')
  })

  it('空串保持空串', () => {
    expect(normalizeRecordType('')).toBe('')
  })
})

describe('isDNSSECRecordType', () => {
  it('大小写不敏感', () => {
    expect(isDNSSECRecordType('ds')).toBe(true)
    expect(isDNSSECRecordType('RRSIG')).toBe(true)
  })

  it('常规记录类型为 false', () => {
    expect(isDNSSECRecordType('A')).toBe(false)
    expect(isDNSSECRecordType('ANY')).toBe(false)
  })

  it('只认 DNSSEC_RECORD_TYPES 里的三类', () => {
    expect([...DNSSEC_RECORD_TYPES]).toEqual(['DS', 'DNSKEY', 'RRSIG'])
  })
})

describe('dnssecDetailFields', () => {
  it('常规记录类型没有额外字段', () => {
    expect(dnssecDetailFields('A')).toEqual([])
    expect(dnssecDetailFields('ANY')).toEqual([])
  })

  it('DS 的字段顺序固定', () => {
    expect(dnssecDetailFields('DS')).toEqual(['keyTag', 'algorithm', 'digestType', 'digest'])
  })

  it('DNSKEY 的字段顺序固定', () => {
    expect(dnssecDetailFields('DNSKEY')).toEqual(['flags', 'protocol', 'algorithm', 'publicKey'])
  })

  it('RRSIG 的字段顺序固定', () => {
    expect(dnssecDetailFields('RRSIG')).toEqual([
      'typeCovered',
      'algorithm',
      'labels',
      'origTtl',
      'expiration',
      'inception',
      'keyTag',
      'signer',
    ])
  })

  it('与字段表一致', () => {
    for (const type of DNSSEC_RECORD_TYPES) {
      expect(dnssecDetailFields(type)).toEqual(DNSSEC_DETAIL_FIELDS[type])
    }
  })
})

describe('dnssecRecordI18n', () => {
  it('常规记录类型没有说明', () => {
    expect(dnssecRecordI18n('A')).toBeUndefined()
  })

  it('键形如 tools.<slug>.records.<TYPE>.title', () => {
    const i18n = dnssecRecordI18n('DS')
    expect(i18n?.title).toBe('tools.dns-lookup.records.DS.title')
    expect(i18n?.summary).toBe('tools.dns-lookup.records.DS.summary')
  })

  it('字段标签键与字段名一一对应', () => {
    const i18n = dnssecRecordI18n('DNSKEY')
    expect(i18n?.fields.flags).toBe('tools.dns-lookup.records.DNSKEY.fields.flags')
    expect(i18n?.fields.publicKey).toBe('tools.dns-lookup.records.DNSKEY.fields.publicKey')
  })

  it('可以指定别的工具 slug', () => {
    expect(dnssecRecordI18n('RRSIG', 'dns-ptr')?.title).toBe('tools.dns-ptr.records.RRSIG.title')
  })

  it('大小写不敏感', () => {
    expect(dnssecRecordI18n('rrsig')?.title).toBe('tools.dns-lookup.records.RRSIG.title')
  })
})
