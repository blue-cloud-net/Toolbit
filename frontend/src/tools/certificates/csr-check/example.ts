/**
 * csr-check 工具的示例数据。
 *
 * 只使用**测试用** CSR 夹具，不含任何真实材料。
 */
import { CSR_PEM } from '@/tools/certificates/fixtures'

export interface CSRCheckExample {
  /** 示例名称。 */
  label: string
  /** CSR PEM。 */
  csr: string
}

/** 默认示例：体检一张服务端 CSR。 */
export const DEFAULT_EXAMPLE: CSRCheckExample = {
  label: '体检一张服务端 CSR',
  csr: CSR_PEM,
}

/** 全部示例。 */
export const EXAMPLES: readonly CSRCheckExample[] = [DEFAULT_EXAMPLE]
