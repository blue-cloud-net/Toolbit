# 路线图

> 状态：Draft ｜ 适用版本：v0.8.0 ~ v1.0.0 ｜ 最后更新：2026-11-17

本文记录 Toolbit 从 `v0.1.0` 到 `v1.0.0` 的版本计划。

> v0.1.0 ~ v0.7.0 的**详细交付记录**（交付物、技术决策、任务清单与完成标准）已移入
> [../CHANGELOG.md](../CHANGELOG.md)；本页只保留版本总览、仍然生效的公共基座，
> 以及尚未完成的版本。

**核心约定**

- `0.x` 是**开发预览**轨道，序号**不设上限**，允许不兼容调整；
- `1.0.0-rc.N` 是**独立的发布候选**轨道，不占用 0.x 序号；
- `1.0.0` 是**首个正式发布版本（GA）**。

---

## 1. 版本策略

### 1.1 0.x 阶段（开发预览）

| 项 | 约定 |
| --- | --- |
| 稳定性 | **不保证**向后兼容 |
| 破坏性变更 | 允许出现在 **MINOR** 位（如 `0.4.0` → `0.5.0`） |
| 披露要求 | **必须**在 [CHANGELOG](../CHANGELOG.md) 的「破坏性变更」小节逐条列出 |
| 序号上限 | **无**。按需递增 `0.10.0`、`0.11.0`、`0.12.0`… |
| 适用人群 | 项目开发者、早期体验者 |
| 部署建议 | **不应**用于生产环境 |

`0.x` 的用途不限于新增工具：补齐能力、质量硬化、范围扩展都可以占用新的 `0.x`。

### 1.2 1.0.0-rc.N（发布候选）

RC 是 `1.0.0` 的**预发布标识**，与 `0.x` 是两条独立轨道。

| 项 | 约定 |
| --- | --- |
| 命名 | `1.0.0-rc.1`、`1.0.0-rc.2`…（SemVer 预发布标识） |
| 前置条件 | `0.x` 的功能与质量版本 DoD **全部**达成 |
| **允许** | 修缺陷、补文档、不破坏契约的内部实现调整 |
| **禁止** | 新增工具、新增端点、新增依赖、变更 API 字段 / 错误码 / 警告码 |
| 轮次 | 不设上限；每轮**必须**有实际缺陷修复，**禁止**空转发版 |
| 与 0.x 的关系 | RC 期间发现设计缺陷 → **退回 `0.x`**（如 `0.17.0`）修复，再重新进入 RC |
| 出口 | 全部门禁连续通过且满足观察期 → 发布 `1.0.0` |

### 1.3 1.0.0 起（正式发布）

| 版本位 | 含义 |
| --- | --- |
| MAJOR | 破坏性变更（API 不兼容、镜像行为变化） |
| MINOR | 向后兼容的新功能（新工具、新端点） |
| PATCH | 向后兼容的缺陷修复与文档修订 |

从 `v1.0.0` 起：

- `/api/v1` **必须**只做向后兼容的新增；
- 删除字段、改变字段语义、改变错误码含义 **必须**引入 `/api/v2`；
- `backend/catalog/tools.yaml` 中已发布工具的 `slug` **禁止**改名（改名等同于删除 + 新增）。

---

## 2. 版本总览

| 版本 | 主题 | 新增工具 | 累计 | 状态 |
| --- | --- | --- | --- | --- |
| `v0.1.0` | 文档与契约 | 0 | 0 | ✅ 已完成 |
| `v0.2.0` | **后端骨架与基础设施** | 2 | 2 | ✅ 已完成 |
| `v0.2.1` | **前端骨架** | 0 | 2 | ✅ 已完成 |
| `v0.3.0` | 密码学核心 | 7 | 9 | ✅ 已完成 |
| `v0.3.1` | 密码学文件工具 | 1 | 10 | ✅ 已完成 |
| `v0.4.0` | 密钥管理 | 6 | 16 | ✅ 已完成 |
| `v0.5.0` | PKI 解析与链验证 | 8 | 24 | ✅ 已完成 |
| `v0.6.0` | PKI 生成、吊销与容器 | 12 | 36 | ✅ 已完成 |
| `v0.7.0` | 网络探测 | 7 | 43 | ✅ 已完成（`ct-search` 未实现） |
| `v0.8.0` | 通用工具与文档处理 | 61 | 104 | ✅ 已完成 |
| `v0.9.0` | **统计体系** | 0 | 104 | 已实现，待验收与发布 |
| `v0.10.0` | 正确性与使用基线 | 0 | 104 | 已规划，待开始 |
| `v0.11.0` | 现有工具体验完善 | 0 | 104 | 已规划，待开始 |
| `v0.12.0` | 结构校验与域名策略 | 计划3 | 预计107 | 已规划，待开始 |
| `v0.13.0` | 数据与配置辅助能力 | 计划4 | 预计111 | 已规划，待开始 |
| `v0.14.0` | 跨工具使用流程与范围冻结 | 0 | 预计111 | 已规划，待开始 |
| `v0.15.0`+ | 质量与硬化（至少连续两版） | 0 | 按冻结清单 | 待开始 |
| `v1.0.0-rc.N` | 发布候选 | 0 | 按冻结清单 | 待开始 |
| `v1.0.0` | **正式发布（GA）** | 0 | 按冻结清单 | 待开始 |

当前已登记工具总数 **104**（后续预测不代表已实现），与 [`backend/catalog/tools.yaml`](../backend/catalog/tools.yaml) 一致。

