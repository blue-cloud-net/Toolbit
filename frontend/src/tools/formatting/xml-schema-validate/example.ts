/**
 * xml-schema-validate 工具的示例数据。
 *
 * 只用于演示，**不含**任何真实凭据。
 */
export interface XMLSchemaValidateExample {
  /** 示例名称。 */
  label: string
  /** XSD 模式文本。 */
  schema: string
  /** 待校验的 XML 文档。 */
  instance: string
  /** XSD 版本。 */
  version: '1.0' | '1.1'
  /** 返回的错误条数上限。 */
  maxErrors: number
}

/** 默认示例：一个自包含的小模式与一份合法文档。 */
export const DEFAULT_EXAMPLE: XMLSchemaValidateExample = {
  label: '合法文档',
  schema: [
    '<?xml version="1.0"?>',
    '<xs:schema xmlns:xs="http://www.w3.org/2001/XMLSchema">',
    '  <xs:element name="root">',
    '    <xs:complexType>',
    '      <xs:sequence>',
    '        <xs:element name="item" type="xs:string" maxOccurs="unbounded"/>',
    '      </xs:sequence>',
    '      <xs:attribute name="version" type="xs:string" use="required"/>',
    '    </xs:complexType>',
    '  </xs:element>',
    '</xs:schema>',
  ].join('\n'),
  instance: '<root version="1.0">\n  <item>first</item>\n  <item>second</item>\n</root>',
  version: '1.0',
  maxErrors: 50,
}

/** 违规示例：文档缺少必填属性。 */
export const MISSING_ATTRIBUTE_EXAMPLE: XMLSchemaValidateExample = {
  label: '缺少必填属性',
  schema: DEFAULT_EXAMPLE.schema,
  instance: '<root>\n  <item>first</item>\n</root>',
  version: '1.0',
  maxErrors: 50,
}

/** 违规示例：出现模式未声明的元素。 */
export const UNEXPECTED_ELEMENT_EXAMPLE: XMLSchemaValidateExample = {
  label: '未声明的元素',
  schema: DEFAULT_EXAMPLE.schema,
  instance: '<root version="1.0">\n  <item>first</item>\n  <unexpected/>\n</root>',
  version: '1.0',
  maxErrors: 50,
}

/** 全部示例。 */
export const EXAMPLES: readonly XMLSchemaValidateExample[] = [
  DEFAULT_EXAMPLE,
  MISSING_ATTRIBUTE_EXAMPLE,
  UNEXPECTED_ELEMENT_EXAMPLE,
]
