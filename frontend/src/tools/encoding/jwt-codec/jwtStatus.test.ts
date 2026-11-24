/**
 * JWT 结论映射的单元测试。
 *
 * 覆盖三件事：
 * 1. 后端稳定码 → 徽标级别的映射（含「未知码一律中性」这条硬规则）；
 * 2. 生成的 i18n 键在 zh-CN / en-US 两份词条里**都**真实存在；
 * 3. 两份词条的叶子键集合完全一致。
 */
import { describe, expect, it } from 'vitest'

import enUS from '@/locales/en-US/tools/jwt-codec.json'
import zhCN from '@/locales/zh-CN/tools/jwt-codec.json'

import {
  formatUnixTime,
  headerAlgBadge,
  JWT_KEY_KINDS,
  JWT_OUTCOMES,
  JWT_REASONS,
  JWT_TIME_STATUSES,
  keyKindKey,
  keyPath,
  lookup,
  timeStatusBadge,
  verificationBadge,
  verificationReasonKey,
  type JwtBadgeLevel,
} from './jwtStatus'

/** 词条根前缀。 */
const PREFIX = 'tools.jwt-codec.'

/** 两份词条。 */
const LOCALES: { name: string; dict: unknown }[] = [
  { name: 'zh-CN', dict: zhCN },
  { name: 'en-US', dict: enUS },
]

/** 收集词条对象里的全部叶子键路径。 */
function leafKeys(node: unknown, prefix = ''): string[] {
  if (typeof node !== 'object' || node === null || Array.isArray(node)) {
    return prefix ? [prefix] : []
  }
  const entries = Object.entries(node as Record<string, unknown>)
  if (entries.length === 0) {
    return prefix ? [prefix] : []
  }
  return entries.flatMap(([key, value]) => leafKeys(value, prefix ? `${prefix}.${key}` : key))
}

/** 在词条对象里按完整 i18n 键查找叶子值。 */
function resolve(dict: unknown, key: string): unknown {
  let cursor: unknown = dict
  for (const part of keyPath(key)) {
    if (typeof cursor !== 'object' || cursor === null) {
      return undefined
    }
    cursor = (cursor as Record<string, unknown>)[part]
  }
  return cursor
}

/**
 * 在**单工具**词条里查找。
 *
 * per-tool 词条挂在 `tools.<slug>` 下，文件本身是那一层的内容，
 * 因此先去掉 `tools.jwt-codec.` 前缀再逐段查找。
 */
function resolveInTool(dict: unknown, key: string): unknown {
  return resolve(dict, key.startsWith(PREFIX) ? key.slice(PREFIX.length) : key)
}

describe('jwtStatus · 验签结论徽标', () => {
  it('valid 是成功色，invalid 是错误色', () => {
    expect(verificationBadge('valid')).toEqual({
      key: 'tools.jwt-codec.results.verification.outcomes.valid',
      level: 'ok',
    })
    expect(verificationBadge('invalid')).toEqual({
      key: 'tools.jwt-codec.results.verification.outcomes.invalid',
      level: 'bad',
    })
  })

  it('未检测的三种结论都是中性色，既不是成功也不是错误', () => {
    for (const outcome of ['notAttempted', 'algorithmUnsupported', 'keyUnavailable'] as const) {
      const badge = verificationBadge(outcome)
      expect(badge.level).toBe('neutral')
      expect(badge.level).not.toBe('ok')
      expect(badge.level).not.toBe('bad')
      expect(badge.key).toBe(`tools.jwt-codec.results.verification.outcomes.${outcome}`)
    }
  })

  it('未知码与空值一律按中性处理，并落到「未识别」词条', () => {
    const unknown = verificationBadge('brandNewOutcome')
    expect(unknown.level).toBe('neutral')
    expect(unknown.key).toBe('tools.jwt-codec.results.verification.outcomes.unknown')

    expect(verificationBadge(undefined).level).toBe('neutral')
    expect(verificationBadge('').level).toBe('neutral')
    expect(verificationBadge(undefined).key).toBe('tools.jwt-codec.results.verification.outcomes.unknown')
  })

  it('首尾空白不影响判定', () => {
    expect(verificationBadge(' valid ').level).toBe('ok')
    expect(verificationBadge('notAttempted ').level).toBe('neutral')
  })
})

describe('jwtStatus · 时间状态徽标', () => {
  it('none 中性、expired 错误色、notYetValid 警示色', () => {
    expect(timeStatusBadge('none').level).toBe('neutral')
    expect(timeStatusBadge('expired').level).toBe('bad')
    expect(timeStatusBadge('notYetValid').level).toBe('warn')
  })

  it('未知码与空值一律按中性处理', () => {
    expect(timeStatusBadge('brandNewStatus').level).toBe('neutral')
    expect(timeStatusBadge('brandNewStatus').key).toBe('tools.jwt-codec.results.time.statuses.unknown')
    expect(timeStatusBadge(undefined).level).toBe('neutral')
    expect(timeStatusBadge(undefined).key).toBe('tools.jwt-codec.results.time.statuses.unknown')
  })
})

