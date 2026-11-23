# 工具候选清单

> 状态：Stable ｜ 适用版本：v0.10.0+ ｜ 最后更新：2026-11-23

本文记录**候选工具**的能力定义、目标分类、与既有工具的关系、依赖、实现边界与优先级；仅保留尚未完成的候选与增强，交付后从本文移除。

本文是未完成候选的唯一记录处；版本安排与退出标准由 [路线图](roadmap.md) 维护。

**约定**

- 候选工具**未进入** [`backend/catalog/tools.yaml`](../backend/catalog/tools.yaml) 前不得实现；确定落地后按 [../AGENTS.md](../AGENTS.md) §8 的完整流程登记，并递增工具总数。
- slug 一经登记**禁止**改名（[roadmap.md](roadmap.md) §1.3）；候选阶段可调整。
- 「与既有工具的关系」列用于避免重复造能力；既有工具的增强**不新增 slug**、**不递增工具总数**。
- 本表**不记录**任何外部项目名称（[../AGENTS.md](../AGENTS.md) §5 禁止清单）。
- 成本口径：**S** ≈ 半个工作日，**M** ≈ 1–2 天，**L** ≈ 3 天以上。

v0.12.0 的 2 项新增工具与 4 组既有工具增强已交付并从本文移除（目录由 111 增至 113）；当前仅保留 §5 的 4 项待评审候选与 3 项既有工具增强候选，不计入交付预测。

---

## 1. 实现边界与受阻项

候选中触及密码学能力缺口的项，一律按 [../AGENTS.md](../AGENTS.md) §15 处理：**上游未提供的能力跳过，不自研兜底**；缺口登记在 [upstream/tongsuo-go-issues.md](upstream/tongsuo-go-issues.md)。

