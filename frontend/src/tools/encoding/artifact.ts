/**
 * 编码类工具的**下载产物**规则（共享核心）。
 *
 * 两条硬规则：
 *
 * 1. 输出编码决定下载文件名与 MIME：`utf8` → `decoded.txt`、
 *    `hex` → `decoded.hex`、`base64` / `base64url` → `decoded.b64`，
 *    文本类 MIME 统一为 `text/plain;charset=utf-8`。
 * 2. 结果不是合法 UTF-8 时**一律按原始字节落盘**：
 *    `decoded.bin` + `application/octet-stream`。
 *    文本视图可以照常展示（非法字节被替换为 U+FFFD），
 *    但下载必须走 base64 通道，否则 `String(decoded)` 会把字节
 *    永久替换成 U+FFFD，造成数据损坏。
 *
 * 本模块只做纯函数，不依赖 Vue，也不发请求。
 */

/** 输出编码。 */
export type OutputEncoding = 'utf8' | 'hex' | 'base64' | 'base64url'

/** 下载产物。 */
export interface DownloadArtifact {
  /** 下载文件名。 */
  filename: string
  /** 下载内容的 MIME 类型。 */
  mime: string
}

/** 下载载荷：文本视图内容 + 下载内容。 */
export interface DownloadPayload {
  /** 文本视图内容；非法字节已被替换为 U+FFFD。 */
  content: string
  /** base64 通道内容；二进制结果时是原始字节的 base64。 */
  base64: string
  /** 是否是二进制结果。 */
  binary: boolean
  /** 下载文件名；为空表示**不提供**下载。 */
  filename: string
  /** 下载内容的 MIME 类型；为空表示**不提供**下载。 */
  mime: string
}

/** 文本类产物的 MIME。 */
const TEXT_MIME = 'text/plain;charset=utf-8'

/** 二进制产物的 MIME。 */
const BINARY_MIME = 'application/octet-stream'

/** 输出编码 → 下载产物。 */
const ARTIFACTS: Record<OutputEncoding, DownloadArtifact> = {
  utf8: { filename: 'decoded.txt', mime: TEXT_MIME },
  hex: { filename: 'decoded.hex', mime: TEXT_MIME },
  base64: { filename: 'decoded.b64', mime: TEXT_MIME },
  base64url: { filename: 'decoded.b64', mime: TEXT_MIME },
}

/** 二进制结果（原始字节）的下载产物。 */
export const BINARY_ARTIFACT: DownloadArtifact = {
  filename: 'decoded.bin',
  mime: BINARY_MIME,
}

/** 归一化输出编码；未登记的值按 `utf8` 处理。 */
export function normalizeOutputEncoding(encoding: string | undefined | null): OutputEncoding {
  switch (encoding) {
    case 'utf8':
    case 'hex':
    case 'base64':
    case 'base64url':
      return encoding
    default:
      return 'utf8'
  }
}

/**
 * 输出编码 → 下载产物。
 *
 * `binary` 为真时忽略输出编码，一律返回二进制产物。
 */
export function downloadArtifact(encoding: string, binary = false): DownloadArtifact {
  if (binary) {
    return { ...BINARY_ARTIFACT }
  }
  return { ...ARTIFACTS[normalizeOutputEncoding(encoding)] }
}

/**
 * 判断文本能否**无损地**按 UTF-8 编码。
 *
 * JS 字符串是 UTF-16，落单的代理项（如 `\uD800`）按 UTF-8 编码时
 * 会被替换成 U+FFFD —— 那就是数据损坏，因此判否；
 * 完整的代理对（如 `😀`）能正常编码成四字节序列，判是。
 *
 * 注意：非法字节被替换成的 U+FFFD 本身**是**合法字符，
 * 判断「原始字节是不是合法 UTF-8」由后端的 `binary` 字段回答。
 */
export function isValidUtf8(text: string): boolean {
  for (let index = 0; index < text.length; index += 1) {
    const code = text.charCodeAt(index)
    if (code >= 0xd800 && code <= 0xdbff) {
      // 高代理项必须紧跟一个低代理项。
      const next = index + 1 < text.length ? text.charCodeAt(index + 1) : 0
      if (next < 0xdc00 || next > 0xdfff) {
        return false
      }
      index += 1
      continue
    }
    if (code >= 0xdc00 && code <= 0xdfff) {
      // 落单低代理项。
      return false
    }
  }
  return true
}

/**
 * 结果是否应按原始字节下载。
 *
 * 后端的 `binary` 是权威判定；本地再校验一次文本，
 * 避免任何一路把非法字节当成文本存盘。
 */
export function isBinaryOutput(output: string, binary?: boolean): boolean {
  if (binary === true) {
    return true
  }
  return !isValidUtf8(output)
}

/**
 * 由响应拼出下载载荷。
 *
 * 二进制结果走 base64 通道（`binaryBase64`），文本结果直接落盘；
 * 二进制结果但缺少 `binaryBase64` 时**不提供**下载，
 * 宁可没有文件，也不写出一个被替换过的坏文件。
 */
export function buildDownloadPayload(
  output: string,
  encoding: string,
  binary = false,
  binaryBase64 = '',
): DownloadPayload {
  const isBinary = isBinaryOutput(output, binary)
  if (!isBinary) {
    const artifact = downloadArtifact(encoding, false)
    return {
      content: output,
      base64: '',
      binary: false,
      filename: artifact.filename,
      mime: artifact.mime,
    }
  }
  if (binaryBase64 === '') {
    return { content: output, base64: '', binary: true, filename: '', mime: '' }
  }
  const artifact = downloadArtifact(encoding, true)
  return {
    content: output,
    base64: binaryBase64,
    binary: true,
    filename: artifact.filename,
    mime: artifact.mime,
  }
}
