/**
 * base64 工具的下载产物与支持说明（纯函数）。
 *
 * 只做「响应 → 下载载荷 / 逐条说明」的映射，不依赖 Vue：
 * 便于在 vitest 里独立覆盖，也避免工具页里散落判定逻辑。
 */
import {
  buildDownloadPayload,
  type DownloadPayload,
  type OutputEncoding,
} from '@/tools/encoding/artifact'
import {
  buildSupportNotes,
  type SupportReport,
  type Translate,
} from '@/tools/encoding/support'

/** base64 工具的响应。 */
export interface Base64Result {
  /** 产物文本。 */
  output: string
  /** 产物的输出编码。 */
  encoding: string
  /** 结果是否为原始字节（非合法 UTF-8）。 */
  binary?: boolean
  /** 原始字节的 base64；仅二进制结果给出。 */
  binaryBase64?: string
  /** 逐项支持说明。 */
  support?: SupportReport
}

/** 解码支持的输出编码。 */
export const BASE64_OUTPUT_ENCODINGS: readonly OutputEncoding[] = [
  'utf8',
  'hex',
  'base64',
  'base64url',
]

/** 操作名 → i18n 键后缀。 */
const OPERATION_KEYS: Record<string, string> = {
  encode: 'encode',
  decode: 'decode',
  convert: 'convert',
}

/**
 * 由响应拼出下载载荷。
 *
 * 二进制结果走 base64 通道，下载的是**原始字节**；
 * 文本结果按输出编码决定文件名与 MIME。
 */
export function base64DownloadPayload(result: Base64Result | undefined | null): DownloadPayload {
  if (!result) {
    return { content: '', base64: '', binary: false, filename: '', mime: '' }
  }
  const payload = buildDownloadPayload(
    result.output ?? '',
    result.encoding ?? '',
    result.binary,
    result.binaryBase64,
  )
  if (payload.filename === 'decoded.b64') {
    payload.filename = 'result.b64'
  }
  return payload
}

/** 逐项支持说明：当前选项哪些可用、哪些不可用、为什么。 */
export function base64SupportNotes(
  report: SupportReport | undefined | null,
  translate: Translate,
): string[] {
  return buildSupportNotes(report, translate, 'tools.base64', (value) => {
    const key = OPERATION_KEYS[value]
    return key ? translate(`tools.base64.options.operation.${key}`) : value
  })
}
