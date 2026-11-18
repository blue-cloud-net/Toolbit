/**
 * signature 工具的示例数据。
 *
 * 只用于演示，**不含**任何真实密钥或敏感材料。
 *
 * ⚠️ 示例必须**自带签名私钥**：
 * 此前示例只填消息不填密钥，点了「填入示例」仍然缺必填项，
 * 首次体验无法跑通任何一条成功流程。
 */
import { TEST_ED25519_PRIVATE_KEY, TEST_RSA_PRIVATE_KEY } from '@/tools/keys/fixtures'

export interface SignatureExample {
  /** 示例名称。 */
  label: string
  /** 算法。 */
  algorithm: 'SM2' | 'RSA' | 'ECDSA' | 'ED25519' | 'ED448'
  /** 操作。 */
  operation: 'sign' | 'verify'
  /** 消息。 */
  message: string
  /** 消息编码。 */
  messageEncoding: 'utf8' | 'hex'
  /** 签名私钥（sign 时必填）。 */
  privateKey: string
  /** 私钥格式。 */
  privateKeyFormat: 'auto' | 'pem'
}

/** 默认示例：RSA 签名一段文本（自带测试私钥，可直接跑通）。 */
export const DEFAULT_EXAMPLE: SignatureExample = {
  label: '用 RSA 签名一段文本',
  algorithm: 'RSA',
  operation: 'sign',
  message: '待签名内容',
  messageEncoding: 'utf8',
  privateKey: TEST_RSA_PRIVATE_KEY,
  privateKeyFormat: 'pem',
}

/** Ed25519 示例。 */
export const ED25519_EXAMPLE: SignatureExample = {
  label: '用 Ed25519 签名一段文本',
  algorithm: 'ED25519',
  operation: 'sign',
  message: '待签名内容',
  messageEncoding: 'utf8',
  // ⚠️ 必须用 Ed25519 私钥：RSA 私钥无法用于 Ed25519 签名。
  privateKey: TEST_ED25519_PRIVATE_KEY,
  privateKeyFormat: 'pem',
}

/** 全部示例。 */
export const EXAMPLES: readonly SignatureExample[] = [DEFAULT_EXAMPLE, ED25519_EXAMPLE]
