# 凭据 API

> 状态：Stable ｜ 适用版本：v0.12.0 ｜ 最后更新：2026-11-19

覆盖 **6** 个凭据类工具。所有端点为 `POST /api/v1/tools/{slug}`，请求与响应使用[统一信封](../README.md)。

| slug | 名称 | 请求通道 | 档位 |
| --- | --- | --- | --- |
| [secret-gen](#secret-gen) | 随机秘密生成 | JSON | light |
| [password-policy](#password-policy) | 口令策略检查 | JSON | light |
| [password-strength](#password-strength) | 口令强度评估 | JSON | light |
| [totp](#totp) | TOTP 生成校验 | JSON | light |
| [basic-auth](#basic-auth) | Basic 凭据编解码 | JSON | light |
| [secret-scan](#secret-scan) | 配置凭据检查 | JSON | standard |

---

## 通用约定

### 敏感材料

六个工具都处理**敏感材料**（密钥、口令、令牌、私钥）。共同约定：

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

## secret-gen

随机秘密生成：随机字符口令、可发音口令与随机字节密钥。

### 请求

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `mode` | string | 否 | 生成模式：`charset` \| `passphrase` \| `bytes`；默认 `charset` |
| `length` | int | 否 | 长度；**单位随模式而变**：字符池与口令按字符，随机字节按字节。默认 16 / 32 |
| `count` | int | 否 | 生成份数，默认 1（1–100；随机字节模式 1–64） |
| `charsets` | array | 否 | 字符集集合：`lower` `upper` `digit` `symbol`；仅字符池模式有效 |
| `excludeAmbiguous` | bool | 否 | 排除 `0O1lI` 等易混字符 |
| `requireEachClass` | bool | 否 | 每类字符至少出现一次；仅字符池模式有效 |
| `customCharset` | string | 否 | 自定义字符集（覆盖 `charsets`）；先去重，字符数上限 1024 |
| `template` | string | 否 | 策略模板：`simple` \| `strong` \| `pin`；仅字符池模式有效 |
| `separator` | string | 否 | 多份结果之间的分隔符（≤ 8 字符）；留空用换行 |
| `wordSeparator` | string | 否 | 可发音口令的单词分隔符（≤ 16 字符），默认 `-` |
| `excludeChars` | string | 否 | 额外排除的字符（≤64 字符），在 `excludeAmbiguous` 之后应用 |
| `wordCount` | int | 否 | 可发音口令的单词数，默认 3（1–12） |
| `encoding` | string | 否 | 随机字节的输出编码：`hex` \| `base64` \| `base64url`；默认 `base64` |
| `purpose` | string | 否 | 用途标签：`api_key` \| `nonce` \| `session_secret` \| `custom`；默认 `custom` |

### 响应

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `secrets` | array | 生成的秘密列表 |
| `text` | string | 按 `separator` 拼接后的文本 |
| `mode` | string | 实际使用的生成模式 |
| `entropyBits` | number | 单个秘密的位数（bit） |
| `entropyMethod` | string | 熵的计算方式：`charset` \| `passphrase` \| `bytes` |
| `template` | string | 实际套用的策略模板；未套用时为空串 |
| `charsets` | array | 实际生效的字符集；非字符池模式或使用了自定义字符集时为空数组 |
| `requireEachClass` | bool | 实际生效的「每类字符至少一个」 |
| `poolSize` | int | 字符池大小（剔除排除字符后的基数）；非字符池模式为 0 |
| `length` | int | 实际使用的长度（单位随模式而变） |
| `count` | int | 实际生成的份数 |
| `encoding` | string | 实际使用的输出编码；非随机字节模式为空串 |
| `encodedLength` | int | 单份秘密编码后的字符数；非随机字节模式为 0 |
| `purpose` | string | 用途标签；非随机字节模式为空串 |

### 错误

`INVALID_FIELD`、`MISSING_FIELD`。

> **模式决定生成规则**：字符池模式按字符集挑选字符；可发音口令模式由内置单词表拼装；
> 随机字节模式生成原始随机字节并按指定编码输出。
> 各模式**只校验自己用得到的字段**，其它模式的字段一律忽略。
>
> **熵按生成过程的取值空间计算**，不是「任意用户口令的真实熵」。
> 三种口径由 `entropyMethod` 标明：
>
> - `charset`：取值空间是「至少含每类一个字符」的字符串数，用**容斥原理**计算：
>
>   ```text
>   N = Σ_{S ⊆ 类集} (-1)^|S| · (|P| − Σ_{i∈S} |C_i|)^L
>   ```
>
>   由于 `N ≤ |P|^L`，受约束时的报告值**低于**未约束的朴素公式，
>   因此这个值对实际生成过程是**保守**的：它不夸大。
>   中间结果用 `big.Int` **精确**计算（大字符池与长口令会让 `|P|^L` 超出 `float64` 范围）。
> - `passphrase`：按**实际构造**用链式法则计算 —— 每个单词从「长度放得下的候选集」里
>   等概率选出，贡献 `log2(候选集大小)` bit；追加的数字与符号各贡献 `log2(池大小)` bit；
>   分隔符是固定值，不贡献熵。单词**不会被截断**：放不下就不放那个位置。
>   批量生成时 `entropyBits` 取**最小**的那个，保证是保守值。
> - `bytes`：**精确值** `length × 8` —— 随机字节没有取值空间上的约束。
>
> 随机源是 Tongsuo 的 CSPRNG，字符选择使用**拒绝采样**避免模偏差。
> **禁止**用 `math/rand`。
> `customCharset` 与 `requireEachClass` **互斥**：同时提供返回 `INVALID_FIELD`。
> `customCharset` 会先**去重**：重复字符不增加熵，只会把字符池撑大；
> 去重后字符数超过 1024 返回 `INVALID_FIELD`。
> 自定义字符集按**字符（rune）**处理，多字节字符不会被拆坏。
> `purpose` 只是**提示**：它不改变生成过程，也不代表任何第三方服务的令牌已生效。

**策略模板**只作用于字符池模式，且只填充**未显式指定**的字段，用户显式给出的值优先：

| 模板 | 字符集默认值 | `requireEachClass` 默认值 |
| --- | --- | --- |
| `simple` | `lower` `upper` `digit` | false |
| `strong` | `lower` `upper` `digit` `symbol` | true |
| `pin` | `digit` | false |

> `template` 在 `passphrase` 与 `bytes` 模式下返回 `INVALID_FIELD`：模板是字符集策略，
> 对这两种模式没有意义。
> 可发音口令模式下 `length` 必须落在 8–64；随机字节模式下 `length × count` 不得超过 **8192**。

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

## password-policy

按策略检查口令合规性（Password Policy Checker）。

### 请求

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `password` | string | 是 | 待检查口令 |
| `preset` | string | 否 | `basic` `medium` `strict`，默认 `medium` |
| `minLength` | int | 否 | 最小长度；缺省取预设值 |
| `maxLength` | int | 否 | 最大长度；`0` 表示不限 |
| `requireUpper` | bool | 否 | 是否要求大写字母 |
| `requireLower` | bool | 否 | 是否要求小写字母 |
| `requireDigit` | bool | 否 | 是否要求数字 |
| `requireSymbol` | bool | 否 | 是否要求符号 |
| `maxRepeatRun` | int | 否 | 连续重复字符上限；`0` 表示不限 |

### 响应

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `preset` | string | 生效的预设 |
| `compliant` | bool | 是否满足整体策略 |
| `score` | int | **规则通过率**（0–100） |
| `complianceLevel` | string | **规则通过率**的等级：`low` \| `medium` \| `high` \| `full` |
| `notice` | string | 语义说明的稳定码；固定为 `compliance_is_not_guessability` |
| `checks` | array | 检查项 `[{ check, passed, message }]` |
| `suggestions` | array | 改进建议 |

### 错误

`INVALID_FIELD`。

> **纯规则检查**：不涉及密码学运算，也不存储口令；常见口令表内置在服务端。
>
> **`complianceLevel` 只反映规则通过率**，不掺入长度或其它因素：
> 一条短但全部达标的口令与一条长但全部达标的口令得到同一个等级。
> 它**不是**抗猜测强度 —— 全部规则都通过的口令依然可能是极易被猜中的弱口令，
> 因此响应固定带上 `notice: compliance_is_not_guessability`。
> 抗猜测强度请用独立的[口令强度评估](credentials.md#password-strength)。

---

---

## totp

生成与校验 TOTP 动态口令（TOTP Generator）。

### 请求

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `operation` | string | 否 | `generate` 生成 / `verify` 校验，默认 `generate` |
| `secret` | string | 是 | Base32 密钥 |
| `algorithm` | string | 否 | `SHA1` `SHA256` `SHA512`，默认 `SHA1` |
| `digits` | int | 否 | 验证码位数，取值 6–10，默认 6 |
| `period` | int | 否 | 时间步长（秒），取值 1–300，默认 30 |
| `timestamp` | int | 否 | Unix 时间戳（秒）；`0` 表示当前时间 |
| `code` | string | 否 | 待校验的验证码；`verify` 模式必填 |
| `window` | int | 否 | 允许的时间步容差，默认 1 |

### 响应

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `operation` | string | 操作 |
| `code` | string | 验证码 |
| `valid` | bool | 校验结论；生成模式下为 `null` |
| `algorithm` | string | 摘要算法 |
| `digits` | int | 验证码位数 |
| `period` | int | 时间步长 |
| `counter` | int | 时间步计数 |
| `validFrom` | string | 生效起点（RFC 3339） |
| `validUntil` | string | 失效点（RFC 3339） |
| `remainingSeconds` | int | 剩余有效秒数 |

### 错误

`MISSING_FIELD`、`INVALID_FIELD`。

> HMAC 计算经服务端转调 Tongsuo；标准向量见 RFC 6238。

---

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
