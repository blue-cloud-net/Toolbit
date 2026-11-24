# 编码 API

> 状态：Stable ｜ 适用版本：v0.13.0 ｜ 最后更新：2026-11-24

覆盖 **9** 个编码类工具。端点均为 `POST /api/v1/tools/{slug}`，全部为 `light` 档位。

| slug | 名称 |
| --- | --- |
| [base64](#base64) | Base64 编解码 |
| [url-codec](#url-codec) | URL 编解码 |
| [jwt-codec](#jwt-codec) | JWT 编解码 |
| [number-base](#number-base) | 进制转换 |
| [encoding-convert](#encoding-convert) | 编码转换 |
| [gzip-deflate](#gzip-deflate) | GZip/Deflate |
| [html-escape](#html-escape) | HTML 转义 |
| [protobuf-decoder](#protobuf-decoder) | Protobuf 解码器 |
| [protobuf-encoder](#protobuf-encoder) | Protobuf 编码器 |

---

## base64

Base64 编解码，以及标准变体与 URL 安全变体之间的互转。

### 请求

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `operation` | string | 是 | `encode` \| `decode` \| `convert` |
| `input` | object | 是 | `{ data, encoding }`；`encoding` ∈ `utf8` \| `hex`（`convert` 时仅 `utf8`） |
| `variant` | string | 否 | `standard`（默认）\| `url`；`convert` 时可取 `auto` |
| `padding` | bool | 否 | 是否保留 `=` 填充（默认 `true`） |
| `outputEncoding` | string | 否 | 输出编码，默认 `utf8`；取值 `utf8` \| `hex` \| `base64` \| `base64url`，仅 `decode` 生效 |
| `targetVariant` | string | 否 | `convert` 的输出变体：`standard` \| `url`（默认 `url`） |

### 响应

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `output` | string | 结果 |
| `encoding` | string | 输出编码（`base64` \| `base64url` \| `utf8` \| `hex`） |
| `binary` | bool | 结果不是合法 UTF-8 文本时为 `true`（解码出非 UTF-8 字节） |
| `binaryBase64` | string | 原始字节的 Base64；仅 `binary` 为真时出现 |
| `support` | object | 逐项支持说明（见下） |

### 错误

`INVALID_BASE64`、`INVALID_ENCODING`、`INVALID_FIELD`。

> 解码时忽略换行与空白；`variant: url` 使用 `-` / `_` 字符集。
>
> `convert` 在字节层面完成：先按 `variant` 解出字节，再按 `targetVariant` 重新编码。
> `variant: auto` 按输入用到的字符判断来源变体；两组字母表混用（既含 `+`/`/` 又含 `-`/`_`）返回 `INVALID_BASE64`。
>
> `support` 回答「哪些选项与组合当前可用、为什么」：
>
> - `status`：`supported` \| `conditional` \| `unsupported`；
> - `items[]`：`{ item, value, status, reason }` —— 单个选项的可用性；
> - `combinations[]`：`{ kind, from, to, status, reason }` —— 「源 → 目标」组合的可用性，
>   `kind` 为 `charset`（字符集组合）或 `option`（选项组合）；
> - `reason` 是稳定原因码（如 `OUTPUT_ENCODING_DECODE_ONLY`、`TARGET_VARIANT_CONVERT_ONLY`），
>   **不**回显用户输入；受支持时为空。
>
> 下载文件名与 MIME 由输出编码决定：`utf8` → `decoded.txt`、`hex` → `decoded.hex`、
> `base64` / `base64url` → `decoded.b64`（MIME `text/plain;charset=utf-8`）；
> `binary` 为真时按原始字节下载为 `decoded.bin`（MIME `application/octet-stream`），
> 此时 `output` 只是占位文本，原始字节取自 `binaryBase64`。

---

## url-codec

URL 编解码与解析。

### 请求

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `operation` | string | 是 | `encode` \| `decode` \| `parse` |
| `input` | object | 是 | `{ data, encoding }` |
| `component` | string | 否 | `full`（默认）\| `query` \| `path` \| `fragment` |
| `plusAsSpace` | bool | 否 | `+` 是否视为空格（默认 `true`，仅 `decode`） |

### 响应

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `output` | string | 结果 |
| `parsed` | object | `parse` 时返回 `{ scheme, host, port, path, query, params }` |

### 错误

`INVALID_ENCODING`、`INVALID_FIELD`。

> `parsed.params` 为查询参数的键值对数组（同名参数保留多个条目）。

---

## jwt-codec

JWT 解码、编码与校验。

### 请求

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `operation` | string | 是 | `decode` \| `encode` \| `verify` |
| `token` | string | `decode` / `verify` 时是 | JWT 字符串 |
| `header` | object | `encode` 时是 | JWT 头部 |
| `payload` | object | `encode` 时是 | JWT 载荷 |
| `secret` | string | `encode` / `verify`（HS 系列）时是 | 密钥（HMAC 系列） |
| `publicKey` | string | `verify`（RS / PS / ES 系列）时是 | 公钥（PEM，SPKI 或 PKCS#1） |
| `algorithm` | string | 否 | 生成时用于 `encode`，默认 `HS256`；见下方支持矩阵 |

**签名算法支持矩阵**

| 算法 | `decode` | `encode` | `verify` |
| --- | --- | --- | --- |
| `HS256` `HS384` `HS512` | ✅ | ✅ | ✅ |
| `RS256` `RS384` `RS512` | ✅ | ❌ | ✅ |
| `PS256` `PS384` `PS512` | ✅ | ❌ | ✅ |
| `ES256` | ✅ | ❌ | ✅ |
| `ES384` | ✅ | ❌ | ❌ |

> `ES384` 受上游限制暂不支持：`cryptosvc` 的 ECDSA 摘要固定为 SHA-256；请求中传入会返回 `UNSUPPORTED_ALGORITHM`。
> `verify` 用哪个算法由**令牌头部的 `alg`** 决定：HS 系列取 `secret`，RS / PS / ES 系列取 `publicKey`。

### 响应

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `header` | object | 头部 |
| `payload` | object | 载荷 |
| `signature` | string | 签名（base64url，无填充） |
| `token` | string | `encode` 时返回完整 token |
| `verification` | object | 验签结论，见下方字段表 |
| `time` | object | 载荷的时间声明与状态，见下方字段表 |
| `headerAlg` | object | 头部 `alg` 的识别结果，见下方字段表 |
| `valid` | bool | **兼容字段**：只在真的做了验签尝试时出现（`verification.attempted` 为真） |
| `status` | object | **兼容字段**：只在载荷含 `exp` / `nbf` 时出现，值为 `{ expired, notYetValid }` |

**`verification` 字段**

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `attempted` | bool | 是否真的做了验签尝试 |
| `outcome` | string | 验签结论：`valid` \| `invalid` \| `notAttempted` \| `algorithmUnsupported` \| `keyUnavailable` |
| `reason` | string | 原因稳定码，见下方取值清单 |
| `algorithm` | string | 签名头里的算法串（归一化后的大写形式）；头部没有 `alg` 时为空串 |
| `keyKind` | string | 密钥类型：`hmac` \| `rsa` \| `ec` \| `sm2`；没有用到密钥时为空串 |

**`time` 字段**

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `status` | string | 时间状态：`none` \| `expired` \| `notYetValid` |
| `iat` | int | 签发时间（Unix 秒）；载荷没有则为 `0` |
| `exp` | int | 过期时间（Unix 秒）；载荷没有则为 `0` |
| `nbf` | int | 生效时间（Unix 秒）；载荷没有则为 `0` |
| `now` | int | 服务端当前时间（Unix 秒） |

**`headerAlg` 字段**

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `known` | bool | 算法是否在受支持集合内；未知算法与 `alg: none` 都是 `false` |
| `value` | string | 归一化后的算法串；头部没有 `alg` 时为空串 |

**`verification.outcome` 取值清单**

| 取值 | 含义 | 展示语义 |
| --- | --- | --- |
| `valid` | 验签通过 | 成功 |
| `invalid` | 做了验签但没通过 | 失败 |
| `notAttempted` | 本次操作没有做验签尝试（`decode` / `encode`） | 未检测（中性） |
| `algorithmUnsupported` | 算法不可用（`alg` 缺失、`alg: none` 或算法不在受支持集合内），没法验签 | 未检测（中性） |
| `keyUnavailable` | 密钥不可用（缺密钥、密钥无法解析、密钥类型与算法不匹配），没法验签 | 未检测（中性） |

> `notAttempted` / `algorithmUnsupported` / `keyUnavailable` 是**结论**而不是错误：响应仍是 `200`。
> 前端用**中性**徽标展示它们，既不标成功也不标失败；`headerAlg.known` 为 `false` 时同样用中性样式。

**`verification.reason` 取值清单**

| 取值 | 含义 |
| --- | --- |
| `notAttempted` | 本次操作不做验签尝试 |
| `signatureValid` | 验签通过 |
| `signatureMismatch` | 验签不通过（签名与密钥不匹配） |
| `signatureMalformed` | 签名结构非法 |
| `algorithmMissing` | 头部没有声明 `alg` |
| `algorithmNone` | `alg` 为 `none`（未签名令牌） |
| `algorithmUnsupported` | 算法不在受支持集合内 |
| `keyMissing` | 没有提供验签所需的密钥 |
| `keyInvalid` | 密钥不可用（无法解析或不是公钥） |
| `keyTypeMismatch` | 密钥类型与算法不匹配 |

**`time.status` 取值清单**

| 取值 | 含义 |
| --- | --- |
| `none` | 载荷里没有任何时间声明 |
| `expired` | 令牌已过期（`exp` 早于服务端当前时间） |
| `notYetValid` | 令牌尚未生效（`nbf` 晚于服务端当前时间） |

> 同时过期与未生效时以 `expired` 为准：过期的令牌永远不可用。

### 错误

`INVALID_JWT`、`INVALID_FIELD`、`MISSING_FIELD`、`UNSUPPORTED_ALGORITHM`。

> 缺密钥、缺公钥、算法不支持、密钥类型不匹配都是**结论**（写在 `verification` 里）而不是请求错误：响应仍是 `200`。
> 解码 `exp` / `nbf` 时返回**提示性**的时间状态，**不**作为错误。

---

## number-base

进制转换（2–36）。

### 请求

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `value` | string | 是 | 待转换的值（字符串，支持大整数） |
| `from` | int | 是 | 源进制（2–36） |
| `to` | int | 是 | 目标进制（2–36） |
| `prefix` | bool | 否 | 是否加进制前缀（`0x` / `0o` / `0b`） |

### 响应

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `result` | string | 转换结果 |
| `from` / `to` | int | 进制 |

### 错误

`INVALID_FIELD`。

> 使用任意精度整数，**不**受 64 位限制。

---

## encoding-convert

字符编码转换（UTF-8 / UTF-16 / GBK / Big5 / Latin-1 / Shift_JIS 等）。

### 请求

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `input` | object | 是 | `{ data, encoding }`；`encoding` 是**传输编码**（`utf8` \| `hex` \| `base64` \| `base64url`），不是字符集 |
| `from` | string | 是 | 源字符集；`auto` 表示自动探测 |
| `to` | string | 是 | 目标字符集（不支持 `auto`） |
| `bom` | bool | 否 | 是否写入 BOM（默认否） |
| `outputEncoding` | string | 否 | 输出传输编码，默认 `base64`；取值 `utf8` \| `hex` \| `base64` \| `base64url` |

### 响应

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `output` | string | 转换结果（按 `outputEncoding` 编码的文本） |
| `encoding` | string | 实际输出编码 |
| `detected` | string | `from: auto` 时的探测结果 |
| `binary` | bool | 结果不是合法 UTF-8 文本时为 `true`（目标字符集非 UTF-8 时出现） |
| `binaryBase64` | string | 原始字节的 Base64；仅 `binary` 为真时出现 |
| `support` | object | 逐项支持说明（见下） |

### 错误

`INVALID_ENCODING`、`INVALID_FIELD`。

> 非法字节序列**必须**替换为 U+FFFD 并在 `meta.warnings` 中提示，**不**直接失败。
>
> `support` 的结构与 base64 一致：`status` 为 `supported` \| `conditional` \| `unsupported`；
> `items[]` 为 `{ item, value, status, reason }`（`item` 取 `from` / `to` / `bom` / `outputEncoding`）；
> `combinations[]` 为 `{ kind, from, to, status, reason }`，`kind` 为 `charset`（字符集组合）
> 或 `option`（选项组合）；`reason` 是稳定原因码（如 `AUTO_DETECT_LIMITED`、`LOSSY_POSSIBLE`、
> `BOM_NOT_APPLICABLE`），**不**回显用户输入。
>
> 下载文件名与 MIME 由输出编码决定：`utf8` → `decoded.txt`、`hex` → `decoded.hex`、
> `base64` / `base64url` → `decoded.b64`（MIME `text/plain;charset=utf-8`）；
> `binary` 为真时按原始字节下载为 `decoded.bin`（MIME `application/octet-stream`），
> 此时 `output` 只是占位文本，原始字节取自 `binaryBase64`。

---

## gzip-deflate

压缩与解压。

### 请求

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `operation` | string | 是 | `compress` \| `decompress` |
| `format` | string | 否 | `gzip`（默认）\| `deflate`（zlib）\| `raw`（无头）\| `zstd` \| `brotli` |
| `input` | object | 是 | `{ data, encoding }` |
| `level` | int | 否 | 压缩级别；区间**随格式而变**（见下表） |
| `outputEncoding` | string | 否 | 默认 `base64` |

压缩级别的取值区间：

| `format` | 级别区间 | 说明 |
| --- | --- | --- |
| `gzip` / `deflate` / `raw` | 0–9 | 缺省用压缩库的默认级别 |
| `zstd` | 1–22 | 数值越大压缩率越高、速度越慢 |
| `brotli` | 0–11 | 数值越大压缩率越高、速度越慢 |

超出区间返回 `INVALID_FIELD`，`params` 含 `field` 与允许区间。

### 响应

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `output` | string | 压缩 / 解压结果 |
| `encoding` | string | 实际使用的输出编码 |
| `ratio` | number | 压缩比 |

### 错误

`INVALID_FIELD`、`TOO_LARGE`、`DECRYPT_FAILED`（解压失败统一映射）。

> 解压时对输出有上限保护（默认 400 MB），超出返回 `TOO_LARGE`，防止**解压炸弹**。
> 该上限对**全部**格式生效，包括 `zstd` 与 `brotli`。
>
> `zstd` 与 `brotli` **只做压缩与解压**，不涉及任何密码学运算。

---

## html-escape

HTML 实体编解码（HTML Escape）。

### 请求

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `mode` | string | 否 | `encode` 转义 / `decode` 反转义，默认 `encode` |
| `input` | string | 是 | 待处理文本 |

### 响应

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `mode` | string | 模式 |
| `output` | string | 转义 / 反转义结果 |
| `changedCount` | int | 发生变化的字符数 |

### 错误

`INVALID_FIELD`。

> 只处理命名实体与十进制 / 十六进制数字实体，不做 CSS / JS 上下文转义。

---

## protobuf-decoder

解析 protobuf 二进制数据。支持两种模式：`wire`（按线格式解析，不需要描述文件）与
`schema`（按 `.proto` 描述解释字段名与声明类型）。

### 请求

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `mode` | string | 否 | `wire`（默认）\| `schema` |
| `input` | object | 是 | `{ data, encoding }`；`encoding` ∈ `utf8` \| `hex` \| `base64` \| `base64url` |
| `schema` | string | `schema` 模式必填 | `.proto` 描述文本；只支持单文件 |
| `messageType` | string | 否 | 顶层消息全名或简名；`schema` 中顶层消息唯一时可省略 |
| `maxDepth` | int | 否 | 嵌套解析深度上限（0–128），默认 `32` |
| `maxFields` | int | 否 | 字段总数上限（1–100000），默认 `10000` |
| `inferStrings` | bool | 否 | 是否**优先**把长度分隔字段识别为 UTF-8 文本，默认 `true` |
| `includeHexDump` | bool | 否 | 是否返回十六进制转储，默认 `false` |

### 响应

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `mode` | string | 实际使用的解析模式 |
| `messageType` | string | 解析所用的消息名；`wire` 模式为空 |
| `byteLength` | int | 输入字节数 |
| `fieldCount` | int | 解析出的字段总数（含嵌套字段） |
| `depth` | int | 实际达到的最大嵌套深度 |
| `maxDepth` | int | 生效的深度上限 |
| `fields` | array | 顶层字段列表 |
| `json` | string | 解析结果的 JSON 文本 |
| `unknownFieldCount` | int | `schema` 模式下无法识别的字段数 |
| `hexDump` | string | 十六进制转储；未请求时为空 |
| `truncated` | bool | 结果是否因上限被截断 |

`fields[]` 的元素结构：

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `path` | string | 字段路径：根为 `root`，子字段逐级追加 `/<字段号>`，重复字段的元素追加 `[<下标>]` |
| `offset` | int | 该字段在线格式字节流中的起始偏移 |
| `fieldNumber` | int | 字段号 |
| `name` | string | 字段名；仅 `schema` 模式有值 |
| `wireType` | string | 线类型：`varint` \| `fixed32` \| `fixed64` \| `bytes` \| `group` |
| `declaredType` | string | 声明类型；仅 `schema` 模式有值 |
| `value` | string | 字段值的文本表示 |
| `length` | int | 长度分隔字段的字节数 |
| `text` | bool | 该值是否被识别为 UTF-8 文本 |
| `message` | bool | 该值是否被识别为嵌套消息 |
| `hex` | string | 二进制值的十六进制预览（最多 64 字节） |
| `float` | number | 32 / 64 位浮点字段的浮点解释 |
| `children` | array | 嵌套消息的子字段，结构同上 |

### 错误

`INVALID_PROTOBUF`、`MISSING_FIELD`、`INVALID_FIELD`、`UNSUPPORTED_MODE`、
`INVALID_ENCODING`、`INVALID_HEX`、`INVALID_BASE64`。

> `wire` 模式只依据字节结构判断语义：长度分隔字段先看是不是可打印的 UTF-8 文本，
> 不是才尝试按嵌套消息解析，两者都不成立则给出十六进制预览。
>
> `schema` 模式支持 Google 标准类型（如 `google/protobuf/timestamp.proto`）；
> 其它 import 需要先把定义合并进同一份描述文件。
>
> 超出 `maxFields` / `maxDepth` 时结果被**截断**并置 `truncated: true`，不报错。

---

## protobuf-encoder

把字段规格或 protojson 编码成 protobuf 二进制数据。

### 请求

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `mode` | string | 否 | `wire`（默认）\| `schema` |
| `schema` | string | `schema` 模式必填 | `.proto` 描述文本；只支持单文件 |
| `messageType` | string | 否 | 顶层消息全名或简名 |
| `message` | string | `schema` 模式必填 | protojson 文本 |
| `fields` | array | `wire` 模式必填 | 字段规格列表 |
| `outputEncoding` | string | 否 | 默认 `base64` |

`fields[]` 的元素结构：

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `field` | int | 是 | 字段号（1–536870911） |
| `type` | string | 是 | 语义类型名，见下表 |
| `value` | string | 是 | 值的文本表示；**一律用字符串**，避免 64 位整数丢精度 |
| `encoding` | string | 否 | `bytes` 类型值的编码（`utf8` \| `hex` \| `base64` \| `base64url`） |
| `fields` | array | 否 | `message` 类型的子字段规格 |

`type` 的取值与对应的线类型：

| `type` | 线类型 | `value` 的含义 |
| --- | --- | --- |
| `int32` / `int64` | varint | 十进制有符号整数 |
| `uint32` / `uint64` | varint | 十进制无符号整数（也支持 `0x` 前缀的十六进制） |
| `sint32` / `sint64` | varint | 十进制有符号整数，按 ZigZag 编码 |
| `bool` | varint | `true` / `false` |
| `enum` | varint | 十进制有符号整数（无线格式时只支持数值） |
| `fixed32` / `sfixed32` | fixed32 | 32 位整数 |
| `float` | fixed32 | 32 位浮点数 |
| `fixed64` / `sfixed64` | fixed64 | 64 位整数 |
| `double` | fixed64 | 64 位浮点数 |
| `string` | bytes | UTF-8 文本 |
| `bytes` | bytes | 按 `encoding` 解释的字节 |
| `message` | bytes | 由子字段编码出的嵌套消息 |

### 响应

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `output` | string | 编码结果 |
| `encoding` | string | 实际使用的输出编码 |
| `byteLength` | int | 结果字节数 |
| `fieldCount` | int | 写入的字段总数（含嵌套字段） |

### 错误

`INVALID_PROTOBUF`、`MISSING_FIELD`、`INVALID_FIELD`、`UNSUPPORTED_MODE`、
`INVALID_ENCODING`、`INVALID_HEX`、`INVALID_BASE64`。

> `wire` 模式按字段在列表中的**先后顺序**依次写出，不做字段号排序；
> 同一个字段号出现多次即为 protobuf 的重复字段语义。
>
> `schema` 模式按 protojson 规范解析 `message`：64 位整数用字符串表示，
> `bytes` 用 Base64 表示，枚举可以用枚举名；编码结果按**字段号**排序，输出稳定可复现。

---

## idn-convert

国际化域名（Unicode / Punycode）转换（**不出网**）。

### 请求

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `input` | string | 是 | 待转换的域名，上限 512 个字符 |
| `direction` | string | 否 | `auto`（默认）`toAscii` `toUnicode`；大小写不敏感 |
| `profile` | string | 否 | `uts46`（默认）`transitional` `registration`；大小写不敏感 |

### 响应

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `input` | string | 回显请求 |
| `direction` | string | 实际方向：`toAscii` `toUnicode` |
| `profile` | string | 实际使用的 IDNA 配置 |
| `output` | string | 转换结果 |
| `valid` | bool | 域名在形式上是否可用 |
| `labels` | array | 逐标签明细 `{ index, unicode, ascii, changed, scripts }` |
| `findings` | array | 问题列表 `{ code, severity, labelIndex, scripts }` |

`severity` ∈ `error` `warn` `info`；`labelIndex` 为 `-1` 时表示与具体标签无关。
`code` 取值：`empty-label`、`invalid-label`、`label-too-long`、`domain-too-long`、
`malformed-alabel`、`double-encoded`、`hyphen-position`、`mixed-scripts`、`no-change`。

### 错误

`MISSING_FIELD`、`INVALID_FIELD`、`INVALID_ENCODING`、`TOO_LARGE`。

> `direction` 为 `auto` 时：含非 ASCII 字符按 `toAscii` 处理，纯 ASCII 按 `toUnicode` 处理。
> `uts46` 是 UTS #46 非过渡映射（`ß` 不变 `ss`）；`transitional` 是过渡映射（`ß` → `ss`）；
> `registration` 是注册校验（RFC 5891 §4），不做映射、不符合就拒绝。
>
> 逐标签转换，因此错误能定位到具体标签；`xn--` 双重编码用**原始 Punycode** 解码独立判定，
> 不受带校验的解码失败影响。
>
> 「脚本混用」只是形式提示：本工具**不比对同形字符数据库**，给不出安全结论。
> 长度上限按 ASCII 形式计算：单标签 63 字节、整个域名 253 字节。

---

## 相关文档

- [../README.md](../README.md) —— 通用信封与通用类型
- [../errors.md](../errors.md) —— 错误码全集
- [../../standards/01-frontend.md](../../standards/01-frontend.md) —— 前端规范
