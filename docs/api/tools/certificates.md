# 证书 API

> 状态：Stable ｜ 适用版本：v0.13.0 ｜ 最后更新：2026-11-24

覆盖 **25** 个证书类工具 —— 本项目最大的分类。端点均为 `POST /api/v1/tools/{slug}`，除 `cert-chain-fetch`（multipart + 出网）外均为 JSON。

| slug | 名称 | 档位 | 出网 |
| --- | --- | --- | --- |
| [cert-parse](#cert-parse) | 证书解析 | standard | 否 |
| [csr-gen](#csr-gen) | CSR 生成 | standard | 否 |
| [csr-parse](#csr-parse) | CSR 解析 | standard | 否 |
| [csr-check](#csr-check) | CSR 体检 | standard | 否 |
| [pem-der](#pem-der) | PEM/DER 转换 | light | 否 |
| [asn1-view](#asn1-view) | ASN.1 视图 | standard | 否 |
| [cert-chain-parse](#cert-chain-parse) | 证书链解析 | standard | 否 |
| [cert-chain-verify](#cert-chain-verify) | 证书链验证 | standard | 否 |
| [cert-chain-repair](#cert-chain-repair) | 证书链修复 | standard | 否 |
| [revocation-check](#revocation-check) | 吊销状态检查 | standard | 否 |
| [crl-parse](#crl-parse) | CRL 解析 | standard | 否 |
| [crl-gen](#crl-gen) | CRL 生成 | heavy | 否 |
| [ocsp-request](#ocsp-request) | OCSP 请求生成 | standard | 否 |
| [ocsp-response](#ocsp-response) | OCSP 响应解析 | standard | 否 |
| [cert-gen](#cert-gen) | 证书生成 | heavy | 否 |
| [pfx-pack](#pfx-pack) | PKCS#12 打包 | heavy | 否 |
| [pfx-parse](#pfx-parse) | PKCS#12 解析 | heavy | 否 |
| [pfx-change-password](#pfx-change-password) | PKCS#12 改密 | heavy | 否 |
| [p7b-pack](#p7b-pack) | PKCS#7 打包 | standard | 否 |
| [p7b-extract](#p7b-extract) | PKCS#7 提取 | standard | 否 |
| [caa-gen](#caa-gen) | CAA 生成 | light | 否 |
| [cert-chain-fetch](#cert-chain-fetch) | 证书链获取 | network | 是 |
| [ct-search](#ct-search) | 证书透明度查询 | network | 是 |
| [domain-verify](#domain-verify) | 域名验证 | network | 是 |
| [oid-lookup](#oid-lookup) | OID 查询 | light | 否 |

---

## 数组字段的两种编码

「已查询、确认没有该项」在本 API 里有**两种**编码，语义不同，客户端必须区别对待：

| 编码 | 含义 | 字段 |
| --- | --- | --- |
| `null` | 已查询，确认没有该项 | `certificate.san`、`certificate.keyUsage`、`certificate.extendedKeyUsage`、`policies[].cpsUris`、`policies[].noticeNumbers` |
| `[]` | 结构性字段，恒为空数组 | `certificate.subject`、`certificate.issuer`、`certificate.extensions`、`certificate.policies`、`fingerprints`、`chain` |

原因：上游在扩展缺失时返回 `nil`（原样透传 ⇒ `null`），而结构性字段由服务端显式构造空切片（⇒ `[]`）。

> **客户端注意**：读取这些字段前必须判空（JavaScript 里 `null.length` 会直接抛异常）。

### 十六进制的大小写

本 API 的**全部**十六进制值统一用**大写**：标识符（`subjectKeyId` / `authorityKeyId`）、
扩展值（`extensions[].value`）、签名字节（`signatureHex`）、指纹（`fingerprints[].value`）、
公钥指纹与 SPKI。

> 指纹过去是小写；v0.8.1 起与大写口径统一，方便肉眼比对同一份证书的两处哈希。

---

## cert-parse

解析 X.509 证书。

### 请求

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `input` | object | 是 | `PemBundle`（自动识别 PEM / DER / base64 / hex） |
| `atTime` | string | 否 | 以该时刻判断有效性（RFC3339）；为空时按当前时间 |
| `fingerprints` | array | 否 | 需要计算的指纹算法；为空时只算 `["SHA256"]` |

`fingerprints` 的合法取值：`MD5`、`SHA1`、`SHA256`、`SHA384`、`SHA512`、`SM3`（大小写不敏感，输出统一小写算法名）。
弱算法（`MD5`、`SHA1`）**不拒绝**，只附 `WEAK_HASH` 警告。

### 响应

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `certificate` | object | 证书主体信息（见下表） |
| `validity` | object | `{ status, daysRemaining }`；`status` ∈ `valid` \| `expired` \| `not_yet_valid`；`daysRemaining` 是**小数**（保留 1 位），已过期为负数 |
| `fingerprints` | array | `[{ algorithm, value }]` |
| `selfSigned` | bool | 是否自签名 |
| `rawDerBase64` | string | 原始 DER（base64） |
| `pem` | string | 证书的 PEM 文本 |
| `publicKey` | object | 公钥展开视图（见下表） |
| `textView` | string | OpenSSL `x509 -text` 体例的文本视图（由 Tongsuo 命令行工具生成，与 `openssl x509 -text` **逐字一致**）；命令行工具不可用时为空串 |

`certificate` 的字段：

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `version` | int | 版本号（2 表示 v3） |
| `subject` / `issuer` | array | RDN 条目 `[{ field, value }]`（`field` 短名如 `CN`、`O`）；恒为数组 |
| `subjectText` / `issuerText` | string | OpenSSL 风格单行文本，如 `/C=CN/O=Toolbit Test/CN=leaf.example.com` |
| `serial` | string | 序列号（大写十六进制） |
| `notBefore` / `notAfter` | string | 生效 / 过期时间（RFC3339） |
| `publicKey` | object | `{ algorithm, bits, curve }` |
| `signatureAlgorithm` / `signatureAlgorithmOid` | string | 签名算法短名 / 点分 OID |
| `isCa` | bool | 是否为 CA 证书 |
| `pathLen` | int | 路径长度约束；非 CA 或无该扩展为 `-1` |
| `san` | array \| null | 主体备用名条目；无该扩展时为 `null` |
| `keyUsage` | array \| null | 密钥用途位名；无该扩展时为 `null` |
| `extendedKeyUsage` | array \| null | 扩展密钥用途 `[{ name, oid }]`；无该扩展时为 `null` |
| `subjectKeyId` / `authorityKeyId` | string | 主题 / 签发者密钥标识符（大写十六进制） |
| `subjectHash` / `issuerHash` | string | 名称的 `X509_NAME_hash` |
| `extensions` | array | `[{ nid, oid, name, critical, value }]`；恒为数组 |
| `selfSigned` | bool | 是否自签名 |
| `signatureHex` | string | 签名字节的十六进制（大写） |
| `policies` | array | certificatePolicies 扩展里的策略 `[{ oid, cpsUris, organization, noticeNumbers, explicitText }]`；恒为数组 |

`extendedKeyUsage[]` 的字段：

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `name` | string | 扩展密钥用途的短名（如 `serverAuth`）。上游对象库只收录到 `1.3.6.1.5.5.7.3.32`，更晚分配的用途由服务端按 IANA 注册表补上短名（如 RFC 9336 的 `documentSigning`）；两边都没有收录的 OID 才是空串 |
| `oid` | string | 点分 OID（如 `1.3.6.1.5.5.7.3.1`）。由服务端从扩展的原始 DER 解出，**始终权威** |

> 客户端展示时：`name` 非空就用本地化名称；为空就显示 `-`，OID 由相邻列给出 ——
> **不要**把 OID 再填进名称列，同一串数字在相邻两列各写一遍会被读成两个字段。
`policies[]` 的附加字段：

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `cpsUris` | array \| null | 策略声明 URL；无声明时为 `null` |
| `noticeNumbers` | array \| null | 通知编号；无编号时为 `null` |

`extensions[]` 的附加字段：

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `text` | string | 扩展的可读文本（OpenSSL 体例，如 `CA:TRUE, pathlen:0`、`DNS:example.com`、`keyid:AB:CD`）；未知扩展为空串，前端回落 `value` 的十六进制 |

`publicKey` 的字段：

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `algorithm` / `bits` / `curve` | string / int / string | 与 `certificate.publicKey` 相同 |
| `pem` | string | 公钥的 SPKI PEM 文本 |
| `spkiHex` | string | SPKI DER 的十六进制 |
| `fingerprint` | string | SPKI DER 的 SHA-256 指纹（小写十六进制） |
| `modulus` / `exponent` | string | RSA 模数与公钥指数（大写十六进制）；非 RSA 为空 |
| `x` / `y` | string | 椭圆曲线公钥点分量（大写十六进制）；非椭圆曲线为空 |

### 错误

`INVALID_CERT`、`INVALID_PEM`、`INVALID_DER`、`INVALID_TIME`、`UNSUPPORTED_ALGORITHM`、`TOO_LARGE`。

### 警告

`EXPIRED_CERT`、`NOT_YET_VALID`、`SELF_SIGNED_CERT`、`WEAK_HASH`。

---

## csr-gen

生成 PKCS#10 证书签名请求。支持两种模式：`new`（新建密钥）与 `from-cert`
（由证书导出，等价 `openssl x509 -x509toreq`）。

另提供只读端点 `GET /api/v1/tools/csr-gen/presets`，返回用途预设的默认值
（密钥用途、扩展用途、密钥参数）与签名摘要目录，带 `ETag` 与 `Cache-Control`。

预设端点的响应数据：

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `presets` | array | 用途预设 `[{ id, keyUsage, extKeyUsage, isCa, pathLen, keyAlgorithm, keyBits, keyCurve, sanFromCn }]` |
| `digests` | object | 签名摘要目录：`{ all, byAlgorithm }`；`byAlgorithm` 是「密钥算法 → 可用摘要」的映射。**没有摘要概念**的算法（Ed25519 / Ed448 与后量子签名）其值为**空数组** `[]`——客户端据此判定「该算法不可选摘要」，**不得**回退成全部摘要 |

### 请求

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `mode` | string | 否 | `new`（默认）\| `from-cert` |
| `certType` | string | 否 | 用途预设：`server`（默认）\| `client` \| `email` \| `code-signing` \| `ca` \| `intermediate-ca`；决定默认的 KU / EKU / 基本约束 |
| `certificate` | object | `from-cert` 必填 | `PemBundle`：源证书 |
| `subject` | object | 否 | DN 字段（`CN` `C` `ST` `L` `O` `OU` `serialNumber` `emailAddress` `title` `DC`）；空字段被跳过。`from-cert` 下留空沿用证书主体，填写的字段**覆盖**同名字段 |
| `key` | object | 否 | `{ type, bits, curve }`；缺省 `RSA` 2048。`type` ∈ `RSA` \| `SM2` \| `EC` \| `Ed25519` \| `Ed448` \| 后量子签名算法（`ML-DSA-*` \| `SLH-DSA-*`，取值见 [keys.md](keys.md#后量子算法取值域)） |
| `existingPrivateKey` | object | `from-cert` 必填 | `KeyInput`（`{ data, format, passphrase }`，格式 `auto` / `pem` / `der` / `base64` / `hex`）；提供时**不**返回私钥 |
| `sans` | array | 否 | 结构化备用名 `[{ type, value }]`；`type` ∈ `dns` \| `ip` \| `email` \| `uri` \| `registeredId`。`from-cert` 下留空沿用证书 SAN，非空则**整体覆盖** |
| `challengePassword` | string | 否 | 挑战口令（响应只报告存在性） |
| `digest` | string | 否 | 签名摘要（OpenSSL 短名）：`SHA-256` \| `SHA-384` \| `SHA-512` \| `SM3`；为空时按密钥类型自动选择。与密钥算法**不兼容**时返回 `UNSUPPORTED_ALGORITHM`（SM2 只接受 `SM3`；`SM3` 不适用于 RSA / EC；Ed25519 / Ed448 没有摘要概念） |
| `keyUsages` / `extKeyUsages` | array | 否 | 覆盖按 `certType` 推出的默认值 |
| `basicConstraints` | object | 否 | `{ isCa, pathLen }`；`pathLen` 为负数表示不指定。**未提交时按 `certType` 预设推导**（只有声明为 CA 的预设才带该扩展） |
| `privateKeyPassphrase` | string | 否 | 用来加密返回的私钥；留空时输出明文 PKCS#8 |
| `privateKeyCipher` | string | 否 | `AES-256-CBC`（默认）\| `DES-EDE3-CBC` |

### 响应

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `mode` | string | 本次实际走的生成模式 |
| `csrPem` | string | CSR 的 PEM |
| `privateKeyPem` | string | 新生成时的私钥 PEM；使用已有私钥时为空 |
| `privateKeyFormat` | string | `pkcs8` \| `pkcs8-encrypted`；没有返回私钥时为空串 |
| `keyType` / `keyBits` / `keyCurve` | string / int / string | 密钥参数 |
| `info` | object | `{ subjectText, sans, keyUsage, extendedKeyUsage, basicConstraints, publicKey, signatureAlgorithm, challengePasswordPresent, signatureValid, fingerprintSha256 }` |
| `textView` | string | OpenSSL `req -text` 体例的文本视图（挑战口令值已脱敏）；命令行工具不可用时为空串 |
| `publicKeyFingerprint` | string | CSR 公钥的 SPKI SHA-256 指纹 |
| `digest` | string | 本次实际使用的签名摘要；为空表示按密钥类型自动选择 |

`info.sans[]` 形如 `{ "type": "dns", "value": "example.com" }`；`info.basicConstraints` 为 `{ isCa, pathLen }`，请求里没有该扩展时为 `null`（叶证书预设即如此）。

### 错误

`MISSING_FIELD`、`INVALID_FIELD`、`UNSUPPORTED_ALGORITHM`、`UNSUPPORTED_FORMAT`、`INVALID_KEY`、`INVALID_CERT`、`KEY_MISMATCH`。

### 警告

`CLI_UNAVAILABLE`（文本视图未生成；其余字段照常返回）。

> `from-cert` 模式要求私钥与源证书配对，否则返回 `KEY_MISMATCH`。
> `challengePasswordPresent` **只报存在性**，口令值绝不回显（见 AGENTS.md §4.5）。
> `privateKeyPassphrase` 绝不写入响应或日志；响应里只会出现加密后的私钥。

### 签名摘要的兼容性

`digest` 与**实际签名密钥**绑定，兼容性由上游决定：

| 密钥算法 | 可用摘要 |
| --- | --- |
| RSA / EC | `SHA-256` / `SHA-384` / `SHA-512`（**不含 `SM3`**） |
| SM2 | `SM3` |
| Ed25519 / Ed448 | 无（没有摘要概念） |
| ML-DSA / SLH-DSA | 无（后量子签名走无摘要路径，没有摘要概念） |

`ML-KEM` **不能签名**，不出现在上表涉及的场景里。

不兼容的组合直接返回 `UNSUPPORTED_ALGORITHM`，**不静默回落**成默认摘要。
`GET /api/v1/tools/csr-gen/presets` 的 `digests` 字段给出同一份映射，客户端据此渲染选项。

---

## csr-parse

解析 PKCS#10 CSR。

### 请求

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `input` | object | 是 | `PemBundle` |

### 响应

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `subject` | array | 主体 RDN 条目 `[{ field, value }]` |
| `subjectText` | string | 主体单行文本（OpenSSL 风格） |
| `sans` | array | 主体备用名条目 `[{ type, value }]`（`type` ∈ `dns` \| `ip` \| `email` \| `uri` \| `registeredId`） |
| `publicKey` | object | `{ algorithm, bits, curve }` |
| `signatureAlgorithm` / `signatureAlgorithmOid` | string | 签名算法短名 / 点分 OID |
| `extensions` | array | 请求扩展 `[{ nid, oid, name, critical, value }]` |
| `fingerprintSha256` | string | CSR 的 SHA-256 指纹 |
| `challengePasswordPresent` | bool | 是否携带挑战口令（**只报存在性，绝不回显口令值**） |
| `signatureValid` | bool | CSR 自签名是否校验通过 |
| `pem` | string | CSR 的 PEM 文本（规范化后的） |
| `textView` | string | OpenSSL `req -text` 体例的文本视图；命令行工具不可用时为空串 |

### 错误

`INVALID_CSR`、`INVALID_PEM`、`INVALID_DER`。

### 警告

`CLI_UNAVAILABLE`（文本视图未生成；其余字段照常返回）。

> CSR 的 SAN 以结构化条目返回（`{ type, value }`），不再使用 OpenSSL 前缀字符串。

---

## csr-check

对一张 CSR 做合规体检，按固定规则逐条给出 `pass` / `warn` / `fail` 结论；
只**报告**问题，不修改请求。

### 请求

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `input` | object | 是 | `PemBundle`：待体检的 CSR |
| `expectedType` | string | 否 | 预期用途预设（与 `csr-gen` 的 `certType` 同一取值域）；为空表示不比对扩展密钥用途 |

### 响应

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `checks` | array | 逐条结论 `[{ id, level, message, index }]`；`level` ∈ `pass` \| `warn` \| `fail`，`index` 是相关 SAN 条目下标（`-1` 表示不针对具体条目） |
| `summary` | object | `{ pass, warn, fail }` 计数 |
| `subject` / `subjectText` | array / string | 主体 RDN 条目与单行文本 |
| `sans` | array | 结构化备用名 `[{ type, value }]` |
| `publicKey` | object | `{ algorithm, bits, curve }` |
| `signatureAlgorithm` | string | 签名算法短名 |
| `fingerprintSha256` | string | CSR 的 SHA-256 指纹 |

`checks[].id` 是稳定的机器可读标识，客户端据此取本地化文案；`message` 是英文兜底文案。
当前规则：`signature-valid`、`subject-present`、`san-present`、`cn-in-san`、`san-wildcard`、
`san-ip`、`san-duplicate`、`key-strength`、`eku-match`、`email-match`、`challenge-password`。

### 错误

`MISSING_FIELD`、`INVALID_FIELD`、`INVALID_CSR`、`INVALID_PEM`、`INVALID_DER`。

> 体检不涉及私钥；响应不会回显 CSR 里的任何原始输入文本。

---

## pem-der

PEM ↔ DER 互转。

### 请求

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `input` | object | 是 | `{ data, format }`；`format` ∈ `auto` \| `pem` \| `der` \| `base64` \| `hex` |
| `type` | string | 否 | `cert` \| `key` \| `csr` \| `crl` \| `any`（默认 `any`） |
| `to` | string | 是 | `pem` \| `der` |
| `label` | string | 否 | 输出 PEM 的标签；为空时沿用源标签 |

### 响应

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `output` | object | `{ data, format, encoding }`；`data` 在 `to: der` 时是 base64，`encoding` 为 `base64` / `utf8` |
| `labels` | array | 输入中识别到的 PEM 标签列表 |
| `blockCount` | int | 输出块数 |

### 错误

`INVALID_PEM`、`INVALID_DER`、`UNSUPPORTED_FORMAT`、`MISSING_FIELD`。

> `to: der` 时**只允许一个块**：DER 装不下多个对象。单个输入的 PEM 块上限 64。

---

## asn1-view

ASN.1 结构树可视化。

### 请求

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `input` | object | 是 | `PemBundle`（PEM 会先剥掉外壳） |
| `maxDepth` | int | 否 | 最大展开深度；`0` 或省略表示默认 32，上限 64 |

### 响应

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `length` | int | 输入字节长度 |
| `tree` | object | 根节点（见下表） |
| `nodeCount` | int | 解析出的节点总数 |
| `depth` | int | 实际展开到的深度 |
| `maxDepth` | int | 生效的深度上限 |
| `hexDump` | string | 十六进制转储 |

`tree` 的节点字段：`offset`（tag 字节的绝对偏移）、`tag`、`class`（0 通用 / 1 应用 / 2 上下文 / 3 私有）、`number`（tag 编号）、`constructed`、`length`、`value`（十六进制）、`truncated`（因超出深度未展开）、`children`（子节点数组）。

### 错误

`INVALID_DER`、`INVALID_PEM`、`TOO_LARGE`、`TOO_MANY_ITEMS`。

> 限额：请求体 **1 MB**；解析深度上限 64、节点数上限 10000，超出返回 `TOO_LARGE` / `TOO_MANY_ITEMS`。

---

## cert-chain-parse

解析并排序证书链（PEM bundle）。

### 请求

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `bundle` | object | 是 | `PemBundle`（多张证书） |
| `fingerprints` | array | 否 | 需要计算的指纹算法；为空时只算 `["SHA256"]` |

`fingerprints` 的合法取值与 [cert-parse](#cert-parse) 相同。

### 响应

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `count` | int | 证书数量 |
| `chain` | array | `[{ pem, info, role, link, validity, fingerprints, publicKey }]`（已排序，叶 → 根） |
| `ordered` | bool | 输入是否已按序排列 |
| `missingRoot` | bool | 是否缺少根证书 |
| `selfSigned` | bool | 根证书是否自签名 |
| `linkBasis` | string | 链上相邻证书的连接判定依据：`name+signature`（名字与签名都通过）\| `name`（仅名字对得上）\| `signature`（仅签名验得过）\| `none`；单张证书（无相邻连接）时为空串 |
| `signaturesVerified` | int | 用上一级公钥验签通过的连接数 |
| `linkVerified` | bool | 主链上的连接是否**全部**通过验签；单张证书时为 `false` |

`info` 的字段与 [cert-parse](#cert-parse) 的 `certificate` 相同。

链条目的附加字段：

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `role` | string | 链中角色：`leaf`（叶）\| `intermediate`（中间 CA）\| `root`（根）\| `unlinked`（无法接入主链） |
| `link` | object | `{ method, ok, reason, basis, nameLinked, signatureVerified, verified, verifyReason }`：与上一级的连接方式与断链诊断 |
| `link.method` | string | `leaf`（链起点）\| `keyid`（AKID ↔ SKID 匹配）\| `name`（按名称匹配）\| `self`（自签名） |
| `link.ok` | bool | 连接是否成立 |
| `link.reason` | string | 断链原因：`keyid_mismatch`（密钥标识符不匹配）\| `missing_intermediate`（缺中间 CA）\| `unlinked`（多余证书）；正常时为空 |
| `link.basis` | string | 连接判定依据：`name+signature`\| `name`\| `signature`\| `none`；链起点（无上一级）为空 |
| `link.nameLinked` | bool | 子证书的签发者与上一级证书的主体是否同名 |
| `link.signatureVerified` | bool | 子证书签名能否用上一级证书的公钥验证通过 |
| `link.verified` | bool | 该连接是否名字与签名都通过 |
| `link.verifyReason` | string | 验签未通过的原因：`name_mismatch`（名字对不上）\| `signature_invalid`（签名验不过）；通过时为空 |
| `validity` | object | `{ status, daysRemaining }`，语义同 `cert-parse` 的 `validity` |
| `fingerprints` | array | `[{ algorithm, value }]`，按请求的算法顺序；计算失败的算法不出现在列表里 |
| `publicKey` | object | 公钥展开视图，字段同 `cert-parse` 的 `publicKey` |

### 错误

`INVALID_CERT`、`INVALID_PEM`、`TOO_MANY_ITEMS`、`UNSUPPORTED_ALGORITHM`。

> 证书链上限 64 张，超出返回 `TOO_MANY_ITEMS`。

### 链 PEM 的拼接形式

服务端导出的整链 PEM 采用 **RFC 7468 严格形式**（§3 Figure 3）：

- 每个块以 `-----END CERTIFICATE-----` 加一个换行收尾；
- **块与块之间恰好一个换行，没有空行**；
- 标签只使用 `CERTIFICATE`（§8 禁止生成 `CERTIFICATE CHAIN` 标签）。

解析侧按 §2 的要求忽略块之间的空白与换行差异，因此**输入**时块间空行可有可无。
> 排序优先按 **AKID ↔ SKID** 匹配，退回主体 / 签发者文本；同一层有多个候选时按输入顺序取第一个（稳定排序）。
> `ordered: false` **只**表示输入需要重排，**不是**错误。

---

## cert-chain-verify

验证证书链。

### 请求

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `bundle` | object | 是 | `PemBundle` |
| `trustedRoots` | array | 否 | 受信任根证书列表（每项一个 `PemBundle`）；为空时用链内的自签名根作隐含信任锚 |
| `atTime` | string | 否 | 验证时刻（RFC3339）；为空时按当前时间 |
| `host` | string | 否 | 校验主机名匹配；为空时不做名字匹配 |

### 响应

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `valid` | bool | 整链是否可信 |
| `errors` | array | `[{ code, message, depth }]`；`code` 是 `X509_V_ERR_*` 名，`depth` 为出错深度（0 为待验证证书本身） |
| `details` | array | `[{ subject, issuer, valid, reason }]` |
| `hostnameMatch` | bool | 主机名是否匹配（保留字段，等价于 `hostnameStatus === "match"`） |
| `hostnameStatus` | string | 主机名三态：`match`（匹配）\| `mismatch`（不匹配）\| `notChecked`（未做主机名校验，`host` 为空） |
| `hostnameError` | string | 主机名不匹配的**稳定码**：`hostnameMismatch`（名字对不上）\| `invalidCertificate`（证书无法用于主机名校验）\| `hostnameUnknown`（其他）；未做校验时为空 |
| `implicitTrust` | bool | 是否使用了「链内自签名根」作为隐含信任锚 |
| `chainPem` | string | 主链（叶 → 根）拼好的整链 PEM，块间恰好一个换行 |

### 错误

`INVALID_CERT`、`INVALID_PEM`、`INVALID_TIME`、`TOO_MANY_ITEMS`。

### 警告

`EXPIRED_CERT`、`NOT_YET_VALID`、`SELF_SIGNED_CERT`、`UNTRUSTED_CHAIN`。

> 验证**不通过**是**业务结果**，返回 `200` + `valid: false`。
> **本项目尚未接入默认信任路径**（见 [接入计划](../../roadmap.md#71-tongsuo-go-能力接入与边界整理)）：`trustedRoots` 为空时把链内的自签名根当作隐含信任锚，此时 `valid: true` **只**说明链内自洽，不代表被外部信任；`implicitTrust` 为 `true` 即表示这种情况。
> 主机名匹配**只**比对名字，不参与链可信判定。

---

## cert-chain-repair

按缺失的中间证书补全证书链。

### 请求

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `cert` | object | 是 | 叶证书 |
| `intermediates` | array | 否 | 可用于补链的中间证书列表（每项一个 `PemBundle`）；**v0.5.0 新增的可选字段** |
| `trustedRoots` | array | 否 | 受信任根证书列表（每项一个 `PemBundle`）；同样参与补链 |

### 响应

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `chainPem` | array | 补全后的链（叶 → 根） |
| `chainPemText` | string | 补全后的整链 PEM 文本（块间恰好一个换行），便于直接复制或下载 |
| `addedCount` | int | 补充的证书数 |
| `addedFroms` | array | 每张补充证书的来源（`intermediates` / `trustedRoots`） |
| `reachedRoot` | bool | 是否到达自签名根或受信任根 |
| `note` | string | 结论枚举：`reached_root` \| `already_complete` \| `missing_intermediate` |

### 错误

`INVALID_CERT`、`INVALID_PEM`、`TOO_MANY_ITEMS`。

> **纯本地**：只从 `intermediates` 与 `trustedRoots` 里挑，**不**联网下载（出网能力在 v0.7.0 之后）。

---

## revocation-check

用 CRL 检查证书吊销状态。内置示例选用测试 CRL 有效期内的判定时刻。

### 请求

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `cert` | object | 是 | 待检查证书 |
| `crl` | object | 是 | CRL（`PemBundle`） |
| `issuer` | object | 否 | 签发者证书；提供时**先验签再判定** |
| `atTime` | string | 否 | 判定时刻（RFC3339）；为空时按当前时间 |

### 响应

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `status` | string | `good` \| `revoked` \| `unknown` \| `unverified` |
| `signatureVerified` | bool | CRL 签名是否已验证 |
| `serial` | string | 证书序列号（大写十六进制） |
| `revokedAt` | string | 吊销时间；未吊销时为零值 |
| `reasonCode` | int | 吊销原因码；未吊销为 `-1` |
| `reasonText` | string | 原因名（如 `keyCompromise`） |
| `crlNumber` | int | CRL Number 扩展值 |
| `crlThisUpdate` / `crlNextUpdate` | string | CRL 的时间窗 |

### 错误

`INVALID_CERT`、`INVALID_CRL`、`INVALID_PEM`、`INVALID_TIME`。

### 警告

`CRL_UNVERIFIED`（未提供 `issuer` 时）。

> 服务端**必须**先校验 CRL 签名与有效期，再判断吊销状态；验签失败**直接**返回 `INVALID_CRL`，不给任何吊销结论。
> 未提供 `issuer` 时**绝不**返回 `good`：最多给出 `revoked`（有正面证据）或 `unverified`（无结论）。
> 过期的 CRL 一律拒绝（`INVALID_CRL`），无论结论是正是负。

---

## crl-parse

解析证书吊销列表。

### 请求

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `input` | object | 是 | `PemBundle` |

### 响应

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `issuer` | array | 签发者 RDN 条目 `[{ field, value }]` |
| `issuerText` | string | 签发者单行文本（OpenSSL 风格） |
| `thisUpdate` / `nextUpdate` | string | 本次 / 下次更新时间（RFC3339）；`nextUpdate` 缺失时为零值 |
| `signatureAlgorithm` / `signatureAlgorithmOid` | string | 签名算法短名 / 点分 OID |
| `number` | int | CRL Number 扩展值；无该扩展为 `-1` |
| `version` | int | CRL 版本（`1` = v1，`2` = v2） |
| `revoked` | array | `[{ serial, revokedAt, reasonCode, reasonText }]` |
| `pem` | string | CRL 的 PEM 文本（规范化后的） |
| `textView` | string | OpenSSL `crl -text` 体例的文本视图；命令行工具不可用时为空串 |

### 错误

`INVALID_CRL`、`INVALID_PEM`、`TOO_MANY_ITEMS`。

### 警告

`CLI_UNAVAILABLE`（文本视图未生成；其余字段照常返回）。

> 吊销条目上限 10000。
> `serial` 为**空字符串**表示序列号超过 64 位：当前读取路径使用 64 位序列号入口，尚未接入无损读取，此时**不**输出错误值。

---

## crl-gen

生成证书吊销列表。

### 请求

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `issuerCert` | object | 是 | 签发者证书（须为带 SKID 的 CA 证书） |
| `issuerKey` | object | 是 | `{ data, format, passphrase? }` |
| `number` | string | 否 | CRL 编号（十六进制）；为空时自动生成 |
| `thisUpdate` / `nextUpdate` | string | 否 | 有效期（RFC3339）；`thisUpdate` 为空时用当前时间 |
| `revoked` | array | 否 | `[{ cert, revokedAt?, reasonCode }]` |

### 响应

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `crlPem` | string | CRL 的 PEM |
| `crlDerBase64` | string | CRL 的 DER（base64） |
| `issuerText` | string | 签发者单行文本 |
| `number` | int | CRL 编号 |
| `thisUpdate` / `nextUpdate` | string | 实际生效的时间窗 |
| `revokedCount` | int | 写入的吊销条目数 |

### 错误

`INVALID_CERT`、`INVALID_KEY`、`KEY_MISMATCH`、`INVALID_FIELD`、`INVALID_TIME`、`TOO_MANY_ITEMS`。

> 原因码取 RFC 5280 §5.3.1，码值 `7` 为保留值，**禁止**使用（返回 `INVALID_FIELD`）。
> 当前吊销项**只接受证书**，按序列号吊销尚未接入；见 [接入计划](../../roadmap.md#71-tongsuo-go-能力接入与边界整理)。
> 签发者证书必须带 SKID，否则返回 `INVALID_CERT`；`nextUpdate` 必须晚于 `thisUpdate`。
> 吊销条目上限 10000。

---

## ocsp-request

生成 OCSP 请求（DER）。

### 请求

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `cert` | object | 是 | 待查询证书 |
| `issuer` | object | 是 | 签发者证书 |
| `hash` | string | 否 | `SHA1`（默认）\| `SHA256` \| `SM3` |

### 响应

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `hash` | string | 实际哈希算法 |
| `derBase64` | string | 请求 DER（base64） |
| `derHex` | string | 请求 DER（hex） |
| `length` | int | 字节长度 |

### 错误

`INVALID_CERT`、`KEY_MISMATCH`、`UNSUPPORTED_ALGORITHM`。

---

## ocsp-response

解析 OCSP 响应。

### 请求

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `response` | object | 是 | `PemBundle`（自动识别 DER / base64 / hex） |
| `cert` | object | 是 | 被查询证书 |
| `issuer` | object | 是 | 签发者证书 |
| `trustedRoots` | array | 否 | 响应签名的信任根；为空时**不验签** |

> 前端示例填齐响应与证书材料，使用仅供解析和验签演示的历史测试响应，不表示证书当前吊销状态。

### 响应

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `status` | int | 响应级状态码（`0` 表示 successful） |
| `statusText` | string | 响应级状态说明 |
| `certStatus` | string | `good` \| `revoked` \| `unknown` |
| `signatureVerified` | bool | 响应签名是否已验证 |
| `producedAt` / `thisUpdate` / `nextUpdate` | string | 时间 |
| `revocationTime` | string | 吊销时间 |
| `reasonCode` | int | 吊销原因码；无原因时为 `-1` |
| `reasonText` | string | 原因名 |
| `responderCount` | int | 响应内嵌的响应者证书数 |

### 错误

`INVALID_CERT`、`INVALID_DER`、`MISSING_FIELD`、`SIGNATURE_INVALID`。

### 警告

`CRL_UNVERIFIED`（未提供 `trustedRoots` 时）。

> 响应签名校验需要 `trustedRoots`：未提供时**不**验签，`signatureVerified` 为 `false`，
> 此时响应内容只被解读，**不能**据此相信结论。
> `cert` 与 `issuer` 必填：响应里的 CertID 需要它们才能定位目标证书。

---

## cert-gen

签发证书（自签或由 CA 签发）。

### 请求

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `signMode` | string | 是 | `self`（自签）\| `ca`（由 CA 签发） |
| `issuer` | object | `ca` 时是 | `{ cert, key: { data, format, passphrase? } }` |
| `subject` | object | `self` 时是 | 主体 DN（用 `csr` / `templateCert` 时可省） |
| `csr` | object | 二选一 | `PemBundle`；公钥取自 CSR |
| `templateCert` | object | 二选一 | `PemBundle`；**只**复用其公钥与有效期 |
| `subjectOverride` | object | 否 | 逐项覆盖主体字段 |
| `key` | object | 否 | `{ type, bits, curve }`；`type` ∈ `RSA` \| `SM2` \| `EC` \| `Ed25519` \| `Ed448` \| 后量子签名算法（`ML-DSA-*` \| `SLH-DSA-*`，取值见 [keys.md](keys.md#后量子算法取值域)）。`ML-KEM` 只能密钥封装，**不能签名** |
| `existingPrivateKey` | object | 否 | 使用已有私钥 |
| `notAfterDays` | int | 否 | 有效期天数，默认 365 |
| `notAfter` | string | 否 | 绝对失效时间（RFC3339），优先于 `notAfterDays` |
| `serial` | string | 否 | 序列号（十六进制）；缺省随机生成 |
| `sans` / `keyUsages` / `extKeyUsages` | array | 否 | 扩展 |
| `basicConstraints` | object | 否 | `{ isCa, pathLen }` |

### 响应

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `certPem` | string | 新证书的 PEM |
| `privateKeyPem` | string | 新生成密钥时的 PKCS#8 私钥 |
| `chainPem` | array | `ca` 模式下为「叶 → 签发者」；`self` 模式只有叶证书 |
| `serial` | string | 序列号（大写十六进制） |
| `subjectText` / `issuerText` | string | 主体 / 签发者单行文本 |
| `notBefore` / `notAfter` | string | 有效期（RFC3339） |
| `keyType` / `keyBits` / `keyCurve` | string / int / string | 新证书公钥参数 |

### 错误

`MISSING_FIELD`、`INVALID_FIELD`、`INVALID_CERT`、`INVALID_KEY`、`KEY_MISMATCH`、
`NOT_AFTER_BEFORE_NOW`、`SERIAL_INVALID`、`INVALID_TIME`、`UNSUPPORTED_FORMAT`。

> `ca` 模式**必须**校验签发者私钥与签发者证书是否配对；`self` 模式校验公钥与签名私钥是否配对。两者不匹配均返回 `KEY_MISMATCH`。
> SKID / AKID **默认自动补齐**：CA 模式下叶证书的 AKID 取自签发者证书的 SKID。
> 当前 `templateCert` **不**拷贝扩展；扩展 DER 写入与复制策略尚未接入，见接入计划。
> 当前 `serial` 必须落在正 `int64` 范围，超出返回 `SERIAL_INVALID`。

---

## pfx-pack

打包 PKCS#12。

### 请求

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `cert` | object | 是 | 叶证书 |
| `key` | object | 是 | 与证书配对的私钥（`KeyInput`） |
| `caCerts` | array | 否 | 随包的 CA 链（每个一项 `PemBundle`） |
| `passphrase` | string | 否 | 容器口令；为空表示不加密 |
| `friendlyName` | string | 否 | 友好名称 |

### 响应

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `base64` | string | PKCS#12 容器的 DER（base64） |
| `length` | int | 字节长度 |
| `encoding` | string | 固定 `base64` |

### 错误

`INVALID_CERT`、`INVALID_KEY`、`KEY_MISMATCH`、`INVALID_PKCS12`、`TOO_MANY_ITEMS`。

### 警告

`LOSSY_FORMAT`（口令为空时，容器不受口令保护）。

---

## pfx-parse

解析 PKCS#12。

### 请求

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `container` | object | 是 | `PemBundle`（DER / base64 / hex） |
| `passphrase` | string | 否 | 容器口令 |

### 响应

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `hasPrivateKey` | bool | 容器是否含私钥 |
| `certificate` | object | 主证书的元信息（无证书时为 `null`） |
| `privateKeyPem` | string | 容器内私钥的 PKCS#8 PEM |
| `certPem` | string | 主证书的 PEM；容器不含证书时为空串 |
| `caCertificates` | array | 随包 CA 链的元信息 |
| `caPems` | array | 随包 CA 链的 PEM，顺序与 `caCertificates` 一致 |
| `caCount` | int | CA 证书数量 |

### 错误

`INVALID_PKCS12`、`PASSPHRASE_INCORRECT`、`INVALID_CERT`、`MISSING_FIELD`、`UNSUPPORTED_PKCS12_LEGACY`。

> `UNSUPPORTED_PKCS12_LEGACY` 表示容器用了**旧版加密方案**（legacy PBE）：
> 这类容器即使用对口令也解不开，且本项目**不**实现自研兜底解密。
> 遇到它请用支持该算法的工具重新打包（见 [docs/upstream/tongsuo-go-issues.md](../../upstream/tongsuo-go-issues.md)）。

---

## pfx-change-password

修改 PKCS#12 口令。

### 请求

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `container` | object | 是 | `PemBundle` |
| `oldPassphrase` | string | 是 | 原口令 |
| `newPassphrase` | string | 是 | 新口令 |

### 响应

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `base64` | string | 改密后的容器（base64） |
| `length` | int | 字节长度 |
| `encoding` | string | 固定 `base64` |

### 错误

`INVALID_PKCS12`、`PASSPHRASE_INCORRECT`、`MISSING_FIELD`、`UNSUPPORTED_PKCS12_LEGACY`。

> ⚠️ 只支持**本库打包**的容器：当前尚未开放外部容器改密，接入与互通验收见接入计划。
> 两个口令都必填：缺任一返回 `MISSING_FIELD`。
> 容器若使用**旧版加密方案**（legacy PBE），返回 `UNSUPPORTED_PKCS12_LEGACY` —— 这类容器解不开，且本项目不做自研兜底。

---

## p7b-pack

打包 PKCS#7（DER / PEM）。

### 请求

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `certs` | array | 是 | 待打包证书（每个一项 `PemBundle`），上限 64 |

### 响应

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `pem` | string | 证书袋的 PEM |
| `derBase64` | string | 证书袋的 DER（base64） |
| `length` | int | DER 字节长度 |
| `certCount` | int | 打包的证书数量 |

### 错误

`INVALID_CERT`、`INVALID_PKCS7`、`MISSING_FIELD`、`TOO_MANY_ITEMS`。

> 只支持**证书袋**：签名 / 加密容器不在本版范围。

---

## p7b-extract

从 PKCS#7 中提取证书。

### 请求

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `container` | object | 是 | `PemBundle`（自动识别 DER / base64 / hex） |

### 响应

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `certificates` | array | 提取出的证书元信息 |
| `count` | int | 证书数量 |
| `pems` | array | 提取出的证书 PEM |

### 错误

`INVALID_PKCS7`、`INVALID_PEM`、`INVALID_DER`、`TOO_MANY_ITEMS`。

---

## caa-gen

生成 CAA（证书颁发机构授权）记录。

### 请求

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `domain` | string | 是 | 域名 |
| `records` | array | 是 | `[{ flags?, tag, value }]`；`tag` ∈ `issue` \| `issuewild` \| `iodef` |
| `ttl` | int | 否 | TTL 秒数；`0` 表示不输出 TTL |

### 响应

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `domain` | string | 域名 |
| `records` | array | `[{ flags, tag, value, zone }]` |
| `zoneLines` | array | 可直接粘贴到区域文件的行（含 TTL） |
| `count` | int | 记录数量 |

### 错误

`MISSING_FIELD`、`INVALID_FIELD`。

> 纯字符串拼装，**不**涉及密码学运算；记录数上限 32。

---

## cert-chain-fetch

从目标主机获取证书链（需出网）。

> 工具按**凭据画像**分别握手：同一站点可能同时挂多张不同算法的单证书
> （nginx 的 RSA + ECDSA + SM2 并存），也可能提供 NTLS 的签名 + 加密双证书。
> 只有分别握手才能把它们全部取到。

### 请求

JSON：`POST /api/v1/tools/cert-chain-fetch`。

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `host` | string | 是 | 目标主机 |
| `port` | number | 否 | 默认 `443` |
| `serverName` | string | 否 | SNI，缺省用 `host` |
| `timeoutMs` | int | 否 | 超时，默认 `30000` |
| `depth` | int | 否 | 链深度上限，默认 `5`，最大 `10` |
| `probes` | array | 否 | 要探测的凭据画像，缺省为全部 |

`probes` 的合法取值：

| 取值 | 含义 |
| --- | --- |
| `tls-default` | 不加约束的 TLS 基线：服务端按自己的偏好选证书 |
| `tls-rsa` | 收窄到 RSA 认证的套件与签名算法 |
| `tls-ecdsa` | 收窄到 ECDSA 认证的套件与签名算法 |
| `rfc8998` | 国密 TLS 1.3 严格模式（RFC 8998，单 SM2 证书） |
| `ntls` | 国密 TLCP 双证书（签名证书 + 加密证书） |

> 出现未知取值返回 `INVALID_FIELD`，**不**静默忽略。

### 响应

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `host` / `port` | string / number | 回显目标 |
| `chainPem` | string | **首条链**的完整链 PEM（叶证书在前） |
| `chainSummary` | object | **首条链**的 `{ count, subject, issuer, notBefore, notAfter, selfSigned, chainValid, chainErrors[], verified }` |
| `probes` | array | 各画像的探测结论 `[{ id, supported, reason?, protocol?, cipher?, version? }]` |
| `chains` | array | 抓到的全部证书链，见下 |

`chains[]` 的每一项：

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `id` | string | 凭据画像标识 |
| `protocol` | string | 协议模式名（`TLS` / `NTLS` / `RFC8998`） |
| `version` | string | 协商出的版本短名 |
| `cipher` | string | 协商出的套件名 |
| `role` | string | 链的角色：`leaf` / `sign` / `enc` |
| `chainPem` | string | 该链的 PEM（叶证书在前） |
| `chain` | object | 该链的解析结果，**与 `cert-chain-parse` 同构**（`count` / `chain[]` / `ordered` / `missingRoot` / `selfSigned`） |
| `certificate` | object | 该链的叶证书摘要与链验证结论 |

`chains[].role` 取值：`leaf`（普通单证书）、`sign`（NTLS 签名证书）、
`enc`（NTLS 加密证书）。

> **兼容字段**（`chainPem` / `chainSummary`）取**第一条链**，
> 与旧版「一次握手拿到的链」语义一致。
> `chains` 已按叶证书去重：同一张证书被多个画像命中时只保留一份，
> 且保留**更具体**的画像标识（`tls-rsa` 优于 `tls-default`）。
> NTLS 的签名链与加密链叶证书不同，因此**两条都在** `chains` 里。

### 错误

`SSRF_BLOCKED`、`DNS_ERROR`、`TLS_ERROR`、`HOST_UNREACHABLE`、`UPSTREAM_TIMEOUT`、
`NETWORK_DISABLED`、`INVALID_DOMAIN`、`INVALID_FIELD`。

> 私网 / 环回 / 链路本地地址**一律**被拦截（`SSRF_BLOCKED`）。
> 端口只允许固定白名单（43 / 53 / 80 / 443 / 853 / 8443 / 9443），
> 其它端口同样返回 `SSRF_BLOCKED`。
> 只返回服务端在 TLS 握手中**实际发送**的证书，工具**不**补链。
> 全部画像都失败时返回**第一个**有代表性的错误：策略类错误
> （`SSRF_BLOCKED` / `NETWORK_DISABLED`）优先于握手失败。

---

## ct-search

查询证书透明度日志（需出网）。

> 出网经 **netguard** 守卫：主机固定为 CT 查询服务、端口固定 443，
> 用户输入只影响查询参数（不存在把请求指向内网的路径）。

### 请求

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `domain` | string | 是 | 域名 |
| `matchType` | string | 否 | `exact`（默认）\| `contains` \| `wildcard` |
| `limit` | int | 否 | 返回条数，默认 20（1–100） |
| `timeoutMs` | int | 否 | 超时，默认 `5000` |

### 响应

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `domain` | string | 被查询的域名 |
| `matchType` | string | 实际使用的匹配方式 |
| `count` | int | 返回的条目数 |
| `totalCount` | int | 匹配到的条目总数（可能大于 `count`） |
| `truncated` | bool | 结果是否被条数上限截断 |
| `entries` | array | `[{ id, issuerName, commonName, nameValue, notBefore, notAfter, entryTimestamp }]` |
| `issuerNames` | array | 出现过的签发 CA（去重后按字典序） |
| `earliestNotBefore` | string | 最早的生效时间 |
| `latestNotAfter` | string | 最晚的失效时间 |

### 错误

`MISSING_FIELD`、`INVALID_FIELD`、`INVALID_DOMAIN`、`UPSTREAM_ERROR`、
`UPSTREAM_TIMEOUT`、`NETWORK_DISABLED`、`SSRF_BLOCKED`。

> 匹配语义：`exact` 要求证书名**等于**域名；`contains` 要求证书名包含该域名
> （按标签边界，`notexample.com` 不算包含 `example.com`）；
> `wildcard` 只匹配子域。

---

## domain-verify

域名所有权验证（需出网）。

### 请求

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `type` | string | 是 | `dns-txt` \| `dns-cname` \| `http-file` |
| `domain` | string | 是 | 域名 |
| `expected` | string | 是 | 期望值 |
| `filePath` | string | `http-file` 时是 | 文件路径（相对站点根） |
| `resolvers` | array | 否 | 自定义 DNS 服务器，形如 `1.1.1.1:53`，最多 8 个 |
| `timeoutMs` | int | 否 | 超时，默认 `5000` |

### 响应

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `type` / `domain` / `expected` | string | 回显请求 |
| `matched` | bool | 是否匹配 |
| `perResolver` | array | `[{ resolver, values[], matched, error }]`（DNS 方式） |
| `httpStatus` | number | HTTP 方式的状态码 |
| `bodyPreview` | string | 响应体预览（最多 512 字节） |

### 错误

`INVALID_DOMAIN`、`INVALID_FIELD`、`MISSING_FIELD`、`DNS_ERROR`、`UPSTREAM_ERROR`、
`UPSTREAM_TIMEOUT`、`SSRF_BLOCKED`、`NETWORK_DISABLED`。

> DNS 方式逐台解析器给结论，**任一匹配即总体匹配**；单台失败不返回错误，
> 记在对应 `perResolver[].error` 里。
> HTTP 方式固定访问 `https://<域名>/<路径>`，只有 `200` 且内容（忽略首尾空白）完全一致才算匹配。
> 自定义解析器同样要过出网防护，私网地址会被拦截。

---

## oid-lookup

OID（对象标识符）树状查询（**不出网**）。

### 请求

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `oid` | string | 否 | 待查询的对象标识符；空表示浏览**根节点**（`0` / `1` / `2`） |
| `query` | string | 否 | 搜索词；按 OID、英文名、中文名、说明与别名做子串匹配 |
| `offset` | int | 否 | 分页偏移量，默认 `0` |
| `limit` | int | 否 | 单页条数，默认 `50`，上限 `200` |

> `oid` 与 `query` **互斥**：同时给出返回 `INVALID_FIELD`。
> 两者都不给时返回**根节点**。
> `oid` 会被归一化：去掉空白、`OID:` 前缀与首尾的点（` OID:1.2.3. ` → `1.2.3`）。

### 响应

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `mode` | string | 查询模式：`root` \| `node` \| `search` |
| `oid` | string | 规范化后的查询 OID；搜索模式为空串 |
| `query` | string | 规范化后的搜索词；非搜索模式为空串 |
| `matched` | bool | 是否命中精确节点 |
| `node` | object \| null | 命中的节点；未命中时为 `null` |
| `path` | array | 命中节点的祖先链（从根到父节点）；未命中时是最近祖先的路径（含最近祖先自身） |
| `pathChildren` | object | 祖先链各层的子节点，键为父 OID |
| `children` | array | 命中节点的直接子节点（已分页） |
| `total` | number | 子节点总数；搜索模式下是命中总数 |
| `offset` / `limit` | number | 本页的分页参数 |
| `hasMore` | bool | 是否还有下一页 |
| `matches` | array | 搜索结果 `[{ node, path }]`；非搜索模式为空数组 |
| `nearestOid` | string | 未命中时的最近祖先 OID |
| `missingSuffix` | string | 相对最近祖先缺失的弧后缀（如 `.9999`） |
| `dataVersion` | string | 数据集版本 |

`node` 的字段：

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `oid` | string | 点分十进制对象标识符 |
| `arc` | string | 末弧号 |
| `name` | string | 官方英文名 |
| `nameZh` | string | 中文名 |
| `description` | string | 官方英文说明 |
| `descriptionZh` | string | 中文说明 |
| `kind` | string | `root` \| `branch` \| `leaf` |
| `status` | string | `current` \| `reserved` \| `deprecated` \| `obsolete` |
| `source` | string | 来源标注，如 `RFC 5280` |
| `sourceUrl` | string | 来源链接；无链接时为空串 |
| `aliases` | array | 历史别名与常见写法 |
| `childCount` | number | 直接子节点数量 |

### 错误

`INVALID_FIELD`。

> **未收录不是错误**：语法合法但不在数据集里的 OID 返回 `200`，
> `matched: false`，并给出 `nearestOid` 与 `missingSuffix`。
> 非法 OID 语法（如 `1.2.3.x`）才返回 `INVALID_FIELD`，错误**不回显**用户输入。
>
> 数据来自**内置快照**：IANA SMI / PKIX / S/MIME 注册表、IETF RFC、ITU-T 与
> GM/T 标准，**不联网**。收录范围与取舍见
> `backend/internal/tools/pki/dataset/README.md`。

---

## 相关文档

- [../README.md](../README.md) —— 通用信封与通用类型
- [../errors.md](../errors.md) —— 错误码全集
- [../../standards/03-crypto.md](../../standards/03-crypto.md) —— 密码学与 PKI 规范
