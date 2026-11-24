/**
 * 交接矩阵与字段筛选的单元测试。
 *
 * 三条口径：
 *
 * 1. 推荐矩阵与 `docs/v0.13.0.md` §4.13 一致；
 * 2. **只对白名单里的目标**发起交接，字段也按白名单裁剪；
 * 3. 没有可交接内容的推荐目标直接不出现。
 */
import { describe, expect, it } from 'vitest'

import { HANDOFF_FIELD_WHITELIST } from '@/tools/handoff'

import {
  HANDOFF_TARGETS,
  handoffCandidates,
  handoffFieldLabelKey,
  handoffFieldsFor,
  handoffReasonKey,
  handoffTargets,
  looksLikeIPv4,
  pickHandoffFields,
} from './handoffMatrix'

describe('HANDOFF_TARGETS', () => {
  it('与 §4.13 的推荐矩阵一致', () => {
    expect(HANDOFF_TARGETS['dns-lookup']).toEqual([
      'dns-ptr',
      'dns-whois',
      'dnssec-check',
      'domain-verify',
      'ssl-check',
    ])
    expect(HANDOFF_TARGETS['dns-ptr']).toEqual(['dns-whois', 'dns-lookup'])
    expect(HANDOFF_TARGETS['dns-whois']).toEqual(['dns-lookup', 'dnssec-check'])
    expect(HANDOFF_TARGETS['dnssec-check']).toEqual(['dns-lookup'])
    expect(HANDOFF_TARGETS['domain-verify']).toEqual(['dns-lookup', 'dns-whois'])
    expect(HANDOFF_TARGETS['ssl-check']).toEqual(['cert-chain-parse'])
  })

  it('推荐的目标都在交接白名单里', () => {
    for (const [source, targets] of Object.entries(HANDOFF_TARGETS)) {
      for (const target of targets) {
        expect(HANDOFF_FIELD_WHITELIST[target], `${source} → ${target}`).toBeDefined()
      }
    }
  })

  it('未知来源没有推荐目标', () => {
    expect(handoffTargets('no-such-tool')).toEqual([])
  })
})

describe('pickHandoffFields', () => {
  it('只保留白名单里的字段', () => {
    expect(pickHandoffFields('dns-ptr', { domain: 'example.com', secret: 'x' })).toEqual({
      domain: 'example.com',
    })
  })

  it('丢掉空串与空白', () => {
    expect(pickHandoffFields('dns-lookup', { host: '  ', type: 'A' })).toEqual({ type: 'A' })
  })

  it('去掉首尾空白', () => {
    expect(pickHandoffFields('dns-lookup', { host: ' example.com ' })).toEqual({
      host: 'example.com',
    })
  })

  it('未知目标没有字段', () => {
    expect(pickHandoffFields('no-such-tool', { host: 'example.com' })).toEqual({})
  })
})

describe('handoffFieldsFor', () => {
  it('PTR 查询拿域名与 IP', () => {
    expect(handoffFieldsFor('dns-ptr', { host: 'example.com', address: '1.2.3.4' })).toEqual({
      domain: 'example.com',
      ip: '1.2.3.4',
    })
  })

  it('WHOIS 拿域名与 IP', () => {
    expect(handoffFieldsFor('dns-whois', { host: 'example.com', address: '1.2.3.4' })).toEqual({
      domain: 'example.com',
      ip: '1.2.3.4',
    })
  })

  it('DNSSEC 检查只拿域名', () => {
    expect(handoffFieldsFor('dnssec-check', { host: 'example.com', address: '1.2.3.4' })).toEqual({
      domain: 'example.com',
    })
  })

  it('域名记录校验拿域名、类型与期望值', () => {
    expect(
      handoffFieldsFor('domain-verify', {
        host: 'example.com',
        type: 'A',
        value: '1.2.3.4',
      }),
    ).toEqual({
      domain: 'example.com',
      type: 'A',
      expected: '1.2.3.4',
    })
  })

  it('TLS 检查拿主机名与端口', () => {
    expect(handoffFieldsFor('ssl-check', { host: 'example.com', port: '443' })).toEqual({
      host: 'example.com',
      port: '443',
    })
  })

  it('证书链解析拿 PEM 证书', () => {
    expect(handoffFieldsFor('cert-chain-parse', { pem: '-----BEGIN CERTIFICATE-----' })).toEqual({
      pem: '-----BEGIN CERTIFICATE-----',
    })
  })

  it('DNS 查询拿域名、类型与服务器', () => {
    expect(
      handoffFieldsFor('dns-lookup', {
        host: 'example.com',
        type: 'A',
        proto: 'dot',
        addr: '1.1.1.1:853',
      }),
    ).toEqual({
      host: 'example.com',
      type: 'A',
      proto: 'dot',
      addr: '1.1.1.1:853',
    })
  })
})

