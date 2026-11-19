/**
 * 凭据类工具的共享类型。
 *
 * 字段名必须与 `backend/internal/tools/credentials/` 下对应文件的
 * `json:` tag 逐字一致：名字对不上时页面不会报错，只会**一直空白**。
 */

/** secret-gen 工具的响应。 */
export interface SecretGenResult {
  /** 生成的秘密列表。 */
  secrets: string[]
  /** 按分隔符拼接后的文本；便于直接复制或下载。 */
  text: string
  /** 实际使用的生成模式：charset | passphrase | bytes。 */
  mode: string
  /** 单个秘密的位数（bit）。 */
  entropyBits: number
  /** 熵的计算方式：charset | passphrase | bytes。 */
  entropyMethod: string
  /** 实际套用的策略模板；未套用时为空串。 */
  template: string
  /** 实际生效的字符集；仅 charset 模式有意义。 */
  charsets: string[]
  /** 实际生效的「每类字符至少一个」。 */
  requireEachClass: boolean
  /** 字符池大小；仅 charset 模式有意义。 */
  poolSize: number
  /** 实际使用的长度（单位随模式而变）。 */
  length: number
  /** 实际生成的份数。 */
  count: number
  /** 实际使用的输出编码；仅 bytes 模式有意义。 */
  encoding: string
  /** 单份秘密编码后的字符数；仅 bytes 模式有意义。 */
  encodedLength: number
  /** 用途标签；仅 bytes 模式有意义。 */
  purpose: string
}

/** 一项策略检查的结果。 */
export interface PolicyCheck {
  /** 检查项标识（`check` 字段，全局唯一）。 */
  check: string
  /** 是否通过。 */
  passed: boolean
  /** 检查说明。 */
  message: string
}

/** password-policy 工具的响应。 */
export interface PasswordPolicyResult {
  /** 实际使用的策略预设。 */
  preset: string
  /** 是否满足全部启用的检查项。 */
  compliant: boolean
  /** **规则通过率**，取值 0~100。 */
  score: number
  /**
   * **规则通过率**的等级：low / medium / high / full。
   *
   * 它只反映策略检查的通过情况，**不是**抗猜测强度。
   */
  complianceLevel: string
  /** 语义说明的稳定码；固定为 `compliance_is_not_guessability`。 */
  notice: string
  /** 各项检查结果。 */
  checks: PolicyCheck[]
  /** 改进建议。 */
  suggestions: string[]
}

/** basic-auth 工具的响应。 */
export interface BasicAuthResult {
  /** 实际执行的操作。 */
  operation: string
  /** 完整的 Authorization 头值。 */
  header: string
  /** Base64 载荷（不含 `Basic ` 前缀）。 */
  encoded: string
  /** 用户名。 */
  username: string
  /** 口令。 */
  password: string
  /** 凭据的字符集约定。 */
  charset: string
  /** 是否含非 ASCII 字符。 */
  nonAscii: boolean
}

/** password-strength 工具的一段可猜测模式。 */
export interface StrengthPattern {
  /** 模式类型。 */
  type: string
  /** 起始位置（字符下标，0-based）。 */
  start: number
  /** 结束位置（字符下标，不含）。 */
  end: number
  /** 该段的长度（字符数）。 */
  length: number
  /** 该段的猜测量级（以 10 为底的对数）。 */
  guessesLog10: number
  /** 命中的词表名。 */
  dictionary?: string
  /** 词表中的排名。 */
  rank?: number
  /** 序列名。 */
  sequenceName?: string
  /** 键盘路径的转折次数。 */
  turns?: number
  /** 是否使用了字符替换。 */
  l33t?: boolean
  /** 是否是反写的。 */
  reversed?: boolean
  /** 识别出的年份。 */
  year?: number
}

/** password-strength 的一种攻击假设。 */
export interface StrengthScenario {
  /** 场景标识。 */
  id: string
  /** 破解耗时的以 10 为底的对数（秒）。 */
  log10Seconds: number
  /** 该场景假设的尝试速率。 */
  guessesPerSecond: number
}

/** password-strength 的模型信息。 */
export interface StrengthModelInfo {
  /** 模型名。 */
  name: string
  /** 模型版本。 */
  version: string
  /** 参与匹配的词表。 */
  dictionaries: string[]
  /** 词表覆盖的语言。 */
  languages: string[]
  /** 模型的已知局限（稳定码）。 */
  limitations: string[]
}

/** password-strength 工具的响应。 */
export interface PasswordStrengthResult {
  /** 模型给出的分数（0–4）。 */
  score: number
  /** 强度等级（稳定码）。 */
  level: string
  /** 整体猜测量级（以 10 为底的对数）。 */
  guessesLog10: number
  /** 口令中可猜测的模式列表。 */
  patterns: StrengthPattern[]
  /** 风险提示（稳定码）。 */
  warnings: string[]
  /** 改进建议（稳定码）。 */
  suggestions: string[]
  /** 不同攻击假设下的破解时间。 */
  scenarios: StrengthScenario[]
  /** 模型信息。 */
  model: StrengthModelInfo
}

/** secret-scan 的一条发现。 */
export interface SecretFinding {
  /** 行号（1-based）。 */
  line: number
  /** 列号（1-based，按字符计）。 */
  column: number
  /** 结束列号（不含）。 */
  endColumn: number
  /** 检测类别。 */
  category: string
  /** 命中的规则标识。 */
  ruleId: string
  /** 严重程度。 */
  severity: string
  /** 遮罩后的片段。 */
  mask: string
  /** 被匹配材料的字符数。 */
  valueLength: number
  /** 处理建议的稳定码。 */
  hint: string
}

/** secret-scan 的分类计数。 */
export interface ScanCounts {
  /** 私钥材料的条数。 */
  privateKey: number
  /** 令牌的条数。 */
  token: number
  /** 疑似明文口令的条数。 */
  password: number
  /** URL 内嵌凭据的条数。 */
  urlCredential: number
  /** 高熵随机串的条数。 */
  highEntropy: number
}

/** secret-scan 工具的响应。 */
export interface SecretScanResult {
  /** 发现的疑似凭据。 */
  findings: SecretFinding[]
  /** 按类别统计的发现条数。 */
  counts: ScanCounts
  /** 实际检查的行数。 */
  scannedLines: number
  /** 发现的总数。 */
  totalFindings: number
  /** 结果或输入是否被截断。 */
  truncated: boolean
  /** 高熵启发式是否启用。 */
  highEntropyEnabled: boolean
}
