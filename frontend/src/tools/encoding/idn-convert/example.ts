/**
 * idn-convert 工具的示例数据。
 *
 * 只用于演示，**不含**任何真实域名凭据或敏感材料。
 */

/** 示例数据。 */
export interface IDNConvertExample {
  /** 示例名称。 */
  label: string
  /** 待转换的域名。 */
  input: string
  /** 转换方向。 */
  direction: string
  /** IDNA 配置。 */
  profile: string
}

/** 默认示例：Unicode 域名转 Punycode。 */
export const DEFAULT_EXAMPLE: IDNConvertExample = {
  label: 'Unicode 转 Punycode',
  input: 'bücher.example.com',
  direction: 'auto',
  profile: 'uts46',
}

/** 全部示例。 */
export const EXAMPLES: readonly IDNConvertExample[] = [
  DEFAULT_EXAMPLE,
  {
    label: 'Punycode 转 Unicode',
    input: 'xn--bcher-kva.example.com',
    direction: 'auto',
    profile: 'uts46',
  },
  {
    label: '过渡映射对比',
    input: 'faß.de',
    direction: 'auto',
    profile: 'transitional',
  },
]
