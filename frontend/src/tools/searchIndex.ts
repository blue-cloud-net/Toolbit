/**
 * 工具搜索索引。
 *
 * 首页搜索、命令面板与侧栏共用**同一套**匹配规则：
 *
 *   - 命中字段：中文名、英文名、slug、中文描述、英文描述、任务关键词；
 *   - 多词分词：查询按空白拆成若干词，**全部**命中才算匹配
 *     （「证书 过期」应命中「证书有效期检查」）；
 *   - 命中解释：结果里说明命中的是哪个字段，便于用户判断。
 *
 * 为什么要有「任务关键词」：
 * 不知道工具名的用户会用**任务词**搜索（「证书还有多久过期」「去重行」
 * 「URL 参数」）。名称匹配不到时，描述与关键词能把工具带出来。
 */
import { toolDescription, toolNames } from '@/tools/meta'

/** 命中来源。 */
export type SearchField = 'name' | 'slug' | 'description' | 'keyword'

/** 一条搜索结果。 */
export interface SearchHit {
  /** 工具 slug。 */
  slug: string
  /** 中文名。 */
  name: string
  /** 英文名。 */
  nameEn: string
  /** 中文描述。 */
  description: string
  /** 英文描述。 */
  descriptionEn: string
  /** 命中的字段（按优先级取第一个命中的）。 */
  matched: SearchField
  /** 命中的文本片段（用于解释）。 */
  snippet: string
  /** 排序分值：越小越靠前。 */
  score: number
}

/**
 * 任务关键词表：slug → 任务词（空格分隔）。
 *
 * 这些词是**用户视角的说法**，不是工具名：
 * 「过期」「有效期」「去重」「排序」「URL 参数」「二维码」……
 *
 * 关键词是**补充**而不是替代：名称与描述仍然参与匹配。
 */
