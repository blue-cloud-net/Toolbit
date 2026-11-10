# API 总览

> 状态：Stable ｜ 适用版本：v0.9.0 ｜ 最后更新：2026-11-10

本文描述 Toolbit 的 HTTP 接口约定。所有工具共用**一个分发端点**，请求与响应结构由 catalog 驱动。

工具的逐项契约见 [tools/](tools/) 目录：

| 文件 | 分类 | 工具数 |
| --- | --- | --- |
| [crypto.md](tools/crypto.md) | 加密 | 10 |
| [keys.md](tools/keys.md) | 密钥 | 7 |
| [certificates.md](tools/certificates.md) | 证书 | 24 |
| [encoding.md](tools/encoding.md) | 编码 | 9 |
| [formatting.md](tools/formatting.md) | 格式化 | 9 |
| [text.md](tools/text.md) | 文本 | 7 |
| [data.md](tools/data.md) | 数据 | 14 |
| [system.md](tools/system.md) | 系统 | 8 |
| [network.md](tools/network.md) | 网络 | 13 |
| [documents.md](tools/documents.md) | 文档 | 3 |

错误码见 [errors.md](errors.md)，管理与运维接口见 [admin.md](admin.md)。

---

## 1. 端点

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| `GET` | `/api/health` | 进程健康（DB 状态、版本、uptime） |
| `GET` | `/api/v1/meta` | 服务元信息（版本、commit、构建时间、locales、features、工具目录状态） |
| `GET` | `/api/v1/tools` | 工具目录（带 `ETag`） |
| `POST` | `/api/v1/tools/{slug}` | 执行工具（JSON 或 multipart） |
| `GET` | `/api/v1/tools/{slug}/stream` | WebSocket 流式（仅 `ssl-check`） |
| `GET` | `/api/v1/stats/summary` | 公开统计摘要 |
| `GET` | `/api/v1/stats/trend` | 公开调用趋势 |
| `GET` | `/api/v1/stats/popular` | 公开聚合（工具使用排行） |
| `GET` | `/api/v1/stats/overview` | 详细统计（需 `X-Stats-Token`） |

> `/api/v1` 为版本化前缀。v1 内**只允许**向后兼容地新增字段；删除或改变字段语义**必须**引入 v2。

---

## 2. 统一信封

