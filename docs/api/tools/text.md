# 文本 API

> 状态：Stable ｜ 适用版本：v0.13.0 ｜ 最后更新：2026-11-23

覆盖 **7** 个文本类工具。端点均为 `POST /api/v1/tools/{slug}`。

| slug | 名称 | 档位 |
| --- | --- | --- |
| [regex-tester](#regex-tester) | 正则测试 | standard |
| [text-convert](#text-convert) | 文本转换 | light |
| [text-diff](#text-diff) | 文本对比 | light |
| [regex-validate](#regex-validate) | 正则校验 | light |
| [regex-build](#regex-build) | 正则生成 | light |
| [data-mask](#data-mask) | 数据脱敏 | light |
| [text-stats](#text-stats) | 文本统计 | light |

---

## regex-tester

正则表达式测试、正反例测试集与目标语言字面量（Regex Tester）。

### 请求

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `pattern` | string | 是 | 正则表达式（**Go RE2** 方言），长度上限 64 KiB |
| `flags` | array | 否 | 标志名列表：`i` `m` `s` `x` |
| `input` | object | 是 | `{ data }`，主输入文本 |
| `maxMatches` | int | 否 | 最多返回匹配数，默认 1000，上限 1000 |
| `groupNames` | array | 否 | 捕获组名称（按顺序对应第 1、2 … 组） |
| `testCases` | array | 否 | 正反例测试集，最多 50 条；`[{ name, input, expect }]` |

`testCases[]` 字段：

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `name` | string | 否 | 用例名称，最多 64 个字符 |
| `input` | string | 否 | 用例输入；**空串**回落到请求的主输入 |
| `expect` | string | 是 | 期望结果：`match` / `no-match` |

### 响应

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `pattern` | string | 实际使用的正则（含已内联的标志） |
| `dialect` | string | 正则方言，固定 `RE2` |
| `dialectNotes` | array | 方言差异清单 `[{ code, params? }]`，无差异时为 `[]` |
| `literals` | array | 目标语言字面量 `[{ language, literal, note }]` |
| `valid` | bool | 表达式是否可编译 |
| `error` | object | 编译错误 `{ messageCode, offset, position }`；无错误时为 `null` |
| `matches` | array | `[{ index, text, line, column, groups[], names? }]` |
| `count` | int | 匹配总数 |
| `truncated` | bool | 是否因上限截断 |
| `cases` | array | 用例结果 `[{ name, input, expect, matched, count, countTruncated, line, column, passed }]` |
| `passed` | int | 实际符合期望的用例数 |
| `failed` | int | 与期望不符的用例数 |

`matches[].column` 与 `cases[].line` / `cases[].column` 均按**字符**（Unicode 码点）计数；
`matches[].index` 仍是**字节**偏移，可直接用于切片。`cases[]` 行内的 `line` / `column` 是
**首个**匹配的位置，无匹配时为 `0`。

`literals[]` 的 `language` 固定为 `go` `javascript` `python` `java` `dotnet` 之一；
`note` 说明该字面量的构造方式（如 `goRawString` / `goQuotedString` / `flagsInline`），
转义完全由服务端完成，调用方无需再处理。

### 错误

`INVALID_REGEX`（编译失败且不属于已知方言构造）、`INVALID_FIELD`、`MISSING_FIELD`、`TOO_MANY_ITEMS`。

> `testCases` 超过 50 条返回 `TOO_MANY_ITEMS`；单条 `input` 超过 16 KiB、
> `name` 超过 64 字符或 `expect` 不是枚举值返回 `INVALID_FIELD`。
> 错误响应**不回显**用户输入，`INVALID_REGEX` 只携带 `messageCode` 参数。

### 警告

`REGEX_DIALECT_DIFFERENCE`（参数 `{ dialect, count }`）—— 仅当 `dialectNotes` **非空**时出现。

### 方言差异清单

Go 使用 RE2 方言。`dialectNotes[].code` 来自固定清单，**不含散文**：

| 分组 | `code` |
| --- | --- |
| RE2 不支持（`valid: false`） | `lookahead` `lookbehind` `backreference` `atomicGroup` `possessiveQuantifier` `recursion` `conditional` `inlineComment` `endAnchor` `unsupportedEscape` `extendedFlag` |
| 与 JavaScript / PCRE 语义不同 | `asciiClass` `posixClass` `namedGroup`（`params.syntax` = `python` / `angle`） `inlineFlags` `ungreedy` `absoluteAnchor` `unicodeProperty`（`params.property`） `quoteEscape` `dollarEnd` |

出现**不支持类**构造时，服务端仍返回 `200`：`valid: false`、`error` 给出 `messageCode`、
`matches` 与 `cases` 为空数组，前端据此提示「该构造在 RE2 方言下不可用」，而不是笼统报错。

> 服务端使用 RE2（**线性时间**匹配，无灾难性回溯）。表达式长度上限 64 KiB。

---

## text-convert

文本大小写与命名风格转换。

### 请求

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `input` | object | 是 | `{ data }` |
| `style` | string | 否 | 见下表；**空串**表示只用 `separator` 连接 |
| `separator` | string | 否 | 自定义分隔符；仅在 `style` 为空串时生效 |

| `style` | 结果 |
| --- | --- |
| `lower` | 全部小写 |
| `upper` | 全部大写 |
| `title` | 单词首字母大写（`Http Server`） |
| `sentence` | 句首大写（`Http server`） |
| `camel` | 驼峰（`camelCase`） |
| `pascal` | 帕斯卡（`PascalCase`） |
| `snake` | 下划线（`snake_case`） |
| `kebab` | 短横线（`kebab-case`） |
| `constant` | 常量（`CONSTANT_CASE`） |
| `dot` | 点分（`dot.case`） |
| `path` | 路径（`path/case`） |

### 响应

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `output` | string | 转换结果 |
| `style` | string | 实际使用的风格 |
| `words` | array | 切分出的词元 |

### 错误

`INVALID_FIELD`、`MISSING_FIELD`。

> 单词切分规则：**仅**非字母数字字符视为分隔符，不做驼峰反向切分。
> 因此 `HTTPServer` 是一个词元（`snake` 风格下得到 `httpserver`），
> `http-server` 是两个词元（`http_server`）。

---

## text-diff

文本行级与 JSON 结构化差异对比（Text Diff）。

### 请求

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `mode` | string | 否 | `text` 行级对比 / `json` 结构化对比，默认 `text` |
| `left` | object | 是 | `{ data }`，基准侧文本 |
| `right` | object | 是 | `{ data }`，对比侧文本 |
| `ignoreWhitespace` | bool | 否 | 忽略**行尾**空白，默认 `false` |
| `ignoreCase` | bool | 否 | 忽略大小写，默认 `false` |
| `ignoreBlankLines` | bool | 否 | 忽略空行，默认 `false` |
| `contextLines` | int | 否 | 每处差异保留的上下文行数，取值 0–100，默认 `3` |

### 响应

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `mode` | string | 实际使用的对比模式 |
| `identical` | bool | 两侧是否完全一致 |
| `lines` | array | `[{ op, leftLineNum, rightLineNum, text }]` |
| `changes` | array | JSON 模式的结构化差异 `[{ path, op, left, right }]` |
| `appliedIgnore` | array | **实际生效**的忽略规则（服务端回执），顺序稳定 |
| `hunks` | array | 按上下文切分出的差异块 `[{ leftStart, rightStart, lines }]` |
| `omittedLines` | int | 未包含在任何差异块中的未变行数 |
| `stat` | object | `{ added, removed, unchanged, changes, hunks }` |

`appliedIgnore` 取值：`ignoreWhitespace` `ignoreCase` `ignoreBlankLines`；
JSON 模式按结构比对，不套用行级忽略规则，此时为空数组。

> 忽略规则只影响**比较**：输出始终是原文，行首缩进仍算差异
> （`ignoreWhitespace` 只去掉行尾空白）。
> 忽略空行时行号取**原始行号**，不会错位。
>
> `hunks[].lines` 是块内行（含上下文行）；`leftStart` / `rightStart` 是块内
> 首行在该侧的原始行号，该侧无内容时为 `0`。
> 一处变更在 `lines` 中占两行（先删后增），因此 `contextLines` 为 1 时
> 块内通常是 4 行。

### 错误

`MISSING_FIELD`、`INVALID_FIELD`、`TOO_LARGE`。

> 单侧输入上限 512 KiB、行数上限 20000。
>
> `text` 模式的 LCS 矩阵大小是**两侧行数的乘积**：完整矩阵需要
> `(n+1)×(m+1)` 个单元，只限制单侧行数时 20000 × 20000 会分配约 3.2 GB。
> 因此另有**乘积预算**（800 万个单元，按 `int32` 存储约 32 MB）：
> 乘积超预算时返回 `TOO_LARGE`，而不是把内存打满。
> 计算过程响应请求取消。

---

## regex-validate

只校验正则语法，不做匹配（Regex Validator）。

### 请求

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `pattern` | string | 是 | 正则表达式（**Go RE2** 方言），长度上限 64 KiB |
| `flags` | array | 否 | 标志名列表：`i` `m` `s` `x` |

### 响应

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `valid` | bool | 表达式是否合法 |
| `dialect` | string | 正则方言，固定 `RE2` |
| `flags` | array | 生效的标志 |
| `error` | object | 语法错误 `{ messageCode, offset, position }`；合法时为 `null` |
| `suggestions` | array | 改进建议 `[{ code, priority }]` |
| `captureGroups` | int | 捕获组数量 |

`error` 字段：

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `messageCode` | string | 稳定错误码，见下表；空模式为 `emptyPattern` |
| `offset` | int | 字节偏移；`-1` 表示无法定位 |
| `position` | object | 数值行列 `{ line, column }`，**按字符**计数；无法定位时为 `null` |

`messageCode` 取值：`emptyPattern` `invalidCharClass` `invalidCharRange` `invalidEscape`
`invalidNamedCapture` `invalidPerlOp` `invalidRepeatOp` `invalidRepeatSize` `invalidUTF8`
`expressionTooLarge` `missingBracket` `missingParen` `missingRepeatArgument`
`nestingDepthExceeded` `trailingBackslash` `unexpectedParen` `internalError` `syntaxError`。

`suggestions[].code` 取值：`unbalancedParen` `unbalancedBracket` `unbalancedBrace`
`doubleQuantifier` `unusedCapture` `greedyRepeat` `longPattern`；
`priority` 为 `high` / `medium` / `low`。文案由前端按码本地化，响应不含散文。

### 错误

`MISSING_FIELD`、`INVALID_FIELD`、`INVALID_REGEX`。

> 服务端使用 RE2（**线性时间**匹配，无灾难性回溯）；只校验语法，不做匹配。
> 启用 `x` 标志时由服务端预处理（去除空白与注释）后再编译，**不**依赖 `(?x)` 内联语法。

---

## regex-build

由结构化选项拼装正则表达式（Regex Builder）。

### 请求

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `parts` | array | 否 | 片段名列表，见下表 |
| `prefix` | string | 否 | 固定前缀（自动转义） |
| `suffix` | string | 否 | 固定后缀（自动转义） |
| `quantifier` | object | 否 | `{ min, max }`，`max` 为 -1 表示无上限 |
| `anchored` | bool | 否 | 是否加 `^` 与 `$` 锚点，默认 `false` |

### 响应

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `pattern` | string | 生成的表达式 |
| `valid` | bool | 生成的表达式是否合法 |
| `dialect` | string | 正则方言，固定 `RE2` |
| `dialectNotes` | array | 方言差异清单 `[{ code, params? }]`，无差异时为 `[]` |
| `explanation` | array | 逐段释义 `[{ part, fragment, code, params }]` |
| `error` | object | 校验错误 `{ messageCode, offset, position }`；合法时为 `null` |
| `captureGroups` | int | 捕获组数量 |

`explanation[]` 的 `code` 固定为 `partMeaning`，`params.part` 指明是哪一段；
片段文案由前端按 `part` 本地化，响应**不含**散文。空模式返回 `valid: false`、
`error.messageCode` 为 `emptyPattern`、`explanation` 为空数组。

### 错误

`INVALID_FIELD`。

> 生成是纯字符串拼装，结果仍按 RE2 方言校验；固定前后缀会自动转义。
> `parts` 未知、`quantifier` 上下界颠倒（`max < min` 且 `max != -1`）返回 `INVALID_FIELD`。

---

## data-mask

手机号、证件号、邮箱等敏感数据脱敏（Data Masking）。

### 请求

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `text` | string | 是 | 待脱敏文本 |
| `types` | array | 否 | 脱敏类型：`phone` `idCard` `bankCard` `email` `name` `ip` |
| `position` | string | 否 | `keepHead` `keepTail` `keepBoth` `hash`，默认 `keepHead` |
| `keepCount` | int | 否 | 保留字符数，取值 0–32 |

### 响应

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `masked` | string | 脱敏后的文本 |
| `matches` | array | 各类命中统计 `[{ type, count, sample }]` |
| `total` | int | 脱敏总数 |

### 错误

`MISSING_FIELD`、`INVALID_FIELD`。

> **纯文本处理**：输入不落盘、不写任何浏览器存储；命中统计里的 `sample` 同样已脱敏。

---

## text-stats

字数、行数与字符构成统计（Text Statistics）。

### 请求

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `text` | string | 是 | 待统计文本 |

### 响应

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `characters` | int | 字符总数 |
| `charactersNoSpace` | int | 不含空白的字符数 |
| `words` | int | 词数（中文按字、英文按词） |
| `chineseChars` | int | 中文字符数 |
| `englishWords` | int | 英文单词数 |
| `digits` | int | 数字字符数 |
| `punctuation` | int | 标点符号数 |
| `lines` | int | 行数 |
| `paragraphs` | int | 段落数 |
| `bytes` | int | UTF-8 字节数 |

### 错误

`MISSING_FIELD`、`INVALID_FIELD`。

> 中文按字计、英文按词计，`words` 为两者之和。

---

## 相关文档

- [../README.md](../README.md) —— 通用信封与通用类型
- [../errors.md](../errors.md) —— 错误码全集
