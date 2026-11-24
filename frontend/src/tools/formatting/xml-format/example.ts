/**
 * xml-format 工具的示例数据。
 *
 * 只用于演示，**不含**任何真实凭据。
 */
export interface XmlFormatExample {
  /** 示例名称。 */
  label: string
  /** 输入内容。 */
  input: string
  /** 操作：format / minify / validate / extract。 */
  action: 'format' | 'minify' | 'validate' | 'extract'
  /** 缩进宽度。 */
  indent: number
  /** 是否保留注释。 */
  keepComments: boolean
  /** 提取时是否把元素属性附在文本后面。 */
  includeAttributes?: boolean
}

/** 默认示例：美化一段 XML。 */
export const DEFAULT_EXAMPLE: XmlFormatExample = {
  label: '美化 XML',
  input: '<root><name>toolbit</name><item id="1">first</item></root>',
  action: 'format',
  indent: 2,
  keepComments: false,
}

/** 压缩示例：去掉标签之间的空白。 */
export const MINIFY_EXAMPLE: XmlFormatExample = {
  label: '压缩 XML',
  input: '<root>\n  <name>toolbit</name>\n</root>',
  action: 'minify',
  indent: 2,
  keepComments: false,
}

/** 提取文本示例：丢弃处理指令与注释，只留文本内容。 */
export const EXTRACT_EXAMPLE: XmlFormatExample = {
  label: '提取文本',
  input: '<?xml version="1.0" encoding="UTF-8"?>\n<!-- 说明 -->\n<root>\n  <item id="1">first</item>\n  <item id="2"><![CDATA[second <raw>]]></item>\n</root>',
  action: 'extract',
  indent: 2,
  keepComments: false,
  includeAttributes: false,
}

/** 全部示例。 */
export const EXAMPLES: readonly XmlFormatExample[] = [
  DEFAULT_EXAMPLE,
  MINIFY_EXAMPLE,
  EXTRACT_EXAMPLE,
]
