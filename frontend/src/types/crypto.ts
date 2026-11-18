/**
 * 口令类工具的共享类型。
 *
 * 字段名必须与 `backend/internal/tools/crypto/passwordpolicy.go` 的
 * `json:` tag 逐字一致：名字对不上时页面不会报错，只会**一直空白**
 * 或把「通过」显示成「失败」。
 */

/** 一项策略检查的结果。 */
export interface PolicyCheck {
  /** 检查项标识（`check` 字段，全局唯一）。 */
  check: string
  /** 是否通过。 */
  passed: boolean
  /** 检查说明。 */
  message: string
}

/** password-policy 工具的响应。 */
export interface PasswordPolicyResult {
  /** 实际使用的策略预设。 */
  preset: string
  /** 是否满足全部启用的检查项。 */
  compliant: boolean
  /** **规则通过率**，取值 0~100。 */
  score: number
  /**
   * **规则通过率**的等级：low / medium / high / full。
   *
   * 它只反映策略检查的通过情况，**不是**抗猜测强度。
   */
  complianceLevel: string
  /** 语义说明的稳定码；固定为 `compliance_is_not_guessability`。 */
  notice: string
  /** 各项检查结果。 */
  checks: PolicyCheck[]
  /** 改进建议。 */
  suggestions: string[]
}