const TASK_KEYWORDS: Record<string, string> = {
  'cert-parse': '证书 解析 查看 读取 指纹 有效期 过期 证书还有多久过期',
  'cert-gen': '证书 生成 签发 自签',
  'cert-chain-parse': '证书链 链 解析 中间证书',
  'cert-chain-verify': '证书链 验证 校验 信任链',
  'cert-chain-fetch': '抓取 证书链 服务器 站点 实际使用',
  'cert-chain-repair': '修复 补全 证书链 缺失',
  'csr-gen': 'CSR 生成 签名请求 证书导出 私钥口令 SAN',
  'csr-parse': 'CSR 解析 查看',
  'csr-check': 'CSR 体检 检查 合规 SAN 密钥用途 自签名',
  'crl-gen': '吊销列表 CRL 生成',
  'crl-parse': 'CRL 吊销列表 解析',
  'revocation-check': '吊销 状态 查询 是否吊销',
  'ocsp-request': 'OCSP 请求 证书状态 在线查询',
  'ocsp-response': 'OCSP 响应 解析 状态',
  'pfx-pack': 'PKCS12 PFX 打包 导出 容器',
  'pfx-parse': 'PKCS12 PFX 解析 容器',
  'pfx-change-password': 'PKCS12 PFX 改口令 换密码',
  'p7b-pack': 'P7B 打包 导出 签名容器',
  'p7b-extract': 'P7B 提取 解包 签名',
  'caa-gen': 'CAA 域名 授权 记录',
  'ct-search': 'CT 证书透明度 日志 历史证书',
  'domain-verify': '域名 验证 所有权 TXT CNAME',
  'asn1-view': 'ASN.1 DER 解析 查看 结构',
  'pem-der': 'PEM DER 转换 编码 格式',
  'oid-lookup': 'OID 查询 编号 标识',
  'key-convert': '密钥 转换 格式 私钥 公钥',
  'key-parse': '密钥 解析 查看 信息',
  'key-match': '密钥 配对 匹配 公私钥',
  'key-ops': '密钥 运算 导出 转换',
  'keygen': '密钥 生成 密钥对',
  'ssh-keygen': 'SSH 密钥 生成 公钥 私钥',
  'secret-gen': '密码 生成 随机 强密码 口令 短语 passphrase 密钥 令牌 secret 随机数 nonce',
  'password-policy': '密码 策略 强度 复杂度 合规',
  'password-strength': '密码 强度 抗猜测 弱口令 破解 熵 字典 键盘 序列',
  'basic-auth': 'Basic 认证 授权头 Authorization 凭据 用户名 口令',
  'secret-scan': '密钥 泄露 扫描 凭据 检查 .env 配置 私钥 令牌',
  'hash-calc': '哈希 摘要 校验 MD5 SHA SM3 指纹',
  'hmac-gen': 'HMAC 消息认证码 签名',
  'signature': '签名 验签 数字签名',
  'asymmetric-crypt': '非对称 加解密 公钥 私钥 RSA SM2',
  'symmetric-crypt': '对称 加解密 AES SM4 密钥',
  'ecdh': '密钥协商 共享密钥 ECDH 派生',
  'sm4-file-crypt': '文件 加密 大文件 分块',
  'totp': '动态口令 验证码 2FA 双因素',
  'jwk-xml-convert': 'JWK 转换 密钥集',
  'json-to-types': '类型 定义 TS Go Rust Java 结构',
  'json-schema-validate': 'JSON Schema 校验 验证 模式 约束',
  'csv-convert': 'CSV 表格 转换 JSON',
  'json-format': 'JSON 格式化 美化 压缩 校验',
  'yaml-format': 'YAML 格式化 美化 压缩 校验',
  'toml-format': 'TOML 格式化 美化 压缩',
  'xml-format': 'XML 格式化 美化 压缩',
  'html-format': 'HTML 格式化 美化 压缩',
  'sql-format': 'SQL 格式化 美化 大小写',
  'js-format': 'JavaScript 格式化 美化 JS',
  'format-convert': '格式 转换 互转 JSON YAML TOML XML',
  'text-diff': '差异 对比 比较 diff 变更',
  'text-stats': '统计 计数 行数 字数',
  'text-convert': '文本 转换 编码 大小写',
  'regex-build': '正则 生成 构造',
  'regex-tester': '正则 测试 匹配',
  'regex-validate': '正则 校验 语法',
  'encoding-convert': '编码 转换 字符集 GBK',
  'idn-convert': '国际化域名 IDN Punycode 转换 中文域名 编码',
  'base64': 'Base64 编码 解码',
  'gzip-deflate': 'gzip 压缩 解压 归档',
  'url-codec': 'URL 编码 解码 参数 转义 URL参数',
  'html-escape': 'HTML 转义 反转义 实体',
  'number-base': '进制 转换 二进制 八进制 十六进制',
  'jwt-codec': 'JWT 令牌 解析 签名 校验',
  'uuid-gen': 'UUID 标识 生成',
  'id-generator': 'ID 雪花 ULID NanoID 生成',
  'id-validator': '身份证 校验 号码 手机号 统一社会信用代码',
  'qr-code': '二维码 生成 识别',
  'date-calc': '日期 计算 加减 差 天数 工作日',
  'timestamp': '时间戳 转换 Unix 时间',
  'time-format': '时间 格式化 时区',
  'cidr-calc': 'CIDR 网段 IP 计算 展开',
  'dns-lookup': 'DNS 查询 解析 记录',
  'dns-whois': 'WHOIS 域名 注册信息 查询',
  'dnssec-check': 'DNSSEC 签名 验证 部署 检查',
  'dns-ptr': 'PTR 反向解析 IP 查询',
  'dns-servers': 'DNS 服务器 解析 公共',
  'ssl-check': 'SSL TLS 证书 握手 检查 扫描',
  'http-status': 'HTTP 状态码 查询',
  'mime-lookup': 'MIME 类型 扩展名 查询',
  'ua-header-gen': 'User-Agent UA 生成',
  'ua-header-parse': 'User-Agent UA 解析',
  'nginx-config': 'nginx 配置 生成',
  'docker-compose-gen': 'Compose Docker 生成 配置',
  'docker-run-convert': 'Docker run 命令 转换',
  'firewall-rules': '防火墙 规则 UFW 生成',
  'chmod-calc': '权限 chmod 计算',
  'crontab-generator': 'Cron 定时 表达式 生成',
  'data-mask': '脱敏 遮蔽 隐藏 敏感',
  'file-analyze': '文件 分析 魔数 类型 识别',
  'archive-inspect': '压缩包 归档 检视 ZIP TAR',
  'mock-data': '模拟数据 生成 测试',
  'color-convert': '颜色 转换 HEX RGB HSL',
  'protobuf-decoder': 'Protobuf 解码 反序列化',
  'protobuf-encoder': 'Protobuf 编码 序列化',
  'markdown-convert': 'Markdown 转换 HTML',
  'markdown-preview': 'Markdown 预览 渲染',
  'eml-parser': '邮件 EML 解析',
  'common-ports': '端口 查询 常用',
  'country-code': '国家代码 国旗 区号',
  'cn-regions': '行政区划 省份 查询',
  'exit-code': '退出码 查询 含义',
  'websocket-test': 'WebSocket 测试 连接',
  'mail-domain-check': '邮件 域名 SPF DKIM DMARC MX 策略 发信 检查',
}

