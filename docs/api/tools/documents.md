# 文档 API

> 状态：Stable ｜ 适用版本：v0.8.0 ｜ 最后更新：2026-10-29

覆盖 **3** 个文档类工具。端点均为 `POST /api/v1/tools/{slug}`。

| slug | 名称 | 请求通道 | 档位 |
| --- | --- | --- | --- |
| [markdown-preview](#markdown-preview) | Markdown 预览 | JSON | light |
| [eml-parser](#eml-parser) | EML 邮件解析 | JSON | light |
| [markdown-convert](#markdown-convert) | Markdown 转换 | JSON | light |

> `eml-parser` 本版**只**支持 JSON 输入（`input.text`），**不**支持 multipart 上传。

---

## markdown-preview

Markdown 渲染为 HTML，并生成目录。

### 请求

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `markdown` | string | 是 | Markdown 源文 |
| `flavor` | string | 否 | `gfm`（默认）\| `commonmark` |
| `allowHtml` | bool | 否 | 是否允许内嵌 HTML（默认 `false`） |
| `breaks` | bool | 否 | 单换行是否视为换行（默认 `false`） |

### 响应

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `html` | string | 渲染后的 HTML |
| `toc` | array | 目录 `[{ level, text, id }]` |

### 错误

`INVALID_FIELD`、`TOO_LARGE`。

### 安全

- `allowHtml: false`（默认）时，原始 HTML **必须**被转义；
- 输出 HTML **必须**经过 HTML 净化（禁止 `script`、事件属性、`javascript:` URL）；
- 前端渲染时**必须**在隔离容器 / 沙箱中插入，**禁止**直接 `v-html` 到主文档。

---

## eml-parser

解析 EML 邮件（RFC 5322）。

### 请求

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `input` | object | 是 | `{ text, encoding }` |
| `maxAttachmentBytes` | int | 否 | 单附件最大字节数，默认 10 MB |

### 响应

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `headers` | array | 原始头字段 `[{ name, value }]`（按出现顺序） |
| `headerMap` | object | 头字段映射（小写键） |
| `bodies` | array | `[{ contentType, charset, text, html? }]` |
| `attachments` | array | `[{ filename, mime, size, rawBase64, truncated }]` |

### 错误

`INVALID_FIELD`、`MISSING_FIELD`、`TOO_LARGE`。

> 附件**必须**按 `maxAttachmentBytes` 截断并在结果中标记；超限附件**不**返回内容，只返回元信息。

---

## markdown-convert

Markdown 与 HTML 互转（Markdown Converter）。

### 请求

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `mode` | string | 否 | `toHtml` / `toMarkdown`，默认 `toHtml` |
| `input` | string | 是 | 源文本 |
| `gfm` | bool | 否 | 是否启用 GitHub 风格扩展，默认 `false` |

### 响应

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `mode` | string | 转换方向 |
| `output` | string | 转换结果 |
| `headingCount` | int | 标题数量 |
| `linkCount` | int | 链接数量 |
| `codeBlockCount` | int | 代码块数量 |
| `wordCount` | int | 词数 |

### 错误

`MISSING_FIELD`、`INVALID_FIELD`。

> HTML 转 Markdown 采用**结构化解析**；内联样式与脚本内容会被丢弃。

---

## 相关文档

- [../README.md](../README.md) —— 通用信封与通用类型
- [../errors.md](../errors.md) —— 错误码全集
- [../../standards/06-security.md](../../standards/06-security.md) —— 安全规范（XSS 防护）
