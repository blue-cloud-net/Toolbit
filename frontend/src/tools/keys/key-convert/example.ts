/**
 * key-convert 工具的示例数据。
 *
 * 只使用**测试用**公钥夹具，不含任何真实密钥。
 */
import { TEST_RSA_PRIVATE_KEY, TEST_RSA_PUBLIC_KEY } from '@/tools/keys/fixtures'

export interface KeyConvertExample {
  /** 示例名称。 */
  label: string
  /** 源密钥 PEM。 */
  key: string
  /** 源格式。 */
  from: string
  /** 目标格式。 */
  to: string
  /**
   * 是否预期**失败**。
   *
   * 格式约束是**方向性**的：公钥不能转成私钥格式。
   * 这类反例单独标记，用户选择时已知会报错。
   */
  expectedFailure?: boolean
}

/**
 * 默认示例：私钥转 PKCS#1。
 *
 * ⚠️ 默认示例**必须**是一次能跑通的转换：
 * 此前的默认示例是「SPKI 公钥转 PKCS#8」——那是被明确禁止的转换，
 * 点「填入示例」必然失败，用户以为工具坏了。
 */
export const DEFAULT_EXAMPLE: KeyConvertExample = {
  label: '把 RSA 私钥转成 PKCS#1',
  key: TEST_RSA_PRIVATE_KEY,
  from: 'auto',
  to: 'pkcs1',
}

/** DER 示例：私钥转 DER。 */
export const DER_EXAMPLE: KeyConvertExample = {
  label: '把 RSA 私钥转成 DER',
  key: TEST_RSA_PRIVATE_KEY,
  from: 'auto',
  to: 'der',
}

/** 反例：公钥转私钥格式（**预期失败**，用于演示格式约束）。 */
export const PUBLIC_KEY_EXAMPLE: KeyConvertExample = {
  label: '把 SPKI 公钥转成 PKCS#8（预期失败：公钥不能转私钥格式）',
  key: TEST_RSA_PUBLIC_KEY,
  from: 'auto',
  to: 'pkcs8',
  expectedFailure: true,
}

/** 全部示例。 */
export const EXAMPLES: readonly KeyConvertExample[] = [
  DEFAULT_EXAMPLE,
  DER_EXAMPLE,
  PUBLIC_KEY_EXAMPLE,
]
