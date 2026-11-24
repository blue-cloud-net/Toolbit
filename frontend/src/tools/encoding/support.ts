/**
 * 「逐项支持说明」的前端渲染（共享核心）。
 *
 * 后端只给**稳定码**：字段名、状态（supported / conditional / unsupported）、
 * 原因码；文案在前端 i18n 里，两边靠本模块的映射对齐。
 *
 * 不支持的组合要**逐项**说明，而不是笼统报一个错 ——
 * 用户据此知道哪个选项当前不可用、为什么、以及换个操作能不能用。
 */

/** 单项支持状态。 */
export interface SupportItem {
  /** 字段名。 */
  item?: string
  /** 取值。 */
  value?: string
  /** 状态：supported / conditional / unsupported。 */
  status?: string
  /** 原因码。 */
  reason?: string
}

/** 组合支持状态。 */
export interface SupportCombination {
  /** 组合类型：charset（字符集）或 option（选项）。 */
  kind?: string
  /** 源。 */
  from?: string
  /** 目标。 */
  to?: string
  /** 状态。 */
  status?: string
  /** 原因码。 */
  reason?: string
}

/** 支持报告。 */
export interface SupportReport {
  /** 总体状态。 */
  status?: string
  /** 逐项说明。 */
  items?: SupportItem[]
  /** 逐组合说明。 */
  combinations?: SupportCombination[]
}

/** 翻译函数签名（与 vue-i18n 的 `t` 对齐）。 */
export type Translate = (key: string, named?: Record<string, unknown>) => string

/**
 * 字段名 → i18n 键后缀。
 *
 * i18n 路径按 `.` 分层，字段名里的点必须换掉
 * （`input.encoding` → `inputEncoding`）。
 */
const ITEM_KEYS: Record<string, string> = {
  operation: 'operation',
  'input.encoding': 'inputEncoding',
  variant: 'variant',
  outputEncoding: 'outputEncoding',
  targetVariant: 'targetVariant',
  padding: 'padding',
  from: 'from',
  to: 'to',
  bom: 'bom',
}

/** 状态 → i18n 键后缀。 */
const STATUS_KEYS: Record<string, string> = {
  supported: 'supported',
  conditional: 'conditional',
  unsupported: 'unsupported',
}

/** 原因码 → i18n 键后缀（只翻译后端已登记的码，避免缺键告警）。 */
const REASON_KEYS: Record<string, string> = {
  AUTO_DETECT_LIMITED: 'AUTO_DETECT_LIMITED',
  LOSSY_POSSIBLE: 'LOSSY_POSSIBLE',
  BOM_NOT_APPLICABLE: 'BOM_NOT_APPLICABLE',
  AUTO_ONLY_CONVERT: 'AUTO_ONLY_CONVERT',
  CONVERT_INPUT_UTF8_ONLY: 'CONVERT_INPUT_UTF8_ONLY',
  OUTPUT_ENCODING_DECODE_ONLY: 'OUTPUT_ENCODING_DECODE_ONLY',
  TARGET_VARIANT_CONVERT_ONLY: 'TARGET_VARIANT_CONVERT_ONLY',
}

/** 组合类型 → i18n 键后缀。 */
const KIND_KEYS: Record<string, string> = {
  charset: 'charset',
  option: 'option',
}

/** 字段标签；未知字段名原样返回。 */
export function supportItemLabel(item: string, translate: Translate, prefix: string): string {
  const key = ITEM_KEYS[item]
  if (!key) {
    return item
  }
  return translate(`${prefix}.support.items.${key}`)
}

/** 状态文案；未知状态原样返回。 */
export function supportStatusText(status: string, translate: Translate, prefix: string): string {
  const key = STATUS_KEYS[status]
  if (!key) {
    return status
  }
  return translate(`${prefix}.support.status.${key}`)
}

/** 原因文案；未知原因码原样返回。 */
export function supportReasonText(reason: string, translate: Translate, prefix: string): string {
  const key = REASON_KEYS[reason]
  if (!key) {
    return reason
  }
  return translate(`${prefix}.support.reasons.${key}`)
}

/** 组合类型文案；未知类型原样返回。 */
export function supportKindText(kind: string, translate: Translate, prefix: string): string {
  const key = KIND_KEYS[kind]
  if (!key) {
    return kind
  }
  return translate(`${prefix}.support.kinds.${key}`)
}

/** 选项组合的目标：形如 `variant:auto`，拆成字段标签与取值。 */
function optionTarget(
  target: string,
  translate: Translate,
  prefix: string,
  valueLabel: (value: string) => string,
): string {
  const index = target.indexOf(':')
  if (index < 0) {
    return valueLabel(target)
  }
  const field = target.slice(0, index)
  const value = target.slice(index + 1)
  return `${supportItemLabel(field, translate, prefix)} = ${valueLabel(value)}`
}

/** 组合说明的可读描述。 */
function combinationValue(
  combination: SupportCombination,
  translate: Translate,
  prefix: string,
  valueLabel: (value: string) => string,
): string {
  const from = combination.from ?? ''
  const to = combination.to ?? ''
  if (combination.kind === 'option') {
    return `${valueLabel(from)} · ${optionTarget(to, translate, prefix, valueLabel)}`
  }
  return `${valueLabel(from)} → ${valueLabel(to)}`
}

/** 拼一条说明。 */
function formatNote(
  label: string,
  value: string,
  status: string,
  reason: string,
  translate: Translate,
  prefix: string,
): string {
  const statusText = supportStatusText(status, translate, prefix)
  if (reason === '') {
    return translate(`${prefix}.support.noteNoReason`, { label, value, status: statusText })
  }
  return translate(`${prefix}.support.note`, {
    label,
    value,
    status: statusText,
    reason: supportReasonText(reason, translate, prefix),
  })
}

/**
 * 把支持报告渲染成逐条说明。
 *
 * `valueLabel` 用来把枚举值渲染成可读名称（如字符集、操作名）；
 * 缺省时用原值。
 */
export function buildSupportNotes(
  report: SupportReport | undefined | null,
  translate: Translate,
  prefix: string,
  valueLabel?: (value: string) => string,
): string[] {
  if (!report) {
    return []
  }
  const label = valueLabel ?? ((value: string) => value)
  const notes: string[] = []
  for (const item of report.items ?? []) {
    notes.push(
      formatNote(
        supportItemLabel(item.item ?? '', translate, prefix),
        label(item.value ?? ''),
        item.status ?? '',
        item.reason ?? '',
        translate,
        prefix,
      ),
    )
  }
  for (const combination of report.combinations ?? []) {
    notes.push(
      formatNote(
        supportKindText(combination.kind ?? '', translate, prefix),
        combinationValue(combination, translate, prefix, label),
        combination.status ?? '',
        combination.reason ?? '',
        translate,
        prefix,
      ),
    )
  }
  return notes
}
