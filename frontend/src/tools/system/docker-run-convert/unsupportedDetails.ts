/**
 * 「不支持项」清单的纯函数。
 *
 * 后端把每个未转换的项拆成 `{item, kind, reason, suggestion}`：
 *
 * - `item`：项名（命令行参数名或 Compose 键路径），**不含取值**；
 * - `kind`：类别（`flag` / `key`）；
 * - `reason` / `suggestion`：**稳定码**，文案由前端按语言组装。
 *
 * 因此这个模块只做三件事：**码 → 文案** 的映射、响应形状的校验、
 * 以及表格行的拼装；不含 Vue 依赖，便于单测覆盖。
 */
import type { DataTableRow } from '@/components/tool/DataTable.vue'

/** 未支持项的类别。 */
export type UnsupportedKind = 'flag' | 'key'

/** 一条未支持项。 */
export interface UnsupportedDetail {
  /** 项名：命令行参数名（如 `--env-file`）或 Compose 键路径（如 `web.depends_on`）。 */
  item: string
  /** 类别：`flag`（命令行参数）或 `key`（镜像 / 配置项键）。 */
  kind: UnsupportedKind
  /** 原因稳定码。 */
  reason: string
  /** 建议稳定码。 */
  suggestion: string
}

/** 翻译函数：由调用方注入，便于单测。 */
export type Translate = (key: string) => string

/** 全部合法类别。 */
export const UNSUPPORTED_KINDS: readonly UnsupportedKind[] = ['flag', 'key']

/** 类别 → i18n 键。 */
export const KIND_I18N_KEYS: Record<UnsupportedKind, string> = {
  flag: 'tools.docker-run-convert.results.unsupported.kinds.flag',
  key: 'tools.docker-run-convert.results.unsupported.kinds.key',
}

/** 原因稳定码 → i18n 键。 */
export const REASON_I18N_KEYS: Record<string, string> = {
  no_compose_equivalent: 'tools.docker-run-convert.results.unsupported.reasons.noComposeEquivalent',
  unknown_flag: 'tools.docker-run-convert.results.unsupported.reasons.unknownFlag',
  no_run_equivalent: 'tools.docker-run-convert.results.unsupported.reasons.noRunEquivalent',
  multiple_networks: 'tools.docker-run-convert.results.unsupported.reasons.multipleNetworks',
}

/** 建议稳定码 → i18n 键。 */
export const SUGGESTION_I18N_KEYS: Record<string, string> = {
  manual_compose: 'tools.docker-run-convert.results.unsupported.suggestions.manualCompose',
  manual_run: 'tools.docker-run-convert.results.unsupported.suggestions.manualRun',
  check_flag: 'tools.docker-run-convert.results.unsupported.suggestions.checkFlag',
  split_services: 'tools.docker-run-convert.results.unsupported.suggestions.splitServices',
}

/** 类别文案；未知类别回落为原始码。 */
export function kindText(kind: string, translate: Translate): string {
  const key = KIND_I18N_KEYS[kind as UnsupportedKind]
  return key ? translate(key) : kind
}

/** 原因文案；未知原因码回落为原始码（便于定位新码）。 */
export function reasonText(reason: string, translate: Translate): string {
  const key = REASON_I18N_KEYS[reason]
  return key ? translate(key) : reason
}

/** 建议文案；未知建议码回落为原始码。 */
export function suggestionText(suggestion: string, translate: Translate): string {
  const key = SUGGESTION_I18N_KEYS[suggestion]
  return key ? translate(key) : suggestion
}

/**
 * 解析后端返回的逐项说明。
 *
 * 形状不合法的条目（缺项名、类别不是 `flag` / `key`）一律丢弃：
 * 清单宁可少几条，也不能渲染出空行或半截内容。
 */
export function parseUnsupportedDetails(value: unknown): UnsupportedDetail[] {
  if (!Array.isArray(value)) {
    return []
  }
  const details: UnsupportedDetail[] = []
  for (const entry of value) {
    if (!entry || typeof entry !== 'object') {
      continue
    }
    const record = entry as Record<string, unknown>
    const item = typeof record.item === 'string' ? record.item.trim() : ''
    const kind = typeof record.kind === 'string' ? record.kind : ''
    const reason = typeof record.reason === 'string' ? record.reason : ''
    const suggestion = typeof record.suggestion === 'string' ? record.suggestion : ''
    if (item === '' || !UNSUPPORTED_KINDS.includes(kind as UnsupportedKind)) {
      continue
    }
    details.push({ item, kind: kind as UnsupportedKind, reason, suggestion })
  }
  return details
}

/**
 * 从错误参数里取逐项说明。
 *
 * 严格模式失败时清单随错误参数下发（`unsupportedDetails`），
 * 这样界面在错误态也能展示清单，而不是只看到一个笼统错误。
 */
export function detailsFromErrorParams(params: unknown): UnsupportedDetail[] {
  if (!params || typeof params !== 'object') {
    return []
  }
  return parseUnsupportedDetails((params as Record<string, unknown>).unsupportedDetails)
}

/** 把逐项说明拼成表格行（项 / 类别 / 原因 / 建议）。 */
export function unsupportedDetailRows(
  details: readonly UnsupportedDetail[],
  translate: Translate,
): DataTableRow[] {
  return details.map((detail, index) => ({
    key: `${detail.kind}-${detail.item}-${index}`,
    cells: {
      item: detail.item,
      kind: kindText(detail.kind, translate),
      reason: reasonText(detail.reason, translate),
      suggestion: suggestionText(detail.suggestion, translate),
    },
  }))
}
