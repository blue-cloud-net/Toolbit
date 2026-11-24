/**
 * Crontab 表达式的前端纯函数模型。
 *
 * 只做**展示用**的解析与组句：字段是否合法、是否命中宏一律以服务端返回为准。
 * 本模块与后端 `backend/internal/tools/system/crontabgenerator.go` 的解析规则保持一致，
 * 用于粘贴预览、逐段高亮与「含义」组句。
 */

/** 一段字段。 */
export interface CronFieldPart {
  /** 字段名：second / minute / hour / dayOfMonth / month / dayOfWeek。 */
  name: string
  /** 字段原文。 */
  raw: string
  /** 归一化后的字段文本。 */
  normalized: string
}

/** 可展开为五段式表达式的宏。 */
export const CRON_MACROS: Record<string, string> = {
  '@hourly': '0 * * * *',
  '@daily': '0 0 * * *',
  '@weekly': '0 0 * * 0',
  '@monthly': '0 0 1 * *',
  '@yearly': '0 0 1 1 *',
}

/** 没有对应表达式的宏：只在开机时触发。 */
export const CRON_MACRO_REBOOT = '@reboot'

/** 五段式字段名。 */
const FIELD_NAMES = ['minute', 'hour', 'dayOfMonth', 'month', 'dayOfWeek']

/** 六段式字段名（首段为秒）。 */
const FIELD_NAMES_WITH_SECOND = ['second', 'minute', 'hour', 'dayOfMonth', 'month', 'dayOfWeek']

/** 描述句子的一段。 */
export interface CronDescriptionPart {
  /** 相对 `tools.crontab-generator.results.describe` 的键。 */
  key: string
  /** i18n 参数。 */
  params?: Record<string, string>
}

/** 粘贴文本的一段（用于逐段高亮）。 */
export interface CronPasteSegment {
  /** 段落类型。 */
  type: 'blank' | 'comment' | 'macro' | 'expression' | 'command'
  /** 段落文本。 */
  text: string
}

/** 归一化一个字段文本：去掉空白与数字的前导零。 */
export function normalizeCronField(raw: string): string {
  const trimmed = raw.trim()
  if (trimmed === '') {
    return '*'
  }
  if (/^\d+$/.test(trimmed)) {
    return String(Number(trimmed))
  }
  return trimmed
}

/** 判断一个片段是否可能是 crontab 字段。 */
export function isCronFieldToken(token: string): boolean {
  if (token === '') {
    return false
  }
  return /^[0-9*/,-]+$/.test(token)
}

/** 判断文本是否是受支持的宏；是则返回宏名。 */
export function macroOf(text: string): string | null {
  const trimmed = text.trim()
  if (!trimmed.startsWith('@')) {
    return null
  }
  const name = trimmed.split(/\s+/)[0] ?? ''
  if (name === CRON_MACRO_REBOOT) {
    return name
  }
  return name in CRON_MACROS ? name : null
}

/** 展开宏；`@reboot` 或未知宏返回 null。 */
export function expandMacro(name: string): string | null {
  return CRON_MACROS[name] ?? null
}

/** 取首个有效行：跳过空行与 `#` 注释行。 */
export function firstValidLine(text: string): string {
  for (const raw of text.split('\n')) {
    const trimmed = raw.trim()
    if (trimmed === '' || trimmed.startsWith('#')) {
      continue
    }
    return trimmed
  }
  return ''
}

/**
 * 拆分一行 crontab 文本。
 *
 * 前若干段是时间字段；第 6 段若仍是合法字段则按「带秒的六段式」解释，
 * 否则自第 6 段起视为命令部分。
 */