/** 搜索索引条目。 */
interface IndexEntry {
  slug: string
  name: string
  nameEn: string
  description: string
  descriptionEn: string
  keywords: string
}

/** 构建搜索索引。 */
export function buildSearchIndex(slugs: string[]): IndexEntry[] {
  return slugs.map((slug) => {
    const names = toolNames(slug)
    return {
      slug,
      name: names.zh,
      nameEn: names.en,
      description: toolDescription(slug, 'zh-CN'),
      descriptionEn: toolDescription(slug, 'en-US'),
      keywords: TASK_KEYWORDS[slug] ?? '',
    }
  })
}

/** 归一化：转小写并去掉多余空白。 */
function normalize(text: string): string {
  return text.trim().toLowerCase()
}

/**
 * 按查询词打分。
 *
 * 分值越小越靠前；返回 -1 表示不匹配。
 */
export function scoreEntry(entry: IndexEntry, tokens: string[]): { score: number; matched: SearchField; snippet: string } | null {
  const fields: { field: SearchField; text: string; weight: number }[] = [
    { field: 'name', text: normalize(entry.name + ' ' + entry.nameEn), weight: 0 },
    { field: 'slug', text: normalize(entry.slug), weight: 1 },
    { field: 'description', text: normalize(entry.description + ' ' + entry.descriptionEn), weight: 2 },
    { field: 'keyword', text: normalize(entry.keywords), weight: 3 },
  ]

  let best = Number.POSITIVE_INFINITY
  let bestField: SearchField = 'name'
  let bestSnippet = ''

  for (const token of tokens) {
    // **所有**词都必须命中（多词分词）。
    let tokenBest = Number.POSITIVE_INFINITY
    let tokenField: SearchField = 'name'
    let tokenSnippet = ''
    for (const { field, text, weight } of fields) {
      if (text.includes(token)) {
        if (weight < tokenBest) {
          tokenBest = weight
          tokenField = field
          tokenSnippet = token
        }
      }
    }
    if (tokenBest === Number.POSITIVE_INFINITY) {
      return null
    }
    if (tokenBest < best) {
      best = tokenBest
      bestField = tokenField
      bestSnippet = tokenSnippet
    }
  }

  return { score: best, matched: bestField, snippet: bestSnippet }
}

/** 把查询拆成词。 */
export function tokenize(query: string): string[] {
  return normalize(query)
    .split(/\s+/)
    .filter((token) => token !== '')
}

/**
 * 在索引里搜索。
 *
 * 返回按分值升序排列的结果；分值相同时按 slug 升序，保证顺序稳定。
 */
export function searchIndex(index: IndexEntry[], query: string): SearchHit[] {
  const tokens = tokenize(query)
  if (tokens.length === 0) {
    return []
  }
  const hits: SearchHit[] = []
  for (const entry of index) {
    const scored = scoreEntry(entry, tokens)
    if (!scored) {
      continue
    }
    hits.push({
      slug: entry.slug,
      name: entry.name,
      nameEn: entry.nameEn,
      description: entry.description,
      descriptionEn: entry.descriptionEn,
      matched: scored.matched,
      snippet: scored.snippet,
      score: scored.score,
    })
  }
  hits.sort((a, b) => (a.score !== b.score ? a.score - b.score : a.slug.localeCompare(b.slug)))
  return hits
}