### 2.1 成功

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "output": "..."
  },
  "error": null,
  "meta": {
    "durationMs": 12,
    "inputBytes": 256,
    "outputBytes": 512,
    "warnings": []
  },
  "requestId": "0193f4c2-7a1b-7c3d-9e55-8f2a1b3c4d5e"
}
```

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `code` | number | 固定为 `0` |
| `message` | string | 固定为 `"ok"` |
| `data` | object \| null | 业务结果 |
| `error` | null | 成功时恒为 `null` |
| `meta` | object | 执行元信息 |
| `requestId` | string | 请求标识，用于日志关联 |

### 2.2 失败

```json
{
  "code": 400,
  "message": "invalid field value",
  "data": null,
  "error": {
    "code": "INVALID_FIELD",
    "params": { "field": "key", "expected": 16, "actual": 24 }
  },
  "meta": {
    "durationMs": 1,
    "inputBytes": 64,
    "outputBytes": 0,
    "warnings": []
  },
  "requestId": "0193f4c2-7a1b-7c3d-9e55-8f2a1b3c4d5e"
}
```

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `code` | number | **等于 HTTP 状态码** |
| `message` | string | 英文兜底文案，**不含**用户输入 |
| `data` | null | 失败时恒为 `null` |
| `error.code` | string | 机器可读错误码，见 [errors.md](errors.md) |
| `error.params` | object | 可插值参数，可缺省 |

> `code` 同时出现在顶层与 HTTP 状态，是为了让**不支持读取状态码**的客户端也能区分结果。

### 2.3 二进制响应

文件类工具（如 `sm4-file-crypt`、`gzip-deflate`）**不**使用信封，直接返回二进制流：

| 响应头 | 说明 |
| --- | --- |
| `Content-Type` | 如 `application/octet-stream` |
| `Content-Disposition` | `attachment; filename*=UTF-8''<percent-encoded>` |
| `X-Request-Id` | 请求标识 |
| `X-Duration-Ms` | 耗时（毫秒） |
| `X-Input-Bytes` / `X-Output-Bytes` | 字节数 |
| `X-Warnings` | 警告列表（JSON 数组，元素形如 `{"code":"…","params":{…}}`）；无警告时**不**出现该头 |
| `Cache-Control` | 固定 `no-store` |

> 二进制响应**没有**信封可挂 `meta`，因此元信息与警告改走响应头。
>
> **失败时仍返回 JSON 信封**：只要错误能在响应头发出之前确定
> （参数非法、密钥不对、输入格式不对），服务端就返回标准的
> `code` / `error` 信封，而不是一个半截的二进制流。

---

## 3. meta

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `durationMs` | number | 服务端处理耗时（毫秒，向上取整） |
| `inputBytes` | number | 请求体字节数 |
| `outputBytes` | number | 响应体字节数 |
| `warnings` | array | 警告列表，见 §6 |

**必须**：`meta` 字段**只允许新增**，不得改变语义。

---

## 4. 通用类型

### 4.1 Encoding

```json
"utf8" | "hex" | "base64" | "base64url"
```

### 4.2 ByteInput / Output

```json
{ "data": "48656c6c6f", "encoding": "hex" }
```

`data` **始终**是字符串，字节序列由 `encoding` 解释。**禁止**在 JSON 中直接放二进制。

### 4.3 KeyInput

```json
{
  "data": "-----BEGIN PRIVATE KEY-----...",
  "format": "auto",
  "passphrase": "optional"
}
```

| 字段 | 取值 |
| --- | --- |
| `format` | `auto` \| `pem` \| `der` \| `hex` \| `base64` |
| `passphrase` | 可选；加密私钥必填 |

`format: auto` 的识别顺序：**PEM 头 → DER → base64 → hex**，全部失败返回 `INVALID_PEM`。

### 4.4 PemBundle

```json
{ "data": "-----BEGIN CERTIFICATE-----\n...\n-----END CERTIFICATE-----" }
```

自动识别单个 / 多个 PEM 拼接、裸 DER、base64、hex。

### 4.5 FileInput

multipart 的 `file` 字段，**单文件**，**流式**读取，**禁止**落盘。

> **文件部分必须是最后一个 part**：服务端按顺序读表单，
> 读到文件后就无法回头取后面的字段。
> 因此客户端**必须**先发所有普通字段，最后再发文件。

### 4.6 TimeInput

RFC3339 字符串，或 Unix 秒 / 毫秒整数（自动识别位数）。

### 4.7 Output

```json
{ "data": "…", "encoding": "utf8" }
```

---

## 5. 限额与限流

限流档位由 catalog 的 `rateClass` 决定。

| 档位 | 速率 / 突发 | 请求体上限 | 超时 | 典型工具 |
| --- | --- | --- | --- | --- |
| `light` | 30 rps / burst 60 | 1 MB | 5 s | base64、json-format、timestamp、cidr-calc、chmod-calc |
| `standard` | 10 rps / burst 20 | 4 MB | 15 s | symmetric-crypt、cert-parse、pfx-pack、eml-parser |
| `heavy` | 2 rps / burst 4 | 20 MB | 30 s | keygen、cert-gen、crl-gen、pfx-pack |
| `file` | 1 并发 / 1 rps | 100 MB | 180 s | sm4-file-crypt |
| `network` | 1 rps / burst 2 | 256 KB | 20 s | ssl-check、dns-lookup、ct-search、domain-verify |

**输出上限**：JSON 响应 8 MB；文件响应 400 MB（输入上限 100 MB）。

**限流响应**：

```http
HTTP/1.1 429 Too Many Requests
Retry-After: 2
X-RateLimit-Limit: 10
X-RateLimit-Remaining: 0
X-RateLimit-Reset: 1760000000
```

- 限流键：**IP**；
- **不**信任 `X-Forwarded-For`，除非显式设置 `TOOLBIT_TRUST_PROXY=true`；
- `Retry-After` 单位为**秒**。

---

## 6. warnings

`meta.warnings` 中的每一项：

```json
{ "code": "INSECURE_ECB", "params": { "mode": "ECB" } }
```

警告**不改变** HTTP 状态，也不影响 `data` 的可用性。完整列表见 [errors.md §4](errors.md)。

---

## 7. 通用响应头

| 头 | 值 |
| --- | --- |
| `Content-Type` | `application/json; charset=utf-8`（或二进制类型） |
| `Cache-Control` | `no-store` |
| `X-Request-Id` | 请求标识 |
| `X-Content-Type-Options` | `nosniff` |
| `Referrer-Policy` | `no-referrer` |

---

## 8. 请求处理顺序

服务端按以下顺序校验，**命中第一个失败即返回**：

1. 路由与工具存在性 → `TOOL_NOT_FOUND` / `TOOL_DISABLED`
2. HTTP 方法 → `METHOD_NOT_ALLOWED`
3. `Content-Type` → `UNSUPPORTED_MEDIA_TYPE`（按工具**实现能力**分流：
   支持 multipart 的工具走表单 + 二进制流通道，其余走 JSON 通道）
4. `Origin` / `Sec-Fetch-Site` → `CROSS_ORIGIN_BLOCKED`
5. 限流 → `RATE_LIMITED`
6. 请求体大小 → `TOO_LARGE`
7. 语法解码 → `INVALID_JSON` / `INVALID_FIELD`
8. 字段语义 → `INVALID_FIELD` / `MISSING_FIELD`
9. 跨字段一致性 → `KEY_MISMATCH` 等
10. 算法相关 → `UNSUPPORTED_ALGORITHM` / `KEY_SIZE_MISMATCH`

---

## 9. 跨站请求防护

- **不**开启 CORS（无 `Access-Control-Allow-Origin`）。
- 对 `POST` 等不安全方法校验 `Origin`（与 `Host` 比对）与 `Sec-Fetch-Site`。
- `Sec-Fetch-Site: cross-site` **一律拒绝**（403 + `CROSS_ORIGIN_BLOCKED`）。
- 部署在反向代理后时，反代**必须**覆写 `Origin` / `Sec-Fetch-Site`，**禁止**透传客户端伪造值。

---

## 10. 工具目录端点

```http
GET /api/v1/tools
```

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "version": 1,
    "categories": [
      { "slug": "crypto", "order": 1, "icon": "lock" }
    ],
    "tools": [
      {
        "slug": "symmetric-crypt",
        "category": "crypto",
        "order": 3,
        "enabled": true,
        "maxBodyBytes": 4194304,
        "sensitive": true,
        "autoRun": false,
        "wide": false
      }
    ]
  },
  "error": null,
  "meta": { "durationMs": 1, "inputBytes": 0, "outputBytes": 2048, "warnings": [] },
  "requestId": "…"
}
```

