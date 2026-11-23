/**
 * 正则三工具（regex-tester / regex-validate / regex-build）共享的稳定码与展示辅助。
 *
 * 后端只返回**稳定码 + 参数**（方言、错误、建议、字面量说明与生成器片段含义），
 * 文案一律由前端 i18n 词条组装。本模块把「码 → 词条键」的映射集中在一处，
 * 三个页面共用，避免各自复制一份 switch。
 *
 * 词条位于 `tools.common.regex`（`toolCommon.json`），中英双语成对维护。
 */

/** RE2 方言名；与后端 `dialect` 字段一致。 */
export const REGEX_DIALECT_RE2 = 'RE2'

/** 测试用例期望：应当匹配。 */
export const REGEX_EXPECT_MATCH = 'match'

/** 测试用例期望：不应匹配。 */
export const REGEX_EXPECT_NO_MATCH = 'no-match'

/** 测试用例条数上限；与服务端 `maxRegexTestCases` 一致。 */
export const REGEX_MAX_TEST_CASES = 50

/** 共享词条前缀。 */
const COMMON_PREFIX = 'tools.common.regex'

/** 未识别码统一回落的词条后缀。 */
const UNKNOWN_CODE = 'unknown'

/** 一条已定位的词条：键 + 插值参数，由页面交给 `t()`。 */
export interface RegexText {
  /** 词条键。 */
  key: string
  /** 插值参数。 */
  params: Record<string, unknown>
}

/** 方言差异说明（稳定码 + 参数）。 */
export interface RegexNote {
  /** 稳定码。 */
  code: string
  /** 说明参数。 */
  params?: Record<string, unknown>
}

/** 目标语言字面量。 */
export interface RegexLiteral {
  /** 目标语言标识。 */
  language: string
  /** 字面量源码。 */
  literal: string
  /** 字面量说明。 */
  note?: RegexNote | null
}

/** 表达式中的行列位置，从 1 开始按字符计数。 */
export interface RegexPosition {
  /** 行号。 */
  line: number
  /** 字符列号。 */
  column: number
}

/** 语法错误；后端只回稳定码与数值位置。 */
export interface RegexError {
  /** 错误稳定码。 */
  messageCode: string
  /** 字节偏移；`-1` 表示后端无法定位。 */
  offset: number
  /** 行列位置；无法定位时为 `null`。 */
  position: RegexPosition | null
}

/** 修复建议。 */
export interface RegexSuggestion {
  /** 建议稳定码。 */
  code: string
  /** 优先级：high / medium / low。 */
  priority: string
}

/** 正反例测试用例。 */
export interface RegexTestCase {
  /** 用例名称。 */
  name: string
  /** 待匹配文本；空串表示回落到主输入。 */
  input: string
  /** 期望结果。 */
  expect: string
}

/** 单条用例的执行结果。 */
export interface RegexTestCaseResult {
  /** 用例名称。 */
  name: string
  /** 用例输入。 */
  input: string
  /** 用例期望。 */
  expect: string
  /** 实际是否命中。 */
  matched: boolean
  /** 命中条数。 */
  count: number
  /** 条数是否被截断。 */
  countTruncated: boolean
  /** 首次命中的行号。 */
  line: number
  /** 首次命中的字符列号。 */
  column: number
  /** 是否符合期望。 */
  passed: boolean
}

/** 错误稳定码清单；与后端 `regexSyntaxCodes` 的值集合一致。 */
export const REGEX_MESSAGE_CODES: readonly string[] = [
  'emptyPattern',
  'internalError',
  'invalidCharClass',
  'invalidCharRange',
  'invalidEscape',
  'invalidNamedCapture',
  'invalidPerlOp',
  'invalidRepeatOp',
  'invalidRepeatSize',
  'invalidUTF8',
  'expressionTooLarge',
  'missingBracket',
  'missingParen',
  'missingRepeatArgument',
  'nestingDepthExceeded',
  'trailingBackslash',
  'unexpectedParen',
  'syntaxError',
]

