# 数据 API

> 状态：Stable ｜ 适用版本：v0.13.0 ｜ 最后更新：2026-11-24

覆盖 **14** 个数据类工具。端点均为 `POST /api/v1/tools/{slug}`。

| slug | 名称 | 档位 |
| --- | --- | --- |
| [timestamp](#timestamp) | 时间戳转换 | light |
| [time-format](#time-format) | 时间格式速查 | light |
| [uuid-gen](#uuid-gen) | UUID 生成 | light |
| [date-calc](#date-calc) | 日期计算 | light |
| [country-code](#country-code) | 国家代码 | light |
| [cn-regions](#cn-regions) | 中国行政区划 | light |
| [qr-code](#qr-code) | 二维码生成 | light |
| [id-validator](#id-validator) | 号码校验 | light |
| [csv-convert](#csv-convert) | CSV 转换 | light |
| [json-to-types](#json-to-types) | JSON 转类型 | light |
| [mock-data](#mock-data) | 模拟数据 | light |
| [archive-inspect](#archive-inspect) | 归档查看 | light |
| [file-analyze](#file-analyze) | 文件识别 | light |
| [id-generator](#id-generator) | ID 生成 | light |

---

## timestamp

时间戳与日期互转。

### 请求

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `value` | string \| number | 否 | 待转换值；缺省取当前时间 |
| `unit` | string | 否 | `s`（秒）\| `ms`（毫秒）\| `us` \| `ns` |
| `timezone` | string | 否 | IANA 时区名，如 `Asia/Shanghai`；缺省用 UTC |
| `operation` | string | 否 | `toDate`（默认）\| `toTimestamp` |

### 响应

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `timestamp` | object | `{ s, ms }` |
| `iso8601` | string | ISO 8601 格式 |
| `rfc3339` | string | RFC 3339 格式 |
| `local` | string | 指定时区的本地时间 |
| `utc` | string | UTC 时间 |
| `formats` | array | 各常见格式的时间文本 `{ key, value }`；顺序固定，前端据此逐行展示 |

### 错误

`INVALID_TIME`、`INVALID_FIELD`。

### 警告

`TIMEZONE_ASSUMED` —— 未指定时区时按 UTC 处理。

> Unix 时间戳自动按位数识别秒 / 毫秒（10 位 / 13 位）。

---

## uuid-gen

UUID 生成。

### 请求

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `version` | int | 否 | `4`（默认）\| `1` \| `7` |
| `count` | int | 否 | 生成数量，默认 1（≤ 1000） |
| `uppercase` | bool | 否 | 是否大写 |
| `hyphens` | bool | 否 | 是否带连字符（默认 `true`） |
| `braces` | bool | 否 | 是否带花括号 |

### 响应

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `uuids` | array | 生成的 UUID 列表 |
| `count` | number | 生成条数 |

### 错误

`INVALID_FIELD`、`TOO_MANY_ITEMS`。

> UUID v1 与 v7 **必须**使用单调时钟保证同毫秒内不重复。

---

## date-calc

日期计算。

### 请求

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `operation` | string | 是 | `diff` \| `add` \| `sub` \| `workdays` |
| `dateA` | string | 是 | 日期（RFC3339 或 `YYYY-MM-DD`） |
| `dateB` | string | `diff` 时是 | 第二个日期 |
| `days` | int | `add` / `sub` 时是 | 增减天数 |
| `unit` | string | 否 | `day`（默认）\| `week` \| `month` \| `year` |
| `holidays` | array | 否 | 节假日（`YYYY-MM-DD`），`workdays` 时排除 |

### 响应

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `resultDate` | string | 计算结果（`add` / `sub`） |
| `diffDays` | number | 相差天数（`diff`） |
| `workdays` | number | 工作日数（`workdays`） |

### 错误

`INVALID_TIME`、`INVALID_FIELD`、`MISSING_FIELD`。

> `diff` 按自然日计算（忽略时分秒），端点**不**判断节假日（`holidays` 仅在 `workdays` 中生效）。

---

## country-code

国家与地区代码查询。

### 请求

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `query` | string | 否 | 名称或代码关键词；缺省返回全部 |

### 响应

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `countries` | array | `[{ alpha2, alpha3, numeric, nameZh, nameEn }]` |
| `total` | number | 匹配条数 |
| `dataVersion` | string | 数据集版本 |

### 错误

`INVALID_FIELD`。

> 数据源为 ISO 3166-1（离线内置，**不**出网）。
>
> 缺省请求返回**全量**国家与地区（249 条），供前端一次性取回后在本地筛选。

---

## cn-regions

中国行政区划查询。

### 请求

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `query` | string | 否 | 名称或编码关键词 |
| `province` | string | 否 | 指定省级行政区，缩小城市查询范围 |
| `level` | string | 否 | 层级过滤：`province` \| `city` \| `district` \| `all`；为空表示缺省只返回省级 |

### 响应

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `provinces` | array | 省级行政区 |
| `cities` | array | 地级 / 县级行政区 |
| `total` | number | 匹配条数 |
| `dataVersion` | string | 数据集版本 |

### 错误

`INVALID_FIELD`。

> 数据为**离线内置快照**，含行政区划代码（6 位）。数据版本**必须**在响应元信息中标注。
>
> `level=all` 返回全部层级（约 3400 条），供前端一次性取回后在本地筛选；
> `level` 与 `query` / `province` 可叠加。

---

## qr-code

二维码生成与识别。生成时可以直接给内容，也可以给一个**场景**（`scenario`），
由服务端按场景拼装载荷并转义；识别时回报内容的类别（`contentKind`），
能识别成场景时一并给出结构化的 `scenario`。

### 请求

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `operation` | string | 是 | `generate` \| `decode` |
| `text` | string | `generate` 时是 | 二维码内容；与 `scenario` 二选一，两者都给时以 `scenario` 为准 |
| `scenario` | object | 否 | 场景：`{ kind, fields }`，`kind` ∈ `url` `wifi` `vcard` `sms` `email` `geo` `text` |
| `options` | object | 否 | `{ size, margin, ecLevel, fg, bg }` |
| `imageBase64` | string | `decode` 时是 | 待识别的二维码图片（base64 的 PNG / JPEG） |

### 场景字段

| `kind` | 必填字段 | 可选字段 | 拼装出的载荷 |
| --- | --- | --- | --- |
| `url` | `url` | — | 链接原文 |
| `wifi` | `ssid`、`encryption` | `password`、`hidden` | `WIFI:T:<encryption>;S:<ssid>[;P:<password>][;H:true];;` |
| `vcard` | `name` | `phone`、`email`、`org`、`title`、`url` | `BEGIN:VCARD` … `END:VCARD`（vCard 3.0） |
| `sms` | `phone`、`message` | — | `smsto:<phone>:<message>` |
| `email` | `email` | `subject`、`body` | `mailto:<email>[?subject=…&body=…]` |
| `geo` | `lat`、`lon` | `altitude` | `geo:<lat>,<lon>[,<altitude>]` |
| `text` | `text` | — | 文本原文 |

> `wifi.encryption` ∈ `WPA` `WEP` `nopass`；`nopass` 不允许同时给 `password`。
> `wifi.hidden` ∈ `true` `false`；`geo.lat` ∈ `-90..90`，`geo.lon` ∈ `-180..180`，`geo.altitude` 为数值。
> 场景里出现未知字段名返回 `INVALID_FIELD`，缺少必填字段返回 `MISSING_FIELD`。

### 转义规则

- **Wi-Fi**：`\` `;` `,` `:` `"` 五个分隔符一律加 `\` 前缀转义，SSID 与口令同样处理。
- **vCard**：字段值转义 `\` `,` `;` 与换行；每行按 **75 字节**折行，续行以一个空格开头；行尾用 CRLF。
- **邮件**：`subject` 与 `body` 按 RFC 3986 百分号编码（保留 `A-Z` `a-z` `0-9` `-` `_` `.` `~`）。
- **短信 / 地理位置 / 链接 / 文本**：不做额外转义。

### 响应

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `svg` | string | 矢量图（`generate`） |
| `pngBase64` | string | 位图（`generate`） |
| `dimension` | number | 模块边长，含静默区（`generate`） |
| `moduleSize` | number | 模块的像素边长（`generate`） |
| `payload` | string | 拼装好的载荷（`generate`，场景模式） |
| `scenario` | object | 场景：生成时回显请求的场景，识别时是解析出的场景 |
| `content` | string | 识别内容（`decode`） |
| `contentKind` | string | 识别内容的类别（`decode`）：`url` `wifi` `vcard` `sms` `email` `geo` `text` `unknown` |
| `format` | string | 图片格式（`decode`） |

### 错误

`INVALID_FIELD`、`MISSING_FIELD`、`TOO_LARGE`。

> `ecLevel` ∈ `L` `M` `Q` `H`（默认 `M`）。生成内容长度上限 4 KB。
> 错误消息只回显字段名与枚举值，**不回显**场景字段内容（口令等敏感值）。
> `contentKind` 为 `unknown` 表示内容为空或无法归入上述类别。

---

## id-validator

身份证、信用代码、手机号、银行卡校验位计算（ID Validator）。

### 请求

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `type` | string | 是 | `idCard` `uscc` `phone` `bankCard` `postcode` |
| `value` | string | 是 | 待校验的号码 |

### 响应

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `type` | string | 校验类型 |
| `value` | string | 规范化后的值 |
| `valid` | bool | 是否通过校验 |
| `normalized` | string | 规范化结果 |
| `checkDigit` | string | 校验位 |
| `region` | string | 归属地区 |
| `birthday` | string | 出生日期 |
| `gender` | string | 性别 |
| `issue` | string | 失败原因；通过时为空串 |

### 错误

`MISSING_FIELD`、`INVALID_FIELD`。

> 只做**校验位计算与格式规范化**，不查询任何外部数据库。

---

## csv-convert

CSV 与 JSON 互转（CSV Converter）。

### 请求

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `operation` | string | 否 | `csvToJson` / `jsonToCsv`，默认 `csvToJson` |
| `input` | string | 是 | 源数据文本 |
| `delimiterPreset` | string | 否 | 分隔符预设：`comma`（默认）/ `tab` / `semicolon` / `pipe` / `custom` |
| `delimiter` | string | 否 | 自定义分隔符（单字符），仅 `delimiterPreset = custom` 时生效 |
| `hasHeader` | bool | 否 | 首行是否为表头，**缺省 `false`** |
| `pretty` | bool | 否 | 输出是否缩进，缺省 `false` |
| `transpose` | bool | 否 | 转置（行列互换），缺省 `false` |
| `trimSpace` | bool | 否 | 去除每个单元格两端空白，缺省 `false` |
| `strictQuotes` | bool | 否 | 关闭宽松引号解析，引号不合法时报错，缺省 `false` |
| `columns` | object | 否 | 列处理，见下表 |

`columns` 子字段：

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `select` | array | 只保留这些列；为空表示不筛选 |
| `drop` | array | 丢弃这些列；**与 `select` 同时出现时以 `drop` 为准** |
| `rename` | object | 旧列名 → 新列名映射；新名与其它列重名时报 `INVALID_FIELD` |
| `order` | array | 指定列顺序；未列出的列保持原顺序并排在后面 |

### 响应

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `operation` | string | 实际使用的转换方向 |
| `output` | string | 转换结果 |
| `rowCount` | int | 数据行数 |
| `columnCount` | int | 列数 |
| `columns` | array | 列名列表 |
| `preview` | object | 结果预览，见下表 |

`preview` 子字段：

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `columns` | array | 预览的列名列表 |
| `rows` | array | 预览数据行，**最多 20 行**；单元格一律为字符串 |

### 错误

`MISSING_FIELD`、`INVALID_FIELD`。

| 场景 | 错误码 | `params` |
| --- | --- | --- |
| `delimiterPreset` 不在枚举内 | `INVALID_FIELD` | `field = delimiterPreset` |
| 自定义分隔符为空或多字符 | `INVALID_FIELD` | `field = delimiter` |
| 严格引号模式下引号不合法 | `INVALID_FIELD` | `field = input` |
| `rename` 后列名重复 | `INVALID_FIELD` | `field = columns` |

> 错误信息**不回显输入内容**：字段名与枚举值可回显，CSV 解析器的原始报错文本一律不透出。

### 警告

| 警告码 | 触发条件 | 参数 |
| --- | --- | --- |
| `CSV_RAGGED_ROWS` | 行的列数与表头不一致（少则补空串、多则截断） | `rows`：受影响行数 |
| `CSV_BOM_STRIPPED` | 输入开头是 UTF-8 BOM，已剥离 | — |

### 语义

- **列处理顺序**：`select`（筛选）→ `drop`（丢弃，**优先于 `select`**）→ `rename`（重命名）→ `order`（排序）。
  `order` 里列过的列按该顺序排列，其余列保持原顺序并排在后面。
- **转置**（`transpose`）：把表头行与数据行当成一个矩阵整体转置，原来的列变成行；CSV→JSON 与 JSON→CSV 双向支持，转置两次回到原样。列处理**先于**转置执行。
- **补位与截断**：行的列数少于表头时补空串，多于表头时截断，并下发 `CSV_RAGGED_ROWS`。
- **重名表头**：用户自己写的表头可能重复（如 `a,a`）；同名列以**最后一列**为准，JSON 里只出现一个键。
- **宽松引号**：默认允许宽松引号解析（`LazyQuotes`）；`strictQuotes = true` 时引号不合法返回 `INVALID_FIELD`。
- **无表头**：列名按 `column1`、`column2` 生成；JSON→CSV 时列名取所有对象的键并集并排序，保证输出稳定。

---

## json-to-types

由 JSON 样本生成语言类型定义（JSON to Types）。

### 请求

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `input` | string | 是 | JSON 样本 |
| `language` | string | 否 | `typescript` `go` `rust` `java`，默认 `typescript` |
| `rootName` | string | 否 | 根类型名，默认按结构推断 |

### 响应

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `language` | string | 目标语言 |
| `output` | string | 生成的类型定义 |
| `typeCount` | int | 类型数量 |

### 错误

`MISSING_FIELD`、`INVALID_FIELD`。

> 类型由样本**推断**得出，不保证与真实结构一致。对象数组的嵌套字段按样本合并，缺失字段标为可选；空数组保留为未知元素类型的数组。
> Rust 产物使用 `serde`（启用 `derive`）及 `serde_json`；Java 的各个 `public class` 需分别保存到同名文件，清洗后的字段通过注释标注原 JSON 键。

---

## mock-data

按字段类型生成假数据（Mock Data）。

### 请求

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `types` | array | 否 | 字段类型列表，见下表；留空表示全部类型 |
| `count` | int | 否 | 每种类型的生成条数，默认 3 |
| `locale` | string | 否 | `zh-CN` / `en-US`，默认 `zh-CN` |
| `prefix` | string | 否 | 生成值前缀 |

### 响应

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `types` | array | 生成的类型列表 |
| `fields` | array | 生成的字段值 `[{ type, value }]` |
| `count` | int | 每种类型的条数 |
| `locale` | string | 语言 |
| `seed` | string | 本次随机种子 |

### 错误

`INVALID_FIELD`。

> 使用**非密码学**随机源，仅用于演示与占位；**不可**用作真实凭据。

---

## archive-inspect

查看 ZIP / TAR / GZIP 的条目清单（Archive Inspector）。

### 请求

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `data` | string | 是 | 归档内容的 Base64 |
| `format` | string | 否 | `zip` `tar` `tarGz` `gzip`；留空则自动识别 |
| `includeContent` | bool | 否 | 是否给出条目内容预览，默认 `false` |

### 响应

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `format` | string | 归档格式 |
| `entryCount` | int | 条目数 |
| `totalSize` | int | 解压后总大小 |
| `compressedSize` | int | 归档大小 |
| `entries` | array | 条目清单 `[{ name, size, compressedSize, isDir, mode, modified, contentPreview }]` |
| `truncated` | bool | 条目清单是否被截断 |

### 错误

`MISSING_FIELD`、`INVALID_FIELD`。

> 条目数上限 5000、单条目解压上限 64 MiB、总解压上限 256 MiB；归档输入上限 32 MiB。

---

## file-analyze

按魔数识别文件类型并给出摘要（File Analyzer）。

### 请求

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `data` | string | 是 | 文件内容的 Base64 |
| `fileName` | string | 否 | 文件名，用于推断扩展名与 MIME |
| `digestAlgorithm` | string | 否 | 摘要算法，默认 `SHA256` |

### 响应

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `fileName` | string | 文件名 |
| `size` | int | 字节数 |
| `mimeType` | string | 媒体类型 |
| `extension` | string | 扩展名 |
| `description` | string | 类型说明 |
| `isTextual` | bool | 是否文本类 |
| `magicHex` | string | 文件头十六进制 |
| `digest` | string | 摘要值 |
| `digestAlgorithm` | string | 摘要算法 |

### 错误

`MISSING_FIELD`、`INVALID_FIELD`。

> 类型识别基于**魔数表**，未收录的类型按扩展名与 MIME 回落。

---

## id-generator

生成 UUID / ULID / 雪花 ID / NanoID（ID Generator）。

### 请求

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `format` | string | 否 | `uuid` `ulid` `snowflake` `nanoid`，默认 `uuid` |
| `count` | int | 否 | 生成条数，默认 1 |
| `length` | int | 否 | NanoID 长度，默认 21 |
| `epoch` | int | 否 | 雪花 ID 起始纪元（毫秒） |
| `nodeId` | int | 否 | 雪花 ID 节点号，取值 0–1023 |
| `uppercase` | bool | 否 | 是否转大写，默认 `false` |

### 响应

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `format` | string | ID 格式 |
| `ids` | array | 生成的 ID 列表 |
| `count` | int | 生成条数 |
| `length` | int | ID 长度 |

### 错误

`INVALID_FIELD`。

> 雪花 ID 的纪元与节点号由请求指定，**不保证**全局唯一。

---

## time-format

速查常见日期时间格式的定义与示例值（Date & Time Format Reference）。

### 请求

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `query` | string | 否 | 查询词：格式标识（如 `unix-ms`）或关键字；缺省返回全量 |
| `category` | string | 否 | `epoch` `standard` `numeric`；为空表示不过滤 |

### 响应

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `query` | string | 规范化后的查询词 |
| `kind` | string | 查询方式：`all` `keyword` |
| `matched` | bool | 是否命中格式条目 |
| `key` | string | 命中的格式标识 |
| `label` | string | 命中的格式名称 |
| `description` | string | 命中的中文说明 |
| `example` | string | 命中的示例值 |
| `category` | string | 命中的格式分类 |
| `matches` | array | 命中的条目 `{ key, label, description, example, category }` |
| `total` | number | 命中条数 |
| `datasetTotal` | number | 数据集条目数 |
| `dataVersion` | string | 数据集版本 |

### 错误

`INVALID_FIELD`。

> 内置数据集离线查询，**不出网**；示例值对应同一时刻 `2026-10-29T12:00:00Z`。

---

## json-schema-validate

用 JSON Schema 校验 JSON 实例（**不出网**）。

### 请求

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `schema` | string | 是 | JSON Schema 文本，上限 256 KiB |
| `instance` | string | 是 | 待校验的实例 JSON 文本，上限 512 KiB |
| `draft` | string | 否 | `auto`（默认）`draft7` `2019-09` `2020-12`；大小写不敏感 |
| `assertFormat` | bool | 否 | 是否强制启用 `format` 断言，默认 `false` |
| `maxErrors` | int | 否 | 返回的明细条数上限，默认 `50`，上限 `200` |

### 响应

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `valid` | bool | 实例是否满足 Schema |
| `requestedDraft` | string | 请求里指定的方言选项 |
| `dialect` | string | 实际生效的方言：`draft-07` `draft/2019-09` `draft/2020-12` 等 |
| `dialectSource` | string | `$schema` 或 `default` |
| `errors` | array | 明细 `{ instancePath, schemaPath, keyword, params }` |
| `errorCount` | int | 发现的违规总数 |
| `truncated` | bool | 明细是否被 `maxErrors` 截断 |
| `stats` | object | `{ schemaBytes, instanceBytes }` |

`instancePath` 与 `schemaPath` 都是 RFC 6901 的 JSON Pointer；
`keyword` 是失败的关键字（`type` `required` `minLength` …）；
`params` 只含**约束侧**信息（类型名、数量上限、缺失属性名），**不含**实例里的字面量。

### 错误

`MISSING_FIELD`、`INVALID_JSON`、`INVALID_FIELD`、`UNSUPPORTED_VERSION`、`TOO_LARGE`。

> Schema 写了 `$schema` 时以它为准；没写时用 `draft` 指定的方言，`auto` 时用 draft/2020-12。
> `$schema` 指向**未知方言**时返回 `UNSUPPORTED_VERSION`；指向**其它地址**的 `$ref` 返回
> `INVALID_FIELD`（`reason` 为 `external-reference-not-allowed`）—— 本工具的装载器拒绝一切外部引用，
> 既不联网也不读本地文件。
>
> `format` 断言的默认行为按方言：draft-07 断言；draft/2019-09 与 draft/2020-12 只当注解，
> 需显式传 `assertFormat` 才会校验。

---

## 相关文档

- [../README.md](../README.md) —— 通用信封与通用类型
- [../errors.md](../errors.md) —— 错误码全集