响应**只包含前端实际消费的字段**：分类只给 `slug` / `order` / `icon`，
工具只给 `slug` / `category` / `order` / `enabled` / `maxBodyBytes` /
`sensitive` / `autoRun` / `wide`。

- **显示名与描述不在响应里**：它们属于前端 i18n 词条
  （`frontend/src/locales/<lang>/toolMeta.json`），由前端静态装配；
- `rateClass` 与 `timeoutMs` 是纯服务端参数，也**不**下发；
- 带 `ETag`（内容哈希），客户端**应当**用 `If-None-Match` 协商；
- 缓存策略按目录来源而定：内嵌目录返回 `Cache-Control: public, max-age=60`
  （内容编译进二进制，不可能变化）；外部目录文件返回 `no-cache`，
  因为内容可在运行期被改。

---

## 11. 指令目录端点

```http
GET /api/v1/tools/nginx-config/directives?version=1.30.6
```

返回 Nginx 官方指令目录（只读静态快照）。仅 `nginx-config` 提供该端点，
其它 slug 返回 `TOOL_NOT_FOUND`。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `version` | string | 本次响应对应的目标版本 |
| `versions` | array | 可选的目标版本列表 |
| `docsVersion` | string | 快照对应的官方文档版本 |
| `source` | string | 官方文档地址 |
| `modules` | array | 模块列表 `{ name, title, buildOption, defaultBuild, commercial, docUrl }` |
| `directives` | array | 指令列表 `{ id, name, module, syntax, default, contexts, block, since, deprecated, removed, commercialParams, available, deprecatedNow, docUrl, summaryZh, summaryEn }` |

- `version` 缺省时返回快照记录的稳定版；传入不存在的版本返回 `INVALID_FIELD`；
- `commercialParams` 表示该指令**含有**仅商业订阅可用的参数，
  **不**表示指令本身不可用于开源版；