/** 方言差异稳定码清单；与后端 `regexDialectNotes` 的码集合一致。 */
export const REGEX_DIALECT_NOTE_CODES: readonly string[] = [
  'lookahead',
  'lookbehind',
  'backreference',
  'atomicGroup',
  'possessiveQuantifier',
  'recursion',
  'conditional',
  'inlineComment',
  'endAnchor',
  'unsupportedEscape',
  'extendedFlag',
  'asciiClass',
  'posixClass',
  'namedGroup',
  'inlineFlags',
  'ungreedy',
  'absoluteAnchor',
  'unicodeProperty',
  'quoteEscape',
  'dollarEnd',
]

/** 字面量说明稳定码清单；与后端字面量说明码一致。 */
export const REGEX_LITERAL_NOTE_CODES: readonly string[] = [
  'goRawString',
  'goQuotedString',
  'flagsInline',
  'flagsSeparate',
  'plainString',
]

/** 建议稳定码清单；与后端 `suggestRegexFix` / `suggestRegexImprovements` 一致。 */
export const REGEX_SUGGESTION_CODES: readonly string[] = [
  'unbalancedParen',
  'unbalancedBracket',
  'unbalancedBrace',
  'doubleQuantifier',
  'unusedCapture',
  'greedyRepeat',
  'longPattern',
]

/** 生成器片段清单；与后端 `RegexPart()` 一致。 */
export const REGEX_PART_CODES: readonly string[] = [
  'prefix',
  'anyChar',
  'digits',
  'letters',
  'word',
  'space',
  'upper',
  'lower',
  'chinese',
  'hyphen',
  'dot',
  'at',
  'slash',
  'suffix',
]

/** 目标语言清单；与后端 `regexLiteralLanguages` 一致。 */
export const REGEX_LITERAL_LANGUAGES: readonly string[] = [
  'go',
  'javascript',
  'python',
  'java',
  'dotnet',
]

/** 优先级清单。 */
export const REGEX_PRIORITIES: readonly string[] = ['high', 'medium', 'low']

/** 字面量说明里的回退原因清单。 */
const REGEX_QUOTED_REASONS: readonly string[] = ['backtick', 'control']

/** 剪裁码：未识别的码回落到 `unknown` 词条。 */
function clipCode(code: string | undefined, allowed: readonly string[]): string {
  if (code === undefined || !allowed.includes(code)) {
    return UNKNOWN_CODE
  }
  return code
}

/** 字面量说明原因：未识别时回落到 `unknown`。 */
function clipReason(reason: string | undefined): string {
  if (reason === undefined || !REGEX_QUOTED_REASONS.includes(reason)) {
    return UNKNOWN_CODE
  }
  return reason
}

/** 方言名文案。 */
export function dialectText(dialect: string): RegexText {
  return {
    key: `${COMMON_PREFIX}.dialects.${dialect === REGEX_DIALECT_RE2 ? 'RE2' : UNKNOWN_CODE}`,
    params: {},
  }
}

/** 行列位置文案；位置缺失时为 `null`。 */
export function positionText(position: RegexPosition | null | undefined): RegexText | null {
  if (!position) {
    return null
  }
  return { key: `${COMMON_PREFIX}.position`, params: { line: position.line, column: position.column } }
}

/** 语法错误文案；无错误时为 `null`。 */
export function messageCodeText(error: RegexError | null | undefined): RegexText | null {
  if (!error) {
    return null
  }
  return {
    key: `${COMMON_PREFIX}.messageCodes.${clipCode(error.messageCode, REGEX_MESSAGE_CODES)}`,
    params: {},
  }
}

/** 方言差异说明文案。 */
export function dialectNoteText(note: RegexNote): RegexText {
  const code = clipCode(note.code, REGEX_DIALECT_NOTE_CODES)
  return {
    key: `${COMMON_PREFIX}.dialectNotes.${code}`,
    params: { ...(note.params ?? {}) },
  }
}