> v0.8.0 的新增数由两段构成：目录扩容 43 → **98**（新增 **55** 个，覆盖十个分类），
> 随后的整理批次 98 → **104**（新增 10 个、移除 4 个：拆分为 `common-ports` /
> `exit-code` / `time-format` 与 `dns-whois` / `dnssec-check` / `dns-ptr`，
> 新增 `oid-lookup` / `protobuf-*` / `docker-run-convert` / `ua-header-*`，
> 移除 `ip-range-expand` / `cert-lifecycle` / `wifi-qr` / `pdf-sign-verify`）。

### 2.1 依赖顺序

```mermaid
flowchart LR
  V1["v0.1.0 ✅<br/>文档与契约"] --> V2["v0.2.0 ✅<br/>后端骨架"]
  V2 --> V21["v0.2.1 ✅<br/>前端骨架"]
  V21 --> V3["v0.3.0 ✅<br/>密码学核心"]
  V3 --> V31["v0.3.1 ✅<br/>密码学文件工具"]
  V31 --> V4["v0.4.0 ✅<br/>密钥管理"]
  V4 --> V5["v0.5.0 ✅<br/>PKI 解析"]
  V5 --> V6["v0.6.0 ✅<br/>PKI 生成"]
  V6 --> V7["v0.7.0 ✅<br/>网络探测"]
  V7 --> V8["v0.8.0 ✅<br/>通用工具"]
  V8 --> V9["v0.9.0<br/>统计体系（已实现）"]
  V9 --> V10["v0.10.0<br/>正确性与使用基线"]
  V10 --> V11["v0.11.0<br/>现有工具体验"]
  V11 --> V12["v0.12.0<br/>结构校验与域名策略"]
  V12 --> V13["v0.13.0<br/>数据与配置辅助"]
  V13 --> V14["v0.14.0<br/>跨工具流程与冻结"]
  V14 --> HARD["v0.15.0+<br/>质量与硬化"]
  HARD --> RC["v1.0.0-rc.N<br/>发布候选"]
  RC --> GA["v1.0.0<br/>GA"]
  RC -.->|发现设计缺陷| HARD
```

每个版本**必须**在上一个版本 DoD 全部达成后才能开始，**禁止**并行开发多个 `0.x`。

### 2.2 发布节奏

- 每个 `0.x` 对应**一个** git tag + 一组镜像（`<version>` + `sha-<short>`）；
- 每个 `1.0.0-rc.N` 同样打 tag 并推镜像，供体验者验证；
- 无固定时间表，按 DoD 达成推进；
- 任一版本若 DoD 未达成，**必须**延期发布，**禁止**降级 DoD。

---

## 3. 跨版本公共基座

**状态**：✅ 已建立（2026-10-29）。

自 v0.4.0 起，后续三个版本（密钥管理 / PKI 解析 / PKI 生成）共用同一套底座。
本节把**跨版本**的决策集中登记，各版本章节只写本版特有的内容。

### 3.1 服务层拆分：`cryptosvc` 与 `pkisvc`

| 层 | 职责 | 允许依赖 |
| --- | --- | --- |
| `backend/internal/cryptosvc/` | 密码学**原语**：摘要 / MAC / 对称加解密 / 非对称运算 / 签名 | `tongsuo-go` |
| `backend/internal/pkisvc/` | 密钥与 **PKI 领域**：密钥生成与格式、X.509、JWK、PKCS 容器 | `tongsuo-go` `cryptosvc` |

- 两者是**仅有的**两个允许 `import tongsuo-go` 的包（AGENTS.md §4.1）；
  `.golangci.yml` 的 `depguard` 以双白名单强制。
- 拆分理由：X.509 / JWK / PKCS#12 的句柄模型与密码学原语模型差异很大，
  混在一个包里会让两边都臃肿；拆开后 `cryptosvc` 保持「纯运算」，
  `pkisvc` 保持「纯格式与结构」。
- **句柄类型互不通用**：`cryptosvc.PrivateKey` 与 `pkisvc.PrivateKey`
  各自持有原生句柄、都必须显式释放；跨层只传 PEM / DER 等**表示层**数据。
- `pkisvc` 的**公开签名不出现** `tongsuo-go` 的类型（`asym.*` / `x509.*`），
  以免 tools 层被迫 import `tongsuo-go` 而破坏边界。

### 3.2 工具装配层

`backend/internal/toolset` 汇总各分类的 `Definitions()`，
进程入口与 API 测试**共用**该装配层；每加一个分类包只改一处。
`toolset` 的测试守住两条：slug 唯一、实现必须已在 catalog 登记。

### 3.3 共享输入类型

`backend/internal/tools` 提供跨分类共享的输入类型：

| 类型 | 用途 | 复用方 |
| --- | --- | --- |
| `tools.Bytes` | 字节输入（utf8 / hex / base64 / base64url） | `crypto`、`encoding` |
| `tools.KeyInput` | 密钥输入（auto / pem / der / base64 / hex） | `crypto`、`keys` |

各工具包用**类型别名**引用既有引用点不变，避免每个包各写一套解析逻辑。

### 3.4 catalog 修正：`revocation-check`

`revocation-check` 在 catalog 中原标为 `rateClass: network` + `requiresNetwork: true`，
但其契约（[api/tools/certificates.md](api/tools/certificates.md)）自 v0.1.0 起
就是**离线**的「证书 + CRL」判定，且出网防护要到 v0.7.0 才引入。
v0.4.0 起该工具改为 `rateClass: standard` + `requiresNetwork: false`。

### 3.5 契约偏差的处置原则

上游能力边界导致的偏差**不改契约字段**，而是：

1. 在 [upstream/tongsuo-go-issues.md](upstream/tongsuo-go-issues.md) 登记缺口；
2. 在对应 API 文档标注「暂不支持」；
3. 实现对越界组合返回 `UNSUPPORTED_FORMAT`（**显式拒绝**，不静默降级）。

