/**
 * base64 工具的下载产物与支持说明：单元测试。
 */
import { describe, expect, it } from 'vitest'

import {
  BASE64_OUTPUT_ENCODINGS,
  base64DownloadPayload,
  base64SupportNotes,
} from '@/tools/encoding/base64/download'
import type { Translate } from '@/tools/encoding/support'

/** 假的翻译函数：查表 + 插值。 */
const translate: Translate = (key, named) => {
  const template = MESSAGES[key] ?? key
  return Object.entries(named ?? {}).reduce(
    (text, [name, value]) => text.replace(`{${name}}`, String(value)),
    template,
  )
}

/** 假的词条表。 */
const MESSAGES: Record<string, string> = {
  'tools.base64.options.operation.decode': '解码',
  'tools.base64.support.items.operation': '操作',
  'tools.base64.support.items.outputEncoding': '输出编码',
  'tools.base64.support.items.targetVariant': '目标变体',
  'tools.base64.support.status.supported': '支持',
  'tools.base64.support.status.unsupported': '不支持',
  'tools.base64.support.reasons.TARGET_VARIANT_CONVERT_ONLY': '仅变体互转可用',
  'tools.base64.support.kinds.option': '选项组合',
  'tools.base64.support.note': '「{label}」取值 {value}：{status}（{reason}）',
  'tools.base64.support.noteNoReason': '「{label}」取值 {value}：{status}',
}
describe('BASE64_OUTPUT_ENCODINGS', () => {
  it('补齐 base64 与 base64url', () => {
    expect(BASE64_OUTPUT_ENCODINGS).toEqual(['utf8', 'hex', 'base64', 'base64url'])
  })
})

describe('base64DownloadPayload', () => {
  it('文本结果下载为 decoded.txt', () => {
    const payload = base64DownloadPayload({ output: 'Hello', encoding: 'utf8' })
    expect(payload.filename).toBe('decoded.txt')
    expect(payload.mime).toBe('text/plain;charset=utf-8')
    expect(payload.base64).toBe('')
    expect(payload.binary).toBe(false)
  })

  it('十六进制结果下载为 decoded.hex', () => {
    const payload = base64DownloadPayload({ output: '48656c6c6f', encoding: 'hex' })
    expect(payload.filename).toBe('decoded.hex')
  })

  it('Base64 结果下载为 decoded.b64', () => {
    const payload = base64DownloadPayload({ output: 'SGVsbG8=', encoding: 'base64' })
    expect(payload.filename).toBe('decoded.b64')
  })

  it('Base64URL 结果下载为 decoded.b64', () => {
    const payload = base64DownloadPayload({ output: 'SGVsbG8=', encoding: 'base64url' })
    expect(payload.filename).toBe('decoded.b64')
  })

  it('二进制结果下载原始字节', () => {
    const payload = base64DownloadPayload({
      output: '\uFFFD',
      encoding: 'utf8',
      binary: true,
      binaryBase64: 'AP8=',
    })
    expect(payload.binary).toBe(true)
    expect(payload.base64).toBe('AP8=')
    expect(payload.filename).toBe('decoded.bin')
    expect(payload.mime).toBe('application/octet-stream')
  })

  it('没有结果时不提供下载', () => {
    const payload = base64DownloadPayload(undefined)
    expect(payload.filename).toBe('')
    expect(payload.mime).toBe('')
    expect(payload.content).toBe('')
  })
})

describe('base64SupportNotes', () => {
  it('逐项列出可用与不可用的选项', () => {
    const notes = base64SupportNotes(
      {
        status: 'supported',
        items: [
          { item: 'operation', value: 'decode', status: 'supported' },
          {
            item: 'targetVariant',
            value: 'url',
            status: 'unsupported',
            reason: 'TARGET_VARIANT_CONVERT_ONLY',
          },
        ],
        combinations: [],
      },
      translate,
    )
    expect(notes).toEqual([
      '「操作」取值 解码：支持',
      '「目标变体」取值 url：不支持（仅变体互转可用）',
    ])
  })

  it('没有报告时不产出说明', () => {
    expect(base64SupportNotes(undefined, translate)).toEqual([])
  })
})
