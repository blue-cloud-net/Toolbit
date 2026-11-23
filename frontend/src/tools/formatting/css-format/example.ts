/**
 * css-format 工具的示例数据。
 *
 * 只用于演示，**不含**任何真实凭据。
 */
export interface CSSFormatExample {
  /** 示例名称。 */
  label: string
  /** 输入内容。 */
  input: string
  /** 操作：format / minify / validate。 */
  action: 'format' | 'minify' | 'validate'
  /** 缩进宽度。 */
  indent: number
  /** 是否保留注释。 */
  keepComments: boolean
}

/** 默认示例：美化一段 CSS。 */
export const DEFAULT_EXAMPLE: CSSFormatExample = {
  label: '美化 CSS',
  input: '.card{color:#333;padding:12px 16px;margin:0 auto}',
  action: 'format',
  indent: 2,
  keepComments: true,
}

/** 压缩示例：去掉多余空白。 */
export const MINIFY_EXAMPLE: CSSFormatExample = {
  label: '压缩 CSS',
  input: '.card {\n  color: #333;\n  padding: 12px 16px;\n}\n',
  action: 'minify',
  indent: 2,
  keepComments: true,
}

/** 媒体查询示例：展示嵌套块的缩进。 */
export const MEDIA_EXAMPLE: CSSFormatExample = {
  label: '媒体查询',
  input: '@media screen and (min-width:768px){.card{display:flex}.title{font-weight:600}}',
  action: 'format',
  indent: 2,
  keepComments: true,
}

/** 自定义属性示例：展示连续空格的保留。 */
export const CUSTOM_PROPERTY_EXAMPLE: CSSFormatExample = {
  label: '自定义属性',
  input: ':root{--shadow:0  1px  2px rgba(0,0,0,.2);--gap:8px}',
  action: 'format',
  indent: 2,
  keepComments: true,
}

/** 全部示例。 */
export const EXAMPLES: readonly CSSFormatExample[] = [
  DEFAULT_EXAMPLE,
  MINIFY_EXAMPLE,
  MEDIA_EXAMPLE,
  CUSTOM_PROPERTY_EXAMPLE,
]
