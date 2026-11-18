/** 文件预处理取消、选择竞态与读取失败。 */
import { effectScope } from 'vue'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { useFileRead } from '@/composables/useFileRead'

class DelayedReader {
  static readers: DelayedReader[] = []
  result: string | null = null
  onload: (() => void) | null = null
  onerror: (() => void) | null = null
  onabort: (() => void) | null = null
  abort = vi.fn(() => this.onabort?.())
  readAsDataURL(): void { DelayedReader.readers.push(this) }
  finish(text: string): void { this.result = `data:;base64,${text}`; this.onload?.() }
}

function setup() {
  DelayedReader.readers = []
  vi.stubGlobal('FileReader', DelayedReader)
  const scope = effectScope()
  const read = scope.run(() => useFileRead())!
  return { scope, ...read }
}

afterEach(() => vi.unstubAllGlobals())

describe('useFileRead', () => {
  it('读取期间显示运行中，完成后返回 Base64', async () => {
    const reader = setup()
    const pending = reader.readAsBase64(new File(['a'], 'a.txt'))
    expect(reader.reading.value).toBe(true)
    DelayedReader.readers[0]!.finish('YQ==')
    expect(await pending).toBe('YQ==')
    expect(reader.reading.value).toBe(false)
    reader.scope.stop()
  })

  it.each(['cancel', 'dispose'])('%s 之后晚到的读取不会生效', async (action) => {
    const reader = setup()
    const pending = reader.readAsBase64(new File(['a'], 'a.txt'))
    const old = DelayedReader.readers[0]!
    if (action === 'dispose') { reader.scope.stop() } else { reader.cancelRead() }
    old.finish('YQ==')
    expect(await pending).toBeNull()
    expect(old.abort).toHaveBeenCalledOnce()
    expect(reader.reading.value).toBe(false)
    expect(reader.readFailed.value).toBe(false)
    reader.scope.stop()
  })

  it('A 晚于 B 完成时只返回 B，A 不清除 B 的读取状态', async () => {
    const reader = setup()
    const first = reader.readAsBase64(new File(['a'], 'a.txt'))
    const second = reader.readAsBase64(new File(['b'], 'b.txt'))
    DelayedReader.readers[0]!.finish('YQ==')
    expect(await first).toBeNull()
    expect(reader.reading.value).toBe(true)
    DelayedReader.readers[1]!.finish('Yg==')
    expect(await second).toBe('Yg==')
    reader.scope.stop()
  })

  it('读取失败显示反馈，重置清除反馈', async () => {
    const reader = setup()
    const pending = reader.readAsBase64(new File(['a'], 'a.txt'))
    DelayedReader.readers[0]!.onerror?.()
    expect(await pending).toBeNull()
    expect(reader.readFailed.value).toBe(true)
    reader.cancelRead()
    expect(reader.readFailed.value).toBe(false)
    reader.scope.stop()
  })
})
