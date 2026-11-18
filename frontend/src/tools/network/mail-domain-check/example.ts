/**
 * mail-domain-check 工具的示例数据。
 *
 * 只用于演示，**不含**任何真实域名凭据或敏感材料。
 */

/** 示例数据。 */
export interface MailDomainCheckExample {
  /** 示例名称。 */
  label: string
  /** 邮件域名。 */
  domain: string
  /** DKIM selector 列表（逗号分隔）。 */
  selectors: string
  /** 自定义 DNS 服务器（每行一条）。 */
  servers: string
}

/** 默认示例：检查一个域名的邮件策略。 */
export const DEFAULT_EXAMPLE: MailDomainCheckExample = {
  label: '检查邮件域名策略',
  domain: 'example.com',
  selectors: 'default',
  servers: '',
}

/** 全部示例。 */
export const EXAMPLES: readonly MailDomainCheckExample[] = [
  DEFAULT_EXAMPLE,
  {
    label: '多台 DNS 服务器对比',
    domain: 'example.com',
    selectors: 'default,google',
    servers: 'udp 8.8.8.8:53\nudp 1.1.1.1:53',
  },
]
