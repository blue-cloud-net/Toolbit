/**
 * 受限 JSONPath 的前端预检。
 *
 * 后端 `json-format` 只接受**定位**够用的子集：
 * `$`、`.name`、`['name']`、`[n]`、`[*]`。
 * 过滤器、递归下降、脚本表达式依赖具体实现且各语言方言不一致，
 * 一律拒绝——这里做**同样的**预检，让用户在发请求前就看到问题。
 *
 * **判定以后端为准**：本模块只做语法形态检查，不解析 JSON，
 * 也不判断路径是否命中；网络失败或后端升级时，仍以响应为准。
 */

/** 预检不通过的原因。 */
export type JsonPathReason =
  | 'empty'
  | 'prefix'
  | 'recursive'
  | 'wildcardMember'
  | 'filterOrScript'
  | 'bracket'
  | 'segment'

/** 预检结果。 */
export interface JsonPathCheck {
  /** 形态是否可用。 */
  ok: boolean
  /** 不通过时的原因；通过时为 `undefined`。 */
  reason?: JsonPathReason
}

/** 判断字符是否是「`.name` 形式可用」的键字符。 */
function isBareNameChar(ch: string): boolean {
  return ch !== ' ' && ch !== '\t' && ch !== '\r' && ch !== '\n' && ch !== '"' && ch !== "'" && ch !== '[' && ch !== ']'
}

/** 判断字符是否是阿拉伯数字。 */
function isDigit(ch: string | undefined): boolean {
  return ch !== undefined && ch >= '0' && ch <= '9'
}

/**
 * 检查受限 JSONPath 的形态。
 *
 * @param path 用户填写的路径
 * @returns 形态是否可用；不通过时给出稳定原因标记（不含用户输入）
 */
export function validateJsonPath(path: string): JsonPathCheck {
  if (path === '') {
    return { ok: false, reason: 'empty' }
  }
  if (!path.startsWith('$')) {
    return { ok: false, reason: 'prefix' }
  }

  let index = 1
  while (index < path.length) {
    const ch = path[index]

    if (ch === '.') {
      index += 1
      if (path[index] === '.') {
        return { ok: false, reason: 'recursive' }
      }
      const start = index
      while (index < path.length && path[index] !== '.' && path[index] !== '[') {
        index += 1
      }
      const name = path.slice(start, index)
      if (name === '') {
        return { ok: false, reason: 'segment' }
      }
      if (name === '*') {
        return { ok: false, reason: 'wildcardMember' }
      }
      for (const nameChar of name) {
        if (!isBareNameChar(nameChar)) {
          return { ok: false, reason: 'segment' }
        }
      }
      continue
    }

    if (ch !== '[') {
      return { ok: false, reason: 'segment' }
    }

    index += 1
    if (index >= path.length) {
      return { ok: false, reason: 'bracket' }
    }
    const inner = path[index]

    if (inner === '*') {
      index += 1
      if (path[index] !== ']') {
        return { ok: false, reason: 'bracket' }
      }
      index += 1
      continue
    }

    if (inner === '?' || inner === '(') {
      return { ok: false, reason: 'filterOrScript' }
    }

    if (inner === "'" || inner === '"') {
      const quote = inner
      index += 1
      let closed = false
      while (index < path.length) {
        if (path[index] === '\\') {
          index += 2
          continue
        }
        if (path[index] === quote) {
          closed = true
          index += 1
          break
        }
        index += 1
      }
      if (!closed || path[index] !== ']') {
        return { ok: false, reason: 'bracket' }
      }
      index += 1
      continue
    }

    if (isDigit(inner)) {
      while (index < path.length && isDigit(path[index])) {
        index += 1
      }
      if (path[index] !== ']') {
        return { ok: false, reason: 'bracket' }
      }
      index += 1
      continue
    }

    return { ok: false, reason: 'bracket' }
  }

  return { ok: true }
}
