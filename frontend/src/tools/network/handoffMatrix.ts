/**
 * 域名诊断工具之间的**推荐矩阵**与交接字段筛选（纯函数模块）。
 *
 * - `HANDOFF_TARGETS`：来源工具 → 推荐的目标工具（见 `docs/v0.13.0.md` §4.13）；
 * - `handoffCandidates()`：把矩阵、白名单与当前结果拼成「可交接的候选」，
 *   **只对白名单里的目标**发起交接，且丢掉空字段。
 *
 * 界面只负责渲染候选与确认跳转，判定逻辑全在这里，便于单测。
 */
import { HANDOFF_FIELD_WHITELIST } from '@/tools/handoff'

/**
 * 推荐矩阵：来源工具 slug → 推荐的目标工具 slug（顺序即展示顺序）。
 *
 * `dns-servers` 不在 `docs/v0.13.0.md` §4.13 的推荐矩阵里，
 * 但它的「实测」原本走 URL 传参跳 DNS 查询；E12 把这条路径迁到交接模块，
 * 因此这里补上唯一的一个目标。
 */
export const HANDOFF_TARGETS: Record<string, readonly string[]> = {
  'dns-lookup': ['dns-ptr', 'dns-whois', 'dnssec-check', 'domain-verify', 'ssl-check'],
  'dns-ptr': ['dns-whois', 'dns-lookup'],
  'dns-whois': ['dns-lookup', 'dnssec-check'],
  'dnssec-check': ['dns-lookup'],
  'domain-verify': ['dns-lookup', 'dns-whois'],
  'ssl-check': ['cert-chain-parse'],
  'dns-servers': ['dns-lookup'],
}

/** 当前结果里可用于交接的素材。 */
export interface HandoffContext {
  /** 被查询的域名。 */
  host?: string
  /** 查询的记录类型。 */
  type?: string
  /** 解析出的地址（A / AAAA）。 */
  address?: string
  /** 记录值。 */
  value?: string
  /** 端口。 */
  port?: string
  /** DNS 服务器协议（udp / tcp / dot / doh）。 */
  proto?: string
  /** DNS 服务器地址。 */
  addr?: string
  /** PEM 证书文本。 */
  pem?: string
}

/** 一个可交接的候选。 */
export interface HandoffCandidate {
  /** 目标工具 slug。 */
  target: string
  /** 交接字段（已按白名单裁剪，且不含空值）。 */
  fields: Record<string, string>
}

/** 取来源工具推荐的目标列表。 */
export function handoffTargets(source: string): readonly string[] {
  return HANDOFF_TARGETS[source] ?? []
}

/**
 * 按白名单裁剪字段。
 *
 * 未登记的字段一律丢弃；空串与未定义的值同样丢弃。
 */
export function pickHandoffFields(
  target: string,
  fields: Record<string, string | undefined>,
): Record<string, string> {
  const allowed = HANDOFF_FIELD_WHITELIST[target] ?? []
  const picked: Record<string, string> = {}
  for (const key of allowed) {
    const raw = fields[key]
    if (raw === undefined || raw === null) {
      continue
    }
    const text = raw.trim()
    if (text === '') {
      continue
    }
    picked[key] = text
  }
  return picked
}

/**
 * 按目标工具组装交接字段。
 *
 * 每个目标只取自己白名单里、且语义对得上的字段：
 * 例如「PTR 查询」要的是域名与 IP，「域名记录校验」要的是域名、类型与期望值。
 */
export function handoffFieldsFor(target: string, context: HandoffContext): Record<string, string> {
  const candidates: Record<string, Record<string, string | undefined>> = {
    'dns-lookup': {
      host: context.host,
      type: context.type,
      proto: context.proto,
      addr: context.addr,
    },
    'dns-ptr': {
      domain: context.host,
      ip: context.address,
    },
    'dns-whois': {
      domain: context.host,
      ip: context.address,
    },
    'dnssec-check': {
      domain: context.host,
    },
    'domain-verify': {
      domain: context.host,
      type: context.type,
      expected: context.value,
    },
    'ssl-check': {
      host: context.host,
      port: context.port,
    },
    'cert-chain-parse': {
      pem: context.pem,
    },
  }
  return pickHandoffFields(target, candidates[target] ?? {})
}

/**
 * 判断一段文本是不是 IPv4 地址。
 *
 * 只用于**界面上的素材分类**（要不要把查询目标当域名交接），
 * 不是安全判据：真正的地址合法性由后端校验。
 */
export function looksLikeIPv4(text: string): boolean {
  const parts = text.trim().split('.')
  if (parts.length !== 4) {
    return false
  }
  return parts.every((part) => /^\d{1,3}$/.test(part) && Number(part) <= 255)
}

/**
 * 生成交接候选。
 *
 * 只保留**白名单里有字段**且**字段非空**的目标：
 * 没有可交接内容的推荐目标直接不出现，免得给用户一个空跳转。
 */
export function handoffCandidates(source: string, context: HandoffContext): HandoffCandidate[] {
  const out: HandoffCandidate[] = []
  for (const target of handoffTargets(source)) {
    const fields = handoffFieldsFor(target, context)
    if (Object.keys(fields).length === 0) {
      continue
    }
    out.push({ target, fields })
  }
  return out
}

/** 交接字段标签的词条键。 */
export function handoffFieldLabelKey(source: string, field: string): string {
  return `tools.${source}.nextStep.fields.${field}`
}

/** 交接推荐原因的词条键。 */
export function handoffReasonKey(source: string, target: string): string {
  return `tools.${source}.nextStep.reasons.${target}`
}
