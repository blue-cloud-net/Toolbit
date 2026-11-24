/**
 * 正则共享码表测试。
 *
 * 后端的稳定码必须**都有**中英词条：缺失时页面会直接显示原始键名
 * （如 `tools.common.regex.dialectNotes.lookahead`）。这里把码表与词条目录
 * 双向对齐，新增码却漏写文案会立即失败。
 */
import { describe, expect, it } from 'vitest'

import enUSToolCommon from '@/locales/en-US/toolCommon.json'
import zhCNToolCommon from '@/locales/zh-CN/toolCommon.json'
import {
  REGEX_DIALECT_NOTE_CODES,
  REGEX_LITERAL_LANGUAGES,
  REGEX_LITERAL_NOTE_CODES,
  REGEX_MAX_TEST_CASES,
  REGEX_MESSAGE_CODES,
  REGEX_PART_CODES,
  REGEX_PRIORITIES,
  REGEX_SUGGESTION_CODES,
  canAddTestCase,
  createTestCase,
  dialectNoteText,
  dialectText,
  expectationText,
  languageText,
  literalNoteText,
  messageCodeText,
  offsetText,
  partText,
  positionText,
  priorityText,
  suggestionText,
  withAddedTestCase,
  withRemovedTestCase,
  withUpdatedTestCase,
} from '@/tools/text/regexShared'

/** 词条对象。 */
type Messages = Record<string, unknown>

/** 共享词条分组。 */
const ZH = (zhCNToolCommon as Messages).regex as Messages
const EN = (enUSToolCommon as Messages).regex as Messages

/** 读取点号路径。 */
function read(source: Messages, path: string): unknown {
  let current: unknown = source
  for (const part of path.split('.')) {
    if (typeof current !== 'object' || current === null) {
      return undefined
    }
    current = (current as Messages)[part]
  }
  return current
}

/** 断言某个键在中英词条里都存在。 */
function expectPaired(path: string): void {
  expect(read(ZH, path), `zh-CN/toolCommon.json 缺少 regex.${path}`).toBeTruthy()
  expect(read(EN, path), `en-US/toolCommon.json 缺少 regex.${path}`).toBeTruthy()
}

/** 各组码表 → 词条分组。 */
const CODE_GROUPS: { group: string; codes: readonly string[] }[] = [
  { group: 'messageCodes', codes: REGEX_MESSAGE_CODES },
  { group: 'dialectNotes', codes: REGEX_DIALECT_NOTE_CODES },
  { group: 'suggestions', codes: REGEX_SUGGESTION_CODES },
  { group: 'parts', codes: REGEX_PART_CODES },
  { group: 'languages', codes: REGEX_LITERAL_LANGUAGES },
  { group: 'priorities', codes: REGEX_PRIORITIES },
  { group: 'expectations', codes: ['match', 'no-match'] },
  { group: 'dialects', codes: ['RE2'] },
]

describe('正则共享码表与词条', () => {
  describe.each(CODE_GROUPS)('$group', ({ group, codes }) => {
    it.each(codes)('%s 有中英词条', (code) => {
      expectPaired(`${group}.${code}`)
    })
  })

  it.each(REGEX_LITERAL_NOTE_CODES.filter((code) => code !== 'goQuotedString'))(
    '字面量说明 %s 有中英词条',
    (code) => {
      expectPaired(`literalNotes.${code}`)
    },
  )

  it.each(['backtick', 'control', 'unknown'])('双引号回退原因 %s 有中英词条', (reason) => {
    expectPaired(`literalNotes.goQuotedString.${reason}`)
  })

  it.each(['messageCodes', 'dialectNotes', 'literalNotes', 'suggestions', 'parts', 'languages', 'priorities', 'dialects', 'expectations'])(
    '%s 分组提供 unknown 回落词条',
    (group) => {
      expectPaired(`${group}.unknown`)
    },
  )

  it('位置与偏移词条存在', () => {
    expectPaired('position')
    expectPaired('offset')
    expectPaired('offsetUnknown')
  })
})