describe('handoffCandidates', () => {
  it('丢掉没有可交接字段的目标', () => {
    // 「证书链解析」要的是 PEM 证书，域名诊断的结果里没有。
    expect(handoffCandidates('ssl-check', { host: 'example.com' })).toEqual([])
  })

  it('只有域名时给出除证书链解析外的全部推荐目标', () => {
    const candidates = handoffCandidates('dns-lookup', { host: 'example.com' })
    expect(candidates.map((item) => item.target)).toEqual([
      'dns-ptr',
      'dns-whois',
      'dnssec-check',
      'domain-verify',
      'ssl-check',
    ])
  })

  it('域名与 IP 齐全时给出全部推荐目标', () => {
    const candidates = handoffCandidates('dns-lookup', {
      host: 'example.com',
      type: 'A',
      address: '1.2.3.4',
      value: '1.2.3.4',
      port: '443',
    })
    expect(candidates.map((item) => item.target)).toEqual([
      'dns-ptr',
      'dns-whois',
      'dnssec-check',
      'domain-verify',
      'ssl-check',
    ])
  })

  it('没有素材时没有候选', () => {
    expect(handoffCandidates('dns-lookup', {})).toEqual([])
  })

  it('DNS 服务器目录只交接选中的服务器', () => {
    const candidates = handoffCandidates('dns-servers', { proto: 'doh', addr: 'https://dns.example/dns-query' })
    expect(candidates).toEqual([
      {
        target: 'dns-lookup',
        fields: { proto: 'doh', addr: 'https://dns.example/dns-query' },
      },
    ])
  })

  it('候选的字段都在白名单里', () => {
    const candidates = handoffCandidates('dns-lookup', {
      host: 'example.com',
      type: 'A',
      address: '1.2.3.4',
      value: '1.2.3.4',
      port: '443',
    })
    for (const candidate of candidates) {
      const allowed = HANDOFF_FIELD_WHITELIST[candidate.target] ?? []
      for (const key of Object.keys(candidate.fields)) {
        expect(allowed, `${candidate.target}.${key}`).toContain(key)
      }
    }
  })

  it('DNSSEC 检查推荐回到 DNS 查询', () => {
    expect(handoffCandidates('dnssec-check', { host: 'example.com' })).toEqual([
      { target: 'dns-lookup', fields: { host: 'example.com' } },
    ])
  })

  it('PTR 查询推荐 WHOIS 与 DNS 查询', () => {
    const candidates = handoffCandidates('dns-ptr', {
      host: 'example.com',
      address: '1.2.3.4',
      type: 'A',
    })
    expect(candidates.map((item) => item.target)).toEqual(['dns-whois', 'dns-lookup'])
    expect(candidates[0]?.fields).toEqual({ domain: 'example.com', ip: '1.2.3.4' })
    expect(candidates[1]?.fields).toEqual({ host: 'example.com', type: 'A' })
  })

  it('WHOIS 查询推荐 DNS 查询与 DNSSEC 检查', () => {
    const candidates = handoffCandidates('dns-whois', { host: 'example.com' })
    expect(candidates.map((item) => item.target)).toEqual(['dns-lookup', 'dnssec-check'])
    expect(candidates[0]?.fields).toEqual({ host: 'example.com' })
    expect(candidates[1]?.fields).toEqual({ domain: 'example.com' })
  })

  it('TLS 检查有证书链时才推荐证书链解析', () => {
    expect(handoffCandidates('ssl-check', { pem: '-----BEGIN CERTIFICATE-----' })).toEqual([
      { target: 'cert-chain-parse', fields: { pem: '-----BEGIN CERTIFICATE-----' } },
    ])
  })
})

describe('looksLikeIPv4', () => {
  it('识别点分十进制', () => {
    expect(looksLikeIPv4('1.2.3.4')).toBe(true)
    expect(looksLikeIPv4(' 8.8.8.8 ')).toBe(true)
  })

  it('域名与非法地址不是 IPv4', () => {
    expect(looksLikeIPv4('example.com')).toBe(false)
    expect(looksLikeIPv4('1.2.3')).toBe(false)
    expect(looksLikeIPv4('1.2.3.256')).toBe(false)
    expect(looksLikeIPv4('1.2.3.4.5')).toBe(false)
  })
})

describe('词条键', () => {
  it('字段标签键落在来源工具的命名空间', () => {
    expect(handoffFieldLabelKey('dns-lookup', 'host')).toBe('tools.dns-lookup.nextStep.fields.host')
  })

  it('推荐原因键落在来源工具的命名空间', () => {
    expect(handoffReasonKey('dns-lookup', 'dns-ptr')).toBe(
      'tools.dns-lookup.nextStep.reasons.dns-ptr',
    )
  })
})