/** 字面量说明文案；无说明时为 `null`。 */
export function literalNoteText(note: RegexNote | null | undefined): RegexText | null {
  if (!note) {
    return null
  }
  const code = clipCode(note.code, REGEX_LITERAL_NOTE_CODES)
  const params = { ...(note.params ?? {}) }
  if (code === 'goQuotedString') {
    // 双引号回退说明附带原因（含反引号 / 含控制字符），文案按原因分支。
    const reason = clipReason(typeof params.reason === 'string' ? params.reason : undefined)
    return { key: `${COMMON_PREFIX}.literalNotes.goQuotedString.${reason}`, params }
  }
  if (typeof params.flags === 'object' && Array.isArray(params.flags)) {
    // 标志以数组下发，展示时拼成 `(?ims)` 这类前缀。
    params.flags = (params.flags as unknown[]).map((item) => String(item)).join('')
  }
  return { key: `${COMMON_PREFIX}.literalNotes.${code}`, params }
}

/** 建议文案。 */
export function suggestionText(suggestion: RegexSuggestion): RegexText {
  return {
    key: `${COMMON_PREFIX}.suggestions.${clipCode(suggestion.code, REGEX_SUGGESTION_CODES)}`,
    params: {},
  }
}

/** 优先级文案。 */
export function priorityText(priority: string): RegexText {
  return {
    key: `${COMMON_PREFIX}.priorities.${clipCode(priority, REGEX_PRIORITIES)}`,
    params: {},
  }
}

/** 生成器片段含义文案。 */
export function partText(part: string): RegexText {
  return {
    key: `${COMMON_PREFIX}.parts.${clipCode(part, REGEX_PART_CODES)}`,
    params: { part },
  }
}

/** 目标语言名称文案。 */
export function languageText(language: string): RegexText {
  return {
    key: `${COMMON_PREFIX}.languages.${clipCode(language, REGEX_LITERAL_LANGUAGES)}`,
    params: {},
  }
}

/** 用例期望文案。 */
export function expectationText(expect: string): RegexText {
  const allowed = [REGEX_EXPECT_MATCH, REGEX_EXPECT_NO_MATCH]
  return {
    key: `${COMMON_PREFIX}.expectations.${allowed.includes(expect) ? expect : UNKNOWN_CODE}`,
    params: {},
  }
}

/** 字节偏移文案；`-1` 表示后端未能定位。 */
export function offsetText(offset: number): RegexText {
  if (offset < 0) {
    return { key: `${COMMON_PREFIX}.offsetUnknown`, params: {} }
  }
  return { key: `${COMMON_PREFIX}.offset`, params: { offset } }
}

/** 新建一条空白用例。 */
export function createTestCase(): RegexTestCase {
  return { name: '', input: '', expect: REGEX_EXPECT_MATCH }
}

/** 是否还能继续新增用例。 */
export function canAddTestCase(cases: readonly RegexTestCase[]): boolean {
  return cases.length < REGEX_MAX_TEST_CASES
}

/** 追加一条空白用例；已达上限时原样返回副本。 */
export function withAddedTestCase(cases: readonly RegexTestCase[]): RegexTestCase[] {
  if (!canAddTestCase(cases)) {
    return [...cases]
  }
  return [...cases, createTestCase()]
}

/** 删除指定下标的用例。 */
export function withRemovedTestCase(cases: readonly RegexTestCase[], index: number): RegexTestCase[] {
  return cases.filter((_, current) => current !== index)
}

/** 就地更新指定下标的用例字段。 */
export function withUpdatedTestCase(
  cases: readonly RegexTestCase[],
  index: number,
  patch: Partial<RegexTestCase>,
): RegexTestCase[] {
  return cases.map((item, current) => (current === index ? { ...item, ...patch } : item))
}

/** 期望值的可选清单（用于下拉框）。 */
export function expectationOptions(): readonly string[] {
  return [REGEX_EXPECT_MATCH, REGEX_EXPECT_NO_MATCH]
}
