/**
 * json-schema-validate 工具的示例数据。
 *
 * 只用于演示，**不含**任何真实密钥或敏感材料。
 */

/** 示例数据。 */
export interface JSONSchemaValidateExample {
  /** 示例名称。 */
  label: string
  /** JSON Schema 文本。 */
  schema: string
  /** 待校验的实例。 */
  instance: string
  /** 方言选项。 */
  draft: string
  /** 是否断言 format。 */
  assertFormat: boolean
  /** 返回错误条数上限。 */
  maxErrors: number
}

/** 默认示例：一个简单的人事信息 Schema。 */
export const DEFAULT_EXAMPLE: JSONSchemaValidateExample = {
  label: '校验对象结构',
  schema:
    '{\n  "type": "object",\n  "properties": {\n    "name": { "type": "string", "minLength": 2 },\n' +
    '    "age": { "type": "integer", "minimum": 0 }\n  },\n  "required": ["name"]\n}',
  instance: '{\n  "name": "张三",\n  "age": 30\n}',
  draft: 'auto',
  assertFormat: false,
  maxErrors: 50,
}

/** 全部示例。 */
export const EXAMPLES: readonly JSONSchemaValidateExample[] = [
  DEFAULT_EXAMPLE,
  {
    label: '类型不符',
    schema: '{\n  "type": "object",\n  "properties": { "age": { "type": "integer" } }\n}',
    instance: '{\n  "age": "30"\n}',
    draft: 'auto',
    assertFormat: false,
    maxErrors: 50,
  },
  {
    label: '缺少必填字段',
    schema: '{\n  "type": "object",\n  "required": ["name", "id"]\n}',
    instance: '{}',
    draft: 'auto',
    assertFormat: false,
    maxErrors: 50,
  },
]
