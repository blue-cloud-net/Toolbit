/**
 * JWT 结论 → i18n 键与徽标级别（纯函数，无副作用、不依赖 Vue）。
 *
 * 后端只给**稳定码**：验签结论（`verification.outcome`）、时间状态（`time.status`）、
 * 头部算法识别结果（`headerAlg.known`）。文案在前端 i18n 词条里，颜色由本模块决定。
 *
 * 徽标级别：
 * - `ok`      成功色（验签通过、受支持的算法）；
 * - `warn`    警示色（尚未生效）；
 * - `neutral` 中性色（**未检测**、无有效期声明、算法不受支持）；
 * - `bad`     错误色（验签不通过、已过期）。
 *
 * 「未检测」是**中性**而不是成功或失败：没做验签尝试 ≠ 验签通过；
 * 没法验签 ≠ 验签不通过。未知码一律按中性处理 —— 后端新增取值时，
 * 界面不会给出错误的颜色，只显示「未识别」文案，而不是裸的 i18n 键。
 */

/** 徽标级别（语义色）。 */
export type JwtBadgeLevel = 'ok' | 'warn' | 'neutral' | 'bad'

/** 一个徽标：i18n 键 + 级别。 */
export interface JwtBadge {
  /** 完整 i18n 键，可直接交给 `t()`。 */
  key: string
  /** 徽标级别。 */
  level: JwtBadgeLevel
}

/** 验签结论（后端 `verification` 字段）。 */
export interface JwtVerification {
  attempted?: boolean
  outcome?: string
  reason?: string
  algorithm?: string
  keyKind?: string
}

/** 时间状态（后端 `time` 字段）。 */
export interface JwtTime {
  status?: string
  iat?: number
  exp?: number
  nbf?: number
  now?: number
}

/** 头部算法识别（后端 `headerAlg` 字段）。 */
export interface JwtHeaderAlg {
  known?: boolean
  value?: string
}

/** jwt-codec 响应（只声明本工具用到的字段）。 */
export interface JwtCodecResult {
  header?: Record<string, unknown>
  payload?: Record<string, unknown>
  signature?: string
  token?: string
  valid?: boolean
  status?: { expired?: boolean; notYetValid?: boolean }
  verification?: JwtVerification
  time?: JwtTime
  headerAlg?: JwtHeaderAlg
}

/** 词条根。 */
const ROOT = 'tools.jwt-codec.results'

/** 后端 `verification.outcome` 的全集。 */
export const JWT_OUTCOMES = [
  'valid',
  'invalid',
  'notAttempted',
  'algorithmUnsupported',
  'keyUnavailable',
] as const

/** 后端 `time.status` 的全集。 */
export const JWT_TIME_STATUSES = ['none', 'expired', 'notYetValid'] as const

/** 后端 `verification.reason` 的全集。 */
export const JWT_REASONS = [
  'notAttempted',
  'signatureValid',
  'signatureMismatch',
  'signatureMalformed',
  'algorithmMissing',
  'algorithmNone',
  'algorithmUnsupported',
  'keyMissing',
  'keyInvalid',
  'keyTypeMismatch',
] as const

/** 后端 `verification.keyKind` 的全集。 */
export const JWT_KEY_KINDS = ['hmac', 'rsa', 'ec', 'sm2'] as const

/** 验签结论 → 徽标级别。 */
const OUTCOME_LEVELS: Record<string, JwtBadgeLevel> = {
  valid: 'ok',
  invalid: 'bad',
  notAttempted: 'neutral',
  algorithmUnsupported: 'neutral',
  keyUnavailable: 'neutral',
}

/** 时间状态 → 徽标级别。 */
const TIME_STATUS_LEVELS: Record<string, JwtBadgeLevel> = {
  none: 'neutral',
  expired: 'bad',
  notYetValid: 'warn',
}

/** 码是否在已知集合里。 */
function isKnown(code: string, known: readonly string[]): boolean {
  return known.includes(code)
}