describe('jwtStatus · 头部算法徽标', () => {
  it('known 为 false 或缺失时是中性色', () => {
    const unknown = headerAlgBadge(false)
    expect(unknown.level).toBe('neutral')
    expect(unknown.level).not.toBe('ok')
    expect(unknown.level).not.toBe('bad')
    expect(unknown.key).toBe('tools.jwt-codec.results.headerAlg.unknown')

    expect(headerAlgBadge(undefined).level).toBe('neutral')
    expect(headerAlgBadge(undefined).key).toBe('tools.jwt-codec.results.headerAlg.unknown')
  })

  it('known 为 true 时是成功色', () => {
    expect(headerAlgBadge(true)).toEqual({
      key: 'tools.jwt-codec.results.headerAlg.known',
      level: 'ok',
    })
  })
})

describe('jwtStatus · 原因与密钥类型', () => {
  it('原因码映射到对应的词条键', () => {
    expect(verificationReasonKey('signatureMismatch')).toBe(
      'tools.jwt-codec.results.verification.reasons.signatureMismatch',
    )
  })

  it('缺失原因与未知原因分开表述', () => {
    expect(verificationReasonKey(undefined)).toBe('tools.jwt-codec.results.verification.reasons.none')
    expect(verificationReasonKey('brandNewReason')).toBe(
      'tools.jwt-codec.results.verification.reasons.unknown',
    )
  })

  it('密钥类型映射到对应的词条键', () => {
    expect(keyKindKey('hmac')).toBe('tools.jwt-codec.results.verification.keyKinds.hmac')
    expect(keyKindKey('sm2')).toBe('tools.jwt-codec.results.verification.keyKinds.sm2')
  })

  it('没有密钥与未知密钥类型分开表述', () => {
    expect(keyKindKey(undefined)).toBe('tools.jwt-codec.results.verification.keyKinds.none')
    expect(keyKindKey('brandNewKind')).toBe('tools.jwt-codec.results.verification.keyKinds.unknown')
  })
})

describe('jwtStatus · 时间格式化', () => {
  it('Unix 秒转 ISO 8601', () => {
    expect(formatUnixTime(1516239022)).toMatch(/^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}\.\d{3}Z$/)
  })

  it('缺值或非法值返回空串', () => {
    expect(formatUnixTime(undefined)).toBe('')
    expect(formatUnixTime(0)).toBe('')
    expect(formatUnixTime(-1)).toBe('')
    expect(formatUnixTime(Number.NaN)).toBe('')
    expect(formatUnixTime(Number.POSITIVE_INFINITY)).toBe('')
  })
})

describe('jwtStatus · 词条完整性', () => {
  const keys: string[] = [
    ...JWT_OUTCOMES.map((outcome) => verificationBadge(outcome).key),
    verificationBadge(undefined).key,
    ...JWT_TIME_STATUSES.map((status) => timeStatusBadge(status).key),
    timeStatusBadge(undefined).key,
    headerAlgBadge(true).key,
    headerAlgBadge(false).key,
    ...JWT_REASONS.map((reason) => verificationReasonKey(reason)),
    verificationReasonKey(undefined),
    verificationReasonKey('brandNewReason'),
    ...JWT_KEY_KINDS.map((kind) => keyKindKey(kind)),
    keyKindKey(undefined),
    keyKindKey('brandNewKind'),
  ]

  it.each(LOCALES)('$name 词条里存在全部引用键', ({ dict }) => {
    for (const key of keys) {
      expect(resolveInTool(dict, key), `缺少词条 ${key}`).toBeDefined()
    }
  })

  it.each(LOCALES)('$name 词条里的引用键都是非空字符串', ({ dict }) => {
    for (const key of keys) {
      expect(typeof resolveInTool(dict, key)).toBe('string')
      expect(resolveInTool(dict, key)).not.toBe('')
    }
  })

  it('两份词条的叶子键集合完全一致', () => {
    expect(leafKeys(enUS).sort()).toEqual(leafKeys(zhCN).sort())
  })

  it('lookup 与 resolve 对同一键给出相同结果', () => {
    const key = verificationBadge('valid').key.slice(PREFIX.length)
    expect(lookup(zhCN, key)).toEqual(resolve(zhCN, key))
    expect(lookup(enUS, key)).toEqual(resolve(enUS, key))
  })

  it('所有引用键都落在 tools.jwt-codec 分组下', () => {
    for (const key of keys) {
      expect(key.startsWith(PREFIX)).toBe(true)
    }
  })

  it('徽标级别取值受限于四种语义色', () => {
    const levels: JwtBadgeLevel[] = ['ok', 'warn', 'neutral', 'bad']
    const produced = [
      verificationBadge('valid').level,
      verificationBadge('invalid').level,
      verificationBadge('notAttempted').level,
      timeStatusBadge('none').level,
      timeStatusBadge('expired').level,
      timeStatusBadge('notYetValid').level,
      headerAlgBadge(true).level,
      headerAlgBadge(false).level,
    ]
    for (const level of produced) {
      expect(levels).toContain(level)
    }
  })
})
