/**
 * html-format 工具的示例数据。
 *
 * 只用于演示，**不含**任何真实凭据。
 */
export interface HtmlFormatExample {
  /** 示例名称。 */
  label: string
  /** 输入内容。 */
  input: string
  /** 操作：format / minify / validate / extract。 */
  action: 'format' | 'minify' | 'validate' | 'extract'
  /** 缩进宽度。 */
  indent: number
  /** 是否移除注释。 */
  removeComments: boolean
  /** 提取时是否把链接地址附在文字后面。 */
  includeLinks?: boolean
  /** 提取时的块分隔方式。 */
  blockSeparator?: 'blankLine' | 'newline' | 'space'
  /** 提取时是否保留 `<pre>` 内的原始空白与换行。 */
  preservePre?: boolean
}

/** 默认示例：美化一段 HTML 片段。 */
export const DEFAULT_EXAMPLE: HtmlFormatExample = {
  label: '美化 HTML',
  input: '<div class="wrap"><p>hello</p><img src="a.png" alt="a"></div>',
  action: 'format',
  indent: 2,
  removeComments: false,
}

/** 压缩示例：去掉标签之间的空白。 */
export const MINIFY_EXAMPLE: HtmlFormatExample = {
  label: '压缩 HTML',
  input: '<div>\n  <p>hello</p>\n</div>',
  action: 'minify',
  indent: 2,
  removeComments: false,
}

/** 移除注释示例：删掉普通注释，保留条件注释。 */
export const REMOVE_COMMENTS_EXAMPLE: HtmlFormatExample = {
  label: '移除注释',
  input: '<div><!-- 说明 --><p>hello</p><!--[if IE]><p>ie</p><![endif]--></div>',
  action: 'minify',
  indent: 2,
  removeComments: true,
}

/** 提取文本示例：跳过脚本、样式与注释，只留正文。 */
export const EXTRACT_EXAMPLE: HtmlFormatExample = {
  label: '提取文本',
  input: '<article>\n  <!-- 侧栏 -->\n  <h1>标题</h1>\n  <p>正文 <a href="https://example.com">示例</a></p>\n  <script>console.log(1)</script>\n  <style>p{color:red}</style>\n</article>',
  action: 'extract',
  indent: 2,
  removeComments: false,
  includeLinks: true,
  blockSeparator: 'blankLine',
  preservePre: false,
}

/** 全部示例。 */
export const EXAMPLES: readonly HtmlFormatExample[] = [
  DEFAULT_EXAMPLE,
  MINIFY_EXAMPLE,
  REMOVE_COMMENTS_EXAMPLE,
  EXTRACT_EXAMPLE,
]
