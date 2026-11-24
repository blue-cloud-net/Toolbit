/**
 * DNS 记录类型的公共定义（纯函数模块）。
 *
 * 三件事：
 *
 * 1. **记录类型清单** —— 下拉框的可选值（含 DNSSEC 的 DS / DNSKEY / RRSIG）；
 * 2. **DNSSEC 判定** —— 哪些记录类型带关键字段；
 * 3. **词条键** —— 记录类型 → 可读说明与字段标签的 i18n 键。
 *
 * 不依赖 Vue，也不碰运行时状态：界面拼装与单测共用同一份口径。
 */

/** 下拉框里的全部记录类型（顺序即展示顺序）。 */
export const DNS_RECORD_TYPES: readonly string[] = [
  'A',
  'AAAA',
  'CNAME',
  'MX',
  'TXT',
  'NS',
  'SOA',
  'SRV',
  'CAA',
  'PTR',
  'DS',
  'DNSKEY',
  'RRSIG',
  'ANY',
]

/** DNSSEC 的三类记录。 */
export const DNSSEC_RECORD_TYPES = ['DS', 'DNSKEY', 'RRSIG'] as const

/** DNSSEC 记录类型。 */
export type DNSSECRecordType = (typeof DNSSEC_RECORD_TYPES)[number]

/**
 * DNSSEC 记录的关键字段（展示顺序）。
 *
 * 字段名与后端 `dnssecRecordDetails` 返回的 `details` 键一一对应。
 */
export const DNSSEC_DETAIL_FIELDS: Record<DNSSECRecordType, readonly string[]> = {
  DS: ['keyTag', 'algorithm', 'digestType', 'digest'],
  DNSKEY: ['flags', 'protocol', 'algorithm', 'publicKey'],
  RRSIG: [
    'typeCovered',
    'algorithm',
    'labels',
    'origTtl',
    'expiration',
    'inception',
    'keyTag',
    'signer',
  ],
}

/** 归一化记录类型：去空白并转大写。 */
export function normalizeRecordType(type: string): string {
  return type.trim().toUpperCase()
}

/** 是否是 DNSSEC 记录类型（大小写不敏感）。 */
export function isDNSSECRecordType(type: string): boolean {
  return (DNSSEC_RECORD_TYPES as readonly string[]).includes(normalizeRecordType(type))
}

/**
 * 取某记录类型的关键字段列表。
 *
 * 非 DNSSEC 记录没有额外字段，返回空数组。
 */
export function dnssecDetailFields(type: string): readonly string[] {
  const normalized = normalizeRecordType(type)
  if (!isDNSSECRecordType(normalized)) {
    return []
  }
  return DNSSEC_DETAIL_FIELDS[normalized as DNSSECRecordType]
}

/** 一条 DNSSEC 记录的词条键。 */
export interface DnssecRecordI18n {
  /** 记录类型标题（如「DS（委派签名者）」）。 */
  title: string
  /** 记录类型说明。 */
  summary: string
  /** 关键字段名 → 字段标签的词条键。 */
  fields: Record<string, string>
}

/**
 * 取某记录类型的词条键。
 *
 * 非 DNSSEC 记录返回 undefined（没有额外字段，也没有说明）。
 *
 * `slug` 是词条所属的工具：键形如 `tools.<slug>.records.<TYPE>.title`。
 */
export function dnssecRecordI18n(type: string, slug = 'dns-lookup'): DnssecRecordI18n | undefined {
  const normalized = normalizeRecordType(type)
  if (!isDNSSECRecordType(normalized)) {
    return undefined
  }
  const base = `tools.${slug}.records.${normalized}`
  const fields: Record<string, string> = {}
  for (const field of DNSSEC_DETAIL_FIELDS[normalized as DNSSECRecordType]) {
    fields[field] = `${base}.fields.${field}`
  }
  return {
    title: `${base}.title`,
    summary: `${base}.summary`,
    fields,
  }
}
