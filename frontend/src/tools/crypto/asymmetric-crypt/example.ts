/**
 * asymmetric-crypt 工具的示例数据。
 *
 * 只用于演示，**不含**任何真实密钥或敏感材料。
 *
 * ⚠️ 示例必须**自带密钥材料**：
 * 此前示例只填内容不填密钥，点了「填入示例」仍然缺必填项，
 * 首次体验无法跑通任何一条成功流程。
 */
import { TEST_RSA_PRIVATE_KEY } from '@/tools/keys/fixtures'

export interface AsymmetricCryptExample {
  /** 示例名称。 */
  label: string
  /** 算法。 */
  algorithm: 'SM2' | 'RSA'
  /** 操作。 */
  operation: 'encrypt' | 'decrypt'
  /** RSA 填充。 */
  rsaPadding: 'oaep' | 'pkcs1'
  /** OAEP 摘要。 */
  oaepHash: 'SHA256' | 'SHA384' | 'SHA512'
  /** 输入内容。 */
  input: string
  /** 输入编码。 */
  inputEncoding: 'utf8' | 'hex'
  /** 密钥（加密时用私钥，解密时用公钥）。 */
  key: string
  /** 密钥格式。 */
  keyFormat: 'auto' | 'pem'
}

/** 默认示例：RSA 加密一段中文（自带测试私钥，可直接跑通）。 */
export const DEFAULT_EXAMPLE: AsymmetricCryptExample = {
  label: 'RSA 加密一段中文',
  algorithm: 'RSA',
  operation: 'encrypt',
  rsaPadding: 'oaep',
  oaepHash: 'SHA256',
  input: '待加密内容',
  inputEncoding: 'utf8',
  key: TEST_RSA_PRIVATE_KEY,
  keyFormat: 'pem',
}

/** RSA 示例。 */
export const RSA_EXAMPLE: AsymmetricCryptExample = {
  label: 'RSA-OAEP 加密一段中文',
  algorithm: 'RSA',
  operation: 'encrypt',
  rsaPadding: 'oaep',
  oaepHash: 'SHA256',
  input: '待加密内容',
  inputEncoding: 'utf8',
  key: TEST_RSA_PRIVATE_KEY,
  keyFormat: 'pem',
}

/** 全部示例。 */
export const EXAMPLES: readonly AsymmetricCryptExample[] = [DEFAULT_EXAMPLE, RSA_EXAMPLE]
