/**
 * secret-gen 工具的示例数据。
 *
 * 只用于演示，**不含**任何真实密钥或口令材料。
 */

/** 生成模式。 */
export type SecretGenMode = 'charset' | 'passphrase' | 'bytes'

/** secret-gen 的示例。 */
export interface SecretGenExample {
  /** 示例名称。 */
  label: string
  /** 生成模式。 */
  mode: SecretGenMode
  /** 长度（单位随模式而变）。 */
  length: number
  /** 份数。 */
  count: number
  /** 字符集集合。 */
  charsets: readonly string[]
  /** 是否排除易混字符。 */
  excludeAmbiguous: boolean
  /** 是否要求每类字符至少一个。 */
  requireEachClass: boolean
  /** 单词数（可发音口令模式）。 */
  wordCount: number
  /** 单词分隔符（可发音口令模式）。 */
  wordSeparator: string
  /** 输出编码（随机字节模式）。 */
  encoding: string
  /** 用途标签（随机字节模式）。 */
  purpose: string
}

/** 默认示例：强字符口令。 */
export const DEFAULT_EXAMPLE: SecretGenExample = {
  label: '生成 16 位强口令',
  mode: 'charset',
  length: 16,
  count: 1,
  charsets: ['lower', 'upper', 'digit', 'symbol'],
  excludeAmbiguous: false,
  requireEachClass: true,
  wordCount: 3,
  wordSeparator: '-',
  encoding: 'base64',
  purpose: 'custom',
}

/** 可发音口令示例。 */
export const PASSPHRASE_EXAMPLE: SecretGenExample = {
  label: '生成 4 词可发音口令',
  mode: 'passphrase',
  length: 24,
  count: 1,
  charsets: ['lower', 'upper', 'digit', 'symbol'],
  excludeAmbiguous: true,
  requireEachClass: false,
  wordCount: 4,
  wordSeparator: '-',
  encoding: 'base64',
  purpose: 'custom',
}

/** 随机字节示例。 */
export const BYTES_EXAMPLE: SecretGenExample = {
  label: '生成 32 字节 Base64 密钥',
  mode: 'bytes',
  length: 32,
  count: 1,
  charsets: ['lower', 'upper', 'digit', 'symbol'],
  excludeAmbiguous: false,
  requireEachClass: false,
  wordCount: 3,
  wordSeparator: '-',
  encoding: 'base64',
  purpose: 'api_key',
}

/** 全部示例。 */
export const EXAMPLES: readonly SecretGenExample[] = [
  DEFAULT_EXAMPLE,
  PASSPHRASE_EXAMPLE,
  BYTES_EXAMPLE,
]
