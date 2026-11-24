/**
 * 格式转换的信息丢失模型。
 *
 * 后端只给**稳定码**（`kind` / `detail`），文案由前端按当前语言组装：
 * 切换语言时丢失说明要跟着换，后端不该也不能给中文。
 */

/** 一次信息丢失。 */
export interface FormatLoss {
  /** 丢失发生的位置（点号路径）。 */
  path: string
  /** 丢失的种类（稳定码）。 */
  kind: string
  /** 补充说明（稳定码）。 */
  detail: string
}

/** 已知的丢失种类。 */
export const LOSS_KINDS = ['xmlAttributes', 'mixedContent', 'nullDropped'] as const

/** 已知的丢失说明。 */
export const LOSS_DETAILS = [
  'attributesDropped',
  'textMergedWithChildren',
  'nullRenderedAsEmpty',
] as const

/** 丢失种类的词条键前缀。 */
const KIND_PREFIX = 'tools.format-convert.results.lossKinds.'

/** 丢失说明的词条键前缀。 */
const DETAIL_PREFIX = 'tools.format-convert.results.lossDetails.'

/**
 * 判断丢失种类是否已知。
 *
 * 未知种类要**原样显示**：后端新增种类而前端词条还没跟上时，
 * 直接显示码比显示空白更可用。
 */
export function isKnownLossKind(kind: string): boolean {
  return (LOSS_KINDS as readonly string[]).includes(kind)
}

/** 判断丢失说明是否已知。 */
export function isKnownLossDetail(detail: string): boolean {
  return (LOSS_DETAILS as readonly string[]).includes(detail)
}

/** 取丢失种类的词条键；未知种类返回空串。 */
export function lossKindKey(kind: string): string {
  return isKnownLossKind(kind) ? `${KIND_PREFIX}${kind}` : ''
}

/** 取丢失说明的词条键；未知说明返回空串。 */
export function lossDetailKey(detail: string): string {
  return isKnownLossDetail(detail) ? `${DETAIL_PREFIX}${detail}` : ''
}

/** 丢失条目的展示顺序：种类固定，路径用于排序。 */
export function compareLosses(left: FormatLoss, right: FormatLoss): number {
  return left.path.localeCompare(right.path)
}
