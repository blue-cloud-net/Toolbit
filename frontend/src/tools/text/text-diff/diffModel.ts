/**
 * 文本差异的纯函数模型。
 *
 * 只做**不依赖运行时的**计算：规则码映射、区块标签与变更标记。
 * 文案由 i18n 词条提供，这里只给出词条键。
 */

/** 忽略规则码（与服务端 `appliedIgnore` 回执一致）。 */
export const DIFF_IGNORE_CODES = ['ignoreWhitespace', 'ignoreCase', 'ignoreBlankLines'] as const

/** 忽略规则码类型。 */
export type DiffIgnoreCode = (typeof DIFF_IGNORE_CODES)[number]

/** 忽略规则码 → i18n 词条键。 */
const IGNORE_LABEL_KEYS: Record<DiffIgnoreCode, string> = {
  ignoreWhitespace: 'tools.text-diff.results.ignore.ignoreWhitespace',
  ignoreCase: 'tools.text-diff.results.ignore.ignoreCase',
  ignoreBlankLines: 'tools.text-diff.results.ignore.ignoreBlankLines',
}

/**
 * 把服务端回执的规则码映射成 i18n 词条键。
 *
 * 未知规则码被丢弃：服务端新增规则时旧版前端不应崩溃。
 */
export function ignoreLabelKeys(codes: readonly string[]): string[] {
  const keys: string[] = []
  for (const code of codes) {
    const key = IGNORE_LABEL_KEYS[code as DiffIgnoreCode]
    if (key) {
      keys.push(key)
    }
  }
  return keys
}

/**
 * 差异块的展示标签。
 *
 * 形如 `12-15`；起始行号为 0（该侧无内容）时退化为 `0-3`。
 */
export function hunkLabel(leftStart: number, size: number): string {
  if (size <= 0) {
    return `${leftStart}`
  }
  return `${leftStart}-${leftStart + size - 1}`
}

/**
 * 变更标记。
 *
 * `insert` 为 `+`、`delete` 为 `-`、`update` 为 `~`，其余为空格。
 */
export function diffMarker(op: string): string {
  if (op === 'insert') {
    return '+'
  }
  if (op === 'delete') {
    return '-'
  }
  if (op === 'update') {
    return '~'
  }
  return ' '
}
