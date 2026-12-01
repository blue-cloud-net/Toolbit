import { describe, expect, it, vi } from 'vitest'
import { createI18n } from 'vue-i18n'

const files = import.meta.glob<unknown>('/src/locales/**/*.json', {
  eager: true,
  import: 'default',
})

function collectMessages(value: unknown, path: string): [string, string][] {
  // 示例原文由 tm() 读取，包含 JSON、URL 或其他待填入的数据。
  if (/\.examples\.\d+\.value$/.test(path)) {
    return []
  }
  if (typeof value === 'string') {
    return [[path, value]]
  }
  if (value === null || typeof value !== 'object') {
    return []
  }
  return Object.entries(value).flatMap(([key, child]) => collectMessages(child, `${path}.${key}`))
}

function compileErrors(messages: [string, string][]): string[] {
  const locale = 'en-US'
  const i18n = createI18n({
    legacy: false,
    locale,
    messages: { [locale]: Object.fromEntries(messages.map(([, value], index) => [`m${index}`, value])) },
    missingWarn: false,
    warnHtmlMessage: false,
  })
  const log = vi.spyOn(console, 'error').mockImplementation(() => undefined)
  try {
    return messages.flatMap(([key], index) => {
      log.mockClear()
      try {
        i18n.global.t(`m${index}`, {})
        return log.mock.calls.map((args) => `${key}: ${args.join(' ')}`)
      } catch (error) {
        return [`${key}: ${String(error)}`]
      }
    })
  } finally {
    log.mockRestore()
    i18n.dispose()
  }
}

describe('语言包可以由 vue-i18n 编译', () => {
  it('能捕获未转义的 @', () => {
    expect(compileErrors([['test', 'Use @import.']])).not.toEqual([])
  })

  it.each(Object.entries(files))('%s', (path, contents) => {
    expect(compileErrors(collectMessages(contents, path))).toEqual([])
  })
})