| 事项 | 结论 | 依据 |
| --- | --- | --- |
| `ssh-keygen` 口令加密私钥 | **受阻，必须走上游** | 该变体需要 bcrypt KDF 与密文格式转换；AGENTS §15 禁止自研密码学运算与密文格式转换 |
| `scrypt` / PBKDF2 / HKDF 派生 | **已有上游入口，需本项目接入** | 锁定的 `tongsuo-go v0.14.0` 提供相应入口；先确认运行时能力、互通向量与资源预算，再由 `cryptosvc` 暴露，不与口令存储格式混为一谈 |
| `bcrypt` / Argon2id / `.htpasswd` 口令存储 | **不排首批，需能力与格式评审** | 不用第三方密码学实现兜底；不能把 Argon2id 的函数声明等同可用实现，也不能把原始 KDF 输出当成 PHC 或部署口令文件；缺失能力及格式转换须走上游 |
| DES / 3DES | **待接入与运行时验证** | 锁定上游已有入口，见 [路线图 §7.1](roadmap.md#71-tongsuo-go-能力接入与边界整理)；ECIES 尚无明确互通格式，不列为待实现工具 |
| 一切出网类需求 | **需单独评审** | SSRF 校验、限流与出网总开关要求见 [standards/06-security.md](standards/06-security.md) |
| 任何新增依赖 | **需说明理由** | 变更 `backend/go.mod` 必须在提交信息写明 `adds: <pkg> <version>`（AGENTS §12） |
| `hash-calc` 扩充摘要算法（SHA3 / BLAKE2 / CRC32 等） | **需先确认上游** | 现支持 SM3 / MD5 / SHA1 / SHA224 / SHA256 / SHA384 / SHA512；新增算法须经 `cryptosvc` 转调 Tongsuo，上游无入口则走上游 issue，**不得**用标准库 `crypto/*` 兜底 |

---

## 2. 落地检查清单

每项候选交付前，必须逐项完成；交付后从本文移除对应条目，已交付能力以产品规格与 API 文档为准：

1. 在 [`backend/catalog/tools.yaml`](../backend/catalog/tools.yaml) 登记 slug、分类、`enabled`、`rateClass`、`maxBodyBytes`、`timeoutMs`、`sensitive`、`autoRun`、`wide`（顺序由文件内位置决定）；
2. 后端实现：请求 / 响应结构体与 `Validate()`，错误统一走 `toolerr`；涉及密码学时经 `cryptosvc` / `pkisvc` 转调；
3. 前端实现：`frontend/src/tools/<category>/<slug>/{index.ts,Tool.vue,example.ts}`，并在 `frontend/src/tools/index.ts` 登记；优先复用共享组件；
4. 双语词条：名称与描述进 `frontend/src/locales/{zh-CN,en-US}/toolMeta.json`，其余字段进 `frontend/src/locales/{zh-CN,en-US}/tools/<slug>.json`；
5. 契约测试：`backend/testdata/contract/<slug>.json`；
6. 文档同步：[tools.md](tools.md)、对应 [api/tools/](api/tools/) 分类文件、[roadmap.md](roadmap.md) §2 工具总数；
7. `make check-docs` 通过。

---

## 3. 相关文档

| 主题 | 文档 |
| --- | --- |
| 候选工具的来源 | [roadmap.md](roadmap.md) §10.1 |
| 新增工具的完整流程 | [../AGENTS.md](../AGENTS.md) §8 |
| 已交付工具的产品规格 | [tools.md](tools.md) |
| 工具元数据唯一事实来源 | [`backend/catalog/tools.yaml`](../backend/catalog/tools.yaml) |
| 上游依赖缺口 | [upstream/tongsuo-go-issues.md](upstream/tongsuo-go-issues.md) |
| 密码学实现约束 | [standards/03-crypto.md](standards/03-crypto.md) |
| 文档写作约定 | [standards/09-docs.md](standards/09-docs.md) |

## 4. 产品扩展批次（待实施）

以下暂定 slug 尚未登记或实现；正式交付前完成能力、依赖与契约评审。
版本与退出标准以[路线图 §6](roadmap.md)为准。
当前实际目录为 113 项；本表编号沿用原项，不随版本重排改号；
移出版本的候选保留编号并转入 §6，不复用、不计入交付数量。

本节当前**没有待实施批次**：v0.12.0 的新增工具（N06 `css-format`、
N07 `xml-schema-validate`）与 4 组既有工具增强（`json-format` 的 JSONC 方言、
`js-format` 的 `obfuscate` 动作、`html-format` 的移除注释选项、`gzip-deflate`
的 `zstd` 与 `brotli`）已交付，目录由 111 增至 113，均已从本文移除；
首版范围与退出标准见[路线图 §6.3](roadmap.md#63-v0120--格式化与压缩能力)。

> 密码与凭据、结构校验与域名策略已随 `v0.10.0`、`v0.11.0` 交付并从本表移除。
> 集合与清单比较（N04）、语义化版本范围检查（N05）已移出 v0.12.0，见 §6。

## 5. 后续推荐（待评审，不计入工具总数预测）

调研只提炼任务与能力，不复制外部产品的源码、界面或文案，不在仓库中记录参考项目名称或路径。
除明确列为增强的项目外，以下能力均未实现；默认在 v0.14.0 范围评审时决定是否纳入后续版本。
若要在冻结前交付，需另排开发预览版本，并同步修改路线图和工具数量。

### 5.1 凭据与安全工具候选

| 编号 | 暂定 slug | 推荐用途 | 首版限制与依赖 | 优先级 / 成本 |
| --- | --- | --- | --- | --- |
| R06 | `kdf-derive` | 为开发联调派生指定长度密钥 | 首版评审 PBKDF2 / HKDF / scrypt，先复用锁定上游已有能力；经 `cryptosvc`，有标准向量、CPU / 内存 / 迭代 / 输出长度总预算与重操作并发限制；不冒充可直接部署的口令存储格式 | 中 / M–L |
| R08 | `security-headers` | 检查 HTTP 响应头的基础安全配置 | 首版仅解析主动粘贴的头字段，覆盖 HSTS、CSP 与常见策略项；结合用户声明的 HTTPS / 嵌入场景解释，不把字段存在当成安全结论，不主动探测目标站点 | 中 / M |
| R09 | `htpasswd` | 为反向代理生成可互通的口令文件条目 | 独立于 Basic 请求头编码；先确认铜锁封装具备目标算法及完整存储格式；bcrypt 等缺能力时走上游，不以弱算法或手工拼装格式兜底 | 低 / L，依赖未定 |
| R10 | `password-hash` | 演示口令哈希参数、生成与校验 | 先定义支持的存储格式、成本参数和验证接口；原始 KDF 接口不等于 PHC / bcrypt 字符串支持；当前 Argon2id 入口不能视为可用实现，缺失能力先走上游 | 低 / L，依赖未定 |

### 5.2 优先复用既有工具的增强

| 能力 | 归属 | 取舍 |
| --- | --- | --- |
| OTP 配置 URI 解析、生成与二维码导入导出 | `totp` 与 `qr-code` | 不再新增同类动态口令 slug；密钥与 URI 敏感，手动交接、明确目标、仅内存保存 |
| 更大或多语言口令词表 | `secret-gen` | 先做词表许可、维护、重复项、Unicode 与易混项审查；按实际候选空间估计熵，不因更易记就宣称更强 |
| 密码规则与站点长度约束预设 | `secret-gen` / `password-policy` | 通过用户可见的参数模板实现，避免为每种站点规则创建独立工具 |

| 编号 | 候选能力 | 进入条件与边界 |
| --- | --- | --- |
| R01 | 图片元数据查看与移除 | 明确上传处理；限制解码尺寸；下载后再次检查定位及设备信息 |
| R02 | 图片格式转换与压缩 | 核实依赖、许可与资源限额；说明透明度及质量变化 |
| R03 | 无障碍配色检查 | 优先增强 `color-convert`；明确适用标准、文字大小及判定条件 |
| R04 | 文本转义与反转义 | 与 HTML / URL 编码去重；指定目标语法；禁止任意代码求值 |

以上候选默认后移 1.x。
R01–R04、R06 与 R08–R10 在 v0.14.0 统一评审；N08–N10 与 R07 已纳入首批计划，不自动扩张 GA 范围。

### 5.3 已排除的方向

R05 泄露口令查询：不开发，原因是依赖第三方查询接口。原编号保留用于追溯，不复用，也不计入待评审候选或工具数量。

## 6. 长期候选（待排期）

以下能力尚未实现，须先评审与既有工具、共享流程的关系；不计入当前版本数量预测。

| 编号 | 暂定 slug | 能力 | 评审边界 |
| --- | --- | --- | --- |
| N04 | `list-compare` | 集合与清单比较 | 原排期于 v0.12.0，因范围收敛而移出；交并差、重复和缺失项；大小写、空白、重复项及顺序规则显式；可复制下载 |
| N05 | `semver-check` | 语义化版本范围检查 | 原排期于 v0.12.0，因范围收敛而移出；声明一种范围方言；版本比较、范围满足及预发布边界有测试 |
| — | `json-format` 的 JSON5 方言 | JSON5 支持 | v0.12.0 只交付 JSONC；JSON5 需**保持键序**，且重复键检出与 `Infinity` / `NaN` 的处理必须先定义清楚，再排期 |
| — | `sql-dialect` | SQL 方言转换 | 与 `sql-format` 区分；明确自增、分页、拼接、引用符与类型名的转换及有损边界 |
| — | `step-chain` | 管道式多步加工 | 先验证路线图 W02 的内存交接；单独评审中间态表示、错误定位与资源预算 |
| — | `batch` | 多输入并行处理 | 先完成路线图 W03 容量评审；明确并发、限流、逐项失败与取消，不持久化用户输入 |
