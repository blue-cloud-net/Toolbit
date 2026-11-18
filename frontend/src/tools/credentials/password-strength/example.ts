/**
 * password-strength 工具的示例数据。
 *
 * 只用于演示，**不含**任何真实口令。
 */

/** password-strength 的示例。 */
export interface PasswordStrengthExample {
  /** 示例名称。 */
  label: string
  /** 待评估的口令。 */
  password: string
  /** 附加词（站点名、用户名等），每行一个。 */
  userInputs: string
}

/** 默认示例：典型弱口令。 */
export const WEAK_EXAMPLE: PasswordStrengthExample = {
  label: '评估一个弱口令',
  password: 'password123',
  userInputs: '',
}

/** 强口令示例。 */
export const STRONG_EXAMPLE: PasswordStrengthExample = {
  label: '评估一个强口令',
  password: '7Kq#vR2mZpLd9wYtNx4c',
  userInputs: '',
}

/** 全部示例。 */
export const EXAMPLES: readonly PasswordStrengthExample[] = [WEAK_EXAMPLE, STRONG_EXAMPLE]
