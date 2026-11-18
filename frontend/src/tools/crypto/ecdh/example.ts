/**
 * ecdh 工具的示例数据。
 *
 * 只用于演示，**不含**任何真实密钥或敏感材料。
 *
 * ⚠️ 示例必须**自带双方密钥**：
 * 此前示例只填曲线参数，点了「填入示例」仍然缺私钥与对端公钥，
 * 首次体验无法跑通任何一条成功流程。
 */
import {
  TEST_ECDH_LOCAL_PRIVATE_KEY,
  TEST_ECDH_PEER_PUBLIC_KEY,
} from '@/tools/crypto/ecdh/fixtures'

export interface ECDHExample {
  /** 示例名称。 */
  label: string
  /** 曲线。 */
  curve: string
  /** 是否启用 KDF 派生。 */
  useKDF: boolean
  /** KDF 摘要。 */
  hash: string
  /** 派生长度。 */
  length: number
  /** 本地私钥。 */
  privateKey: string
  /** 对端公钥。 */
  peerPublicKey: string
}

/** 默认示例：P-256 协商。 */
export const DEFAULT_EXAMPLE: ECDHExample = {
  label: 'P-256 协商共享密钥',
  curve: 'P-256',
  useKDF: false,
  hash: 'SHA256',
  length: 32,
  privateKey: TEST_ECDH_LOCAL_PRIVATE_KEY,
  peerPublicKey: TEST_ECDH_PEER_PUBLIC_KEY,
}

/** 带 KDF 的示例。 */
export const KDF_EXAMPLE: ECDHExample = {
  label: 'P-256 协商并用 HKDF 派生',
  curve: 'P-256',
  useKDF: true,
  hash: 'SHA256',
  length: 32,
  privateKey: TEST_ECDH_LOCAL_PRIVATE_KEY,
  peerPublicKey: TEST_ECDH_PEER_PUBLIC_KEY,
}

/** 全部示例。 */
export const EXAMPLES: readonly ECDHExample[] = [DEFAULT_EXAMPLE, KDF_EXAMPLE]
