/**
 * 跨工具内存交接（handoff）单测。
 *
 * 覆盖：白名单裁剪、TTL 过期、命中即清、拒绝未实现目标。
 */
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import { HANDOFF_FIELD_WHITELIST, HANDOFF_TTL_MS, handoffTargetPath, useHandoffStore } from '@/tools/handoff'

beforeEach(() => {
  setActivePinia(createPinia())
})

describe('暂存', () => {
  it('只保留白名单内的字段，空串丢弃', () => {
    const handoff = useHandoffStore()

    const accepted = handoff.stage('dns-ptr', {
      ip: '203.0.113.10',
      domain: 'example.com',
      secret: '不该被交接',
      empty: '',
    })

    expect(accepted).toBe(true)
    expect(handoff.peek()?.fields).toEqual({ ip: '203.0.113.10', domain: 'example.com' })
  })

  it('拒绝未实现的目标工具', () => {
    const handoff = useHandoffStore()

    expect(handoff.stage('not-a-tool', { host: 'example.com' })).toBe(false)
    expect(handoff.peek()).toBeUndefined()
  })

  it('拒绝没有白名单的目标工具', () => {
    const handoff = useHandoffStore()

    expect(handoff.stage('base64', { text: 'x' })).toBe(false)
  })

  it('拒绝没有有效字段的交接', () => {
    const handoff = useHandoffStore()

    expect(handoff.stage('dns-lookup', { host: '' })).toBe(false)
    expect(handoff.stage('dns-lookup', { unknown: 'x' })).toBe(false)
  })

  it('目标路径为工具路由', () => {
    expect(handoffTargetPath('dns-ptr')).toBe('/tools/dns-ptr')
  })
})

describe('消费', () => {
  it('命中即清，第二次消费拿不到', () => {
    const handoff = useHandoffStore()
    handoff.stage('dns-lookup', { host: 'example.com', type: 'A' })

    expect(handoff.consume('dns-lookup')).toEqual({ host: 'example.com', type: 'A' })
    expect(handoff.consume('dns-lookup')).toBeUndefined()
    expect(handoff.hasPending).toBe(false)
  })

  it('目标不匹配时不消费也不清空', () => {
    const handoff = useHandoffStore()
    handoff.stage('dns-lookup', { host: 'example.com' })

    expect(handoff.consume('dns-ptr')).toBeUndefined()
    expect(handoff.peek('dns-lookup')?.fields).toEqual({ host: 'example.com' })
  })
})

describe('有效期', () => {
  it('超过 TTL 后失效并清空', () => {
    vi.useFakeTimers()
    try {
      const handoff = useHandoffStore()
      handoff.stage('dns-lookup', { host: 'example.com' })

      vi.advanceTimersByTime(HANDOFF_TTL_MS + 1)

      expect(handoff.peek()).toBeUndefined()
      expect(handoff.hasPending).toBe(false)
    } finally {
      vi.useRealTimers()
    }
  })
})

describe('清理', () => {
  it('clear 后没有待消费交接', () => {
    const handoff = useHandoffStore()
    handoff.stage('dns-lookup', { host: 'example.com' })

    handoff.clear()

    expect(handoff.peek()).toBeUndefined()
  })
})

describe('白名单登记', () => {
  it('覆盖计划文档列出的目标工具', () => {
    expect(Object.keys(HANDOFF_FIELD_WHITELIST).sort()).toEqual(
      ['cert-chain-parse', 'dns-ptr', 'dns-lookup', 'dns-whois', 'dnssec-check', 'domain-verify', 'ssl-check'].sort(),
    )
  })
})
