/**
 * 「密钥算法 → 可用签名摘要」的解析。
 *
 * 摘要与密钥算法**兼容性不同**（SM2 只接受 SM3、Ed25519 / Ed448 与后量子签名
 * 没有摘要概念），映射由后端给出，前端不得自行推断。
 */
import type { CSRDigestCatalog } from '@/types/csr'

/**
 * 返回给定密钥算法可用的签名摘要。
 *
 * - 映射里**没有**该算法（后端未覆盖）→ 回退到全部摘要；
 * - 映射里有该算法但取值是**空数组** → 该算法没有摘要概念，返回空数组，
 *   **不能**回退成全部摘要（`null` 序列化的历史遗留会让客户端误判）。
 */
export function resolveDigestOptions(
  catalog: CSRDigestCatalog,
  algorithm: string,
): string[] {
  const options = catalog.byAlgorithm[algorithm]
  return options === undefined ? catalog.all : options
}