export function splitCronLine(line: string): { fields: string[]; command: string } {
  const tokens = line.trim().split(/\s+/).filter((item) => item !== '')
  if (tokens.length < 5) {
    return { fields: tokens, command: '' }
  }
  if (tokens.length === 5) {
    return { fields: tokens, command: '' }
  }
  const sixth = tokens[5] ?? ''
  if (isCronFieldToken(sixth)) {
    const rest = tokens.slice(6)
    return { fields: tokens.slice(0, 6), command: rest.join(' ') }
  }
  return { fields: tokens.slice(0, 5), command: tokens.slice(5).join(' ') }
}

/** 按字段顺序构造逐段结果。 */
export function toFieldParts(fields: string[]): CronFieldPart[] {
  const names = fields.length === 6 ? FIELD_NAMES_WITH_SECOND : FIELD_NAMES
  return fields.map((raw, index) => ({
    name: names[index] ?? '',
    raw: raw.trim(),
    normalized: normalizeCronField(raw),
  }))
}

/**
 * 解析粘贴文本。
 *
 * 返回逐段字段、命中的宏与命令部分；无法解析时 fields 为空。
 */
export function parseCronText(text: string): {
  fields: CronFieldPart[]
  macro: string
  command: string
} {
  const line = firstValidLine(text)
  if (line === '') {
    return { fields: [], macro: '', command: '' }
  }

  const macro = macroOf(line)
  if (macro) {
    if (macro === CRON_MACRO_REBOOT) {
      return { fields: [], macro, command: '' }
    }
    const expanded = expandMacro(macro) ?? ''
    return { fields: toFieldParts(expanded.split(/\s+/)), macro, command: '' }
  }

  const { fields, command } = splitCronLine(line)
  if (fields.length < 5) {
    return { fields: [], macro: '', command }
  }
  return { fields: toFieldParts(fields), macro: '', command }
}

/**
 * 逐段高亮：把粘贴文本切成可分类的段落。
 */
export function highlightCronText(text: string): CronPasteSegment[] {
  const segments: CronPasteSegment[] = []
  for (const raw of text.split('\n')) {
    const trimmed = raw.trim()
    if (trimmed === '') {
      segments.push({ type: 'blank', text: raw })
      continue
    }
    if (trimmed.startsWith('#')) {
      segments.push({ type: 'comment', text: raw })
      continue
    }
    if (macroOf(trimmed)) {
      segments.push({ type: 'macro', text: raw })
      continue
    }
    const { fields, command } = splitCronLine(trimmed)
    const expression = fields.join(' ')
    if (expression !== '') {
      segments.push({ type: 'expression', text: expression })
    }
    if (command !== '') {
      segments.push({ type: 'command', text: command })
    }
  }
  return segments
}

/**
 * 按字段组句，生成「含义」描述。
 *
 * 只产出 i18n 键与参数：文案由前端词条组装，后端不再返回硬编码中文。
 */
export function describeCron(fields: CronFieldPart[]): CronDescriptionPart[] {
  if (fields.length === 0) {
    return []
  }
  const byName = new Map(fields.map((field) => [field.name, field.normalized]))
  const parts: CronDescriptionPart[] = []

  const minute = byName.get('minute')
  if (minute === '*') {
    parts.push({ key: 'everyMinute' })
  } else if (minute !== undefined) {
    parts.push({ key: 'minute', params: { value: minute } })
  }

  const hour = byName.get('hour')
  if (hour === '*') {
    parts.push({ key: 'everyHour' })
  } else if (hour !== undefined) {
    parts.push({ key: 'hour', params: { value: hour } })
  }

  const dayOfMonth = byName.get('dayOfMonth')
  if (dayOfMonth !== undefined && dayOfMonth !== '*') {
    parts.push({ key: 'dayOfMonth', params: { value: dayOfMonth } })
  }

  const month = byName.get('month')
  if (month !== undefined && month !== '*') {
    parts.push({ key: 'month', params: { value: month } })
  }

  const dayOfWeek = byName.get('dayOfWeek')
  if (dayOfWeek !== undefined && dayOfWeek !== '*') {
    parts.push({ key: 'dayOfWeek', params: { value: dayOfWeek } })
  }

  return parts
}
