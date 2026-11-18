/**
 * basic-auth 工具的示例数据。
 *
 * 只用于演示，**不含**任何真实凭据。
 */

/** basic-auth 的示例。 */
export interface BasicAuthExample {
  /** 示例名称。 */
  label: string
  /** 操作：encode | decode。 */
  operation: string
  /** 用户名（encode 时使用）。 */
  username: string
  /** 口令（encode 时使用）。 */
  password: string
  /** 待解析的请求头（decode 时使用）。 */
  header: string
}

/** 默认示例：生成 Basic 凭据。 */
export const DEFAULT_EXAMPLE: BasicAuthExample = {
  label: '生成 Basic 认证头',
  operation: 'encode',
  username: 'demo-user',
  password: 'demo-pass',
  header: '',
}

/** 解析示例。 */
export const DECODE_EXAMPLE: BasicAuthExample = {
  label: '解析 Basic 认证头',
  operation: 'decode',
  username: '',
  password: '',
  header: 'Basic ZGVtby11c2VyOmRlbW8tcGFzcw==',
}

/** 全部示例。 */
export const EXAMPLES: readonly BasicAuthExample[] = [DEFAULT_EXAMPLE, DECODE_EXAMPLE]