v0.4.0 引入的缺口：I-11（PKCS#7 仅证书袋）、I-12（JWK 无 OKP）、
I-13（XML 仅 RSA）、I-14（缺 PKCS#1 公钥入口）。

### 3.6 分支与提交约定

- 每个 `0.x` 版本一个分支（`feat/v0.4.0` / `feat/v0.5.0` / `feat/v0.6.0`），从 `dev` 切出；
- 版本内可多次提交，但**版本收尾时只调用一次** `git-commit` 流程
  （先跑 `preflight.sh`，再按 backend / frontend / docs 分组）；
- 合并回 `dev` 用 `--no-ff`；**不动** `main`，**不** `push`。

---

## 4. v0.8.0 —— 通用工具与文档处理

**状态**：✅ 已完成（2026-11-09）。工具从 **43** 扩充至 **104**。

**目标**：补齐通用工具与文档处理类能力，完成一轮前端体验改版。

### 交付结果

| 分类 | 工具数 | 说明 |
| --- | --- | --- |
| 编码 | 9 | `url-codec` `jwt-codec` `encoding-convert` `gzip-deflate` `html-escape` `protobuf-decoder` `protobuf-encoder` 等 |
| 格式化 | 9 | `json-format` `js-format` `sql-format` `html-format` `xml-format` `toml-format` `yaml-format` `format-convert` `color-convert` |
| 文本 | 7 | `regex-tester` `regex-validate` `regex-build` `text-convert` `text-diff` `data-mask` `text-stats` |
| 数据 | 14 | `timestamp` `time-format` `uuid-gen` `date-calc` `country-code` `cn-regions` `qr-code` `id-validator` `csv-convert` `json-to-types` `mock-data` `archive-inspect` `file-analyze` `id-generator` |
| 系统 | 8 | `curl-generator` `crontab-generator` `chmod-calc` `nginx-config` `firewall-rules` `docker-compose-gen` `docker-run-convert` `exit-code` |
| 文档 | 3 | `markdown-preview` `eml-parser` `markdown-convert` |

- **后端**：103 个可调用端点（`ssl-check` 走 WebSocket 流式通道，`websocket-test` 为纯前端无后端端点）
- **前端**：104 个工具页与 104 份双语词条（`zh-CN` / `en-US`）
- **契约**：101 份契约测试数据

**本版移除的工具**

| 工具 | 原因 |
| --- | --- |
| `pdf-sign-verify` | 只在 catalog 登记、前后端均未实现的僵尸条目 → 移除 |
| `cert-lifecycle` | 能力与 `cert-parse` 重叠 |
| `ip-range-expand` | 互转能力与 `cidr-calc` 重叠，展开能力并入 `cidr-calc` 的 `expand` 选项 |
| `wifi-qr` | 功能与 `qr-code` 重叠 |

**未实现项**：`ct-search` 在 catalog 保留登记，但后端不注册，端点返回 `501 NOT_IMPLEMENTED`
（公开 CT 查询服务无稳定 SLA，待数据源方案确定后实现）。

### 完成标准（已达成）

- 全部 104 个工具可用（`ct-search` 除外），契约测试覆盖 101 份；
- 每个工具 `zh-CN` / `en-US` 词条齐备，key 集合与占位符一致；
- `markdown-preview` 的 XSS 净化测试通过（`script` / 事件属性 / `javascript:` 全部被移除）；
- `gzip-deflate` 解压炸弹、`yaml-format` 别名展开攻击均有上限防护测试。

### 前端体验改版（同版交付）

| 项 | 内容 |
| --- | --- |
| 设计令牌 | 12 组主色预设（明暗双套 × 5 令牌）、字号体系上调、阴影与圆角令牌化 |
| 主色门禁 | `scripts/check-accent.mjs`：52 项对比度校验 + 色板一致性 + 语义色不漂移 |
| 全局检索 | `Ctrl/⌘ + K` 命令面板，覆盖工具 / 分类 / 内建页，中英文模糊匹配 |
| 导航 | 页面标题随路由更新；≤900px 侧栏改抽屉；侧栏内联过滤；顶栏全屏切换（Fullscreen API） |
| 工具页 | `wide` 工具在 ≥1280px 双栏与可拖拽分隔条；结论徽章；汇总统计条；「作为新输入」 |
| 自动运行 | 纯本地工具按 catalog 的 `autoRun` 自动运行（400ms 防抖） |
| 共享组件 | 补齐 10 个缺失组件（`SensitiveInput` / `JsonViewer` / `KeyValueTable` 等） |
| 快捷键 | `/` 聚焦搜索、`?` 快捷键说明、`Alt+↑/↓` 最近使用切换 |
| 体积 | 初始 JS 93.6 KB / 250 KB，单工具 chunk 最大 24.3 KB / 40 KB |

---

## 5. v0.9.0 —— 统计体系

**状态**：已实现，待按 §5.5 完成验收与发布。

