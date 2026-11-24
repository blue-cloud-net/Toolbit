/**
 * 证书链**连接判定**与**主机名校验**的展示映射。
 *
 * 后端只给稳定码（`name+signature`、`signature_invalid`、`notChecked`…），
 * 前端需要把它们翻译成「词条键 + 语义级别」。
 * 本模块是**纯函数**：同样的输入永远得到同样的输出，不依赖组件状态，便于单测。
 *
 * 只放**码**与**词条键**，文案由前端词条按当前语言渲染，
 * 因此本模块不含任何语言相关文本。
 */

import type { CertLevel } from '@/tools/certificates/certDetail'

/** 连接判定的三态结论。 */
export type LinkState = 'verified' | 'failed' | 'notChecked'

/**
 * 连接判定依据 → 词条键后缀。
 *
 * 依据由后端给出：名字与签名都成立是 `name+signature`，
 * 只有名字成立是 `name`，只有签名成立是 `signature`，都不成立是 `none`。
 */
export function linkBasisKey(basis: string): string {
  switch (basis) {
    case 'name+signature':
      return 'name_signature'
    case 'name':
      return 'name'
    case 'signature':
      return 'signature'
    default:
      return 'none'
  }
}

/**
 * 连接判定未通过的原因 → 词条键后缀。
 *
 * `name_mismatch` 表示签发者与上一级主体对不上，
 * `signature_invalid` 表示签名无法用上一级公钥验证。
 */
export function linkVerifyReasonKey(reason: string): string {
  switch (reason) {
    case 'name_mismatch':
      return 'name_mismatch'
    case 'signature_invalid':
      return 'signature_invalid'
    default:
      return 'none'
  }
}

/**
 * 连接判定的三态结论。
 *
 * `linkBasis` 为空表示**没有可判定的连接**（链上只有一张证书），
 * 此时是「未检测」而不是「不通过」——两者在界面上必须区分开。
 */
export function linkState(linkBasis: string, linkVerified: boolean): LinkState {
  if (!linkBasis) {
    return 'notChecked'
  }
  return linkVerified ? 'verified' : 'failed'
}

/** 三态结论 → 语义级别。 */
export function linkStateLevel(state: LinkState): CertLevel {
  switch (state) {
    case 'verified':
      return 'success'
    case 'failed':
      return 'danger'
    default:
      return 'muted'
  }
}

/** 主机名结论 → 词条键后缀。 */
export function hostnameStatusKey(status: string): string {
  switch (status) {
    case 'match':
      return 'match'
    case 'mismatch':
      return 'mismatch'
    case 'notChecked':
      return 'notChecked'
    default:
      return 'unknown'
  }
}

/** 主机名结论 → 语义级别；`notChecked` 是中性色，不算错误。 */
export function hostnameStatusLevel(status: string): CertLevel {
  switch (status) {
    case 'match':
      return 'success'
    case 'mismatch':
      return 'danger'
    default:
      return 'muted'
  }
}

/** 主机名错误码 → 词条键后缀。 */
export function hostnameErrorKey(code: string): string {
  switch (code) {
    case 'hostnameMismatch':
      return 'hostnameMismatch'
    case 'invalidCertificate':
      return 'invalidCertificate'
    default:
      return 'hostnameUnknown'
  }
}
