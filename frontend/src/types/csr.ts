/**
 * CSR 生成与体检相关的类型。
 *
 * 与后端 `backend/internal/tools/pki` 与 `backend/internal/api` 的响应结构保持一致。
 */

/** 主体备用名的类型。 */
export type SANType = 'dns' | 'ip' | 'email' | 'uri' | 'registeredId'

/** 一个主体备用名条目。 */
export interface SANEntry {
  /** 条目类型。 */
  type: SANType
  /** 条目值。 */
  value: string
}

/** CSR 用途预设。 */
export interface CSRPreset {
  /** 预设标识（机器可读）。 */
  id: string
  /** 默认的密钥用途位名。 */
  keyUsage: string[]
  /** 默认的扩展密钥用途。 */
  extKeyUsage: string[]
  /** 默认是否把证书标记为 CA。 */
  isCa: boolean
  /** 默认的路径长度约束；-1 表示不指定。 */
  pathLen: number
  /** 默认的密钥算法。 */
  keyAlgorithm: string
  /** 默认的 RSA 位数；非 RSA 为 0。 */
  keyBits: number
  /** 默认的曲线；非椭圆曲线为空。 */
  keyCurve: string
  /** 是否默认把 CN 复制进 SAN。 */
  sanFromCn: boolean
}

/** 签名摘要目录。 */
export interface CSRDigestCatalog {
  /** 全部受支持的摘要标识（顺序稳定）。 */
  all: string[]
  /** 「密钥算法 → 可用摘要」的映射（顺序稳定）。 */
  byAlgorithm: Record<string, string[]>
}

/** 预设端点的响应数据。 */
export interface CSRPresetsData {
  /** 全部预设（顺序稳定）。 */
  presets: CSRPreset[]
  /** 签名摘要的取值目录。 */
  digests: CSRDigestCatalog
}

/** CSR 生成模式。 */
export type CSRGenMode = 'new' | 'from-cert'

/** 私钥输出格式。 */
export type PrivateKeyFormat = 'pkcs8' | 'pkcs8-encrypted'

/** CSR 基本约束。 */
export interface CSRBasicConstraints {
  /** 是否为 CA。 */
  isCa: boolean
  /** 路径长度约束；-1 表示不指定。 */
  pathLen: number
}

/** CSR 元信息。 */
export interface CSRInfo {
  /** 主体的单行文本。 */
  subjectText: string
  /** 主体备用名条目。 */
  sans: SANEntry[]
  /** 密钥用途位名。 */
  keyUsage: string[]
  /** 扩展密钥用途。 */
  extendedKeyUsage: string[]
  /** 基本约束；请求里没有该扩展时为空。 */
  basicConstraints: CSRBasicConstraints | null
  /** 公钥元信息。 */
  publicKey: CSRPublicKey
  /** 签名算法短名。 */
  signatureAlgorithm: string
  /** 是否携带挑战口令。 */
  challengePasswordPresent: boolean
  /** 自签名是否校验通过。 */
  signatureValid: boolean
  /** CSR 的 SHA-256 指纹。 */
  fingerprintSha256: string
}

/** CSR 公钥元信息。 */
export interface CSRPublicKey {
  /** 算法标识。 */
  algorithm: string
  /** RSA 位数；非 RSA 为 0。 */
  bits: number
  /** 曲线名；非椭圆曲线为空。 */
  curve: string
}

/** 体检结论的等级。 */
export type CSRCheckLevel = 'pass' | 'warn' | 'fail'

/** 一条体检结论。 */
export interface CSRCheck {
  /** 规则标识（机器可读）。 */
  id: string
  /** 等级。 */
  level: CSRCheckLevel
  /** 英文兜底文案。 */
  message: string
  /** 针对的主体备用名条目下标；-1 表示不针对具体条目。 */
  index: number
}

/** 体检结果的计数汇总。 */
export interface CSRCheckSummary {
  /** 通过的条数。 */
  pass: number
  /** 有风险的条数。 */
  warn: number
  /** 不合规的条数。 */
  fail: number
}

/** CSR 生成结果。 */
export interface CSRGenResult {
  /** 本次实际走的生成模式。 */
  mode: CSRGenMode
  /** CSR 的 PEM。 */
  csrPem: string
  /** 新生成时的私钥 PEM；使用已有私钥时为空。 */
  privateKeyPem: string
  /** 私钥的输出格式；没有返回私钥时为空串。 */
  privateKeyFormat: PrivateKeyFormat | ''
  /** 密钥算法。 */
  keyType: string
  /** RSA 位数；非 RSA 为 0。 */
  keyBits: number
  /** 曲线名；非椭圆曲线为空。 */
  keyCurve: string
  /** 刚生成的 CSR 的元信息。 */
  info: CSRInfo
  /** OpenSSL `req -text` 体例的文本视图；命令行工具不可用时为空串。 */
  textView: string
  /** CSR 公钥的 SPKI SHA-256 指纹。 */
  publicKeyFingerprint: string
  /** 本次实际使用的签名摘要；为空表示按密钥类型自动选择。 */
  digest: string
}

/** CSR 体检结果。 */
export interface CSRCheckResult {
  /** 逐条检查结论。 */
  checks: CSRCheck[]
  /** 各等级的计数。 */
  summary: CSRCheckSummary
  /** 主体的 RDN 条目。 */
  subject: { field: string; value: string }[]
  /** 主体的单行文本。 */
  subjectText: string
  /** 主体备用名条目。 */
  sans: SANEntry[]
  /** 公钥元信息。 */
  publicKey: CSRPublicKey
  /** 签名算法短名。 */
  signatureAlgorithm: string
  /** CSR 的 SHA-256 指纹。 */
  fingerprintSha256: string
}
