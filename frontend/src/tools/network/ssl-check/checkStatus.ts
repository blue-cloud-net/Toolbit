/**
 * SSL 检测的**信任来源**与**检查项状态**的展示映射。
 *
 * 后端把「没做的检查」与「检查失败」分开了：
 * `trust.source` 说明信任库从哪来（没有信任库时是 `implicit`，即**未检测**），
 * `checks[].status` 说明每个检查项跑没跑（`ran` / `skipped` / `unsupported`）。
 * 本模块把这些稳定码翻译成「词条键 + 语义级别」，是**纯函数**，便于单测。
 *
 * 只放**码**与**词条键**，文案由前端词条按当前语言渲染。
 */

/** 语义级别；与共享组件的 `level` 取值一致。 */
export type CheckLevel = 'success' | 'warning' | 'danger' | 'info' | 'muted'

/**
 * 信任来源 → 词条键后缀。
 *
 * `implicit` 表示**没有可用信任库**，验签**没做**（未检测），不是「不可信」。
 */
export function trustSourceKey(source: string): string {
  switch (source) {
    case 'system':
      return 'system'
    case 'user':
      return 'user'
    case 'implicit':
      return 'implicit'
    default:
      return 'unknown'
  }
}

/**
 * 信任来源 → 语义级别。
 *
 * `implicit` 用中性色：它是「未检测」，不该渲染成错误。
 */
export function trustSourceLevel(source: string): CheckLevel {
  switch (source) {
    case 'system':
    case 'user':
      return 'success'
    default:
      return 'muted'
  }
}

/** 检查项状态 → 词条键后缀。 */
export function checkStateKey(status: string): string {
  switch (status) {
    case 'ran':
      return 'ran'
    case 'skipped':
      return 'skipped'
    case 'unsupported':
      return 'unsupported'
    default:
      return 'unknown'
  }
}

/**
 * 检查项状态 → 语义级别。
 *
 * `ran` 是正常完成，`skipped` 与 `unsupported` 都是「没跑」，
 * 用中性或提示色，不用错误色。
 */
export function checkStateLevel(status: string): CheckLevel {
  switch (status) {
    case 'ran':
      return 'success'
    case 'unsupported':
      return 'warning'
    default:
      return 'muted'
  }
}

/**
 * 检查项未执行的原因 → 词条键后缀。
 *
 * 原因由后端给稳定码（如 `noRevocationUrl`），这里只做映射；
 * 未知原因落到 `unknown`，不要把原始码直接显示给用户。
 */
export function checkReasonKey(reason: string): string {
  switch (reason) {
    case 'noRevocationUrl':
      return 'noRevocationUrl'
    default:
      return 'unknown'
  }
}
