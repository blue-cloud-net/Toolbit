/**
 * 文档类工具的共享类型。
 *
 * 字段名必须与 `backend/internal/tools/documents/` 的 `json:` tag 逐字一致：
 * 名字对不上时页面不会报错，只会**一直空白**或直接抛异常。
 */

/** markdown-convert 工具的响应。 */
export interface MarkdownConvertResult {
  /** 实际使用的转换方向。 */
  mode: string
  /** 转换结果。 */
  output: string
  /** 标题数量。 */
  headingCount: number
  /** 链接数量。 */
  linkCount: number
  /** 代码块数量。 */
  codeBlockCount: number
  /** 正文字数。 */
  wordCount: number
}
