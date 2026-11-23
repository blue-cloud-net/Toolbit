/**
 * 工具图标映射。
 *
 * 图标属于**展示层**选择：分类图标来自 catalog（`icon` 字段），
 * 单个工具的图标在这里按 slug 登记，未知 slug 回落到所属分类图标，
 * 因此新增工具不登记也不会出现空图标。
 *
 * 语义按「工具做什么」选取（解析 / 生成 / 转换 / 校验…），
 * 而不是按分类重复同一个图标 —— 侧栏子项、折叠态悬浮菜单、首页 / 分类页的
 * 工具卡片与工具页标题都依赖它区分条目。
 *
 * 图标名是 **Iconify** 名（`图标集:图标名`），来自两套同风格集合：
 *
 *   - `lucide` —— 主用，24×24 网格、描边 2、圆角端点
 *   - `tabler` —— 补齐 Lucide 缺的领域图标（ASN.1 / Protobuf / HTML 等）
 *
 * 两个名字**禁止**渲染出同一个图形：Iconify 的 alias 只是父图标的别名，
 * 挂到不同工具上看起来仍是同一个图标（如 `lucide:fingerprint` 与
 * `lucide:fingerprint-pattern`）。由 `frontend/src/tools/toolIcons.test.ts`
 * 按渲染结果校验。
 *
 * 图标数据由 `scripts/gen-icon-data.mjs` 在构建前裁剪，
 * 实际用到的图标名必须真实存在，否则该脚本会直接失败。
 */
import type { IconName } from '@/components/common/AppIcon.vue'

