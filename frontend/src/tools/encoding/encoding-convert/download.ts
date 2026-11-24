/**
 * encoding-convert 工具的下载产物与支持说明（纯函数）。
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

/** encoding-convert 工具的响应。 */
export interface EncodingConvertResult {
  /** 产物文本。 */
  output: string
  /** 产物的输出编码。 */
  encoding: string
  /** 探测到的源字符集。 */
  detected?: string
  /** 结果是否为原始字节（非合法 UTF-8）。 */
  binary?: boolean
  /** 原始字节的 base64；仅二进制结果给出。 */
  binaryBase64?: string
  /** 逐项支持说明。 */
  support?: SupportReport
}

/** 支持的输出编码。 */
export const ENCODING_CONVERT_OUTPUT_ENCODINGS: readonly OutputEncoding[] = [
  'utf8',
  'hex',
  'base64',
  'base64url',
]

/** 字符集取值 → i18n 键后缀（与后端 codecsvc 的字符集枚举一致）。 */
const CHARSET_KEYS: Record<string, string> = {
  'utf-8': 'utf-8',
  'utf-16': 'utf-16',
  'utf-16le': 'utf-16le',
  'utf-16be': 'utf-16be',
  gbk: 'gbk',
  big5: 'big5',
  shift_jis: 'shift_jis',
  'latin-1': 'latin-1',
}

/**
 * 由响应拼出下载载荷。
 *
 * 二进制结果（如转成 GBK 的字节）走 base64 通道，
 * 下载的是**原始字节**；文本结果按输出编码决定文件名与 MIME。
 */
export function encodingConvertDownloadPayload(
  result: EncodingConvertResult | undefined | null,
): DownloadPayload {
  if (!result) {
    return { content: '', base64: '', binary: false, filename: '', mime: '' }
  }
  return buildDownloadPayload(
    result.output ?? '',
    result.encoding ?? '',
    result.binary,
    result.binaryBase64,
  )
}

/** 逐项支持说明：当前源字符集下哪些目标可用、哪些有损、为什么。 */
export function encodingConvertSupportNotes(
  report: SupportReport | undefined | null,
  translate: Translate,
): string[] {
  return buildSupportNotes(report, translate, 'tools.encoding-convert', (value) => {
    const key = CHARSET_KEYS[value]
    return key ? translate(`tools.encoding-convert.options.charset.${key}`) : value
  })
}
