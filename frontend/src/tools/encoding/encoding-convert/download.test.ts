/**
 * encoding-convert 工具的下载产物与支持说明：单元测试。
 */
import { describe, expect, it } from 'vitest'

import {
  ENCODING_CONVERT_OUTPUT_ENCODINGS,
  encodingConvertDownloadPayload,
  encodingConvertSupportNotes,
} from '@/tools/encoding/encoding-convert/download'
import type { Translate } from '@/tools/encoding/support'

/** 假的词条表。 */
const MESSAGES: Record<string, string> = {
  'tools.encoding-convert.options.charset.gbk': 'GBK',
  'tools.encoding-convert.options.charset.utf-8': 'UTF-8',
  'tools.encoding-convert.support.items.from': '源字符集',
  'tools.encoding-convert.support.items.to': '目标字符集',
  'tools.encoding-convert.support.items.outputEncoding': '输出编码',
  'tools.encoding-convert.support.status.supported': '支持',
  'tools.encoding-convert.support.status.conditional': '有条件',
  'tools.encoding-convert.support.reasons.LOSSY_POSSIBLE': '可能丢失字符',
  'tools.encoding-convert.support.kinds.charset': '字符集组合',
  'tools.encoding-convert.support.note': '「{label}」取值 {value}：{status}（{reason}）',
  'tools.encoding-convert.support.noteNoReason': '「{label}」取值 {value}：{status}',
}

/** 假的翻译函数：查表 + 插值。 */
const translate: Translate = (key, named) => {
  const template = MESSAGES[key] ?? key
  return Object.entries(named ?? {}).reduce(
    (text, [name, value]) => text.replace(`{${name}}`, String(value)),
    template,
  )
}

describe('ENCODING_CONVERT_OUTPUT_ENCODINGS', () => {
  it('提供四种输出编码', () => {
    expect(ENCODING_CONVERT_OUTPUT_ENCODINGS).toEqual(['utf8', 'hex', 'base64', 'base64url'])
  })
})

describe('encodingConvertDownloadPayload', () => {
  it('文本结果下载为 decoded.txt', () => {
    const payload = encodingConvertDownloadPayload({ output: 'Hello', encoding: 'utf8' })
    expect(payload.filename).toBe('decoded.txt')
    expect(payload.mime).toBe('text/plain;charset=utf-8')
    expect(payload.base64).toBe('')
  })

  it('十六进制结果下载为 decoded.hex', () => {
    const payload = encodingConvertDownloadPayload({ output: '48656c6c6f', encoding: 'hex' })
    expect(payload.filename).toBe('decoded.hex')
  })

  it('Base64 结果下载为 decoded.b64', () => {
    const payload = encodingConvertDownloadPayload({ output: '1tDOxA==', encoding: 'base64' })
    expect(payload.filename).toBe('decoded.b64')
  })

  it('目标字符集非 UTF-8 时下载原始字节', () => {
    const payload = encodingConvertDownloadPayload({
      output: '\uFFFD',
      encoding: 'utf8',
      binary: true,
      binaryBase64: '1tDOxA==',
    })
    expect(payload.binary).toBe(true)
    expect(payload.base64).toBe('1tDOxA==')
    expect(payload.filename).toBe('decoded.bin')
    expect(payload.mime).toBe('application/octet-stream')
  })

  it('没有结果时不提供下载', () => {
    const payload = encodingConvertDownloadPayload(null)
    expect(payload.filename).toBe('')
  })
})

describe('encodingConvertSupportNotes', () => {
  it('逐项列出目标字符集的支持情况', () => {
    const notes = encodingConvertSupportNotes(
      {
        status: 'conditional',
        items: [
          { item: 'from', value: 'utf-8', status: 'supported' },
          {
            item: 'to',
            value: 'gbk',
            status: 'conditional',
            reason: 'LOSSY_POSSIBLE',
          },
        ],
        combinations: [],
      },
      translate,
    )
    expect(notes).toEqual([
      '「源字符集」取值 UTF-8：支持',
      '「目标字符集」取值 GBK：有条件（可能丢失字符）',
    ])
  })

  it('组合说明列出源与目标字符集', () => {
    const notes = encodingConvertSupportNotes(
      {
        status: 'conditional',
        items: [],
        combinations: [
          {
            kind: 'charset',
            from: 'utf-8',
            to: 'gbk',
            status: 'conditional',
            reason: 'LOSSY_POSSIBLE',
          },
        ],
      },
      translate,
    )
    expect(notes).toEqual(['「字符集组合」取值 UTF-8 → GBK：有条件（可能丢失字符）'])
  })

  it('没有报告时不产出说明', () => {
    expect(encodingConvertSupportNotes(undefined, translate)).toEqual([])
  })
})
