/**
 * secret-scan 工具的示例数据。
 *
 * 只用于演示，**不含**任何真实凭据。
 */

/** secret-scan 的示例。 */
export interface SecretScanExample {
  /** 示例名称。 */
  label: string
  /** 待检查的文本。 */
  content: string
  /** 是否启用高熵启发式。 */
  highEntropy: boolean
}

/** 默认示例：含令牌与疑似口令的配置片段。 */
export const DEFAULT_EXAMPLE: SecretScanExample = {
  label: '检查含令牌的配置片段',
  content: [
    'AWS_ACCESS_KEY_ID=AKIAIOSFODNN7EXAMPLE',
    'DB_PASSWORD=hunter2',
    'API_URL=https://user:pass@example.com/path',
  ].join('\n'),
  highEntropy: false,
}

/** 私钥示例。 */
export const PRIVATE_KEY_EXAMPLE: SecretScanExample = {
  label: '检查含私钥的文本',
  content: [
    '-----BEGIN RSA PRIVATE KEY-----',
    'MIIEowIBAAKCAQEAx0000000000000000000000000000000000000000',
    '-----END RSA PRIVATE KEY-----',
  ].join('\n'),
  highEntropy: false,
}

/** 全部示例。 */
export const EXAMPLES: readonly SecretScanExample[] = [DEFAULT_EXAMPLE, PRIVATE_KEY_EXAMPLE]