迁移、聚合、实时活跃窗口、四个统计端点与统计页均已落地，交付记录见
[CHANGELOG 的未发布条目](../CHANGELOG.md#未发布)。下列任务表保留为验收依据；
本次仅核对实现与记录，未重新执行全量发布门禁。

**目标**：让匿名统计从「只落库」升级为「可读、可展示」，并给出公开的统计页与口径说明。

本版**不新增工具**，只交付统计的聚合、查询端点与展示页面。落库管道已在 v0.2.0 就绪，本版在其之上补齐访客维度与聚合。

> **契约先行**：[api/admin.md](api/admin.md) §4 / §5 的 `/api/v1/stats/popular` 与
> `/api/v1/stats/overview` 契约与后端实现已落地；
> `summary` 与 `trend` 两个端点的契约亦已写定，待按下列标准统一验收。

### 5.1 交付物

| 交付物 | 位置 | 说明 |
| --- | --- | --- |
| 访客标识与日聚合 | `backend/internal/stats/migrations/0002_visitor_and_daily.sql` `backend/internal/stats/aggregate.go` | 访客去重、日聚合表、日盐轮换 |
| 实时活跃窗口 | `backend/internal/stats/live.go` | 2 分钟滑动窗口内的独立访客数 |
| 统计端点 | `backend/internal/api/stats_summary.go` `backend/internal/api/stats_trend.go` `backend/internal/api/stats_popular.go` `backend/internal/api/stats_overview.go` | 公开摘要与趋势、受保护的详情 |
| 统计页 | `frontend/src/views/StatsView.vue` `frontend/src/components/stats/` | 数字卡、趋势图、热门工具、口径说明 |
| 图表库 | `frontend/package.json` | `chart.js` v4，仅在统计页 chunk 引入 |
| 文档同步 | `docs/privacy.md` `docs/architecture.md` `docs/api/admin.md` `docs/api/README.md` `AGENTS.md` | 访客标识口径与端点契约 |

### 5.2 统计口径

| 指标 | 定义 | 数据来源 |
| --- | --- | --- |
| 实时在线 | 最近 2 分钟内有工具调用的独立访客数 | 内存滑动窗口，不落库 |
| 今日浏览 / 累计浏览 | 工具调用总次数 | 明细表与日聚合表 |
| 今日访客 / 累计访客 | 去重访客数；键优先 `visitor_key`，缺失时回退 `ip_day_hash` | 日访客去重表 |
| 工具数量 / 分类数 | catalog 中已启用的工具数与分类数 | catalog，不落库 |
| 趋势 | 近 24 小时（按小时）与近 30 天（按天）的调用数与访客数 | 明细表与日聚合表 |
| 热门工具 | Top N 的调用次数与独立访客数 | 日聚合表 |
| 保留期 | 明细 90 天，日聚合永久 | 清理任务已在 v0.2.0 落地 |
| 爬虫 | 命中 UA 特征的请求不计入任何指标 | 内存过滤，不落库 |

### 5.3 技术决策

| # | 决策 | 理由 |
| --- | --- | --- |
| S-T1 | 访客标识为双层，且**均不落原值**：`visitor_key` 取 `HMAC(secret ‖ 前端随机 UUID)` 的前 16 字节；`ip_day_hash` 取 `HMAC(日盐 ‖ IP)` 的前 16 字节，日盐按日轮换 | 前端 UUID 原值**只**留在浏览器，服务端入库的是伪匿名键——可算累计访客，但库里没有可直接关联到人的标识。代价是 `visitor_key` **跨日稳定**（能看出「同一浏览器多天访问」），已在 [privacy.md](privacy.md) 如实披露；后者按日轮换，跨日不可关联，作为缺失时的回退 |
| S-T2 | 「累计浏览」按工具调用次数计，不新增页面浏览上报端点 | 避免客户端上报带来的刷量面与额外隐私字段 |
| S-T3 | 「实时在线」为 2 分钟滑动窗口内的独立访客 | 无心跳上报时窗口是唯一可解释的近似；页面须写明「静止阅读不计入」 |
| S-T4 | 图表库固定 `chart.js` v4，按需注册 line 与 bar，只做简单折线与柱状，仅在统计页 chunk 引入 | 需同步放开 [standards/01-frontend.md](standards/01-frontend.md) §11 的禁令，并新增「统计页 chunk < 120 KB（gzip）」预算 |
| S-T5 | 日聚合表永久保留，累计值读聚合表 | 明细清理到 90 天后，累计数不会随之减少 |
| S-T6 | 爬虫只在内存按 UA 特征过滤，UA 原文不入库、不入日志 | 既能排除爬虫，又不扩大隐私面 |

### 5.4 任务清单

#### Phase S —— 存储与聚合

| ID | 任务 | 改动 / 新增文件 | 验收标准 | 依赖 |
| --- | --- | --- | --- | --- |
| S1 | 访客与聚合迁移 | `backend/internal/stats/migrations/0002_visitor_and_daily.sql` `backend/internal/stats/store_test.go` | 新增 `tool_calls.visitor_key` 与 `tool_calls.ip_day_hash`（均可空）、`stats_daily`、`stats_daily_visitors`、`stats_secret`；从 `0001` 增量升级幂等；历史空值不参与访客去重 | v0.2.0 |
| S2 | 写入链路增强 | `backend/internal/stats/writer.go` `backend/internal/stats/filter.go` `backend/internal/stats/writer_test.go` | 从 `X-Visitor-Id` 取原值**哈希后**落库（原值不入库、不入日志）；`ip_day_hash` 按日盐生成且盐跨日轮换（有测试）；爬虫请求在内存过滤后不写库 | S1 |
| S3 | 实时活跃窗口 | `backend/internal/stats/live.go` `backend/internal/stats/live_test.go` | 2 分钟窗口内的去重访客数正确；边界用注入时钟验证；过期条目清理后内存占用回落 | S1 |
| S4 | 日聚合 | `backend/internal/stats/aggregate.go` `backend/internal/stats/aggregate_test.go` | 幂等写入 `stats_daily`；`viewers` 由去重表派生；跨日边界与重复事件不重复计数；**后台任务**启动时回填历史、之后每分钟聚合当天与昨天 | S1, S2 |

#### Phase T —— 统计端点

| ID | 任务 | 改动 / 新增文件 | 验收标准 | 依赖 |
| --- | --- | --- | --- | --- |
| T1 | 公开统计端点 | `backend/internal/api/stats_summary.go` `backend/internal/api/stats_trend.go` `backend/internal/api/stats_popular.go` `backend/internal/api/stats_test.go` | `summary` 返回实时、今日与累计的浏览与访客、工具与分类数；`trend?range=24h\|30d` 分桶正确；`popular` 增加访客数字段；参数越界回落默认值；统计关闭时返回零值而非错误 | S3, S4 |
| T2 | 受保护详情端点 | `backend/internal/api/stats_overview.go` `backend/internal/api/stats_overview_test.go` | `X-Stats-Token` 以常数时间比较；错误或缺失返回 401 `STATS_UNAUTHORIZED`；未配置 Token 时返回 404；`Cache-Control: no-store` | S4 |

#### Phase U —— 页面与文档

| ID | 任务 | 改动 / 新增文件 | 验收标准 | 依赖 |
| --- | --- | --- | --- | --- |
| U1 | 放开图表库 | `docs/standards/01-frontend.md` | §1 技术栈列出 `chart.js` v4；§11 由「禁止图表库」改为「唯一允许 `chart.js`，仅在统计页 chunk 引入，只做简单折线与柱状」；新增「统计页 chunk < 120 KB（gzip）」预算行 | — |
| U2 | 统计页 | `frontend/src/views/StatsView.vue` `frontend/src/components/stats/StatCard.vue` `frontend/src/components/stats/TrendChart.vue` `frontend/src/components/stats/PopularTable.vue` `frontend/src/components/stats/CaveatList.vue` `frontend/src/composables/useStatsPolling.ts` `frontend/src/composables/useVisitorId.ts` `frontend/src/api/stats.ts` `frontend/src/types/stats.ts` `frontend/src/locales/zh-CN/stats.json` `frontend/src/locales/en-US/stats.json` | 四类数字卡与工具、分类数量齐备；24 小时与 30 天双趋势由 `chart.js` 渲染；Top 20 展示次数与人数；口径说明不少于 5 条；15 秒轮询且页面隐藏时暂停；`prefers-reduced-motion` 下不动画；移动端不横向滚动 | T1, U1, F4 |
| U3 | 隐私与契约文档 | `docs/privacy.md` `docs/architecture.md` `docs/api/admin.md` `docs/api/README.md` `AGENTS.md` | 三处访客标识定义统一；`privacy.md` 如实披露本地随机标识的用途与清除方式并登记存储键；`admin.md` 覆盖 4 个统计端点与缓存头 | S1, T1, T2 |

**关键路径**：`S1` → `S2` → `S4` → `T1` → `U2`。

### 5.5 完成标准

1. 统计页四类数字与双趋势可用，数值与直接查询数据库一致；
2. `TOOLBIT_STATS_ENABLED=false` 时页面显示零值、不报错、不写库；
3. `visitor_id` 缺失时访客数自动回退 `ip_day_hash`；日盐按日轮换有测试覆盖；
4. 爬虫请求不计入任何指标，日志中无 UA 原文；
5. `overview` 未配置 Token 时返回 404，Token 错误时返回 401；
6. 统计页 chunk 小于 120 KB（gzip），初始 JS 仍小于 250 KB（gzip）；
7. `privacy.md` 与实现一致，`scripts/check-docs.mjs` 与 markdownlint 零问题。

### 5.6 风险

| 风险 | 影响 | 对策 |
| --- | --- | --- |
| 访客标识原值入库 | 可在跨日维度关联同一访客，与「无用户画像」的表述冲突 | 同步改写 `privacy.md` §2 的措辞，并登记存储键与清除方式 |
| 「累计浏览」实际是调用次数 | 与常见的页面 PV 含义不同 | 统计页与文档用同一措辞，不混用「浏览量」字样 |
| 实时在线是近似值 | 静止阅读页面的访客不计入 | 口径说明中明示窗口长度与近似性质 |
| `chart.js` 体积 | 统计页 chunk 可能超预算 | 仅注册 line 与 bar 并懒加载；超预算时在本版内压缩，不引入第二个库 |
| 采集自 v0.2.0 起而聚合自 v0.9.0 起 | 早期数据只存在于明细 | 聚合任务上线时回填既有明细，日聚合表可增量补齐 |

---

## 6. v0.10.0 ~ v0.14.0 —— 产品能力与使用流程

**状态**：已规划，待开始；必须先完成 v0.9.0 验收与发布，再按版本顺序推进。

**目标**：将全仓审查与产品调研形成的方案转为可验收交付，在质量与硬化之前完成现有工具改进、新能力和跨工具流程。下列编号沿用产品方案的 E01–E13、N01–N07、R01–R04；版本范围以本节为准，新增候选的能力定义与暂定 slug 统一登记于 [tool-candidates.md](tool-candidates.md#6-产品扩展批次待实施)。

### 6.1 v0.10.0 —— 正确性与使用基线

**新增工具**：0；目录仍为104项。先消除错误产物与危险边界，后续体验版本不得依赖已知错误行为。

| 任务 | 范围 | 验收标准 |
| --- | --- | --- |
| B01 资源与生命周期 | 文本差异矩阵、密码字符池、实体解码、YAML递归、图片解码、公钥释放及重操作并发 | 有预算与取消路径；边界返回受控错误；成功与失败路径显式释放；不依赖超时掩盖仍在执行的任务 |
| B02 结果正确性 | 防火墙命令、雪花ID、格式化语义、CSV精度、类型生成、日期及网络诊断 | 真实反例回归；危险命令与所选策略一致；转换不静默改值；不同类型的值不误判相同 |
| B03 契约与首次操作 | Markdown、口令策略、TOTP等字段；PFX下载；示例事件；CRL、Cron、chmod参数 | 用真实后端响应验证页面；示例可运行；下载产物可导入；参数修改实际生效；真实文件加密不预填公开密钥 |
| B04 共享恢复与规范 | 路由加载竞态、响应体超时、输入清空、文件读取取消、键盘、错误文案及隐私词条 | 最新操作结果优先；取消贯穿读取阶段；失败可重试；键盘可离开编辑器；规范冲突给出明确处置 |
| B05 审查台账 | 78条审查发现逐项复核；104工具覆盖记录；`ct-search`占位入口 | 确认缺陷有修复与证据；误报有理由；建议明确排期；未实现能力不呈现为可用；不把待复核项直接标完成 |

**退出标准**：无未解决的已确认P0/P1缺陷；影响结果正确性、下载和主要操作路径的P2已解决；其余条目有明确版本或排除理由。现有104项各有一次成功场景或明确的不可用状态；`make verify`通过。此阶段是产品开发的正确性基线，后续质量版本仍负责全量门禁建设与持续验证。

### 6.2 v0.11.0 —— 现有工具体验完善

**新增工具**：0。覆盖全部E01–E13，不为已有能力重复建立工具。

| 批次 | 方案项与工具 | 交付与验收 |
| --- | --- | --- |
| 表达式与结构定位 | E01 Cron、E02 JSON、E08正则 | 完整Cron粘贴并正确拆分，保留时区和预览；JSON错误行列联动、路径查询与选中复制；正则明确Go方言，正反例测试集与目标语言字面量正确 |
| 比较与格式转换 | E03文本差异、E07结构/CSV、E13文本提取 | 差异导航及单侧为空；忽略规则可见；CSV列操作、转置及TSV；有损变化可预览；HTML/XML文本提取规则明确且不执行脚本 |
| 密码学与部署诊断 | E04 JWT、E05 TLS/证书链、E06密钥/容器 | 解码与验签分开；未知/失败/未检测分开；评级附依据；按目标平台引导材料，说明私钥与证书链内容；导出互通验证 |
| 编码与生成 | E09编码、E10命令转换、E11二维码 | 文本与二进制下载正确；不支持选项逐项说明；二维码场景表单和转义正确；候选格式识别由用户触发，不自动上传 |
| 域名诊断衔接 | E12 DNS/PTR/域名验证 | 展示下一步工具与推荐原因；目标和查询类型保留；确认后仅内存交接 |

**退出标准**：13项均有可操作验收场景；覆盖中英文、浅深色、375px窄屏和纯键盘；从示例到结果复制/下载、错误纠正均可完成。JSONPath优先并入`json-format`；所有计算继续走后端，语法与方言明确；`make verify`通过。

### 6.3 v0.12.0 —— 结构校验与域名策略

**计划新增工具**：3项；全部登记交付后目录预计由104增至107，当前不预先修改catalog。

| 方案项 | 能力 | 首版范围与验收 |
| --- | --- | --- |
| N01 | JSON Schema校验 | 明确支持版本；按字段路径返回原因；禁用远程引用；限制递归、输入体积和执行耗时 |
| N02 | 邮件域名策略诊断 | SPF、DKIM、DMARC及MX解析与基础一致性；DKIM要求selector；递归DNS查询有总量预算；存在不等于有效，未知不等于通过 |
| N03 | 国际化域名转换 | Unicode与Punycode双向转换；声明IDNA配置；逐标签展示与错误定位；同形提示不作为安全保证 |

**退出标准**：依赖与许可评审、契约和限额先确定；每项完成catalog、装配、双语页面、正反例及契约测试和文档同步。邮件诊断首版不探测SMTP端口，HTTP策略获取不在本版范围；出网统一经`netguard`；`make verify`通过。

### 6.4 v0.13.0 —— 数据与配置辅助能力

**计划新增工具**：4项；全部登记交付后目录预计由107增至111。

| 方案项 | 能力 | 首版范围与验收 |
| --- | --- | --- |
| N04 | 集合与清单比较 | 交并差、重复和缺失项；大小写、空白、重复项及顺序规则显式；可复制下载 |
| N05 | 语义化版本范围检查 | 声明一种范围方言；版本比较、范围满足及预发布边界有测试 |
| N06 | CSS格式化与压缩 | 保留字符串、自定义属性和必要注释语义；不加载外部资源；产物可解析 |
| N07 | XML/XSD校验 | 安全解析能力先评估；禁外部实体与远程引用；限制体积/递归；错误定位行列 |

**退出标准**：4项按新增工具流程交付，完成标准样例、恶意/边界输入、资源预算及双语使用说明；`make verify`通过。库能力不足必须先解决依赖或上游路径，不用不完整实现冒充通过；无法交付时延期，移出版本须先显式修订路线图和工具数预测。

### 6.5 v0.14.0 —— 跨工具使用流程与范围冻结

**新增工具**：0；预计目录111项。以下为共享流程，不新增步骤链或批处理独立slug。

| 任务 | 交付范围 | 验收标准 |
| --- | --- | --- |
| W01 任务检索与输入识别 | 别名、问题词和任务入口；主动导入后推荐工具 | 推荐给理由；不确定时展示候选；不读取系统剪贴板、不自动上传 |
| W02 结果交接与配置分享 | 编码后格式化、证书获取后解析等流程；只分享公开选项 | 交接前展示材料和目标；只在内存传递、消费后清理；URL及浏览器存储不包含输入、结果或凭据 |
| W03 批量处理评审 | 选择一种同构任务做容量原型，明确并发、限流和取消 | 有逐项失败、取消和总量预算的评估结果；完整多工具并行平台留待1.x，不阻塞本版 |
| W04 保留候选决策 | R01图片元数据、R02图片转换、R03无障碍配色、R04文本转义 | 逐项记录复用、成本、需求证据及纳入/延期/不做结论；默认留待1.x，不计入111项；提前纳入须在硬化前另排0.x版本 |
| W05 冻结清单 | 工具范围、API、默认值、限额、依赖、上游接入范围及剩余问题 | 实际数量由catalog核对；候选与交付明确区分；质量验收覆盖冻结清单；无未决的功能范围 |

**退出标准**：W01–W05均有验收或明确决策；至少验证“数据解码→格式化”和“证书获取→解析/校验”两条完整流程；不增加账号和用户材料存储；`make verify`通过，再进入质量与硬化。

### 6.6 跨版本交付规则

- 每版在前一版DoD达成后开始；没有固定日期，不以赶版本为由削减退出标准。
- 修改输入输出与默认值，同步API、DTO、双语文案和`tools.md`；新增工具额外同步catalog、装配、路由与契约测试。
- 新依赖先说明必要性与资源/许可影响，提交信息按仓库要求记录；密码学仍经服务层转调铜锁。
- 当前目录仍为104项，107/111是计划预测，不能当作已实现统计；实际增加或减少时同步版本总览。
- 硬化阶段的契约扩展类上游接入先在范围冻结前评估；确定纳入的能力在独立0.x版本交付后重置冻结清单，不留到RC新增。

---

## 7. v0.15.0+ —— 质量与硬化（可继续递增）

**目标**：把 GA 所需的全部质量门禁**建成并达成**。本版起 `0.x` 轨道转为质量向，序号可继续递增（`0.16.0`、`0.17.0`…）。

### 为什么不在 RC 里做

门禁建设是「工作」（写 E2E、做性能优化、配多架构镜像），会让版本行为发生变化。
放在 `0.x` 里做完，RC 才能只做「验证不再有缺陷」这一件事。

### 门禁清单

| 门禁 | 判定标准 |
| --- | --- |
| 文档一致性 | `scripts/check-docs.mjs` 零问题（catalog / 错误码 / 配置项 / i18n 四者一致） |
| Markdown | `markdownlint-cli2` 零问题 |
| 内部链接 | `lychee` 零断链 |
| E2E | Playwright覆盖冻结清单全部工具路由与关键路径，全绿；以实际catalog为准 |
| 视觉回归 | Playwright 截图基线：浅色 / 深色 × 首页 / 工具页 / 统计页 |
| 可访问性 | `axe` 扫描无 serious / critical；预设主色对比度 ≥ 4.5:1 |
| 性能预算 | 初始 JS < 250 KB（gzip）；单工具 chunk < 40 KB；统计页 chunk < 120 KB |
| 依赖安全 | `govulncheck`、`pnpm audit`、Trivy 无 high 及以上 |
| 镜像 | 多架构、非 root（UID 10001）、基础镜像 digest 固定、`healthcheck` 可用 |
| 运维演练 | 升级 / 回滚 / 备份恢复 三项演练通过 |
| 可复现部署 | 第三方按 [deploy.md](deploy.md) 在 30 分钟内完成部署并通过 `/readyz` |

**完成标准**

- 上表 **11 项门禁全部达成**，且连续两个 `0.x` 版本保持通过；
- 若本版范围扩展（追加工具或能力），**必须**同步更新 [tools.md](tools.md)、[api/](api/) 与 [`backend/catalog/tools.yaml`](../backend/catalog/tools.yaml)，先退回产品能力阶段另排开发预览版本，更新冻结清单后重新连续两版验收。

---

## 8. v1.0.0-rc.N —— 发布候选

**目标**：在不引入任何新东西的前提下，证明 `1.0.0` 可以发布。

### 硬性约束

| 约束 | 说明 |
| --- | --- |
| **禁止**新增工具 | 工具集合已冻结 |
| **禁止**新增端点 / 字段 | `/api/v1` 契约已冻结 |
| **禁止**新增依赖 | 除非修复安全漏洞，且需在 CHANGELOG 说明 |
| **禁止**变更错误码 / 警告码 | 只允许修缺陷 |
| **禁止**降级门禁 | 任一门禁失败即阻塞发布 |

### 每一轮 RC 必须

- 有**实际缺陷修复**（**禁止**空转发版）；
- 保持 §7 的 **11 项门禁**全部通过；
- 在 [CHANGELOG](../CHANGELOG.md) 记录本轮修复项与已知问题。

### 回退路径

RC 期间若发现**设计层面**缺陷（不是实现 bug），**必须**退回 `0.x`（如 `0.17.0`）修复，
修复完成后重新进入 `1.0.0-rc.1`，**禁止**在 RC 里绕过约束打补丁。

### 退出条件

- 全部门禁保持通过；
- 连续 **14 天**无 P0 / P1 缺陷；
- 无已知的契约级问题。

---

## 9. v1.0.0 —— 正式发布（GA）

**目标**：首个可用于生产的正式版本。

### 完成标准

| 项 | 判定 |
| --- | --- |
| RC 出口 | §8 退出条件全部满足 |
| 全部门禁 | §7 的 11 项门禁**全部**保持通过 |
| 发布公证 | git tag `v1.0.0`、[CHANGELOG](../CHANGELOG.md) 条目、许可证、第三方声明、隐私说明齐备 |
| 镜像 | 以**不可变**标签发布（`1.0.0` + `sha-<short>`），推送 GHCR 双架构 |
| 部署可复现 | 第三方按 [deploy.md](deploy.md) 在 30 分钟内完成部署并通过 `/readyz` |
| 兼容承诺生效 | §1.3 的 SemVer 承诺从本版本起生效 |

### 发布后

- `1.0.x`：只修缺陷，不改 API；
- `1.x.0`：新增工具或向后兼容的新端点；
- `2.0.0`：仅在确实需要破坏 `/api/v1` 时引入。

---

## 10. 1.x 展望

v0.10.0至v0.14.0的已排期范围见§6；保留候选R01–R04在v0.14.0完成评审，默认进入本节后续候选，不自动计入GA。

| 项 | 说明 |
| --- | --- |
| API Schema自动生成 | `GET /api/v1/schema/{slug}`；与v0.12.0的用户数据JSON Schema校验工具分开 |
| OpenAPI | 由反射生成 OpenAPI 3.1 文档 |
| 收藏同步 | 可选的加密导出 / 导入 |
| 更多语言 | 繁体中文、日语 |
| 批量处理 | 多文件 / 多条输入并行 |
| SM9 | 基于标识的密码算法 |
| 链自动下载 | 证书链自动获取（需显式授权） |

### 10.1 候选工具（待排期）

以下能力**尚未实现**。每一项都是一个独立工具，
需先在本表确定优先级，再按 [AGENTS.md](../AGENTS.md) §8 的完整流程落地
（catalog 登记 → 后端实现 → 前端实现 → i18n → 契约测试 → 文档），
并同步递增工具总数。

> 完整的候选台账（含已交付项的能力定义与取舍理由）见
> [tool-candidates.md](tool-candidates.md)。

| 候选 slug | 能力 | 备注 |
| --- | --- | --- |
| `sql-dialect` | SQL 方言转换（MySQL / PostgreSQL / Oracle / SQL Server） | 独立能力，不塞进 `sql-format`；涉及自增、分页、拼接、引用符与类型名差异 |
| `step-chain` | 步骤链：管道式多步加工 | 需设计中间态的表示与错误定位 |
| `batch` | 批量处理：多输入并行 | 与 §10 的「批量处理」同源，需先定容量与限流口径 |

### 10.2 明确不支持的容器格式

| 格式 | 原因 |
| --- | --- |
| JKS（Java KeyStore） | Java 专有格式，OpenSSL / Tongsuo 不提供读写能力；**不得**自研兜底（AGENTS.md §15） |

当前已覆盖的容器格式互转：`pem-der`（PEM ↔ DER）、`key-convert`
（PKCS#1 / PKCS#8 / SPKI / PEM / DER）、`pfx-pack` / `pfx-parse` / `pfx-change-password`
（PKCS#12 打包 / 解析 / 改口令）。

---

## 11. 明确不做

| 项 | 原因 |
| --- | --- |
| 用户账号体系 | 违背「无账号、隐私优先」的设计 |
| 服务端存储用户数据 | 会引入数据泄露风险 |
| 内置 TLS | 交由反向代理，减少实现复杂度与配置面 |
| 自研密码算法 | 安全风险；一律使用 Tongsuo |
| 移动端原生 App | Web 覆盖足够，且维护成本高 |
| 插件系统 | v1 工具集合固定，避免不可信扩展 |

---

## 12. 风险与对策

| 风险 | 影响 | 对策 |
| --- | --- | --- |
| `tongsuo-go` 版本漂移 | API 不兼容 | CI 用 `go doc` 快照比对；锁 `go.sum` |
| 容器内 cgo 兼容性 | 镜像无法启动 | 固定基础镜像 digest；`healthcheck` 兜底 |
| 当前及计划工具范围过大 | 交付延期 | 分功能版本交付；每个 DoD 独立可判定 |
| 出网工具被滥用 | 资源消耗 / 被用于攻击 | SSRF 校验 + 限流 + 出网总开关 |
| 单进程吞吐不足 | 高并发下体验差 | 重操作信号量；后续可横向扩展（统计库为共享瓶颈） |
| 0.x 破坏性变更影响体验者 | 升级成本 | CHANGELOG 强制披露；提供迁移说明 |
| 范围扩展到 104 个工具之外 | 0.x 序号膨胀 | 按 §6 功能版本与 §7 硬化规则递增，同步 catalog 与文档 |
| 版本序列中出现 `v0.2.1` | 版本号不再是纯小数递增，易被误解为补丁版 | 语义上是 `v0.3.0` 的前置版本，本页与 CHANGELOG 均显式说明 |
| RC 期间发现设计缺陷 | GA 延期 | 退回 `0.x` 修复后重新进 RC，**禁止**在 RC 内绕过 |
| `cryptosvc` 与 `pkisvc` 两层并存 | 新增能力时归属不清 | AGENTS.md §4.1 与 §8 给出归属判据；`.golangci.yml` 的 `depguard` 双白名单强制 |
| 单版本工具数过多（v0.6.0 有 12 个） | 前后端在同一提交窗口抢进度 | 版本内分两批提交（后端 + 契约 → 前端），版本收尾只调用一次 `git-commit` |
| 上游能力边界导致契约字段暂不可用 | 用户按文档预期却拿到 `UNSUPPORTED_FORMAT` | 在 API 文档标注「暂不支持」并登记上游缺口（I-11 ~ I-14），不静默降级 |

---

## 13. 相关文档

- [architecture.md](architecture.md) —— 架构与关键决策
- [standards/09-docs.md](standards/09-docs.md) —— 文档规范与同步矩阵
- [standards/10-git.md](standards/10-git.md) —— 版本号与分支约定
- [../AGENTS.md](../AGENTS.md) —— 协作约定
- [../CHANGELOG.md](../CHANGELOG.md) —— 变更记录
