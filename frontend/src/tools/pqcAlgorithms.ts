/**
 * 后量子（PQC）算法清单。
 *
 * 算法名与后端 `pkisvc` 的算法常量**逐字一致**（大写规范名），
 * 与 PEM 往返后回显的算法名相同。
 *
 * 这里是前端侧的**取值域单一事实来源**：keygen / csr-gen / cert-gen
 * 三个工具的算法下拉都从这里取，不得各自硬编码一份。
 */

/** 后量子签名算法（ML-DSA / SLH-DSA）：可签名。 */
export const PQC_SIGNING_ALGORITHMS: readonly string[] = [
  'ML-DSA-44',
  'ML-DSA-65',
  'ML-DSA-87',
  'SLH-DSA-SHA2-128S',
  'SLH-DSA-SHA2-128F',
  'SLH-DSA-SHA2-192S',
  'SLH-DSA-SHA2-192F',
  'SLH-DSA-SHA2-256S',
  'SLH-DSA-SHA2-256F',
  'SLH-DSA-SHAKE-128S',
  'SLH-DSA-SHAKE-128F',
  'SLH-DSA-SHAKE-192S',
  'SLH-DSA-SHAKE-192F',
  'SLH-DSA-SHAKE-256S',
  'SLH-DSA-SHAKE-256F',
]

/** 后量子密钥封装算法（ML-KEM）：只能封装，**不能签名**。 */
export const PQC_KEM_ALGORITHMS: readonly string[] = [
  'ML-KEM-512',
  'ML-KEM-768',
  'ML-KEM-1024',
]

/** 算法下拉的分组结构。 */
export interface AlgorithmGroup {
  /** 分组标识：对应 i18n 键 `options.algorithmGroups.<key>`。 */
  key: string
  /** 组内算法名。 */
  algorithms: readonly string[]
}

/**
 * 构造算法下拉的分组。
 *
 * classic 是各工具自有的传统算法名；后量子签名组恒定存在；
 * withKEM 为真时追加「后量子密钥封装」组（只有 keygen 需要）。
 */
export function buildAlgorithmGroups(
  classic: readonly string[],
  withKEM: boolean,
): AlgorithmGroup[] {
  const groups: AlgorithmGroup[] = [
    { key: 'classical', algorithms: classic },
    { key: 'pqcSignature', algorithms: PQC_SIGNING_ALGORITHMS },
  ]
  if (withKEM) {
    groups.push({ key: 'pqcKEM', algorithms: PQC_KEM_ALGORITHMS })
  }
  return groups
}

/** 判断算法是否属后量子族。 */
export function isPQCAlgorithm(name: string): boolean {
  return PQC_SIGNING_ALGORITHMS.includes(name) || PQC_KEM_ALGORITHMS.includes(name)
}

/** 判断算法是否只能做密钥封装（ML-KEM）。 */
export function isPQCKEMAlgorithm(name: string): boolean {
  return PQC_KEM_ALGORITHMS.includes(name)
}