- 同样带 `ETag` 与 `Cache-Control: public, max-age=60`。

---

## 12. WebSocket 协议

仅 `ssl-check` 使用流式端点。

```http
GET /api/v1/tools/ssl-check/stream
Upgrade: websocket
```

### 12.1 客户端首帧

连接建立后**必须**在 5 秒内发送一帧 JSON，否则服务端以 `1008` 关闭：

```json
{
  "host": "example.com",
  "port": 443,
  "sni": "example.com",
  "depth": 5,
  "mode": "full",
  "checks": ["protocols", "ciphers", "features", "clients", "cert", "revocation", "caa", "hsts"],
  "clients": ["chrome", "firefox"],
  "budgetMs": 60000
}
```

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `host` | string | 是 | 目标主机 |
| `port` | int | 否 | 默认 `443` |
| `sni` | string | 否 | SNI 主机名（缺省用 `host`） |
| `depth` | int | 否 | 证书链深度上限，默认 `5`，最大 `10` |
| `mode` | string | 否 | `quick` \| `full`，默认 `full` |
| `checks` | array | 否 | 要执行的检查项；缺省按 `mode` 推导 |
| `clients` | array | 否 | 要模拟的客户端画像 id；缺省跑全部 |
| `budgetMs` | int | 否 | 总预算，默认 `60000`，上限 `180000` |

`checks` 的合法取值：`protocols` `ciphers` `features` `clients` `cert` `revocation` `caa` `hsts`；
出现未知标识返回 `INVALID_FIELD`，**不**静默忽略。

### 12.2 服务端帧

| `type` | 载荷 |
| --- | --- |
| `progress` | `{ "phase": "handshake", "done": 1, "total": 9, "item": "TLS_AES_128_GCM_SHA256" }` |
| `result` | `{ "type": "result", "data": { … }, "warnings": [ … ] }` |
| `error` | `{ "type": "error", "error": { "code": "TLS_ERROR", "message": "…", "params": {} } }` |

`progress.phase` 取值（顺序即执行顺序）：
`resolve` → `connect` → `handshake` → `certificate` → `protocols` → `ciphers` →
`features` → `clients` → `revocation` → `grade`。

`progress.total` 按本次实际启用的检查项**动态计算**，不是固定值；
`progress.item` 只在 `ciphers` / `clients` 阶段出现，表示当前正在处理的套件名或画像 id。

### 12.3 关闭码

| 码 | 含义 |
| --- | --- |
| `1000` | 正常结束 |
| `1008` | 输入非法或被策略拒绝 |
| `1011` | 服务端内部错误 |
| `1013` | 预算耗尽（超时） |

### 12.4 生命周期

- 首帧必须在上线后 5 秒内到达，否则以 `1008` 关闭；
- 心跳 ping 间隔 30 秒；
- 空闲 60 秒关闭（兜底）；
- 单次任务总预算 180 秒（完整扫描含约 50 次握手）；
- 同一 IP **同时最多 1 条**连接，超出返回 `429` + `RATE_LIMITED`（发生在升级之前）。

> 服务端只在任务结束后写 `result` 或 `error` 帧，随后立即以对应关闭码断开。
> 客户端**不应**在同一条连接上重复提交任务。

---

## 13. 调用示例

### 13.1 Base64 编码

```bash
curl -sS -X POST http://localhost:30234/api/v1/tools/base64 \
  -H 'Content-Type: application/json' \
  -d '{"operation":"encode","input":{"data":"Hello","encoding":"utf8"},"outputEncoding":"base64"}'
```

```json
{
  "code": 0,
  "message": "ok",
  "data": { "output": "SGVsbG8=" },
  "error": null,
  "meta": { "durationMs": 1, "inputBytes": 78, "outputBytes": 152, "warnings": [] },
  "requestId": "…"
}
```

### 13.2 SM4-GCM 加密

```bash
curl -sS -X POST http://localhost:30234/api/v1/tools/symmetric-crypt \
  -H 'Content-Type: application/json' \
  -d '{
    "algorithm": "SM4",
    "operation": "encrypt",
    "mode": "GCM",
    "key": { "data": "0123456789ABCDEFFEDCBA9876543210", "encoding": "hex" },
    "iv":  { "data": "000102030405060708090a0b", "encoding": "hex" },
    "input": { "data": "机密内容", "encoding": "utf8" },
    "outputEncoding": "base64"
  }'
```