describe('码 → 词条映射', () => {
  it('已识别的方言名映射到 RE2 词条', () => {
    expect(dialectText('RE2').key).toBe('tools.common.regex.dialects.RE2')
    expect(dialectText('PCRE').key).toBe('tools.common.regex.dialects.unknown')
  })

  it('未识别的错误码回落到 unknown', () => {
    expect(messageCodeText({ messageCode: 'missingParen', offset: 0, position: null })?.key).toBe(
      'tools.common.regex.messageCodes.missingParen',
    )
    expect(messageCodeText({ messageCode: 'whatever', offset: 0, position: null })?.key).toBe(
      'tools.common.regex.messageCodes.unknown',
    )
    expect(messageCodeText(null)).toBeNull()
  })

  it('方言差异说明按码映射并保留参数', () => {
    expect(dialectNoteText({ code: 'lookahead' }).key).toBe('tools.common.regex.dialectNotes.lookahead')
    expect(dialectNoteText({ code: 'namedGroup', params: { syntax: 'angle' } }).params).toEqual({
      syntax: 'angle',
    })
    expect(dialectNoteText({ code: 'nope' }).key).toBe('tools.common.regex.dialectNotes.unknown')
  })

  it('字面量说明按回退原因分支', () => {
    expect(literalNoteText({ code: 'goRawString' })?.key).toBe('tools.common.regex.literalNotes.goRawString')
    expect(literalNoteText({ code: 'goQuotedString', params: { reason: 'backtick' } })?.key).toBe(
      'tools.common.regex.literalNotes.goQuotedString.backtick',
    )
    expect(literalNoteText({ code: 'goQuotedString', params: { reason: 'weird' } })?.key).toBe(
      'tools.common.regex.literalNotes.goQuotedString.unknown',
    )
    expect(literalNoteText(null)).toBeNull()
  })

  it('内联标志把数组拼成前缀文本', () => {
    const note = literalNoteText({ code: 'flagsInline', params: { flags: ['i', 'm'] } })
    expect(note?.params.flags).toBe('im')
  })

  it('建议、优先级、片段、语言、期望都按码映射', () => {
    expect(suggestionText({ code: 'greedyRepeat', priority: 'medium' }).key).toBe(
      'tools.common.regex.suggestions.greedyRepeat',
    )
    expect(suggestionText({ code: 'other', priority: 'high' }).key).toBe(
      'tools.common.regex.suggestions.unknown',
    )
    expect(priorityText('high').key).toBe('tools.common.regex.priorities.high')
    expect(priorityText('urgent').key).toBe('tools.common.regex.priorities.unknown')
    expect(partText('digits').key).toBe('tools.common.regex.parts.digits')
    expect(partText('oops').key).toBe('tools.common.regex.parts.unknown')
    expect(languageText('dotnet').key).toBe('tools.common.regex.languages.dotnet')
    expect(languageText('rust').key).toBe('tools.common.regex.languages.unknown')
    expect(expectationText('no-match').key).toBe('tools.common.regex.expectations.no-match')
    expect(expectationText('maybe').key).toBe('tools.common.regex.expectations.unknown')
  })

  it('位置与偏移文案', () => {
    expect(positionText({ line: 2, column: 5 })?.params).toEqual({ line: 2, column: 5 })
    expect(positionText(null)).toBeNull()
    expect(offsetText(7).params).toEqual({ offset: 7 })
    expect(offsetText(-1).key).toBe('tools.common.regex.offsetUnknown')
  })
})

describe('测试用例编辑辅助', () => {
  it('新建的用例默认期望匹配', () => {
    expect(createTestCase()).toEqual({ name: '', input: '', expect: 'match' })
  })

  it('追加用例只改副本', () => {
    const original: ReturnType<typeof createTestCase>[] = []
    const added = withAddedTestCase(original)
    expect(added).toHaveLength(1)
    expect(original).toHaveLength(0)
  })

  it('达到上限后不再追加', () => {
    const full = Array.from({ length: REGEX_MAX_TEST_CASES }, () => createTestCase())
    expect(canAddTestCase(full)).toBe(false)
    expect(withAddedTestCase(full)).toHaveLength(REGEX_MAX_TEST_CASES)
    expect(canAddTestCase(full.slice(0, -1))).toBe(true)
  })

  it('删除与更新按下标生效', () => {
    const cases = withAddedTestCase(withAddedTestCase([]))
    const removed = withRemovedTestCase(cases, 0)
    expect(removed).toHaveLength(1)
    const updated = withUpdatedTestCase(cases, 1, { name: '正例', input: 'abc' })
    expect(updated[1]).toMatchObject({ name: '正例', input: 'abc' })
    expect(cases[1]).toMatchObject({ name: '', input: '' })
  })
})
