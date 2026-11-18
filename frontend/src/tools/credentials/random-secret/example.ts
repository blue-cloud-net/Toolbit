/**
 * random-secret 工具的示例数据。
 *
 * 只用于演示，**不含**任何真实密钥或敏感材料。
 */

/** random-secret 的示例。 */
export interface RandomSecretExample {
  /** 示例名称。 */
  label: string
  /** 每份材料的字节数。 */
  bytes: number
  /** 生成份数。 */
  count: number
  /** 输出编码。 */
  encoding: string
  /** 用途标签。 */
  purpose: string
}

/** 默认示例：32 字节的 Base64 材料。 */
export const DEFAULT_EXAMPLE: RandomSecretExample = {
  label: '生成 32 字节密钥',
  bytes: 32,
  count: 1,
  encoding: 'base64',
  purpose: 'api_key',
}

/** 批量示例。 */
export const BATCH_EXAMPLE: RandomSecretExample = {
  label: '批量生成 5 份 16 字节随机数',
  bytes: 16,
  count: 5,
  encoding: 'hex',
  purpose: 'nonce',
}

/** 全部示例。 */
export const EXAMPLES: readonly RandomSecretExample[] = [DEFAULT_EXAMPLE, BATCH_EXAMPLE]