/**
 * 验签结论徽标。
 *
 * 未知码与空值都落到中性徽标「未检测（结论未识别）」。
 *
 * @param outcome 后端 `verification.outcome`。
 */
export function verificationBadge(outcome?: string): JwtBadge {
  const code = (outcome ?? '').trim()
  if (!isKnown(code, JWT_OUTCOMES)) {
    return { key: `${ROOT}.verification.outcomes.unknown`, level: 'neutral' }
  }
  return {
    key: `${ROOT}.verification.outcomes.${code}`,
    level: OUTCOME_LEVELS[code] ?? 'neutral',
  }
}

/**
 * 时间状态徽标。
 *
 * 未知码与空值一律中性。
 *
 * @param status 后端 `time.status`。
 */
export function timeStatusBadge(status?: string): JwtBadge {
  const code = (status ?? '').trim()
  if (!isKnown(code, JWT_TIME_STATUSES)) {
    return { key: `${ROOT}.time.statuses.unknown`, level: 'neutral' }
  }
  return {
    key: `${ROOT}.time.statuses.${code}`,
    level: TIME_STATUS_LEVELS[code] ?? 'neutral',
  }
}

/**
 * 头部算法徽标：`known=false`（或字段缺失）表示该算法不在受支持集合内，用中性色。
 *
 * @param known 后端 `headerAlg.known`。
 */
export function headerAlgBadge(known?: boolean): JwtBadge {
  if (known === true) {
    return { key: `${ROOT}.headerAlg.known`, level: 'ok' }
  }
  return { key: `${ROOT}.headerAlg.unknown`, level: 'neutral' }
}

/**
 * 验签原因 → i18n 键。
 *
 * 缺失原因与未识别原因分开表述：缺失是「没有给出原因」，
 * 未识别是「原因码未识别」。
 *
 * @param reason 后端 `verification.reason`。
 */
export function verificationReasonKey(reason?: string): string {
  const code = (reason ?? '').trim()
  if (!code) {
    return `${ROOT}.verification.reasons.none`
  }
  if (!isKnown(code, JWT_REASONS)) {
    return `${ROOT}.verification.reasons.unknown`
  }
  return `${ROOT}.verification.reasons.${code}`
}

/**
 * 密钥类型 → i18n 键。未提供密钥与未知类型分开表述。
 *
 * @param keyKind 后端 `verification.keyKind`。
 */
export function keyKindKey(keyKind?: string): string {
  const code = (keyKind ?? '').trim()
  if (!code) {
    return `${ROOT}.verification.keyKinds.none`
  }
  if (!isKnown(code, JWT_KEY_KINDS)) {
    return `${ROOT}.verification.keyKinds.unknown`
  }
  return `${ROOT}.verification.keyKinds.${code}`
}

/**
 * Unix 秒 → ISO 8601 字符串。缺值或非法值返回空串（界面显示占位符）。
 *
 * @param seconds Unix 秒。
 */
export function formatUnixTime(seconds?: number): string {
  if (seconds === undefined || !Number.isFinite(seconds) || seconds <= 0) {
    return ''
  }
  const date = new Date(seconds * 1000)
  if (Number.isNaN(date.getTime())) {
    return ''
  }
  return date.toISOString()
}

/**
 * 把 i18n 键拆成路径段，便于逐段核对词条是否存在。
 *
 * @param key 完整 i18n 键。
 */
export function keyPath(key: string): string[] {
  return key.split('.').filter((part) => part.length > 0)
}

/**
 * 在词条对象里按路径查找，返回叶子值。
 *
 * @param dict 词条对象（如某个语言的 per-tool 词条）。
 * @param key 完整 i18n 键。
 */
export function lookup(dict: unknown, key: string): unknown {
  let cursor: unknown = dict
  for (const part of keyPath(key)) {
    if (typeof cursor !== 'object' || cursor === null) {
      return undefined
    }
    cursor = (cursor as Record<string, unknown>)[part]
  }
  return cursor
}