### 13.3 证书解析

```bash
curl -sS -X POST http://localhost:30234/api/v1/tools/cert-parse \
  -H 'Content-Type: application/json' \
  -d '{"input":{"data":"-----BEGIN CERTIFICATE-----\n…\n-----END CERTIFICATE-----"}}'
```

### 13.4 文件加密（multipart）

⚠️ **文件部分必须是最后一个 part**：普通字段先发，文件最后发。

```bash
curl -sS -X POST http://localhost:30234/api/v1/tools/sm4-file-crypt \
  -F 'operation=encrypt' \
  -F 'mode=GCM' \
  -F 'key={"data":"0123456789ABCDEFFEDCBA9876543210","encoding":"hex"}' \
  -F 'file=@report.pdf' \
  -o report.pdf.sm4
```

解密时把 `operation` 换成 `decrypt`，文件换成上一步的产物：

```bash
curl -sS -X POST http://localhost:30234/api/v1/tools/sm4-file-crypt \
  -F 'operation=decrypt' \
  -F 'mode=GCM' \
  -F 'key={"data":"0123456789ABCDEFFEDCBA9876543210","encoding":"hex"}' \
  -F 'file=@report.pdf.sm4' \
  -o report.pdf
```

### 13.5 触发错误

```bash
curl -sS -X POST http://localhost:30234/api/v1/tools/symmetric-crypt \
  -H 'Content-Type: application/json' \
  -d '{"algorithm":"SM4","operation":"encrypt","mode":"GCM","key":{"data":"00","encoding":"hex"},"input":{"data":"x","encoding":"utf8"}}'
```

```json
{
  "code": 400,
  "message": "key size mismatch",
  "data": null,
  "error": {
    "code": "KEY_SIZE_MISMATCH",
    "params": { "field": "key", "expected": 16, "actual": 1 }
  },
  "meta": { "durationMs": 0, "inputBytes": 141, "outputBytes": 0, "warnings": [] },
  "requestId": "…"
}
```

---

## 14. 版本与兼容

- URL 路径前缀 `/api/v1`。
- v1 内**只允许**新增**可选**字段；新增字段对旧客户端**必须**可忽略。
- 改变字段语义、删除字段、改变错误码含义 → **必须**引入 `/api/v2`。
- `GET /api/v1/meta` 返回的 `version` 为**服务版本**（语义化），与 API 版本**独立**。

### 14.1 meta 端点的响应

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "name": "Toolbit",
    "version": "0.11.0",
    "commit": "abc1234",
    "builtAt": "2026-11-09T10:00:00Z",
    "goVersion": "go1.27.2",
    "locales": ["zh-CN", "en-US"],
    "defaultLocale": "zh-CN",
    "features": { "network": true, "stats": true, "rateLimit": true },
    "apiVersion": "v1",
    "catalog": {
      "schemaVersion": 1,
      "total": 104,
      "enabled": 104,
      "source": "file",
      "path": "/etc/toolbit/tools.yaml",
      "hash": "2cd9503b",
      "updatedAt": "2026-11-09T13:59:02+08:00"
    }
  },
  "error": null,
  "meta": { "durationMs": 0, "inputBytes": 0, "outputBytes": 512, "warnings": [] },
  "requestId": "…"
}
```

`catalog` 段描述**当前生效**的工具目录：

| 字段 | 说明 |
| --- | --- |
| `schemaVersion` | 目录的结构版本 |
| `total` / `enabled` | 工具总数与已启用数 |
| `source` | `embedded`（内嵌默认）或 `file`（外部文件） |
| `path` | 外部文件路径；内嵌时为空串 |
| `hash` | 目录**规范化内容**的短哈希（sha256 前 8 位） |
| `updatedAt` | 外部文件取文件修改时间；内嵌时取构建时间 |

`hash` 取自**解析后的结构**而非文件字节：注释与空白的调整不改变哈希值，
两次部署的哈希相同即配置语义一致。

---

## 15. 相关文档

- [errors.md](errors.md) —— 错误码与警告全集
- [admin.md](admin.md) —— 管理与运维接口
- [tools/](tools/) —— 逐工具契约
- [../standards/04-errors.md](../standards/04-errors.md) —— 错误处理规范
- [../architecture.md](../architecture.md) —— 架构与关键决策
