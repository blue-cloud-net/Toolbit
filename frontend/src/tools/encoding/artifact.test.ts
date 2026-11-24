/**
 * 编码类工具的下载产物规则：单元测试。
 */
import { describe, expect, it } from 'vitest'

import {
  buildDownloadPayload,
  downloadArtifact,
  isBinaryOutput,
  isValidUtf8,
  normalizeOutputEncoding,
} from '@/tools/encoding/artifact'

describe('normalizeOutputEncoding', () => {
  it('保留已登记的编码', () => {
    expect(normalizeOutputEncoding('utf8')).toBe('utf8')
    expect(normalizeOutputEncoding('hex')).toBe('hex')
    expect(normalizeOutputEncoding('base64')).toBe('base64')
    expect(normalizeOutputEncoding('base64url')).toBe('base64url')
  })

  it('未登记的编码按 utf8 处理', () => {
    expect(normalizeOutputEncoding('unknown')).toBe('utf8')
    expect(normalizeOutputEncoding('')).toBe('utf8')
    expect(normalizeOutputEncoding(undefined)).toBe('utf8')
  })
})

describe('downloadArtifact', () => {
  it('utf8 输出下载为 decoded.txt', () => {
    expect(downloadArtifact('utf8')).toEqual({
      filename: 'decoded.txt',
      mime: 'text/plain;charset=utf-8',
    })
  })

  it('hex 输出下载为 decoded.hex', () => {
    expect(downloadArtifact('hex')).toEqual({
      filename: 'decoded.hex',
      mime: 'text/plain;charset=utf-8',
    })
  })

  it('base64 与 base64url 输出下载为 decoded.b64', () => {
    expect(downloadArtifact('base64').filename).toBe('decoded.b64')
    expect(downloadArtifact('base64url').filename).toBe('decoded.b64')
    expect(downloadArtifact('base64url').mime).toBe('text/plain;charset=utf-8')
  })

  it('二进制结果一律下载为 decoded.bin', () => {
    expect(downloadArtifact('utf8', true)).toEqual({
      filename: 'decoded.bin',
      mime: 'application/octet-stream',
    })
  })

  it('二进制结果忽略输出编码', () => {
    expect(downloadArtifact('hex', true).filename).toBe('decoded.bin')
    expect(downloadArtifact('base64', true).mime).toBe('application/octet-stream')
  })
})

describe('isValidUtf8', () => {
  it('ASCII 与中文都是合法 UTF-8', () => {
    expect(isValidUtf8('')).toBe(true)
    expect(isValidUtf8('Hello')).toBe(true)
    expect(isValidUtf8('中文')).toBe(true)
  })

  it('替换字符 U+FFFD 合法', () => {
    expect(isValidUtf8('\uFFFD')).toBe(true)
  })

  it('完整代理对合法', () => {
    expect(isValidUtf8('😀')).toBe(true)
  })

  it('落单代理项不合法', () => {
    expect(isValidUtf8('\uD800')).toBe(false)
    expect(isValidUtf8('\uDC00')).toBe(false)
    expect(isValidUtf8('a\uDFFF')).toBe(false)
  })
})

describe('isBinaryOutput', () => {
  it('后端标记为二进制时判是', () => {
    expect(isBinaryOutput('abc', true)).toBe(true)
  })

  it('文本结果判否', () => {
    expect(isBinaryOutput('abc', false)).toBe(false)
    expect(isBinaryOutput('中文')).toBe(false)
  })

  it('落单代理项判是', () => {
    expect(isBinaryOutput('\uD800')).toBe(true)
  })
})

describe('buildDownloadPayload', () => {
  it('文本结果直接落盘，不走 base64 通道', () => {
    const payload = buildDownloadPayload('Hello', 'utf8')
    expect(payload).toEqual({
      content: 'Hello',
      base64: '',
      binary: false,
      filename: 'decoded.txt',
      mime: 'text/plain;charset=utf-8',
    })
  })

  it('十六进制结果按 hex 命名', () => {
    const payload = buildDownloadPayload('48656c6c6f', 'hex')
    expect(payload.filename).toBe('decoded.hex')
    expect(payload.binary).toBe(false)
  })

  it('二进制结果走 base64 通道并按 bin 命名', () => {
    const payload = buildDownloadPayload('\uFFFD', 'utf8', true, 'AP8=')
    expect(payload.binary).toBe(true)
    expect(payload.base64).toBe('AP8=')
    expect(payload.filename).toBe('decoded.bin')
    expect(payload.mime).toBe('application/octet-stream')
  })

  it('二进制结果缺少原始字节时不提供下载', () => {
    const payload = buildDownloadPayload('\uFFFD', 'utf8', true, '')
    expect(payload.binary).toBe(true)
    expect(payload.base64).toBe('')
    expect(payload.filename).toBe('')
    expect(payload.mime).toBe('')
  })
})
