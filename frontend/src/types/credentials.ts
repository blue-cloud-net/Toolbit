/**
 * 凭据类工具的共享类型。
 *
 * 字段名必须与 `backend/internal/tools/credentials/` 下对应文件的
 * `json:` tag 逐字一致：名字对不上时页面不会报错，只会**一直空白**。
 */

/** random-secret 工具的响应。 */
export interface RandomSecretResult {
  /** 生成的随机材料列表。 */
  secrets: string[]
  /** 按分隔符拼接后的单份文本；便于直接复制或下载。 */
  text: string
  /** 实际使用的拼接分隔符；缺省为换行。 */
  separator: string
  /** 每份材料的字节数。 */
  bytes: number
  /** 生成份数。 */
  count: number
  /** 实际使用的输出编码。 */
  encoding: string
  /** 单份材料的位数（字节数 × 8）。 */
  entropyBits: number
  /** 单份材料编码后的字符数。 */
  encodedLength: number
  /** 用途标签。 */
  purpose: string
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
