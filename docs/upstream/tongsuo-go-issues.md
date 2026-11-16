# 上游依赖缺口台账（tongsuo-go）

> 状态：Draft ｜ 适用版本：v0.11.0 ｜ 最后更新：2026-11-12

本文登记 Toolbit 在使用 [`tongsuo-go`](https://github.com/blue-cloud-net/tongsuo-go) 时遇到的**能力缺口**。

每条缺口都对应一份可直接提交给上游的 issue 草稿。Toolbit 的应对策略是：

> **上游未实现的能力一律跳过**——不进 API 契约、不留枚举分支、不自研兜底实现。
> 待上游补齐后，按 MINOR 版本把该能力加回契约。

## 0. 核实环境

| 项 | 值 |
| --- | --- |
| tongsuo-go | v0.10.0（自 v0.9.0 升级；I-03 / I-04 已关闭并删除，其余复核结果见下方清单） |
| Tongsuo | 8.5.0-pre1（OpenSSL 兼容层 3.5.4） |
| 平台 | Linux / x86_64 / Go 1.27 |
| 核实方式 | 直接阅读模块源码 + 运行最小复现程序 |

上游**已补齐、但 Toolbit 尚未接入**的条目（能力仍未进契约，条目继续保留，接入后删除）：

| 条目 | 上游版本 | 上游已提供 |
| --- | --- | --- |
| I-01 / I-02 | 0.6.0 | AES-OFB / AES-CFB、`DES-*` / `DES-EDE*` |
| I-06 | 0.6.0（OAEP）/ 0.8.0（签名可运行） | RSA 的 `sm3` 摘要、`SupportsRSASignatureDigest` |
| I-07 | 0.6.0 | `FormatSignature` / `SignatureParts` / `SignatureDER` |
| I-09 | 0.7.0 | `ecdh.PrivateKey.Close` / `PublicKey.Close`（**BREAKING**：`Public()` 改为返回 error） |
| I-10 | 0.7.0 | SM2 压缩点 C1 的转换与解密 |
| I-11 | 0.7.0 | PKCS#7 `Sign` / `Verify` / `Encrypt` / `Decrypt` |
| I-12 | 0.6.0 | JWK 的 OKP 与 `kty: oct` |
| I-14 | 0.6.0 | `MarshalRSAPublicKeyPKCS1PEM` / `LoadRSAPublicKeyPKCS1PEM` |
| I-15 | 0.7.0 | `x509.CertificateRequest.Close()` |
| I-16 | 0.7.0 | `asn1.ParseWithLimits`（`Parse` 默认 128 层） |
| I-17 | 0.7.0 | `Store.SetDefaultPaths` / `LoadLocations`（铜锁默认路径，非平台信任库） |
| I-18 | 0.7.0 | `RevokedEntry.SerialHex` / `SerialBigInt`（`Serial` 仅作兼容视图） |
| I-19 | 0.7.0 | `Certificate.AddExtensionDER` |
| I-20 | 0.7.0 | `CRLBuilder.RevokeSerial` / `RevokeSerialHex` |
| I-22 | 0.7.0 | `ChangePassword` / `ChangePasswordWithOptions` 支持外部容器 |
| I-28 | 0.9.0 | 原生错误队列在**原生操作线程**上采集 |
| I-26（部分） | 0.10.0 | `ConnectionState.SecureRenegotiation`（原生 RFC 5746 标志）——**已接入** `ssl-check`；压缩状态仍未暴露 |

仍为**真缺口**（上游未有实现）：I-05、I-08、I-13、I-21、I-23、I-24、I-25、I-27。

> **I-24 状态变化（0.10.0）**：上游已提供 `Config.CaptureSCT` 与
> `ConnectionState.SignedCertificateTimestamps`（TLS 扩展 SCT 快照）。
> Toolbit **尚未接入**——它需要开启 `CaptureSCT` 并新增一个与
> 「证书内嵌 SCT」区分开的计数字段，属于契约变更，留待下一版处理。
> 因此 I-24 条目**保留**，但缺口描述已更新。

## 1. 缺口总览

| # | 缺口 | 影响的能力 | Toolbit 承接版本 |
| --- | --- | --- | --- |
| I-01 | `sym` 缺 AES 的 OFB / CFB | `symmetric-crypt` | 0.3.x |
| I-02 | `sym` 缺 DES / 3DES | `symmetric-crypt` | 0.4.0 |
| I-05 | `asym` 缺 ECIES | `asymmetric-crypt` | 待定 |
| I-06 | RSA 的签名 / OAEP 不支持 `sm3` 摘要 | `signature` | 0.3.x |
| I-07 | `asym` 缺签名 DER ↔ 裸值互转 | `signature` | 0.3.x |
| I-08 | RSA-PSS 签名是**裸值**，与 OpenSSL 不互通 | `signature` | 0.3.x |
| I-09 | `ecdh` 的密钥对象**没有 `Close()`** | `ecdh` | 0.3.x |
| I-10 | SM2 **压缩点**裸密文无法解密 | `asymmetric-crypt` | 0.4.0 |
| I-11 | `pkcs/pkcs7` 仅支持**证书袋**，无签名 / 加密 | `p7b-pack` `p7b-extract` | 0.6.0 |
| I-12 | `jwk` 不支持 OKP（Ed25519 / X25519）与对称密钥 | `jwk-xml-convert` | 0.4.0 |
| I-13 | `xml/rsa` **仅支持 RSA** | `jwk-xml-convert` | 0.4.0 |
| I-14 | `asym` 缺 RSA **PKCS#1 公钥**的导出 / 加载入口 | `keygen` `key-convert` | 0.4.0 |
| I-15 | `x509.CertificateRequest` **没有公开的 `Close()`** | `csr-parse` | 0.5.0 |
| I-16 | `x509/asn1.Parse` **没有深度 / 节点数上限参数** | `asn1-view` | 0.5.0 |
| I-17 | `x509.Store` **没有加载系统信任库**的入口 | `cert-chain-verify` | 0.5.0 |
| I-18 | `x509.RevokedEntry.Serial` 是 `int64`，超 8 字节返回 `-1` | `crl-parse` | 0.5.0 |
| I-19 | `x509.Extension.Value` 读取时为空，无法「按 DER 添加扩展」 | `cert-gen` | 0.6.0 |
| I-20 | `x509.CRLBuilder.Revoke` 只接受证书对象 | `crl-gen` | 0.6.0 |
| I-21 | `x509.CreateCertificate` / `CreateSelfSigned` **立即签名**，之后无法再加扩展 | `cert-gen` | 0.6.0 |
| I-22 | `pkcs12.ChangePassword` 无法对外部实现产出的容器改密 | `pfx-change-password` | 0.6.0 |
| I-23 | `ConnectionState` 不含 OCSP 装订响应 | `ssl-check` | 待定 |
| I-24 | `ConnectionState` 不含 SCT 列表（上游 0.10.0 已提供，Toolbit 未接入） | `ssl-check` | 待定 |
| I-25 | 无「会话已复用」标志与 ticket / session 控制 | `ssl-check` | 待定 |
| I-26 | 不暴露压缩 / heartbeat 状态（安全重协商已于 0.10.0 补齐） | `ssl-check` | 待定 |
| I-27 | 无裸握手 / 心跳探测入口 | `ssl-check` | 待定 |
| I-28 | 握手错误分类在**错误线程**上取原生错误队列 | `ssl-check` | 待定 |
| I-29 | `x509` / `asym` 缺 OpenSSL **文本输出**封装（`X509_print` / `X509_REQ_print` / `X509_CRL_print` / `EVP_PKEY_print`） | `cert-parse` `csr-parse` `crl-parse` `key-parse` | 待定 |

---

## I-01 `sym` 缺 AES 的 OFB / CFB 模式

**现象**　`sym` 对 SM4 提供了 `EncryptSM4OFB` / `EncryptSM4CFB` 及其解密入口，
但 AES 只有 `EncryptAESECB` / `CBC` / `CTR` / `GCM`。按名分发路径 `sym.Names()` 中
也只存在 `AES-{128,192,256}-{CBC,CTR,ECB,GCM}`。

**期望**　补齐 `EncryptAESOFB` / `DecryptAESOFB` / `EncryptAESCFB` / `DecryptAESCFB`
（IV 长度为 `BlockSize`），并纳入 `sym.Names()`，使 AES 与 SM4 的模式集合对齐。

**验收**

- `sym.Names()` 含 `AES-128-OFB`、`AES-192-CFB` 等条目；
- 往返测试通过；
- `-tags tongsuocli` 下与 `openssl enc -aes-128-ofb` / `-aes-256-cfb` 交叉验证一致。

**下游影响**　Toolbit 的 `symmetric-crypt` 契约里 AES 只能提供 ECB / CBC / CTR / GCM。

---

## I-02 `sym` 缺 DES / 3DES

**现象**　`sym` 仅覆盖 SM4 / AES / ChaCha20，没有任何 DES 或 3DES 入口，
`sym.Names()` 中亦无对应条目。

**期望**　补 `DES-ECB` / `DES-CBC` / `DES-EDE3-ECB` / `DES-EDE3-CBC` 的一次性入口
与按名分发，`Options.Padding` 支持 `pkcs7` / `zero`。ECB 的安全提示沿用现有注释风格。

**验收**

- `sym.Names()` 含上述四个名字；
- 与 `openssl enc -des-cbc` / `openssl enc -des-ede3-cbc` 结果一致；
- 文档注明仅用于兼容既有数据。

**下游影响**　Toolbit 的 `symmetric-crypt` 当前只提供 SM4 与 AES。

---

## I-05 `asym` 缺 ECIES

**现象**　`asym` 覆盖 SM2 / RSA / EC / Ed25519 / Ed448 / X25519 / X448，
`ecdh` 只做共享密钥派生，库内没有 ECIES（ECDH + KDF + 对称 AEAD 的组合封装）。

**期望**　二选一——

- (a) 提供 `EncryptECIES` / `DecryptECIES`（建议默认 P-256/384/521 搭配
  HKDF-SHA256 与 AES-256-GCM，并给出自描述的容器头）；
- (b) 在 README 与 roadmap 中写明「不计划提供 ECIES，请自行组合
  `ecdh` + `kdf` + `sym`」。

**说明**　若选 (b)，下游会按「组合使用」实现；但这与下游「密码学运算不自行拼装」
的约束冲突，需要上游明确表态。

**下游影响**　Toolbit 的 `asymmetric-crypt` 当前只提供 RSA 与 SM2。

---

## I-06 RSA 的签名 / OAEP 不支持 `sm3` 摘要

**现象**　`SignPSS` / `SignPKCS1v15` / `VerifyPSS` / `VerifyPKCS1v15` 与
`EncryptOAEP` / `DecryptOAEP` 的 `digest` 参数只接受
`sha1` / `sha224` / `sha256` / `sha384` / `sha512`。库内已有 SM3 摘要与
SM2withSM3，唯独 RSA 缺 `sm3`。

**期望**　上述入口接受 `"sm3"`（RSA-PKCS1v15-SM3 / RSA-PSS-SM3 / RSA-OAEP-SM3），
并补标准向量测试。

**验收**　RSA-SM3 签名与 `openssl dgst -sm3 -sign` 的结果可互验；
`Verify*` 对摘要不匹配的情况返回明确错误。

**下游影响**　Toolbit 的 `signature` 中 RSA 的 `hash` 仅有 SHA256 / SHA384 / SHA512。

---

## I-07 `asym` 缺签名 DER ↔ 裸值互转

**现象**　`asym.Format(ct, from, to)` 只处理 **SM2 密文**（`der` / `c1c3c2` / `c1c2c3`）。
签名没有与裸 `r‖s` 互转的入口。

**期望**　新增 `asym.FormatSignature(sig []byte, from, to string) ([]byte, error)`，
`from` / `to` ∈ `der` / `raw`；或按算法提供 `SignRaw` / `VerifyRaw`。

**验收**　`der → raw → der` 往返字节一致；SM2 与 ECDSA 各有用例；
与 `openssl` 的 `-sigopt` 输出可互验。

**下游影响**　Toolbit 的 `signature` 暂不支持裸 `r‖s` 形式的签名。

---

## I-08 RSA-PSS 签名是**裸值**，与 OpenSSL 不互通

**现象**　`asym.SignPSS` / `asym.SignPKCS1v15` 返回的是**裸的 RSA 签名值**
（长度等于模数字节数），**不是** OpenSSL 惯用的 ASN.1 DER
`SEQUENCE { INTEGER r, INTEGER s }`。实测 2048 位 RSA 的 PSS 签名首字节为
`99 c9 c2 62 …`，可确认是裸值。

与之相对，SM2 与 ECDSA 的签名**是** DER（首字节 `0x30`）。

**影响**　OpenSSL / Java / Python 的 RSA-PSS 验签接口期望 DER 输入，
因此用本库产出的 RSA 签名无法被这些实现直接验签，影响跨语言互通。

**期望**　`SignPSS` / `VerifyPSS`（以及 PKCS#1 v1.5 的对应入口）按 OpenSSL 惯例
产出 / 接受 ASN.1 DER；如需保留裸值语义，请另设显式入口（如 `SignPSSRaw`），
并在包文档中说明两种格式。

**验收**　本库产出的 RSA-PSS 签名可被 `openssl dgst -verify` 直接验证；
`VerifyPSS` 同时接受 DER 与裸值（或明确只接受其一并写入文档）。

**下游影响**　Toolbit 已在 `cryptosvc` 中按实际格式做结构校验：
RSA 签名按「长度 == 模数字节数」判定，SM2 / ECDSA 按 DER 判定。

---

## I-09 `ecdh` 的密钥对象**没有 `Close()`**

**现象**　`ecdh.PrivateKey` 与 `ecdh.PublicKey` 持有原生 `EVP_PKEY` 句柄
（内部经 `EVP_PKEY_dup` 复制），但包内**没有**导出 `Close` 方法，
只有 `MarshalPEM` / `Curve` / `ECDH` 等方法。

**影响**　调用方只能依赖 Go 的 GC 与 finalizer 释放句柄。对短生命周期对象
尚可接受，但无法满足「显式释放、禁止依赖 finalizer」这类严格的句柄管理要求，
也无法在请求边界精确控制释放时机。

**期望**　为 `ecdh.PrivateKey` 与 `ecdh.PublicKey` 提供 `Close() error`，
幂等且在释放后返回错误（与 `asym` 的 `Close` 语义一致）。

**验收**　`Close` 幂等；释放后再调用 `ECDH` / `MarshalPEM` 返回错误而非崩溃。

**下游影响**　Toolbit 的 `ecdh` 工具每次请求会留下 2 个待 GC 回收的句柄副本，
量级可控但**不满足**项目「显式释放」的规范要求。

---

## I-10 SM2 **压缩点**裸密文无法解密

**现象**　`asym.Format` 的 `parseSM2Raw` 只在首字节为 `0x04`（未压缩点）时
填充 `x` / `y`；首字节为 `0x02` / `0x03`（压缩点）时虽然 `sm2C1Len` 能正确
返回 33，但坐标**不会被解析**。随后 `buildSM2Raw` 用空的 `x` / `y` 重建 C1，
坐标就此丢失，`DecryptWithOrder` 随即失败。

**期望**　`Format` 支持压缩点输入：解析时按曲线参数解出 `x` / `y`，
输出时按 `to` 指定的表示（未压缩 / 压缩）重建；或在文档中明确
「压缩点不受支持」并让 `Format` 对压缩点输入返回明确错误。

**验收**　`c1c3c2`（压缩）→ `der` → `c1c3c2`（未压缩）往返后，
用未压缩形式可成功解密；或在文档与错误中明确拒绝压缩点。

**下游影响**　Toolbit 的 `asymmetric-crypt` 对压缩点密文返回
`UNSUPPORTED_FORMAT`（不误报为「私钥不匹配」）。

---

## I-11 `pkcs/pkcs7` 仅支持**证书袋**，无签名 / 加密

**现象**　`pkcs/pkcs7` 包的公开入口只有三个：`Build(certs)`（仅证书）、
`MarshalPEM(der)` 与 `Extract(data)`（仅取证书）。包的 API 清单里
`Sign` / `Verify` / `Encrypt` / `Decrypt` 均标注为「规划中（0.7.0）」。
`internal/core.PKCS7` 也只实现了 `NewPKCS7SignedData` 的 certificates-only 形态。

**期望**　补齐 PKCS#7 的签名与加密流程：`Sign` / `Verify` / `Encrypt` / `Decrypt`。

**验收**

- 能产出带 signerInfo 的 SignedData 并验签；
- 能产出 EnvelopedData 并解密；
- 与 `openssl smime -sign` / `-encrypt` 互通。

**下游影响**　Toolbit 的 `p7b-pack` / `p7b-extract` **只做证书袋**（certs-only）。
请求中出现「签名 / 加密容器」语义时返回 `UNSUPPORTED_FORMAT`。

---

## I-12 `jwk` 不支持 OKP（Ed25519 / X25519）与对称密钥

**现象**　`jwk.Parse` 只接受 `kty` 为 `RSA` 与 `EC`，其它一律报
`unsupported kty`；`jwk.MarshalKey` 对 OKP 类型同样不支持。
包文档也写明「目前只支持 RSA 与 EC 参数导出」。

**期望**　补齐 OKP（Ed25519 / Ed448 / X25519 / X448，RFC 8037 / 7748）
与对称密钥（`kty: "oct"`）的导入导出。

**验收**

- `kty: "OKP"` 的 JWK 与 PEM 双向往返一致；
- `kty: "oct"` 的对称密钥可导出与导入；
- 与 `openssl` / RFC 7517 附录的样例一致。

**下游影响**　Toolbit 的 `jwk-xml-convert` 的 JWK 侧**只支持 RSA 与 EC**；
Ed25519 / X448 等输入返回 `UNSUPPORTED_FORMAT`。

---

## I-13 `xml/rsa` **仅支持 RSA**

**现象**　`xml/rsa` 包的四个入口（`MarshalPrivate` / `MarshalPublic` /
`UnmarshalPrivate` / `UnmarshalPublic`）都以 `asym.KeyParams` 的
`Type == "RSA"` 为前提；非 RSA 密钥直接返回
`not an RSA private key` / `not an RSA public key`。

**期望**　要么补齐 EC / SM2 的 XML 表达（.NET 的 `RSAKeyValue` 本身是
RSA 专用，建议另起 `ECKeyValue` 规范），要么在包文档中显式写明
「本包只处理 RSA」。

**验收**　包文档或 README 明确写出适用算法范围。

**下游影响**　Toolbit 的 `jwk-xml-convert` 的 XML 目标**仅支持 RSA**；
EC / SM2 输入返回 `UNSUPPORTED_FORMAT`。

---

## I-14 `asym` 缺 RSA **PKCS#1 公钥**的导出 / 加载入口

**现象**　`asym` 提供了 `MarshalRSAPrivateKeyPKCS1PEM`（PKCS#1 **私钥**），
但**没有**对应的 PKCS#1 **公钥**入口（`RSA PUBLIC KEY` 形态）。
`asym.LoadPublicKeyPEM` 也只接受 SPKI（`PUBLIC KEY`），
无法加载 `-----BEGIN RSA PUBLIC KEY-----` 块。

**期望**　补 `MarshalRSAPublicKeyPKCS1PEM` 与对应的加载入口；
或在包文档中写明「PKCS#1 公钥不支持」，让调用方不必试错。

**验收**　同一把 RSA 密钥的 PKCS#1 公钥 PEM 可被加载并与私钥 `Match` 成功。

**下游影响**　Toolbit 的 `keygen` 的 `publicFormat: pkcs1` 与
`key-convert` 的 `to: pkcs1`（公钥输入）返回 `UNSUPPORTED_FORMAT`；
PEM 块标签为 `RSA PUBLIC KEY` 的输入同样被显式拒绝。

---

## I-15 `x509.CertificateRequest` **没有公开的 `Close()`**

**现象**　`x509.Certificate` 与 `x509.CRL` 都提供了幂等的 `Close()`，
但 `x509.CertificateRequest` **没有**。CSR 的底层句柄只能靠 `finalizer` 回收，
这与 Toolbit「原生句柄必须显式释放」的硬性要求冲突
（见 [AGENTS.md §4.7](../AGENTS.md)）。

**期望**　给 `CertificateRequest` 补一个幂等的 `Close()`，
与 `Certificate.Close()` / `CRL.Close()` 行为一致。

**验收**

- `req.Close()` 可重复调用而不 panic；
- `req.Close()` 后再调 `MarshalDER()` / `Verify()` 会报错，而不是拿到脏数据；
- 与 `Certificate` 的句柄释放语义对齐。

**下游影响**　Toolbit 的 `csr-parse` 只能依赖上游 `finalizer` 释放 CSR 句柄，
**无法**显式释放；这是 v0.5.0 唯一一处句柄释放例外，已在
[密码学规范 §8.6](../standards/03-crypto.md) 登记。

---

## I-16 `x509/asn1.Parse` **没有深度 / 节点数上限参数**

**现象**　`asn1.Parse(der []byte) (*Node, error)` **只**接受字节，
既没有深度上限也没有节点数上限；恶意构造的深层嵌套 DER
（例如几万个嵌套 SEQUENCE）会让它递归展开并占用大量内存。

**期望**　补 `ParseWithLimits(der []byte, maxDepth, maxNodes int) (*Node, error)`，
或为 `Parse` 增加带上限的变体；在超出上限时返回可识别的错误。

**验收**

- 超过深度上限时返回错误而不是展开到底；
- 超过节点数上限时返回错误；
- 默认 `Parse` 行为保持不变。

**下游影响**　Toolbit 的 `asn1-view` 在**调用上游之前**自行测量字节长度与节点数
（限额见 [密码学规范 §9](../standards/03-crypto.md)），超出即返回 `TOO_LARGE`；
这是**调用方侧的保护**，不是上游修复。

---

## I-17 `x509.Store` **没有加载系统信任库**的入口

**现象**　`x509.NewStore()` 只能通过 `AddCert` / `AddCRL` 逐个添加对象，
没有对应 OpenSSL `X509_STORE_set_default_paths()` 的入口，
因此**无法**把操作系统信任库（`/etc/ssl/certs` 等）加载进 store。

**期望**　补 `NewSystemStore()`（或 `SetDefaultPaths()`），
使调用方能像 `openssl verify` 一样默认使用系统信任库。

**验收**

- `NewSystemStore()` 创建的 store 能验证一条系统信任链；
- 不带参数的 `openssl verify` 与上游入口的结论一致。

**下游影响**　Toolbit 的 `cert-chain-verify` **没有系统信任根可用**：
`trustedRoots` 为空时把链内的自签名根当作**隐含信任锚**，
此时 `valid: true` 只说明链内自洽，响应里的 `implicitTrust` 为 `true`。
这一语义已在 API 契约与产品文档中显式说明。

---

## I-18 `x509.RevokedEntry.Serial` 是 `int64`，超 8 字节返回 `-1`

**现象**　`CRL.RevokedEntries()` 返回的 `RevokedEntry.Serial` 是 `int64`，
底层走 `ASN1_INTEGER_get`；当被吊销证书的序列号长度超过 8 字节时，
该函数返回 `-1`，于是**所有**超长序列号都被折叠成同一个值 `-1`，
无法区分。

**期望**　把序列号改为**字符串**（或 `*big.Int`）承载，
至少要能无损表达 20 字节的序列号。

**验收**

- 一个序列号为 20 字节的吊销条目能读出完整值；
- 与 `openssl crl -text` 的输出逐项一致。

**下游影响**　Toolbit 的 `crl-parse` 在序列号为负（溢出标记）时输出**空字符串**，
**不**输出错误的 `-1`；该行为已写入 API 契约的注意事项。

---

## I-19 `x509.Extension.Value` 读取时为空，无法「按 DER 添加扩展」

**现象**　`Certificate.Extensions()` 返回的 `Extension` 有 `Data`（DER 编码的扩展值）
与 `Value`（`X509V3_EXT_conf` 配置串）两个字段，但**读取**已有证书时只填 `Data`，
`Value` 为空。而 `AddExtension` / `AddExtensions` **只接受配置串**，
没有「直接写入 DER」的入口。

**期望**　要么在读取时为 `Value` 填充等价的配置串
（`X509V3_EXT_print` 可做到），要么给 `AddExtension` 增加接受 DER 的变体。

**验收**

- 读出一张证书的 `subjectAltName`，用该 `Extension` 重新 `AddExtensions` 后 DER 一致；
- 或提供 `AddExtensionDER(nid int, critical bool, der []byte) error`。

**下游影响**　Toolbit 的 `cert-gen` 的 `templateCert` **只**复用模板证书的公钥与有效期，
**不**拷贝扩展；字段语义已在 API 契约与产品文档中显式收窄。

---

## I-20 `x509.CRLBuilder.Revoke` 只接受证书对象

**现象**　`CRLBuilder.Revoke(cert *Certificate, at time.Time, reason RevocationReason)`
只接受证书对象。而实际运维场景里，CA 常常只掌握「要吊销哪些序列号」
（原证书已丢失或不在同一台机器上）。

**期望**　补 `RevokeSerial(serial int64, at time.Time, reason RevocationReason) error`，
或接受字符串 / 大整数序列号以覆盖超过 8 字节的场景（见 I-18）。

**验收**

- 不提供证书、只提供序列号时能生成含该条目的 CRL；
- 与 `openssl ca -revoke` 生成的条目逐项一致。

**下游影响**　Toolbit 的 `crl-gen` 的 `revoked[]` **只接受证书**，
契约里没有 `serial` 选项（已在 API 文档与前端提示中写明）。

---

## I-21 `CreateCertificate` / `CreateSelfSigned` **立即签名**，之后无法再加扩展

**现象**　`x509.CreateCertificate` 与 `x509.CreateSelfSigned` 是一次性入口：
它们在返回前就完成签名，而 `Certificate` 在签名后会**锁定**
（再调 `Set*` / `Add*` 一律报 `already signed`）。因此用这两个入口
**无法**在签发时写入 SKID / AKID / SAN / KU 等扩展。

**期望**　提供「分步构建」的便捷入口，或在文档里把
`NewCertificate()` + `Set*` + `Add*` + `Sign()` 的流程写成首选路径。

**验收**　包文档或示例展示带扩展的签发流程，而不只是最小自签示例。

**下游影响**　Toolbit 的 `cert-gen` **必须**走 `NewCertificate()` 分步构建；
这已在 `pkisvc` 的实现注释中固定下来，避免后来者改回便捷入口后丢扩展。

---

## I-22 `pkcs12.ChangePassword` 无法对外部实现产出的容器改密

**现象**　`pkcs12.ChangePassword` 对**本库 `Pack` 产出**的容器有效，
但对 `openssl pkcs12 -export` 产出的容器（无论默认算法还是 `-legacy`
或显式 `-keypbe / -certpbe / -macalg` 组合）一律报
`PKCS12_newpass ... mac verify failure`，而同一容器用
`pkcs12.Parse` + 正确口令**可以正常打开**。

**期望**　让 `ChangePassword` 能处理 OpenSSL 主流实现产出的容器；
或在包文档中显式写明该限制。

**验收**

- `openssl pkcs12 -export` 产出的容器可以被 `ChangePassword` 改密；
- 改密后用旧口令 `Parse` 失败、新口令成功。

**下游影响**　Toolbit 的 `pfx-change-password` **只**支持本库打包的容器；
契约测试数据因此由 Toolbit 自己打包（`TestGenerateToolbitP12`），
并已在 API 文档与前端提示中显式说明。

---

## I-23 `ConnectionState` 不含 OCSP 装订响应

**现象**　`tls.Conn.ConnectionState()` 提供了版本、套件、ALPN、密钥交换组、
对端签名算法与对端证书 DER，但没有 **OCSP 装订响应**（TLS 扩展
`status_request` 的响应内容）与「服务端是否携带装订」这一标志。

**期望**　在 `ConnectionState` 中补两个字段：

- `OCSPStapled bool` —— 是否携带了装订响应；
- `OCSPResponse []byte` —— 装订响应原文（DER）。

**验收**　对一个带装订的本地服务端握手，`ConnectionState().OCSPStapled` 为 `true`，
且 `OCSPResponse` 可直接交给 `x509.ParseOCSPResponseDER` 解析。

**下游影响**　Toolbit 的 `ssl-check` 目前把 `features.ocspStapling` 标为
`unavailable`，吊销结论改用**主动 OCSP 查询**（读证书 AIA 地址）。
该特征不参与计分，也不触发档位上限。

---

## I-24 `ConnectionState` 不含 SCT 列表

> **状态（0.10.0）**：上游**已补齐** `Config.CaptureSCT` 与
> `ConnectionState.SignedCertificateTimestamps`（TLS 扩展 SCT wire 快照）。
> Toolbit **尚未接入**（需新增一个与「证书内嵌 SCT」区分开的计数字段），
> 因此本条**保留**。

**现象**　TLS 扩展 `signed_certificate_timestamp`（RFC 6962）里的 SCT 列表
不在 `ConnectionState` 中；证书**内嵌**的 SCT 扩展可由 `x509` 读到，
但 TLS 握手中的那份拿不到。

**期望**　在 `ConnectionState` 中补 `SignedCertificateTimestamps [][]byte`。

**验收**　对一个带 SCT 的服务端握手，列表非空且每项可按 RFC 6962 解析。

**下游影响**　Toolbit 的 `ssl-check` 目前只统计证书内嵌的 SCT 数量，
TLS 扩展形式的 SCT 尚未展示。

---

## I-25 无「会话已复用」标志与 ticket / session 控制

**现象**　`tls.Config` 没有会话缓存（`ClientSessionCache`）与 ticket 控制入口；
`ConnectionState` 也不报告「本次握手是否复用了会话」。
因此无法回答「服务端支持会话恢复吗」这个问题。

**期望**

- `Config.ClientSessionCache`（或等价的 `SetSessionCache`）；
- `ConnectionState.SessionReused bool`。

上游路线图已把「session / ticket 控制」排到 0.10.0–0.12.0，本条只是补充
「复用标志」这一项。

**验收**　同一 `ClientSessionCache` 连续两次握手，第二次的
`SessionReused` 为 `true`。

**下游影响**　Toolbit 的 `ssl-check` 把 `features.sessionResumption` 标为
`unavailable`。

---

## I-26 不暴露 secure renegotiation / 压缩 / heartbeat 状态

> **状态（0.10.0）**：安全重协商**已补齐**——
> `ConnectionState.SecureRenegotiation` 提供原生 RFC 5746 标志，
> Toolbit 已接入 `ssl-check` 的 `features.secureRenegotiation`。
> 压缩与 heartbeat 状态**仍未暴露**，本条**保留**。

**现象**　`ConnectionState` 不报告：是否支持安全重协商（RFC 5746）、
是否协商了 TLS 层压缩（CRIME 面）、是否启用了 heartbeat 扩展。

**期望**　在 `ConnectionState` 中补对应布尔字段，或提供只读查询入口。

**验收**　对开启压缩的服务端握手，`ConnectionState` 能报告压缩已启用。

**下游影响**　Toolbit 的 `ssl-check` 已把 `features.secureRenegotiation`
改为**真实判定**；`features.compression` 仍标为 `unavailable`。

---

## I-27 无裸握手 / 心跳探测入口（主动漏洞探测）

**现象**　本库只提供「按标准流程完成握手」的客户端，没有暴露
**裸握手 / 报文级**接口：发送畸形 ClientHello、构造空 CCS 记录、
发起 TLS 1.3 key update、发送超长心跳负载等。

因此无法实现主动漏洞探测：Heartbleed、ROBOT、CCS-Injection、POODLE、
Ticketbleed。

**期望**　提供一个**受控的**报文级接口（例如 `RawHandshake` /
`SendRecord`），允许调用方发送自定义记录并读取对端响应；
至少覆盖心跳负载与空 CCS 两种。

**说明**　Toolbit 侧**不会**自行拼装 TLS 报文（见 AGENTS.md §4.15 / §5），
因此该能力只能来自上游；在此之前这些检测项一律标为「不可测」。

**下游影响**　Toolbit 的 `ssl-check` 不覆盖上述 5 项主动探测，
并在 API 文档与工具页 FAQ 中显式写明原因。

---

## I-28 握手错误分类在**错误线程**上取原生错误队列

**现象**　`Conn.HandshakeContext` 把握手放在**后台 goroutine** 里执行，
而 `classifyHandshakeErr` 在**调用方 goroutine** 上调用
`core.DrainErrors()` 读取原生错误队列。

OpenSSL 的错误队列是**线程局部**的：后台 goroutine 里的错误留在它自己的
线程上，调用方线程的队列是空的。于是分类结果恒为 `HandshakeErrorOther`。

实测（v0.9.0，本地回环）：

| 场景 | 期望分类 | 实际分类 |
| --- | --- | --- |
| 客户端只支持 TLS 1.3、服务端只支持 TLS 1.2 | `HandshakeErrorVersion` | `HandshakeErrorOther` |
| 客户端与服务端无共同套件 | `HandshakeErrorCipher` | `HandshakeErrorOther` |

原生错误文本本身是对的（`tlsv1 alert protocol version` /
`ssl/tls alert handshake failure`），只是**归类**丢了。

**期望**　在**握手发生的那个 goroutine**（或它绑定的 OS 线程）上完成分类；
例如让 `HandshakeContext` 在后台 goroutine 内自行分类，再把结果传回。

**验收**　上述两个场景分别得到 `HandshakeErrorVersion` 与 `HandshakeErrorCipher`。

**下游影响**　Toolbit 的 `ssl-check` **不依赖**该分类做结论：

- 协议版本与套件的结论靠**对照握手**（同一目标、逐项放宽参数）得出；
- 客户端模拟的失败归因同样靠**逐步放宽**得出（版本 → 套件 → 组）；
- 只有「本机发不出去的套件名」这类**配置期**失败才依赖分类，
  它走的是 `ErrNoSharedCipher` 哨兵，不经过原生错误队列。

---

## I-29 `x509` / `asym` 缺 OpenSSL **文本输出**封装

**现象**　`x509` 与 `asym` 包只提供**结构化**读取（主体、有效期、扩展、公钥参数），
没有暴露 OpenSSL 的**文本输出**函数：

| OpenSSL 函数 | 作用 | 上游现状 |
| --- | --- | --- |
| `X509_print` | 证书的 `-text` 输出 | 无封装 |
| `X509_REQ_print` | CSR 的 `-text` 输出 | 无封装 |
| `X509_CRL_print` | CRL 的 `-text` 输出 | 无封装 |
| `EVP_PKEY_print` | 密钥的 `-text` 输出 | 无封装 |

实测：v0.5.0（Toolbit 锁定版）与上游 master（0.9.0-TBD）均无。

**期望**　在 `x509` / `asym` 包提供对应的文本输出入口，
输出与 `openssl <cmd> -text` **逐字一致**（含缩进、换行、十六进制分组方式）。

**验收**

- `openssl x509 -in cert.pem -text -noout` 与封装输出逐字符相同；
- `openssl req -in csr.pem -text -noout`、`openssl crl -in crl.pem -text -noout`、
  `openssl pkey -in key.pem -text -noout` 同理。

**下游影响**　Toolbit 的 OpenSSL 风格文本视图**当前由 Tongsuo 命令行工具**
（`/opt/tongsuo/bin/openssl`）生成，输出逐字一致（见 `backend/internal/pkicli`）。
该做法调用的是**同一个铜锁实现**，不属自研兜底（AGENTS.md §4.15），
但依赖「部署环境里有命令行工具」；上游补齐封装后即可去掉这层外部依赖。

> ⚠️ 文本输出里的 **challengePassword 是明文**（`openssl req -text` 的既有行为）。
> Toolbit 侧已强制脱敏（`pkicli.redactChallengePassword`）；
> 上游若补齐封装，建议同时提供「隐藏敏感属性」的开关。

---

## 2. 维护约定

- 上游发布新版本后，**逐条**复核本台账，分两种情况处置：
  - **上游已补齐且 Toolbit 已接入**：删除该条目，并在 §0 的核实环境里注明关闭；
  - **上游已补齐但 Toolbit 尚未接入**：条目**保留**（它仍解释着当前的工具行为），
    并登记到 §0 的「上游已补齐、但尚未接入」清单，接入后连同条目一起删除。
- 「接入」的判据是**代码真的用了新能力**，而不是上游发了版本：能力没进契约，
  条目不删。
- 新发现的缺口追加到本文件，并在同一次提交里向 upstream 提交 issue；
- 本文件只登记**能力缺口**，不登记实现偏好或风格建议。
