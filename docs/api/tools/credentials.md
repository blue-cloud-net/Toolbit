# 凭据 API

> 状态：Stable ｜ 适用版本：v0.10.0 ｜ 最后更新：2026-11-18

覆盖 **4** 个凭据类工具。所有端点为 `POST /api/v1/tools/{slug}`，请求与响应使用[统一信封](../README.md)。

| slug | 名称 | 请求通道 | 档位 |
| --- | --- | --- | --- |
| [random-secret](#random-secret) | 随机密钥生成 | JSON | light |
| [basic-auth](#basic-auth) | Basic 凭据编解码 | JSON | light |
| [password-strength](#password-strength) | 口令强度评估 | JSON | light |
| [secret-scan](#secret-scan) | 配置凭据检查 | JSON | standard |

---

## 通用约定

### 敏感材料

四个工具都处理**敏感材料**（密钥、口令、令牌、私钥）。共同约定：

- 输入只在**服务端内存**中处理：不落盘、不写日志、不进统计；
- 前端**不写**任何浏览器存储（`localStorage` / `sessionStorage` / IndexedDB）；
- 响应**不回显**不应回显的内容：口令类字段只在用户主动请求解析时返回；
- 错误响应的 `params` **不含**用户输入原文（AGENTS.md §4.5）。

### 稳定码

本组工具的响应里有一类**稳定码**字段（`level`、`category`、`severity`、`hint`、
`warning`、`suggestion`、`limitation`、`complianceLevel`、`notice`）：

- 它们是**语义标识**，不是文案；
- 文案由前端 i18n 词条渲染，因此接口**不返回**任何语言的说明文字；
- 新增稳定码是**向后兼容**的变更。

---

## random-secret

按字节数生成随机密钥材料。

### 请求

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `bytes` | int | 否 | 每份材料的字节数，默认 32（1–512） |
| `count` | int | 否 | 生成份数，默认 1（1–64） |
| `encoding` | string | 否 | 输出编码：`hex` \| `base64` \| `base64url`；默认 `base64` |
| `separator` | string | 否 | 多份结果之间的分隔符（≤ 8 字符）；留空用换行 |
| `purpose` | string | 否 | 用途标签：`api_key` \| `nonce` \| `session_secret` \| `custom`；默认 `custom` |

> `bytes × count` 不得超过 **8192**，否则返回 `INVALID_FIELD`。

### 响应

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `secrets` | array | 生成的随机材料列表 |
| `text` | string | 按 `separator` 拼接后的单份文本 |
| `separator` | string | 实际使用的分隔符（缺省为换行） |
| `bytes` | int | 每份材料的字节数 |
| `count` | int | 份数 |
| `encoding` | string | 实际使用的输出编码 |
| `entropyBits` | int | **单份**材料的位数（`bytes × 8`） |
| `encodedLength` | int | **单份**材料编码后的字符数（不含分隔符） |
| `purpose` | string | 用途标签 |

### 错误

`INVALID_FIELD`、`MISSING_FIELD`。

> 随机源是 Tongsuo 的 CSPRNG。
> `purpose` 只是**提示**：它不改变生成过程，也不代表任何第三方服务的令牌已生效。
> `encodedLength` 与 `bytes` 不同：Hex 每字节 2 个字符，Base64 每 3 字节 4 个字符。

---

## basic-auth

按 RFC 7617 生成或解析 HTTP Basic 凭据。

### 请求

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `operation` | string | 否 | `encode` \| `decode`；默认 `encode` |
| `username` | string | `encode` 时是 | 用户名（≤ 256 字符） |
| `password` | string | 否 | 口令（≤ 1024 字符）；RFC 7617 允许空口令 |
| `header` | string | `decode` 时是 | 待解析的 `Authorization` 头（≤ 4096 字符） |

### 响应

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `operation` | string | 实际执行的操作 |
| `header` | string | 完整的 `Authorization` 头值 |
| `encoded` | string | Base64 载荷（不含 `Basic` 前缀与其后的空格） |
| `username` | string | 用户名 |
| `password` | string | 口令 |
| `charset` | string | 字符集约定，固定 `UTF-8` |
| `nonAscii` | bool | 凭据中是否含非 ASCII 字符 |

### 错误

`MISSING_FIELD`、`INVALID_FIELD`、`INVALID_BASE64`。

> **用户名不得包含冒号**（RFC 7617 用第一个冒号分隔 user-id 与 password），
> 也不得包含控制字符；**口令允许包含冒号**。
> 前缀 `Basic`（后接一个空格）大小写不敏感；载荷按标准 Base64 解析，并兼容无填充写法。
> Base64 **不是加密**：本工具只做表示层转换，**不发起任何请求**，也不连接目标服务。

---

## password-strength

评估口令的**抗猜测强度**。

> 与 `password-policy` **相互独立**：后者回答「是否满足站点规则」，
> 本工具回答「有多难被猜中」。两者结论可以相反。

### 请求

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `password` | string | 是 | 待评估的口令（1–128 字符） |
| `userInputs` | array | 否 | 附加词（站点名、用户名等），≤ 8 项，每项 ≤ 64 字符 |

### 响应

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `score` | int | 模型分数（0–4） |
| `level` | string | 强度等级：`very_weak` \| `weak` \| `fair` \| `strong` \| `very_strong` |
| `guessesLog10` | number | 整体猜测量级（以 10 为底的对数） |
| `patterns` | array | 可猜测模式列表，见下 |
| `warnings` | array | 风险提示（稳定码） |
| `suggestions` | array | 改进建议（稳定码） |
| `scenarios` | array | 不同攻击假设下的破解耗时，见下 |
| `model` | object | 模型信息，见下 |

**`patterns[]`**

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `type` | string | `dictionary` \| `spatial` \| `repeat` \| `sequence` \| `regexp` \| `date` \| `bruteforce` |
| `start` / `end` | int | 字符区间（0-based，`end` 不含） |
| `length` | int | 该段长度（字符数） |
| `guessesLog10` | number | 该段的猜测量级 |
| `dictionary` / `rank` | string / int | 仅 `dictionary` 类型：命中的词表名与排名 |
| `sequenceName` / `turns` | string / int | 仅 `spatial` 类型：序列名与转折次数 |
| `l33t` / `reversed` / `year` | bool / bool / int | 字符替换 / 反写 / 年份 |

**`scenarios[]`**

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `id` | string | `online_throttled_100_per_hour` \| `online_unthrottled_10_per_second` \| `offline_slow_hashing_1e4_per_second` \| `offline_fast_hashing_1e10_per_second` |
| `log10Seconds` | number | 破解耗时的以 10 为底的对数（秒） |
| `guessesPerSecond` | number | 该场景假设的尝试速率 |

**`model`**

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `name` / `version` | string | 模型名与版本 |
| `dictionaries` | array | 参与匹配的词表 |
| `languages` | array | 词表覆盖的语言（当前为 `["en"]`） |
| `limitations` | array | 已知局限（稳定码） |

### 错误

`MISSING_FIELD`、`INVALID_FIELD`。

> **响应不含口令片段**：`patterns` 只给出模式类型、位置区间与猜测量级。
> 模型只用**英文**词表，不识别中文与拼音模式：中文口令会被当作无结构的随机串，
> 分数因此偏高。`model.limitations` 固定声明
> `english_dictionaries_only`、`no_chinese_patterns`、`estimate_not_guarantee`。
> 结果是**估计值**，只在 `scenarios` 列出的速率假设下成立。
> 模型依赖与体积基线见[第三方依赖说明](../../third-party.md)。

---

## secret-scan

检查配置文本中的疑似凭据。

### 请求

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `content` | string | 否 | 待检查的文本（≤ 1 MiB） |
| `highEntropy` | bool | 否 | 是否启用高熵启发式；**默认关闭** |

### 响应

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `findings` | array | 发现的疑似凭据，见下 |
| `counts` | object | 分类计数：`privateKey` / `token` / `password` / `urlCredential` / `highEntropy` |
| `scannedLines` | int | 实际检查的行数 |
| `totalFindings` | int | 发现的**总**条数（可能大于 `findings` 的长度） |
| `truncated` | bool | 结果或输入是否被截断 |
| `highEntropyEnabled` | bool | 高熵启发式是否启用 |

**`findings[]`**

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `line` / `column` | int | 位置（1-based；`column` 按字符计） |
| `endColumn` | int | 结束列号（不含） |
| `category` | string | `private_key` \| `token` \| `password` \| `url_credential` \| `high_entropy` |
| `ruleId` | string | 命中的规则标识 |
| `severity` | string | `high` \| `medium` \| `low` \| `info` |
| `mask` | string | 遮罩后的片段 |
| `valueLength` | int | 被匹配材料的字符数 |
| `hint` | string | 处理建议的稳定码 |

### 错误

`INVALID_FIELD`。

> **响应不含完整凭据**：令牌类只保留前 4 个字符以便识别服务商，
> 其余类别完全遮蔽。
> 本工具只做**静态检查**：不保存材料、不调用第三方接口，也**不验证**凭据是否有效。
> 结果是**线索**而不是结论：规则可能漏报，也可能误报。
> 高熵启发式**默认关闭**：通用高熵规则的误报显著更多，阈值固定不可调整；
> 开启后命中的条目标为 `info` 级别。
> 单行超过 8192 字符时只扫描前若干字符，返回条目上限 1000 条；
> 超出时 `truncated` 为 `true`。
