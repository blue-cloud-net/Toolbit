# 格式化 API

> 状态：Stable ｜ 适用版本：v0.13.0 ｜ 最后更新：2026-11-24

覆盖 **11** 个格式化类工具。端点均为 `POST /api/v1/tools/{slug}`；
除 `xml-schema-validate` 为 `standard` 档位外，其余均为 `light` 档位。

| slug | 名称 |
| --- | --- |
| [json-format](#json-format) | JSON 格式化 |
| [js-format](#js-format) | JavaScript 格式化 |
| [sql-format](#sql-format) | SQL 格式化 |
| [html-format](#html-format) | HTML 格式化 |
| [xml-format](#xml-format) | XML 格式化 |
| [toml-format](#toml-format) | TOML 格式化 |
| [yaml-format](#yaml-format) | YAML 格式化 |
| [format-convert](#format-convert) | 格式转换 |
| [color-convert](#color-convert) | 颜色转换 |
| [css-format](#css-format) | CSS 格式化 |
| [xml-schema-validate](#xml-schema-validate) | XML / XSD 校验 |

---

## 通用约定

所有格式化工具共享以下字段：

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `input` | object | 是 | `{ data }` |
| `action` | string | 否 | `format`（默认）\| `minify` \| `validate` |
| `indent` | int | 否 | 缩进宽度，默认 2 |

- `action: validate` **不**改写内容，只返回是否合法；
- 语法错误是**结论**而不是请求失败：格式化类工具返回 HTTP `200` 与 `valid: false`，
  位置与原因放在响应的 `error` 字段里；
- 例外是 `format-convert`：跨格式转换失败时返回
  `INVALID_JSON` / `INVALID_YAML` / `INVALID_TOML` / `INVALID_XML`，`params` 含 `line` 与 `column`；
- 错误响应的 `message` 与 `params` **不含**用户输入内容（字段名与枚举值可以出现）。

> `js-format` 额外接受 `obfuscate` 动作，详见该工具的章节；
> `xml-schema-validate` **不**共用这套字段（它是双输入的校验工具）。

---

## json-format

### 请求

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `input` | object | 是 | `{ data }` |
| `action` | string | 否 | `format`（默认）\| `minify` \| `validate` \| `query` |
| `path` | string | 否 | JSONPath 受限子集（见下）；`action: query` 时必填 |
| `indent` | int | 否 | 缩进宽度（默认 2，取值 `0`–`10`）；`minify` 与 `query` 时忽略 |
| `sortKeys` | bool | 否 | 是否按键排序 |
| `escapeUnicode` | bool | 否 | 是否转义非 ASCII 字符 |
| `dialect` | string | 否 | `json`（默认）\| `jsonc` |

### 响应

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `output` | string | `format` / `minify` 的结果；`validate` 与 `query` 时为空串 |
| `valid` | bool | 内容是否合法 |
| `found` | bool | `query` 是否命中节点；未命中不算错误 |
| `nodeType` | string | 命中节点的类型：`object` \| `array` \| `string` \| `number` \| `boolean` \| `null`；单命中时出现 |
| `value` | string | 命中节点的**压缩** JSON 文本；单命中时出现 |
| `matches` | array | 通配命中的全部节点，元素为 `{ path, value }`；路径含 `[*]` 时出现 |
| `error` | object | `{ line, column, offset, message }`；合法时缺省 |

### 错误

`MISSING_FIELD`（`action: query` 未填 `path`）、`INVALID_FIELD`（`action` / `dialect` 不在枚举内、`indent` 越界，或 `path` 使用了不支持的语法）。

> 语法错误**不是**错误响应：状态码仍为 `200`，`valid` 为 `false`，位置与原因放在 `error` 里。
> `error.message` 只给稳定的原因短语（`duplicate object key`、`trailing content`、`invalid JSONC` 等），
> **不包含**用户输入。
>
> 三个位置字段的口径不同，前端按需选用：`line` 与 `column` 从 1 起算、`column` 以**字符（rune）**计，
> 可直接用于编辑器光标定位；`offset` 是从 1 起算的**字节**偏移，供程序精确切分原文。
> 以下三类此前无位置的错误现在都会给出位置：**重复键**（指向重复键本身）、
> **尾随内容**（指向第一个多余字符）、**JSONC 去注释失败**（指向未闭合的注释起点）。

### JSONPath 受限子集

`action: query` 只接受**定位**够用的语法：

| 形式 | 含义 |
| --- | --- |
| `$` | 根节点 |
| `.name` | 对象成员；`name` 不能含空白、引号或方括号，含这些字符时改用 `['name']` |
| `['name']` | 对象成员；单双引号皆可，支持 `\'`、`\"` 与 `\\` 转义，因此可含任意字符 |
| `[n]` | 数组下标；从 0 起算，不接受负数与前导空白 |
| `[*]` | 通配；数组按下标展开，对象按成员展开 |

- 过滤器（`[?(...)]`）、脚本表达式（`[(...)]`）、递归下降（`..`）与成员通配（`.*`）**一律拒绝**，
  返回 `INVALID_FIELD`（`field: path`，`actual` 只放简短原因标记，如 `recursive descent`、`filter or script`，
  **不回显**填写的路径）；
- **未命中不算错误**：返回 `found: false` 且 `valid: true`，前端据此显示「未命中」而不是错误；
- 通配命中时返回 `matches`，每条带**规范化路径**（如 `$.items[0].id`），可直接粘回查询框再次查询；
- 键名不是合法标识符（含空格、中文标点等）时，规范化路径改用 `['...']` 形式，并对 `\` 与 `'` 转义；
- `query` 与 `dialect: jsonc` 可以组合：JSONC 先被抹成等长 JSON，再按路径取值。

> `dialect: jsonc` 支持 `//` 行注释、`/* */` 块注释与尾逗号。
> 注释与尾逗号在解析前被抹成**等长空白**，因此**键序、重复键检测与错误位置**
> 与标准 JSON 完全一致。
> JSON5 **不在**本版范围。

---

## js-format

### 请求

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `input` | object | 是 | `{ data }` |
| `action` | string | 否 | `format` \| `minify` \| `validate` \| `obfuscate` |
| `indent` | int | 否 | 缩进宽度 |
| `quotes` | string | 否 | `single` \| `double`（默认） |
| `semi` | bool | 否 | 是否保留分号 |
| `mangle` | bool | 否 | 是否重命名标识符（仅 `obfuscate`；默认 `true`） |
| `keepNames` | bool | 否 | 是否保留函数与类的 `name` 属性（仅 `obfuscate`；默认 `false`） |
| `iife` | bool | 否 | 是否把顶层代码收进立即调用函数（仅 `obfuscate`；默认 `false`） |

### 响应

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `output` | string | 结果 |
| `valid` | bool | 是否合法 |
| `error` | object | `{ line, column, message }` |

### 错误

`INVALID_FIELD`。

> 解析与打印由 JS 解析器完成（纯语法操作，**不执行**代码）。
>
> `minify` **保留变量名**，避免改变运行时行为；
> `obfuscate` 会**重命名标识符**并压缩，代码不再可读。
> 两者必须区分：混淆**不是安全措施**，它不加密、不隐藏业务逻辑。
>
> 顶层标识符默认**不重命名**（模块语义要求顶层名字可见）；
> 需要连顶层一起重命名时传 `iife: true`，把代码收进立即调用函数 ——
> 含 `import` / `export` 的模块**不支持**该模式。

---

## sql-format

### 请求

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `input` | object | 是 | `{ data }` |
| `action` | string | 否 | `format` \| `minify` \| `validate` |
| `dialect` | string | 否 | `standard`（默认）\| `mysql` \| `pg` \| `sqlite` |
| `keywordCase` | string | 否 | `upper` \| `lower` \| `keep`（默认） |
| `indent` | int | 否 | 缩进宽度 |

### 响应

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `output` | string | 结果 |
| `valid` | bool | 是否合法 |
| `error` | object | `{ line, column, message }` |

### 错误

`INVALID_FIELD`。

> SQL 格式化是**纯文本**处理，**不**执行 SQL：只做分词与重排空白，token 文本
> （除关键字大小写）保持不变。方言差异**可能**导致语义变化，前端**应当**提示用户复核。

---

## html-format

### 请求

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `input` | object | 是 | `{ data }` |
| `action` | string | 否 | `format` \| `minify` \| `validate` \| `extract` |
| `indent` | int | 否 | 缩进宽度 |
| `removeComments` | bool | 否 | 是否移除注释（默认 `false`，即保留注释） |
| `includeLinks` | bool | 否 | 提取时是否把链接地址附在链接文字后（默认 `false`）；仅 `extract` 生效 |
| `blockSeparator` | string | 否 | 块级元素之间的分隔：`blankLine`（默认，空一行）\| `newline` \| `space`；仅 `extract` 生效 |
| `preservePre` | bool | 否 | 提取时是否保留 `<pre>` 内的原始换行与空白（默认 `false`）；仅 `extract` 生效 |

### 响应

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `output` | string | 结果 |
| `valid` | bool | 是否合法 |
| `error` | object | `{ line, column, message }` |
| `text` | string | 提取出的纯文本；仅 `extract` 动作填充，其余动作为空串 |
| `skippedScriptBlocks` | int | 提取时跳过的 `<script>` 块数 |
| `skippedStyleBlocks` | int | 提取时跳过的 `<style>` 块数 |
| `skippedComments` | int | 提取时跳过的注释数 |

### 错误

`INVALID_FIELD`（`action` 非法、`blockSeparator` 取值非法）、`INVALID_XML`。

> 美化与压缩保留脚本、混合文本及 `pre` / `textarea` 子树中的有效空白；仅纯块级结构之间可以调整排版空白。
> `removeComments` 为 `true` 时移除**普通注释**，条件注释（`<!--[if …]>`）**始终保留** ——
> 它里面装的是标记，删掉会改变旧版浏览器的渲染结果。
> 输出**必须**经过 HTML 转义上下文处理，**禁止**直接回显未净化内容到可执行上下文。

#### 提取文本

`extract` 从解析树里提取可见文本：

- `script` / `style` 子树**整体跳过**（不执行、不进入结果），只计数；
- 注释跳过并计数；HTML 实体由解析器解码；
- 块级元素之间按 `blockSeparator` 分隔；
- `includeLinks` 为 `true` 时，链接地址以「空格 + `[地址]`」追加在链接文字之后；
- `preservePre` 为 `false` 时，`<pre>` 内的换行被压成一行。

> `extract` 的输出是**纯文本**，不含标签；它不是净化结果，也不执行任何脚本。

---

## xml-format

### 请求

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `input` | object | 是 | `{ data }` |
| `action` | string | 否 | `format` \| `minify` \| `validate` \| `extract` |
| `indent` | int | 否 | 缩进宽度 |
| `keepComments` | bool | 否 | 是否保留注释（默认 `true`） |
| `includeAttributes` | bool | 否 | 提取时是否把属性写进文本（默认 `false`）；仅 `extract` 生效 |

### 响应

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `output` | string | 结果 |
| `valid` | bool | 是否合法 |
| `error` | object | `{ line, column, message }` |
| `text` | string | 提取出的纯文本；仅 `extract` 动作填充，其余动作为空串 |
| `skippedProcessingInstructions` | int | 提取时丢弃的处理指令数（含 XML 声明） |
| `skippedComments` | int | 提取时丢弃的注释数 |

### 错误

`INVALID_XML`、`INVALID_FIELD`（`action` 非法）。

### 警告

`COMMENTS_LOST` —— 规范化过程中注释被丢弃。

#### 提取文本

`extract` 从 XML 里提取纯文本：

- 文本按**文档顺序**逐行输出，行之间用换行分隔；
- CDATA 段**保留**为文本内容；
- 处理指令（含 XML 声明 `<?xml …?>`）与注释**丢弃**并计数；
- `includeAttributes` 为 `true` 时，属性以「空格 + `{name="value", other="value"}`」的形式追加在所属元素之后；
- **带 `DOCTYPE` 声明的文档一律拒绝**：`valid` 为 `false`，`error.message` 为 `DOCTYPE is not supported`，
  `error.line` 指向 `<!DOCTYPE` 所在行。DOCTYPE 是 XXE 的入口，提取动作不处理这类文档。
  `format` / `minify` / `validate` 三个动作**不**因此拒绝。

---

## toml-format

### 请求

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `input` | object | 是 | `{ data }` |
| `action` | string | 否 | `format` \| `minify` \| `validate` |
| `indent` | int | 否 | 缩进宽度 |

### 响应

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `output` | string | 结果 |
| `valid` | bool | 是否合法 |
| `error` | object | `{ line, column, message }` |
| `commentsLost` | bool | 注释是否丢失 |

### 错误

`INVALID_TOML`、`INVALID_FIELD`。

### 警告

`COMMENTS_LOST` —— TOML 解析库不保留注释。

---

## yaml-format

### 请求

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `input` | object | 是 | `{ data }` |
| `action` | string | 否 | `format` \| `minify` \| `validate` |
| `indent` | int | 否 | 缩进宽度 |
| `sortKeys` | bool | 否 | 是否按键排序 |

### 响应

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `output` | string | 结果 |
| `valid` | bool | 是否合法 |
| `error` | object | `{ line, column, message }` |

### 错误

`INVALID_YAML`、`INVALID_FIELD`。

### 警告

`COMMENTS_LOST` —— YAML 解析库不保留注释。

> YAML 支持 `anchors` / `aliases`；为避免别名展开攻击（billion laughs），**必须**限制别名展开数量，超限返回 `TOO_LARGE`。

---

## format-convert

JSON / YAML / TOML / XML 之间的结构转换。

### 请求

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `input` | object | 是 | `{ data }` |
| `from` | string | 是 | `json` \| `yaml` \| `toml` \| `xml` |
| `to` | string | 是 | `json` \| `yaml` \| `toml` \| `xml` |
| `indent` | int | 否 | 缩进宽度，默认 2 |
| `pretty` | bool | 否 | 是否美化输出（默认 `true`） |

### 响应

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `output` | string | 转换结果 |
| `from` | string | 实际使用的源格式 |
| `to` | string | 实际使用的目标格式 |
| `lossy` | bool | 是否有信息丢失 |
| `lossyReason` | string | 丢失原因**枚举码**：首个丢失条目的 `kind`；无损时为空串 |
| `losses` | array | 丢失条目 `{ path, kind, detail }`；`path` 为点号路径（数组下标写作 `name[0]`），`kind` 与 `detail` 为稳定码 |

`kind` 取值：`xmlAttributes`（XML 属性丢失）、`mixedContent`（混合内容丢失）、`nullDropped`（空值丢失）；
`detail` 取值：`attributesDropped`、`textMergedWithChildren`、`nullRenderedAsEmpty`。
两者都是**稳定码**，文案由前端按语言组装。

### 错误

`INVALID_JSON` / `INVALID_YAML` / `INVALID_TOML` / `INVALID_XML`、`UNSUPPORTED_FORMAT`、
`INVALID_FIELD`（XML 缺少根元素、或内容无法渲染为带根元素的 XML）。

> XML 缺少根元素与空对象渲染为 XML 都按 `INVALID_FIELD` 处理，
> `params.field` 为 `input`，**不回显**用户输入。

### 警告

`LOSSY_FORMAT` —— 结构无法完全映射（例如 XML 元素名无法表达为 JSON key，或 TOML 顶层非表结构）。
警告与 `losses` 清单同源：只要 `lossy` 为 `true` 就会下发该警告。

---

## color-convert

颜色格式转换与对比度检查（Color Converter）。

### 请求

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `input` | string | 是 | 颜色值 |
| `inputFormat` | string | 否 | `hex` `rgb` `hsl` `oklch`，默认 `hex` |
| `outputFormats` | array | 否 | 需要输出的格式列表，默认全部 |

### 响应

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `input` | string | 输入颜色 |
| `inputFormat` | string | 输入格式 |
| `hex` | string | 十六进制表示 |
| `rgb` | string | RGB 表示 |
| `hsl` | string | HSL 表示 |
| `oklch` | string | OKLCH 表示 |
| `contrastOnWhite` | number | 相对白底的对比度 |
| `contrastOnBlack` | number | 相对黑底的对比度 |
| `isDark` | bool | 是否为深色 |

### 错误

`MISSING_FIELD`、`INVALID_FIELD`。

> 对比度按 WCAG 相对亮度公式计算；只支持 IPv4 / sRGB 色彩空间。

---

## css-format

### 请求

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `input` | object | 是 | `{ data }` |
| `action` | string | 否 | `format` \| `minify` \| `validate` |
| `indent` | int | 否 | 缩进宽度（默认 2）；`minify` 时忽略 |
| `keepComments` | bool | 否 | 是否保留注释（默认 `true`） |

### 响应

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `output` | string | 结果 |
| `valid` | bool | 是否合法 |
| `error` | object | `{ line, column, message }` |
| `commentsLost` | bool | 注释是否被丢弃 |

### 错误

`INVALID_FIELD`。

> **不加载任何外部资源**：`@import` 的目标既不读取也不下载。
>
> 声明的值**逐字取自原文**，因此 `calc(1px + 2px)` 里的空格、函数与字符串
> 都不会被改写；自定义属性（`--x: 1px  solid blue`）的连续空格同样保留。
> 只重排缩进、换行与选择器的空格。
>
> CSS 语法规范要求解析器做**错误恢复**（自动补齐未闭合的括号与块），
> 因此「校验」不能覆盖所有畸形写法。工具**额外**检查块是否闭合与多余花括号，
> 未闭合时报 `unclosed block` 并给出位置。
>
> 压缩时只保留 `/*!` 开头的**重要注释**，其余注释一律丢弃，
> 并在 `commentsLost` 中标记。

---

## xml-schema-validate

### 请求

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `schema` | string | 是 | XSD 模式文本 |
| `instance` | string | 是 | 待校验的 XML 文档 |
| `version` | string | 否 | `1.0`（默认）\| `1.1` |
| `maxErrors` | int | 否 | 返回的错误条数上限（默认 50，上限 200） |

### 响应

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `valid` | bool | 文档是否满足模式 |
| `version` | string | 实际生效的 XSD 版本 |
| `errors` | array | 校验失败明细；**恒为数组**，不会是 `null` |
| `errorCount` | number | 发现的违规总数（可能大于 `len(errors)`） |
| `truncated` | bool | 明细是否被 `maxErrors` 截断 |
| `stats` | object | `{ schemaBytes, instanceBytes }` |

`errors[]` 的每一项：

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `code` | string | 规范错误码，如 `cvc-complex-type.2.4.a` |
| `message` | string | 失败原因（英文，**不含**用户数据） |
| `path` | string | 实例内的元素路径，如 `/root/item[2]` |
| `line` | number | 出错行号；无法定位时为 0 |
| `column` | number | 出错列号；无法定位时为 0 |

### 错误

`MISSING_FIELD`、`INVALID_FIELD`、`TOO_LARGE`。

> **安全边界**：
>
> - 文档里的 `DOCTYPE` 被**拒绝**（外部实体 / XXE 的入口）；
> - 模式里的 `xs:include` / `xs:import` 指向**任何**位置
>   （远程或本地）都是**硬错误** —— 不配解析器就不会打开任何文件；
> - 体积上限：模式 256 KiB、文档 512 KiB，超出返回 `TOO_LARGE`；
> - 深度与节点数由解析器限额约束；
> - **不联网、不读本地文件**，全部计算在内存中完成。
>
> 响应只含**位置**与**原因**，**不回显**实例里的字面量。

---

## 相关文档

- [../README.md](../README.md) —— 通用信封与通用类型
- [../errors.md](../errors.md) —— 错误码全集