/** slug → 图标名。 */
export const TOOL_ICONS: Record<string, IconName> = {
  // ── 加密 / Cryptography ──
  signature: 'lucide:signature',
  'asymmetric-crypt': 'lucide:lock-keyhole-open',
  'symmetric-crypt': 'lucide:lock-keyhole',
  ecdh: 'tabler:arrows-exchange',
  'sm4-file-crypt': 'lucide:file-lock',
  'hmac-gen': 'lucide:fingerprint-pattern',
  'secret-gen': 'lucide:dices',
  'hash-calc': 'lucide:hash',
  'password-policy': 'lucide:shield-half',
  totp: 'lucide:alarm-clock',

  // ── 凭据 / Credentials ──
  'basic-auth': 'lucide:at-sign',
  'password-strength': 'lucide:gauge',
  'secret-scan': 'lucide:radar',

  // ── 密钥 / Keys ──
  keygen: 'lucide:key-round',
  'key-convert': 'lucide:repeat',
  'key-parse': 'lucide:key',
  'key-ops': 'lucide:calculator',
  'key-match': 'lucide:git-compare-arrows',
  'jwk-xml-convert': 'lucide:file-code',
  'ssh-keygen': 'lucide:square-terminal',

  // ── 证书 / Certificates ──
  'cert-parse': 'lucide:scroll-text',
  'csr-gen': 'lucide:file-plus',
  'csr-parse': 'lucide:file-scan',
  'csr-check': 'lucide:clipboard-check',
  'pem-der': 'lucide:arrow-left-right',
  'asn1-view': 'tabler:binary-tree',
  'cert-chain-parse': 'lucide:git-branch',
  'cert-chain-verify': 'lucide:badge-check',
  'cert-chain-repair': 'lucide:refresh-cw',
  'revocation-check': 'lucide:shield-x',
  'crl-parse': 'lucide:list',
  'crl-gen': 'lucide:list-plus',
  'ocsp-request': 'lucide:send',
  'ocsp-response': 'lucide:inbox',
  'cert-gen': 'lucide:file-badge',
  'pfx-pack': 'lucide:package',
  'pfx-parse': 'lucide:package-open',
  'pfx-change-password': 'lucide:file-key',
  'p7b-pack': 'lucide:folder-lock',
  'p7b-extract': 'lucide:folder-open',
  'caa-gen': 'lucide:globe',
  'cert-chain-fetch': 'lucide:cloud-download',
  'ct-search': 'lucide:scan-search',
  'domain-verify': 'lucide:globe-check',
  'oid-lookup': 'tabler:world-search',

  // ── 编码 / Encoding ──
  base64: 'lucide:binary',
  'url-codec': 'lucide:link',
  'jwt-codec': 'lucide:ticket',
  'number-base': 'lucide:sigma',
  'encoding-convert': 'lucide:shuffle',
  'gzip-deflate': 'lucide:archive',
  'html-escape': 'lucide:tag',
  'protobuf-decoder': 'tabler:binary-tree-2',
  'protobuf-encoder': 'lucide:git-merge',
  'idn-convert': 'lucide:waypoints',

  // ── 格式化 / Formatting ──
  'json-format': 'lucide:braces',
  'js-format': 'lucide:file-json',
  'sql-format': 'lucide:database',
  'html-format': 'tabler:brand-html5',
  'xml-format': 'tabler:file-type-xml',
  'toml-format': 'lucide:file-type',
  'yaml-format': 'lucide:list-tree',
  'format-convert': 'lucide:arrow-right-left',
  'color-convert': 'lucide:palette',
  'css-format': 'lucide:swatch-book',
  'xml-schema-validate': 'lucide:file-check-2',

  // ── 文本 / Text ──
  'regex-tester': 'lucide:regex',
  'text-convert': 'lucide:type',
  'text-diff': 'lucide:diff',
  'regex-validate': 'lucide:circle-check',
  'regex-build': 'lucide:wand-sparkles',
  'data-mask': 'lucide:eye-off',
  'text-stats': 'lucide:chart-bar',

  // ── 数据 / Data ──
  timestamp: 'lucide:clock',
  'time-format': 'lucide:calendar',
  'uuid-gen': 'lucide:barcode',
  'date-calc': 'lucide:calendar-days',
  'country-code': 'lucide:map-pin',
  'cn-regions': 'lucide:map',
  'qr-code': 'lucide:qr-code',
  'id-validator': 'lucide:id-card',
  'csv-convert': 'lucide:table',
  'json-to-types': 'lucide:file-code-2',
  'mock-data': 'lucide:list-ordered',
  'archive-inspect': 'lucide:folder-search',
  'file-analyze': 'lucide:file-search',
  'id-generator': 'lucide:contact-round',
  'json-schema-validate': 'lucide:code',

  // ── 系统 / System ──
  'curl-generator': 'lucide:terminal',
  'crontab-generator': 'lucide:calendar-clock',
  'chmod-calc': 'lucide:shield',
  'nginx-config': 'lucide:server',
  'firewall-rules': 'lucide:flame',
  'docker-compose-gen': 'lucide:container',
  'docker-run-convert': 'lucide:boxes',
  'exit-code': 'lucide:log-out',

  // ── 网络 / Network ──
  'cidr-calc': 'lucide:network',
  'ssl-check': 'lucide:shield-check',
  'dns-lookup': 'lucide:globe-2',
  'dns-servers': 'lucide:server-cog',
  'dns-whois': 'lucide:user-round-search',
  'dnssec-check': 'lucide:shield-ban',
  'dns-ptr': 'lucide:corner-down-left',
  'mail-domain-check': 'lucide:check',
  'websocket-test': 'lucide:plug',
  'mime-lookup': 'lucide:file-question',
  'http-status': 'lucide:activity',
  'common-ports': 'lucide:plug-zap',
  'ua-header-parse': 'lucide:app-window',
  'ua-header-gen': 'lucide:clipboard-list',

  // ── 文档 / Documents ──
  'markdown-preview': 'lucide:book-open',
  'eml-parser': 'lucide:mail',
  'markdown-convert': 'lucide:notebook-pen',
}

/** 取工具图标名；未登记时回落到调用方给出的分类图标。 */
export function toolIcon(slug: string, fallback: IconName = 'lucide:file-text'): IconName {
  return TOOL_ICONS[slug] ?? fallback
}
