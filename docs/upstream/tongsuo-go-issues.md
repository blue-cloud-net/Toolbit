# 上游待实现功能（tongsuo-go）

> 状态：Draft ｜ 适用版本：v0.12.0 ｜ 最后更新：2026-11-21

本文只登记**需要 `tongsuo-go` 实现或修改**的事项：现象、期望、验收标准与下游影响。

- **已交付**能力的接入细节（Toolbit 侧怎么接、改了哪些文件）统一列入
  [Toolbit 路线图 §7.1](../roadmap.md#71-tongsuo-go-能力接入与边界整理)；
- 本文只保留上游**仍需做事**的条目，以及已交付项的一句话结论（避免重复登记）。

## 1. 规划核对

以 `tongsuo-go v0.14.0` 源码及上游 `docs/roadmap.md` 为复核基线。
上游规划版本与 Toolbit 发布版本相互独立；规划不代表已交付，接入前必须重新核实。
编号沿用原台账，避免与既有引用混淆；下表编号不等于上游自己的需求编号。

### 1.1 待上游实现

| 编号 | 待实现功能 | 上游规划 | 优先级 |
| --- | --- | --- | --- |
| I-29 | 证书、CSR、CRL 与密钥的原生文本输出 | 路线图未列入，待向上游提议 | 中 |
| I-31 | OCSP 响应级失败时的证书状态语义 | 路线图未列入，待向上游提议 | 高 |
| I-32 | 跨连接共享会话缓存的作用域约定 | 路线图未列入，待向上游提议 | 中 |

上游交付前，Toolbit 继续使用现有明确标注的能力边界，不自行拼装密码学或 TLS 实现。

### 1.2 已交付（结论）

已交付项不再重复展开；接入方式与改动范围见 [路线图 §7.1.3](../roadmap.md#713-上游交付后的接入)。

| 编号 | 功能 | 上游交付 | Toolbit 侧结论 |
| --- | --- | --- | --- |
| I-30 | `x509` 签名的摘要算法可选 | `0.14.0`：`Certificate.SignWithDigest` / `CertificateRequest.SignWithDigest` | 已接入：`csr-gen` 的 `digest` 参数 |
| I-23 | OCSP 装订请求、配置与响应快照 | `0.12.0`：`ConnectionState.OCSPStapled` / `OCSPResponse` / `OCSPFromSession`、`Config.OCSPStaple` / `OCSPPolicy`、`SessionState.WithOCSPResponse` | 已接入：`ssl-check` 真实探测装订，结论在 `revocation.stapled` |
| I-25 | 跨连接会话缓存、复用状态与票据控制 | `0.11.0`：`Conn.WaitSession` / `SessionState`、`ConnectionState.SessionReused`、`NewSessionCache`、`Marshal/ParseSessionDER/PEM`、`TicketKeyManager` | 已接入：`ssl-check` 两次连接判定会话恢复 |

**非上游缺口**　PQC（ML-DSA / SLH-DSA / ML-KEM）已由上游 `0.13.0` 交付
（`asym.GenerateKey`、`asym.PQCAvailable`、`asym.Encapsulate/Decapsulate`，
`x509` 支持 PQC 证书与 CSR），本机运行时全部可用；
Toolbit 侧**已接入**（`pkisvc.KeyAlgorithms()` 纳入 18 个变体，
`keygen` / `csr-gen` / `cert-gen` 可产出 PQC 密钥与签名），
属于**产品任务**而非上游诉求，见 [路线图 §7.1.3](../roadmap.md#713-上游交付后的接入)。

## 2. I-29 `x509` / `asym` 缺 OpenSSL **文本输出**封装

**现象**　`x509` 与 `asym` 包只提供**结构化**读取（主体、有效期、扩展、公钥参数），
没有暴露 OpenSSL 的**文本输出**函数：

| OpenSSL 函数 | 作用 | 上游现状 |
| --- | --- | --- |
| `X509_print` | 证书的 `-text` 输出 | 无封装 |
| `X509_REQ_print` | CSR 的 `-text` 输出 | 无封装 |
| `X509_CRL_print` | CRL 的 `-text` 输出 | 无封装 |
| `EVP_PKEY_print` | 密钥的 `-text` 输出 | 无封装 |

复核：`v0.10.0` 公开 API 与原生绑定中仍无上述封装；上游路线图尚未列入。

**期望**　在 `x509` / `asym` 包提供对应的文本输出入口，
在相同 Tongsuo 版本及相同输出选项下，与命令行文本输出一致；不承诺跨版本文本稳定。
密钥入口应区分公钥视图与私钥详情，私钥详情必须由调用方显式启用。

**验收**

- `openssl x509 -in cert.pem -text -noout` 与封装输出逐字符相同；
- `openssl req -in csr.pem -text -noout`、`openssl crl -in crl.pem -text -noout`、
  `openssl pkey -in key.pem -text -noout` 同理。

**下游影响**　Toolbit 的 OpenSSL 风格文本视图**当前由 Tongsuo 命令行工具**
（`openssl`）生成，输出逐字一致（见 `backend/internal/pkicli`）。
该做法调用的是**同一个铜锁实现**，不属自研兜底（AGENTS.md §4.15），
但依赖「部署环境里有命令行工具」；上游补齐封装后即可去掉这层外部依赖。

---

## 3. I-31 OCSP 响应级失败时的证书状态语义

**现象**　`x509.ParseOCSPResponse` 在**响应级失败**（`responseStatus != 0`，
如 `malformedRequest`）时只填响应级字段并直接返回，`CertStatus` 保持**零值**。
而零值恰好是 `OCSPCertGood`（证书正常）。

复核：`x509/ocsp.go` 中 `ParseOCSPResponse` 的 `if r.Status != 0 { return r, nil }`
分支不设置 `CertStatus`；`Response.CertStatus` 的零值即「正常」。

**危害**　调用方若直接读 `CertStatus` 并按零值映射为「证书正常」，
就会把「**没拿到证书状态**」误报成「**证书正常**」——
这是一条**吊销结论方向相反**的错误，在安全工具里不可接受。
Toolbit 已在 `pkisvc.OCSPResponseInfo.CertStatusName()` 一处兜住，
但任何直接使用上游类型的调用方都会踩到。

**期望**　二选一，或两者都做：

- 让响应级失败时的 `CertStatus` 取一个**不等于** `CertStatusGood` 的显式值
  （例如新增「未知」枚举，或置 `-1`）；
- 或提供一个状态判定入口（例如 `Response.CertStatusName() string`），
  由上游统一处理「响应级失败 → 未知」的映射。

**验收**

- `responseStatus = 1` 的响应经 `ParseOCSPResponse` 解析**成功**，
  但任何按「证书状态」的展示路径都得到「未知」而不是「正常」；
- `responseStatus = 0` 且证书状态为 `good` 时，展示路径仍得到「正常」；
- 上游文档在 `CertStatus` 字段上明确写出「零值不代表正常」。

**下游影响**　`ssl-check` 的 OCSP 装订结论与主动查询、`ocsp-response` 工具
三处都依赖这条语义；修正后本项目的兜底可逐步收敛为直接采用上游判定。

---

## 4. I-32 跨连接共享会话缓存的作用域约定

**现象**　会话缓存的键里包含**配置作用域**，而作用域默认取 `Config` 实例的随机标识
（`Config.sessionScope`）；`Config.SessionPolicyID` 为空时，
**每个 `Config` 实例各自隔离**。

复核：`tls/session.go` 的 `sessionDomain()` 用 `cfg.SessionPolicyID`，
为空时取 `cfg.sessionScope.identifier()`（每实例一个随机十六进制串），
再与端点、握手参数、证书一起哈希成缓存键。

**危害**　「跨连接共享会话缓存」的典型用法是**每次握手新建一个 `Config`**，
此时作用域每次都不同，缓存**永远不命中** ——
而且没有任何报错，连接照常成功，只是会话从未复用。
上游自己的测试能命中，是因为它**复用同一个 `Config` 对象**。

这正好是会话复用的核心用例，却需要调用方知道一个未在 `SessionCache` 字段注释里
突出的约定（`SessionPolicyID` 的注释只说「空值按配置实例隔离」）。

**期望**

- 在 `Config.SessionCache` 与 `Config.SessionPolicyID` 的文档里**显式**写明：
  「若缓存要跨**不同的 `Config` 实例**共享，必须显式设置相同的 `SessionPolicyID`」；
- 或提供一个按缓存实例派生的稳定作用域入口
  （例如 `SessionCache.PolicyID() string`，供调用方直接赋给 `Config.SessionPolicyID`）。

**验收**

- 两次使用**不同** `Config` 实例、但共享同一缓存且设置相同 `SessionPolicyID` 时，
  第二次连接**实际复用**会话（`ConnectionState.SessionReused` 为真）；
- 未设置 `SessionPolicyID` 时两次连接**不复用**（当前行为保持不变）；
- 上游文档写明该约定。

**下游影响**　Toolbit 的 `tlssvc.SessionCache` 自带稳定的 `SessionPolicyID`
来绕开这一点（每次握手都新建 `Config`）；上游补齐后即可去掉这层适配。
