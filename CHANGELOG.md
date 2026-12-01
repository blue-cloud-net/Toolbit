# Changelog

本文件记录 Blue Cloud Toolbit 的所有显著变更。

格式基于 [Keep a Changelog](https://keepachangelog.com/zh-CN/1.1.0/)，
版本号遵循 [语义化版本](https://semver.org/lang/zh-CN/)。

> `0.9.0` ~ `0.13.0` 已完成开发并合入 `dev`，但按[路线图 §3.1 常设发布门禁](docs/roadmap.md#31-常设发布门禁)
> 尚未打 tag、尚未发布；下列日期为该版本**合入 dev** 的日期，不代表已发布。
> 发布顺序见[路线图 §2.2](docs/roadmap.md#22-发布节奏)。

## [0.13.0] - 2026-11-24（未发版）

> 本版是**现有工具的体验完善**：目录仍是 **113** 个工具，无新增工具、无新增依赖。

### Added

- **定时表达式生成（`crontab-generator`）支持粘贴模式**
  - 粘贴整条 crontab 行即可拆出表达式与命令；宏（`@daily` 等）与 `@reboot` 会被识别
  - 支持**六段式**（首段为秒）与五段式；回执给出归一化表达式、逐段字段与未来触发时间
- **JSON 格式化（`json-format`）增加受限 JSONPath 查询**
  - 子集：`$`、`.name`、`['name']`、`[n]`、`[*]`；过滤器、递归下降、脚本**明确不支持**并报 `INVALID_FIELD`
  - 错误位置补齐：重复键、尾随内容、JSONC 去注释失败不再落在 `0:0`
- **正则三工具统一 RE2 方言说明（`regex-tester` / `regex-validate` / `regex-build`）**
  - 正则测试支持**正反例测试集**（≤50 例）与逐例结论；正则校验的位置改为**数值行列**
  - 正则构造给出**逐段解释**（稳定码 + 参数）与五种语言的转义写法对照
- **文本对比（`text-diff`）增加忽略规则与差异块**
  - 可忽略行尾空白、大小写、空行；服务端回执 `appliedIgnore` 说明实际生效的规则
  - 差异按块给出（`hunks`），并统计被折叠的行数（`omittedLines`）
- **格式转换（`format-convert`）给出丢失清单**
  - 逐条列出**丢失位置**与**丢失种类**（XML 属性 / 混合内容 / 空值丢弃）；`lossyReason` 改为枚举码
- **CSV 转换（`csv-convert`）增加列处理与预览**
  - 列选择、丢弃、重命名、排序；转置、去空白、严格引号；分隔符预设
  - 响应给出前 20 行预览；不齐整的行与被剥离的 BOM 会下发警告
- **HTML / XML 格式化增加文本提取动作**
  - HTML：可选保留链接、块分隔方式、保留 `pre` 内换行；`script` / `style` 子树**跳过且不执行**
  - XML：可选带出属性；CDATA 保留，处理指令与注释丢弃并计数
- **JWT 编解码（`jwt-codec`）给出验签、时间与算法结论**
  - 验签结论区分「有效 / 无效 / 未检测 / 算法不支持 / 无密钥」；「未检测」用中性提示
  - 界面分摘要、头部、载荷、签名、验签五个页签
- **SSL 证书检测（`ssl-check`）给出信任来源与检查项结论**
  - 响应给出 `trust{source, rootCount}` 与逐项 `checks[{id,status}]`（已跑 / 未启用 / 不支持）
  - 支持**显式提供信任根**（PEM ≤64 KiB），此时替代系统信任库参与验签
- **证书链解析与验证给出链路依据**
  - 链上相邻证书逐对验证（名称 + 签名）；证书链验证给出主机名三态（匹配 / 不匹配 / 未检查）
  - 证书链验证可下载 `fullchain.pem`，并给出 `openssl verify` 验证步骤
- **密钥与容器工具补齐产物**
  - 密钥格式转换给出**往返校验**结论；密钥生成可分别下载 `private.pem` 与 `public.pem`
  - PKCS#12 解析可导出叶证书与 CA 证书；PKCS#7 打包输出**真实 .p7b 二进制**，提取时逐张可下载
  - 新增「按目标平台需要哪些文件」卡片（nginx / Apache / Tomcat / IIS / Java）
- **编码转换与 Base64 明确下载产物与逐项支持说明**
  - 下载文件名与 MIME 由输出编码决定（`decoded.txt` / `.hex` / `.b64` / `.bin`）
  - 结果不是合法 UTF-8 时**按原始字节落盘**，不写出被替换过的坏文件
  - 不支持的组合**逐项**给出原因，而不是笼统报错
- **docker run 互转给出不支持项明细**
  - 逐条列出不支持的 flag / key 与替代建议
- **二维码生成支持场景载荷**
  - 网址、Wi-Fi、名片、短信、邮件、坐标、文本七种场景，载荷由**后端**拼装并转义
  - 解码结果给出内容类型，并可**由用户点击**载入为场景
- **DNS 查询补充 DNSSEC 记录类型**
  - 支持 `DS` / `DNSKEY` / `RRSIG` 查询，并给出这些记录的可读说明
- **跨工具的内存交接**
  - DNS 相关工具之间可以直接把结果带到下一个工具（如 DNS 查询 → DNS 反查 / WHOIS / DNSSEC 检查），
    跳转前弹确认框；暂存只存在于内存，不落浏览器存储

### Changed

- **（破坏性）定时表达式生成不再返回 `description` 字段**，改由 `fields` + `normalized` 表达；
  迁移方式见下方「升级指引」。
- **（破坏性）正则测试的 `column` 由字节偏移改为字符列**（`index` 仍是字节偏移）；
  迁移方式见下方「升级指引」。
- **（破坏性）文本对比的 `ignoreWhitespace` 语义收窄为「忽略行尾空白」**（原先两端空白都算）；
  迁移方式见下方「升级指引」。
- **（破坏性）格式转换的 `lossyReason` 由英文句子改为枚举码**（`xmlAttributes` / `mixedContent` / `nullDropped`）；
  迁移方式见下方「升级指引」。
- **（破坏性）docker run 互转的严格模式改为抛错**（原为静默忽略不支持项），新增错误码 `UNSUPPORTED_ITEM`。
- **（行为修正）SSL 评级的封顶条件收紧**：只有**真实验签失败**才封顶 `T`。
  没有可用信任库时验签**没有执行**，那是「未检测」——既不封顶也不把证书象限归零，
  并在 `grade.issues` 里记 `certNoTrustStore`（影响为 `unknown`）。
- **（行为修正）CSV 转换的 `hasHeader` 缺省改为 `false`**（原先按首行猜测）。
- **（行为修正）「没跑」不再混进问题清单**：未启用或无法执行的检查项改由 `checks[]` 表达。

### Fixed

- **2026-11-30 浏览器验收修复已合入 `dev`**：修复工具示例、必填校验、进制回填、错误回显、
  下载命名和双语提示，并改善移动端工具标题、侧栏、表格、编辑器与统计图。
- **2026-12-01 第二轮浏览器验收修复已合入 `dev`（`060a18b`）**：移动端运行栏吸底，设置弹窗接管键盘焦点。
  文件工具可直接运行内置示例。SSL 检测显示用时和当前阶段，双语显示词条新增编译校验。
  页脚与关于弹窗使用同一版本，镜像冒烟检查校验构建提交。
- **SSL 流式限流**：并发槽已满时返回 `RATE_LIMITED` 错误帧和 `1013` 关闭码。
  集成客户端应读取错误帧，原来的 HTTP `429` 握手响应已改为流内错误。

- **错误消息不再回显用户输入**：XML 非法元素名原先把键名回显给前端，现只给固定说明。
- **XML 缺根元素、空文档转 XML 的错误码统一为 `INVALID_FIELD`**（原先是裸 `fmt.Errorf`，会变成 500）。
- **JSON 含 `null` 转 TOML 不再 500**：`null` 键会被丢弃并记入丢失清单，而不是让编码器报错。
- **正则校验的 `x` 标志不再拼出非法的 `(?x)`**：改为服务端预处理。

- **深色主题下的主按钮不再用白字压浅色主色**：深色主题的 12 组主色本身是浅色
  （`#a5b4fc`～`#fbbf24`），Element 的 `.el-button--primary` 默认写死白字，
  实测对比度只有 1.51:1（lime）～ 2.72:1（violet），远低于 AA 的 4.5:1；
  现改接 `--tb-primary-contrast`（深色下近黑 `#0b0f17`）。
- **深色主题下的朴素主按钮不再看不见文字**：「选择文件」等 `plain` 变体的底色是
  主色的 10% 淡色（深色主题下近黑），此前与实心主按钮共用同一套文字色覆盖，
  变成「近黑字压近黑底」——对比度只有 1.00:1～1.05:1，文字彻底不可见，
  只有悬浮时底色翻成浅主色才显形；`text` / `link` 变体在深色下同样会消失。
  现按变体分开：实心接 `--tb-primary-contrast`，`plain` 常态用主色本身、
  悬浮 / 按下接近黑，`text` / `link` 始终用主色。
  实测 `plain` 常态对比度回到 7.01:1（violet）～ 12.14:1（lime），悬浮 7.05:1～12.72:1。
- **`scripts/check-accent.mjs` 增加两项主色门禁**：深色主题下 `plain` 主按钮的对比度
  （主色字 / 主色 10% 混黑底）必须 ≥ 4.5:1；实心主按钮的文字色覆盖必须排除
  `plain` / `text` / `link` 变体，否则回归时无处可查。
- **深色主题下的加载骨架与错误提示不再是浅色块**：Element Plus 的深色变量表未引入，
  `--el-fill-color` 与语义色的浅色档仍是明色常量，导致骨架屏发白、`ElAlert type="error"` 泛粉；
  `styles/element-overrides.css` 自行补齐 `--el-fill-color`、五族语义色的
  `light-3 / 5 / 7 / 8 / 9` 与骨架屏专色。
- **系统解析器不再被误判为 SSRF 而整体不可用**：容器里 `/etc/resolv.conf` 指向 `127.0.0.11`
  这类回环桩解析器，未指定解析器时域名验证、DNS 查询、DNS 反查、DNSSEC 检查与邮件域名检查
  一律报 `SSRF_BLOCKED`。`netguard` 新增只接受 IP 字面量、**不做**私网校验的受控旁路
  `Guard.DialSystemResolver`，仅对 `systemDNSServers()` 读出的服务器开放；
  用户自定义的解析器仍走「解析 → 私网校验 → 钉 IP」。
- **必填项为空时不再发起请求**：表单类工具的运行按钮在输入为空时置灰，
  并同时拦下快捷键与自动运行；报告类工具不再因为清空输入而收到后端的空输入错误。
- **提示条不再带逐条复制按钮**：`WarningList` 默认不加复制按钮（提示是说明、不是产物）。
- **复制按钮回到真正值得复制的位置**：结果整体就是一份产物时保留在结果顶栏；
  由指标 / 表格 / 明细拼成的报告把复制下沉到具体项，并去掉与产物区重复的复制与下载按钮。
- **证书链解析与证书链获取的摘要改为「指标卡 + 明细表」两段**：卡片收敛到 4~5 张、
  长值（主体、签发者、有效期、错误列表）下沉到明细表；「连接判定依据」并入「连接已验证」卡片。
- **结果页签补回中文标签**：`mail-domain-check`、`json-schema-validate`、`xml-schema-validate`、
  `format-convert`、`ssh-keygen` 的多页签结果此前直接显示 `summary` / `raw` 之类的内部 id。
- **Protobuf 编码器的参数不再零散**：输出编码并入输入区、空字段表改为占位提示、
  补齐按模式区分的空白校验，并去掉重复的下载按钮。
- **国际化域名转换的复制按钮下放到转换结果本身**：结果顶栏不再提供复制与下载。
- **（既有缺陷）`css-format` 的运行按钮此前从未渲染**：它被放在不存在的 `#runbar` 插槽里，
  且用的是已废弃的 `RunBar` 参数；现移入 `ToolPanel` 的 `#footer` 并改用现行接口。
- **邮件域名诊断的协议与结论状态不再显示原始值**：协议列原先直接显示 `doh` / `dot`，
  MX / SPF / DMARC / DKIM 的状态原先直接取词条键（缺词条时会把
  `status_ok` 这样的键名原样显示出来）；现统一走带回落判断的文案函数，
  词条缺失时回落到原始值而不是显示键名。
- **邮件域名诊断的跨服务器差异项显示为中文字段名**：原先直接显示 `mx` / `spf` / `dmarc`
  与 `dkim:<selector>`，现显示为对应检查项名称，DKIM 保留 selector。
- **邮件域名诊断的查询错误与补充说明上界面**：单台服务器查询失败时，
  错误码由服务端码本地化后显示；跨服务器比对条件不足等补充说明（`consistency.notes`）
  原先只存在于响应里、界面上看不到，现显示在「存在差异的检查项」之后。
- **结果面板支持「正文与产物分离」的下载**：`ResultPanel` 新增 `downloadContent`，
  工具的正文（摘要、指标拼成的文本）与产物（原始 JSON、PEM……）不是同一份内容时，
  可给出真正的产物，避免下载到的是正文却挂了产物的文件名与 MIME。
- **顶栏图标按钮不再叠阴影**：顶栏的图标按钮与搜索按钮原先带 `box-shadow`，
  在浅色顶栏上呈现「浮起」的观感；现改为扁平，窄屏下的搜索按钮同时去掉底色与描边。

### 升级指引

- `crontab-generator`：读取 `description` 的客户端改读 `fields`（逐段名与归一化值）与 `normalized`。
- `regex-tester`：把 `column` 当作**字节偏移**用的客户端改用 `index`；需要字符列请直接用 `column`。
- `text-diff`：原先依赖 `ignoreWhitespace` 忽略两端空白的客户端，改用 `ignoreCase` 与新的行尾空白语义。
- `format-convert`：解析 `lossyReason` 文案的客户端改按枚举码分支，文案交给前端本地化。
- `docker-run-convert`：使用严格模式且依赖「静默忽略」的客户端，需要改为处理 `UNSUPPORTED_ITEM` 错误。

## [0.12.0] - 2026-11-23（未发版）

### Added

- **v0.12.0 格式化与压缩能力**（目录由 111 增至 **113**）
  - **CSS 格式化（`css-format`）**：美化 / 压缩 / 校验 CSS
    - 声明的值**逐字取自原文**：`calc(1px + 2px)` 的空格、函数与字符串都不改写
    - 自定义属性（`--x: 1px  solid blue`）的连续空格**保留** ——
      自定义属性的值是任意记号序列，空白可能有意义
    - 选择器按 CSS 惯例重排（逗号与组合符两侧加空格）
    - **不加载任何外部资源**：`@import` 的目标既不读取也不下载
    - CSS 解析器按规范做**错误恢复**，因此工具**额外**检查块的闭合与多余花括号
  - **XML / XSD 校验（`xml-schema-validate`）**：按 XSD 模式校验 XML 文档
    - 支持 XSD 1.0 与 1.1；错误沿用规范的 `cvc-*` 错误码，并带**行号与列号**
    - 响应只含位置与原因，**不回显**实例里的字面量
    - **安全边界**：文档里的 `DOCTYPE` 被拒绝（XXE 入口）；
      模式里的 `xs:include` / `xs:import` 指向任何位置（远程或本地）
      都是**硬错误** —— 不配解析器就不会打开任何文件
    - 限额：模式 256 KiB、文档 512 KiB、明细 200 条
  - **`json-format` 增加 JSONC 方言**：支持 `//` 与 `/* */` 注释和尾逗号
    - 注释与尾逗号在解析前被抹成**等长空白**，因此**键序、重复键检测
      与错误位置**与标准 JSON 完全一致
    - JSON5 **不在**本版范围
  - **`js-format` 增加 `obfuscate` 动作**：标识符重命名并压缩
    - 与 `minify` 的区别必须区分：`minify` **保留变量名**，
      `obfuscate` 重命名标识符
    - 顶层标识符默认**不重命名**（模块语义要求顶层名字可见）；
      需要连顶层一起重命名时传 `iife`，把代码收进立即调用函数
    - 混淆**不是安全措施**：不加密、不隐藏业务逻辑，界面与文档均明确声明
  - **`html-format` 增加移除注释选项**：缺省**保留**注释
    - 普通注释可一键移除；**条件注释**（`<!--[if …]>`）**始终保留** ——
      它里面装的是标记，删掉会改变旧版浏览器的渲染结果
    - `pre` / `textarea` / `script` / `style` 子树与混合文本中的
      **有效空白保持不变**，行内元素不被拆散
  - **`gzip-deflate` 增加 `zstd` 与 `brotli`**：压缩级别区间**随格式而变**
    （gzip / zlib / 裸 deflate 是 0–9，zstd 是 1–22，brotli 是 0–11）
    - 解压输出上限沿用既有的 400 MB，**解压炸弹**仍被拦截

- **后量子（PQC）密钥接入**（上游 `tongsuo-go v0.13.0` 已交付，本机运行时全部可用）
  - `pkisvc.KeyAlgorithms()` 纳入 18 个后量子变体：ML-DSA（44 / 65 / 87）、
    SLH-DSA（12 个）、ML-KEM（512 / 768 / 1024）
  - **可签名与只能封装分开**：ML-DSA / SLH-DSA（15 个）进
    `SigningKeyAlgorithms()`，`csr-gen` / `cert-gen` 可用其签出请求与证书；
    ML-KEM（3 个）只能做密钥封装、**不能签名**，只对 `keygen` 可见
  - 后量子算法的参数档位由**算法名**决定（如 `ML-DSA-44`），**不接受**
    位数与曲线参数；运行时 provider 不支持某变体时返回 `UNSUPPORTED_ALGORITHM`
  - **摘要契约修正**：`GET /api/v1/tools/csr-gen/presets` 的 `digests.byAlgorithm`
    中，没有摘要概念的算法（Ed25519 / Ed448 与后量子签名）其值由 `null` 改为
    **空数组** `[]` —— 客户端据此判定「该算法不可选摘要」，不再回退成全部摘要
    （此前 Ed25519 / Ed448 会错误地显示全部摘要）
  - 界面：三个工具的算法下拉按「传统 / 后量子签名 / 后量子密钥封装」分组，
    算法清单集中在 `frontend/src/tools/pqcAlgorithms.ts`

- **SSL 检测（`ssl-check`）：会话恢复与 OCSP 装订改为真实探测**
  （上游 `tongsuo-go v0.11.0` / `v0.12.0` 已交付，关闭 I-23 与 I-25）
  - `tlssvc` 透出 `SessionReused` / `OCSPStapled` / `OCSPResponse` / `OCSPFromSession`，
    并提供 `SessionCache` 与 `WaitSession`
  - **会话恢复**：用**两次连接**共享同一个客户端会话缓存判定 ——
    第二次**实际复用**才算支持；两次握手均成功但没复用记为「不支持」，
    握手失败只记为「无法判定」（不把一次失败等同服务端永久不支持）
  - **OCSP 装订**：客户端请求装订并取回原始 DER，验证由 `pkisvc` 完成
    （上游的客户端验证策略要求严格链验证，而探测工具必须能读无效证书）
  - `ssl-check` 响应新增 `revocation.stapled`，与**主动** OCSP 查询分开呈现
  - 顺带修正语义缺陷：OCSP **响应级失败**（`responseStatus != 0`）时上游把
    `CertStatus` 留为零值（恰好是「正常」）；现统一经
    `pkisvc.OCSPResponseInfo.CertStatusName()` 判定，失败一律 `unknown`，
    绝不误报「证书正常」

- **CSR 签名摘要选择**（上游 `tongsuo-go v0.14.0` 已交付，关闭 I-30）
  - `csr-gen` 新增 `digest` 参数与界面上的「签名摘要」选项：
    `SHA-256` / `SHA-384` / `SHA-512` / `SM3`；留空时按密钥类型自动选择
  - `pkisvc.CSRGenOptions.Digest` 由预留扩展点改为**生效字段**，
    透传给上游 `SignWithDigest`
  - 摘要与**实际签名密钥**的兼容性由后端判定，不兼容直接返回
    `UNSUPPORTED_ALGORITHM`（不静默回落）：
    RSA / EC → SHA-2 三种（**不含 SM3**），SM2 → 仅 `SM3`，
    Ed25519 / Ed448 → 无摘要概念
  - `GET /api/v1/tools/csr-gen/presets` 新增 `digests` 字段，
    给出「密钥算法 → 可用摘要」映射；前端据此渲染下拉框
  - 响应新增 `digest`（实际使用的摘要）；结果区展示签名算法与摘要

- **CSR 体检（`csr-check`）**：新增证书类工具（目录由 110 增至 111）
  - 按固定规则逐条检查 CSR：自签名、主体非空、SAN 存在、CN 覆盖、通配符、
    IP 备用名、重复项、密钥强度、用途匹配、邮箱一致性与挑战口令
  - 结论分 `pass` / `warn` / `fail` 三级并给出计数汇总；只读，不修改请求
  - 可选 `expectedType` 比对扩展密钥用途；`checks[].id` 稳定，前端据此取本地化文案
  - 前端结果区分「摘要 / 体检明细 / 请求信息」三个页签

- **CSR 生成（`csr-gen`）能力扩展**
  - 新增 `mode`：`new`（默认）/ `from-cert`（由证书导出，等价 `openssl x509 -x509toreq`）
  - 用途预设扩展为 6 种（`server` / `client` / `email` / `code-signing` / `ca` / `intermediate-ca`），
    并新增只读端点 `GET /api/v1/tools/csr-gen/presets`
  - `sans` 改为**结构化条目** `[{ type, value }]`，类型支持 `dns` / `ip` / `email` / `uri` / `registeredId`
  - 已有私钥支持 PEM / DER / base64 / hex；from-cert 模式校验私钥与证书配对
  - 新增 `privateKeyPassphrase` / `privateKeyCipher`：按 PBE 输出加密私钥（`pkcs8-encrypted`）
  - 响应新增 `mode`、`privateKeyFormat`、`info.keyUsage`、`info.extendedKeyUsage`、
    `info.basicConstraints`、`textView`、`publicKeyFingerprint`
  - **界面分两档详细程度**：默认「基础」只显示用途预设、主体核心字段、
    备用名与密钥参数；「高级」开放完整 DN、用途扩展、挑战口令与私钥加密。
    两档产物一致 —— 基础模式**不提交**扩展字段，由服务端按 `certType` 预设补齐
  - **表单重排**：短字段并排（`.field-row`），长标签压缩，按「主体 / 备用名 /
    密钥 / 用途扩展 / 私钥输出」分区；工具页改为左右分栏（`wide: true`）
  - **服务端行为**：请求未带 `basicConstraints` 时按 `certType` 预设推导
    （只有声明为 CA 的预设才带该扩展）；显式提交时以请求为准

- **v0.12.0 工具重组：随机秘密生成（`secret-gen`）**
  - 由 `password-gen` 与 `random-secret` **合并**而成（目录由 111 降至 110）
  - 请求新增 `mode`：`charset`（随机字符）/ `passphrase`（可发音口令）/ `bytes`（随机字节）
  - `length` 的**单位随模式而变**：字符池与口令按字符（4–128 / 8–64），
    随机字节按字节（1–512）
  - 随机字节模式支持 Hex / Base64 / Base64url 输出与用途标签；
    熵为**精确值**（字节数 × 8），与字符池模式的保守估计区分开
  - 响应新增 `mode`、`charsets`、`requireEachClass`、`length`、`count`、
    `encoding`、`encodedLength`、`purpose`；`secrets` / `text` 取代 `passwords`
  - `separator`（批次输出分隔符）与 `wordSeparator`（单词分隔符）**拆开**，
    不再重载同一个字段
  - **策略模板改为「可编辑预设」**：选中即把字符集与「每类至少一个」填进表单，
    参数仍可逐项改；**任何参数一改，模板自动回落为「不使用模板」**
  - 自定义字符集与「每类至少一个」仍**互斥**（共存会被服务端拒绝），
    填了自定义字符集即自动取消并置灰后者

### Changed

- **容器基础镜像不再固定 digest**
  - `deployments/Dockerfile` 的三个基础镜像改为按**标签**拉取（`golang:1.25-bookworm` /
    `node:22-alpine` / `debian:bookworm-slim`），上游安全更新随标签自动生效
  - 代价：同一标签可能漂移，构建**不保证逐位可复现**；
    [docs/standards/08-deploy.md](docs/standards/08-deploy.md) 的对应条款已同步

- **上游台账（`docs/upstream/tongsuo-go-issues.md`）改为只登记「需要上游做的事」**
  - 已交付能力（I-23 / I-25 / I-30）的接入细节移到
    [路线图 §7.1.3](docs/roadmap.md#713-上游交付后的接入)，台账只留一句话结论
  - 新增两条上游诉求：
    - **I-31（高）**：OCSP **响应级失败**时上游把 `CertStatus` 留零值
      （零值恰好是「正常」），会把「没拿到证书状态」误报成「证书正常」——
      方向相反的吊销结论错误
    - **I-32（中）**：会话缓存键含**配置作用域**，默认按 `Config` 实例隔离；
      「每次握手新建 `Config` + 共享缓存」这一核心用法会**静默永不命中**
  - PQC 明确标注为**非上游缺口**（上游 `0.13.0` 已交付，本项目侧待办）

- **依赖升级：`github.com/blue-cloud-net/tongsuo-go` v0.10.0 → v0.14.0**
  - `0.11.0`：TLS / NTLS / RFC 8998 会话恢复（上游能力，**本次已接入**）
  - `0.12.0`：OCSP 装订与 HTTP/1.1 传输层（OCSP 装订**本次已接入**；HTTP 传输层未接入）
  - `0.13.0`：`asym.GenerateKey`、ML-DSA / SLH-DSA / ML-KEM（上游能力，Toolbit 尚未接入）
  - `0.14.0`：`x509` 的 `SignWithDigest` —— **本次已接入**（见上）
  - 升级不涉及破坏性变更：Toolbit 现有调用全部编译通过且测试无回归

- **破坏性变更：CSR 的 SAN 改为结构化条目**
  - `csr-gen` 请求与 `csr-gen` / `csr-parse` / `csr-check` 响应里的 SAN 不再是
    OpenSSL 前缀字符串（如 `DNS:a.example.com`），而是 `{ "type": "dns", "value": "a.example.com" }`
  - 旧字符串数组的客户端需改为按 `type` + `value` 渲染（目前处于 0.x，允许破坏性变更，
    见 [docs/api/README.md](docs/api/README.md) §14）
  - `csr-gen` 的 `subject` 由必填改为可选：`from-cert` 模式留空时沿用证书主体

- **密钥解析（`key-parse`）**：参数不再只覆盖 RSA
  - 响应 `params` 改为**按算法分族**：`{ type, rsa?, ec?, raw? }`
    —— `type` ∈ `rsa` / `ec` / `raw`
  - `ec` 族给曲线名、公钥点坐标 `x` / `y` 与私钥标量 `d`
    （EC / SM2 通用）；坐标与标量是**定宽**十六进制，宽度由曲线决定
  - `raw` 族给 Ed25519 / Ed448 / X25519 / X448 的原始私钥字节与原始公钥字节
  - **公钥**也返回参数，但只含公开分量（RSA 的 `n` / `e`、EC 的 `x` / `y`、
    Ed/X 的原始公钥字节）；私钥分量只在解析私钥时出现
  - 前端「私钥参数」页签更名为「参数」，并按参数族渲染对应条目
  - 契约数据 `backend/testdata/contract/key-parse.json` 同步更新

- **口令类工具归入「凭据」分类**：三个分类的语义轴由此清晰
  —— **加密 = 算法与运算 / 凭据 = 口令与认证材料 / 密钥 = 密钥材料**
  - `password-policy`（口令策略检查）与 `totp`（TOTP 生成校验）
    由「加密」迁入「凭据」；凭据类工具统一 `autoRun: false`
  - 前端工具目录同步搬迁（`frontend/src/tools/crypto/` → `frontend/src/tools/credentials/`）；
    `PasswordPolicyResult` 与 `SecretGenResult` 统一到 `frontend/src/types/credentials.ts`

### Removed

- **`password-gen`（密码生成）**：能力并入 `secret-gen`
  - 旧端点 `POST /api/v1/tools/password-gen` 返回 `TOOL_NOT_FOUND`
  - 原「可发音口令」不再是模板，而是 `secret-gen` 的 `mode: passphrase`

- **`random-secret`（随机密钥生成）**：能力并入 `secret-gen` 的 `mode: bytes`
  - 旧端点 `POST /api/v1/tools/random-secret` 返回 `TOOL_NOT_FOUND`
  - 原 `bytes` 字段改名为 `length`（单位随模式而变），
    `purpose` / `encoding` / `separator` 语义保持不变

## [0.11.0] - 2026-11-19（未发版）

### Added

- **v0.11.0 结构校验与域名策略**（新增 3 个工具，目录由 108 增至 111）
  - `json-schema-validate`（数据类）：用 JSON Schema 校验 JSON 实例
    - 支持 draft-07 / draft/2019-09 / draft/2020-12；Schema 的 `$schema` 优先
    - 按 JSON Pointer 给出**实例位置**、**Schema 位置**与**失败关键字**，
      参数只含约束侧信息，**不回显实例字面量**
    - 指向其它地址的 `$ref` 一律拒绝（装载器不联网、不读本地文件）；
      未知 `$schema` 返回 `UNSUPPORTED_VERSION`
    - 限额：Schema 256 KiB、实例 512 KiB、明细 200 条
    - 新增依赖 `github.com/santhosh-tekuri/jsonschema/v6` v6.0.3（Apache-2.0）
  - `mail-domain-check`（网络类）：SPF / DKIM / DMARC / MX 的 DNS 层诊断
    - DKIM **必填** selector（记录按 `selector._domainkey.域名` 存放）
    - 各台服务器**并行**检查，每台 12 次查询预算；支持 1 ~ 3 台自定义服务器并给出**差异**
    - SPF 的 `include` 只展开一层；DKIM 公钥位数由 `encoding/asn1` 做结构解析得出
    - 结论区分 `ok` / `missing` / `unknown`：**存在**不等于**有效**，**未知**不等于**通过**
    - 首版不探测 SMTP 端口、不取 HTTP 策略报告
  - `idn-convert`（编码类）：Unicode 域名与 Punycode 互转
    - UTS #46 非过渡 / 过渡 / 注册校验三种 IDNA 配置，逐标签转换与定位
    - 独立判定 `xn--` 双重编码；「脚本混用」只是提示，**不比对同形字符数据库**

## [0.10.0] - 2026-11-18（未发版）

### Added

- **凭据类工具（v0.10.0）**：新增「凭据」分类，交付 4 个工具
  - `random-secret` —— 按字节数生成随机密钥材料，支持 Hex / Base64 / Base64url
    与批量输出；随机源走 `cryptosvc` 转调铜锁；响应给出每份材料的位数与编码后长度
  - `basic-auth` —— 按 RFC 7617 生成或解析 HTTP Basic 认证请求头；
    用户名禁冒号与控制字符，口令允许冒号；**只做表示层转换**，不发请求、不连接目标服务
  - `password-strength` —— 模式匹配式抗猜测强度评估，返回等级、猜测量级、可猜测模式、
    改进建议与四种速率假设下的破解耗时；**响应不含口令片段**
  - `secret-scan` —— 检查配置文本中的疑似明文口令、令牌与私钥，
    返回行列位置、类别、严重程度与遮罩；结构化规则常开，高熵启发式**默认关闭**
  - 新增 `backend/internal/tools/credentials/` 包与 `docs/api/tools/credentials.md`
  - 新增依赖 `github.com/eljamo/zxcvbn` v1.1.0（MIT，纯 Go 标准库）；
    用途、能力边界与体积基线见 `docs/third-party.md`
    （二进制增量 +2.56 MB，128 字符输入单次估计约 3 ms）
  - 目录工具总数由 104 增至 108，分类数由 10 增至 11

- **国密（NTLS / RFC 8998）与多算法证书抓取**：`tongsuo-go` 升级至 v0.10.0，
  `cert-chain-fetch` 与 `ssl-check` 支持国密协议与同一站点的多张证书
  - `backend/internal/tlssvc` 支持三种握手模式：普通 TLS、**NTLS**（TLCP 国密双证书）、
    **RFC 8998**（国密 TLS 1.3 严格模式）；`State` 新增 `PeerEncCertificates`
    （NTLS 加密证书链）、`NTLS`、`Protocol`、`SecureRenegotiation`
  - 新增共享的**凭据画像层** `backend/internal/tools/network/tlsprofiles.go`：
    五个画像（`tls-default` / `tls-rsa` / `tls-ecdsa` / `rfc8998` / `ntls`）各自握手一次，
    两个工具共用同一份实现
  - `cert-chain-fetch` 响应新增 `chains[]` 与 `probes[]`：
    nginx 的 RSA / ECDSA / SM2 多算法单证书会**逐张**抓回，
    NTLS 的签名证书与加密证书作为两条链返回；
    同一张证书被多个画像命中时按叶证书去重，只保留更具体的画像标识；
    直接以「链」为单位返回，**不设「凭据集」中间层**
  - `cert-chain-fetch` 的 `chainPem` 仍取**第一条链**（兼容旧调用方），
    全部链见 `chains[]`
  - `ssl-check` 的 `chains` 恒至少有**一条**（基线握手的那条），
    启用 `cert` 检查时追加其余画像抓到的链
  - 前端「证书」与「证书链」两个页签在多条链时**按链分开显示**
    （页签内再分一层页签，单条链时不显示这层页签）
  - 新增共享组件 `frontend/src/components/tool/SubTabs.vue`（结果区内的子页签容器）
  - `cert-chain-fetch` 与 `ssl-check` 请求新增 `probes`（凭据画像）与 `depth`（链深度）
  - `ssl-check` 协议矩阵新增 **RFC8998**（wire `0x0304`）与 **NTLS1.1**（wire `0x0101`）两行；
    `secureRenegotiation` 特性改为**真实判定**（上游已提供原生 RFC 5746 标志），
    不再是「不可测」
  - 协议象限评分对国密协议折算：RFC 8998 计入 TLS 1.3 档，NTLS 计入 TLS 1.2 档
  - 出网端口白名单新增 `8443` / `9443`（国密网关与 nginx 国密模块的常见端口）
  - 升级 `tongsuo-go`：v0.9.0 → v0.10.0（RFC 8998 严格模式、有序握手诊断、
    TLS 扩展 SCT 快照与安全重协商标志）

- **CT 日志查询（`ct-search`）**：查询公开证书透明日志，按主机名反查
  历史证书（`crt.sh`）
  - 匹配方式分三种：精确（名字相等）、包含（按标签边界，
    `notexample.com` 不算包含 `example.com`）、通配（只匹配子域）
  - 响应给出条目数、匹配总数、截断标记、签发 CA 列表与有效期窗口
  - 出网经 `netguard` 守卫，主机与端口固定，用户输入只影响查询参数；
    上游响应体有字节上限，避免热门域名一次查询吃光内存
  - 工具此前在目录里已登记但后端未实现（分发器返回 501），
    本版补齐实现并同步更新 `docs/api/tools/certificates.md`

- **共享搜索索引**（`frontend/src/tools/searchIndex.ts`）：
  命令面板与首页搜索共用一份索引
  - 索引内容取自工具元信息（名称、slug、描述）加上**任务关键词**表
    —— 关键词表覆盖全部 110 个工具，按「用户会怎么描述这个需求」组织
  - 多词查询要求**全部命中**（AND），单个词可在名称、slug、描述、关键词中任一处命中
  - 排序按命中字段分档：名称 > slug > 描述 > 任务词

### Changed

- **口令生成（`password-gen`）**：熵改为按**生成过程的取值空间**计算
  - 启用「每类字符至少一个」时，取值空间用**容斥原理**精确计算
    （`big.Int`，避免大池长口令溢出 `float64`），
    报告值因此**低于**字符池 × 长度的朴素公式 —— 更保守，不夸大
  - 响应新增 `entropyMethod`（`charset` / `passphrase`），说明这个数**怎么算出来的**
  - 结果区新增下载，页面新增到「口令强度评估」的跳转（**不携带**生成结果）

- **口令策略检查（`password-policy`）**：明确合规语义
  - 响应字段 `strength` 改名为 `complianceLevel`，取值改为
    `low` / `medium` / `high` / `full`，**只反映规则通过率**，不掺入长度
  - 响应新增 `notice`（固定 `compliance_is_not_guessability`），
    声明「规则全过 ≠ 抗猜测强」
  - 页面新增到「口令强度评估」的跳转（**不携带**口令）

- **文档整理**：删除已完成的 SSL 重构设计及重复交付细节，统一候选、上游接入与部署说明的维护入口；
  修正文档中的未实现指标端点、访客标识传输、统计保留期与上游能力归属，补充文档保留和清理规则。

- **后续版本计划重排**：新工具优先，`v0.10.0` 规划密码与凭据工具，
  原结构校验、数据辅助批次分别调整至 `v0.11.0`、`v0.12.0`；
  原正确性批次取消独立版本号，统一回归判据升格为**常设发布门禁**，
  体验与流程版本顺延至 `v0.13.0`、`v0.14.0`，冻结与硬化顺延至 `v0.15.0`+。
  复用现有随机密码生成器，计划新增密码强度评估、随机密钥与令牌、HTTP Basic 及配置凭据检查工具。
  v0.10.0 的 4 项、v0.11.0 的 3 项与 v0.12.0 的 2 项均已交付，
  当前实际目录为 113 项，无剩余规划新增工具。
  排除依赖第三方接口的泄露口令查询；Basic Auth 独立入口保持低优先级评审，配置凭据检查纳入首批计划。
  配置检查仅返回位置、类别、遮罩与建议，不保存材料、不调用第三方接口、不验证凭据有效性。

- **品牌标识换新**：顶栏徽标与标签页图标改用**交叉的扳手 + 闪电**（AI 重绘稿重新矢量化）
  - `frontend/public/favicon.svg` 为唯一矢量源；`favicon-32.png` / `favicon.ico` /
    `apple-touch-icon.png` / `app-icon-512.png` 均由它渲染，不手工维护第二套图形
  - `frontend/src/components/common/BrandMark.vue`：顶栏品牌标识组件，内联同一份轮廓，
    字形用 `<g transform>` 缩放，底板是独立 `<rect rx>`
  - 徽标配色仍**固定靛蓝**（`--tb-brand-from: #6366f1` → `--tb-brand-to: #312e81`），
    **不随主色切换** —— 徽标是品牌锚点
  - 备选方案存档为 `frontend/public/logo-alt.png`（立体透视版 3D 渲染稿），
    **不参与线上渲染**
  - `docs/standards/01-frontend.md` §8.5 同步更新徽标语义、栅格产物清单与矢量结构约束

- **铜锁（Tongsuo）升级至 8.5.0**：镜像与 CI 统一使用 8.5.0
  - `deployments/Dockerfile` 的 `TONGSUO_VERSION` / `TONGSUO_URL` / `TONGSUO_SHA256`
    同步更新；构建期自查新增版本断言（`openssl version` 必须报告 `Tongsuo 8.5.0`）
  - 新增 `.github/workflows/ci.yml` —— 后端 / 前端 / 文档 / 镜像四个作业；
    铜锁按 sha256 校验后编译安装到 `/opt/tongsuo`（与 tongsuo-go 的 cgo 硬编码路径一致）
  - 新增 `scripts/build-tongsuo.sh` —— 本地与 CI 共用同一条安装路径
  - `docs/api/admin.md` 的 `/api/v1/meta` 与 `/internal/version` 示例与实现对齐：
    删除代码里并不存在的 `tongsuoVersion` / `nodeVersion`，补上 `catalog`

### Fixed

- DoT / DoH / HTTPS 的 TLS 握手统一经 `tlssvc` 转调铜锁，移除标准库 TLS 例外；
  HTTPS 使用 HTTP/1.1。统计实例密钥强制注入密码学随机源，不再提供标准库兜底。

- **P1 / P2 / P3 修复复查**：补齐 HTML 混合文本与嵌套空白敏感内容保留、
  JSON 类型生成的嵌套样本合并与字段转义、防火墙命令语法与范围格式、
  权限复选框与八进制数值同步、
  对称加密回填的密文与认证参数快照、文件读取取消与卸载清理。
  OCSP 示例补齐历史测试响应；重置取消自动运行，自动运行结果不触发滚动，
  文本差异允许单侧为空时自动运行；侧栏接入共享任务搜索索引。

- **P1 缺陷修复（20 项）**：全仓代码与工具体验审查（2026-11-17）的 P1 批次
  - **句柄释放**：`cryptosvc.LoadPublicKey` 返回的公钥持有**独立**的原生句柄，
    但没有释放通道；非对称加密、验签与 JWT 非对称验签三条路径都不释放。
    新增幂等 `PublicKey.Close()` 与 `Session.RegisterPublicKey()`，三处调用点显式释放；
    JWT 处「公钥与私钥共享句柄」的注释是错的（那里是独立加载），一并改正
  - **可发音口令的熵**：此前按字符池 × 长度估算，3 个单词的口令显示约 100 bit，
    实际只有约 20 bit。改为按**实际构造**用链式法则计算（单词候选集、补位字符），
    单词表从 120 扩到约 500 个，**不再截断单词**；批量生成取最小值
  - **自定义字符集死循环**：字符池超过 256 时「取 1 字节再取模」的上界变成 0，
    随机循环永不退出。新增 `cryptosvc.RandomIndex`（支持任意池长的拒绝采样），
    字符池先**去重**并限制 1024 个字符，且按**字符（rune）**处理——多字节字符不再被拆坏
  - **雪花 ID 重复**：序列号此前**随机**选择，同一毫秒内批量生成 1000 条就有重复。
    改为按 (纪元, 节点号) 共享的**递增**序列号（互斥锁保护），序列号用尽等下一毫秒，
    时钟回退时沿用上次时间戳
  - **json-to-types 类型输出**：Rust 重复声明 `Root`、数组别名写成 `Vec<number>`；
    Java 数组别名输出空 class 丢失元素类型。按语言分别映射元素类型
    （Rust `f64`、Java `Double`），Java 改为继承 `ArrayList`，Go 同样修正为 `[]float64`
  - **二维码图片尺寸预检**：此前**先完整解码**再检查尺寸，像素炸弹会在限制生效前
    分配内存。改为先 `DecodeConfig` 读图片头，边长与总像素超限直接拒绝
  - **HTML 实体解码死循环**：非法数字实体分支会删除中间文本，
    生成的 `&#&#65;` 让搜索位置原地不动 → 无限循环。改为单次从左到右扫描，
    非法片段**原样保留**
  - **YAML 别名递归**：自引用别名（`a: &a [*a]`）与指数展开（billion laughs）
    会让朴素递归失控。新增路径环检测 + 深度与节点数预算，超限返回 `INVALID_YAML`
  - **HTML 格式化改写内容**：`script` / `style` 的内容被转义、`pre` / `textarea`
    的空白被删除、内联元素之间的空格丢失。改为按父元素语义分别处理，
    压缩路径同样修正
  - **JavaScript 缩进改写模板字符串**：缩进重映射逐行生效，模板字符串的续行
    正好是 4 空格时会被改成 2 空格 → 字符串的值变了。新增模板字符串词法扫描，
    模板内部的行**完全不改写**（缩进、引号、分号都不动）
  - **重操作并发闸门**：只有 `keygen` / `ssh-keygen` 申请了许可，
    `cert-gen` / `csr-gen` / `crl-gen` / `pfx-pack` / `pfx-change-password`
    绕过了 ≤2 的全局上限。新增 `tools.AcquireHeavy` 统一入口，这些工具全部纳入
  - **防火墙命令生成**：`ufw` 默认先 `reset`（会清空宿主机已有策略）→
    改为默认只生成增量规则，清空规则需显式传 `initialize: true`（并附备份与回滚提示）；
    firewalld 丢失来源限制 → 带来源的规则改用 **rich rule**；
    nftables 的 `denyAll` 只是注释「policy drop」而实际仍是 `accept` →
    真正改成 `policy drop` 并先放行已建立连接与本地回环
  - **文本差异内存预算**：完整的 LCS 矩阵在单侧 20000 行时会分配约 3.2 GB。
    新增两侧行数**乘积**上限（800 万单元，`int32` 存储约 32 MB），
    超限返回 `TOO_LARGE`；计算过程响应请求取消
  - **PKCS#12 下载产物不对**：下载按钮把 Base64 **文本**存成 `.p12` 文件，
    产物无法导入。`ProductText` 新增 `base64` 入口，下载时解码成真实 DER
  - **password-policy 结论恒为失败**：前端 DTO 用 `passed` / `code`，
    后端返回的是 `compliant` / `check` → 合规口令也显示失败。
    DTO 按响应重建并移到 `frontend/src/types/crypto.ts`
  - **文件加密默认填公开测试密钥**：`sm4-file-crypt` 初始与重置都预填
    公开的固定密钥，只上传文件就能产出「密钥人人可知」的容器。
    初始与重置一律留空，运行按钮要求同时具备文件与密钥
  - **markdown-convert 读取不存在的字段**：成功响应里没有 `warnings` 与 `gfm`，
    前端无条件访问 `result.warnings.length` → 整个结果区渲染失败。
    DTO 按响应重建并移到 `frontend/src/types/documents.ts`，统计改用真实字段
  - **工具懒加载竞态**：快速从 A 切换到 B 时，A 的 import 晚于 B 完成会
    把 A 的组件写进 B 的页面，并用 B 的 slug 登记 A 的词条。
    加载时捕获 slug 与序号，完成后校验序号、当前 slug 与启用状态，只允许最新一次写入

- **P2 缺陷修复（52 项）**：全仓代码与工具体验审查（2026-11-17）的 P2 批次
  - **统计口径**：
    - 字节数此前取 `c.Writer.Size()`，响应**尚未写出**时它是 -1 —— 统计里全是无效值。
      改为在写完响应后再记录，并用新增的 `httpx.CountBody` / `RequestBytes`
      实测请求字节数（分块传输同样准确），业务载荷字节数取 `httpx.PayloadSize`
    - 实例密钥的随机源此前直接用 `math/rand`，
      改为由装配层注入 `cryptosvc.RandomBytes`（唯一密码学随机源）
  - **数据工具**：
    - CSV 解析未启用 `UseNumber()`，长数字被转成浮点后**精度丢失**；
      分隔符按**字节**取模，多字节分隔符会被截断 —— 改为按 rune 处理
      并拒绝 `\n` `\r` `\0` 与引号
    - 日期差值此前用 `time.Duration` 相减，单侧跨世纪会溢出；
      改为按日历日归一化后计算，工作日统计同样归一化
    - 统一社会信用代码的校验位此前在余数为 0 时**数组越界** panic；
      改为 `usccCharSet[(31-sum%31)%31]`
    - json-to-types 的类型输出此前把可选字段全部标成必填、
      数组元素类型写成 `Vec<number>`、Rust 重复声明 `Root`、
      丢失 JSON 原始键名 —— 改为按语言分别映射
      （TS 引号键、Go tag、Rust `#[serde(rename)]`），并做重名消歧
    - 严格 JSON 解析：新增 `tools.ParseSingleJSON`，
      csv-convert、json-to-types、format-convert、text-diff 共用，
      尾随内容不再被静默接受
  - **格式转换工具**：
    - XML 树的属性与混合内容此前被当作无损，改为标记 `lossy` 并给出原因
    - YAML 的数值字面量此前按十进制解析，`0x10` 变成 16 之外还会被
      当成字符串 —— 改为识别 `0x` / `0o` 前缀，拒绝 `.inf` 与 `.nan`
    - XML 元素名此前不校验，非法名会让下游解析器行为未定义 —— 改为先校验
  - **网络与系统工具**：
    - DNSSEC 判定此前只看 DNSKEY 存在与否，**没有签名**也算「已启用」——
      改为要求同时存在 RRSIG，并单独给出「有密钥」与「有签名」两项证据
    - TXT 记录此前按域名规则匹配，CNAME 记录按精确值匹配 ——
      两种类型的匹配语义恰好反了，改为 TXT 精确、CNAME 域名式
    - IPv6 字面量此前绕过私网地址黑名单 —— 改为先 `netip.ParseAddr` 再判定
    - cron 预览的时刻取自「生成时刻」而非「每条表达式的下一个时刻」，
      改为可注入时钟并按表达式推进游标
    - Compose 生成器的网络开关此前恒为真；
      具名卷此前把相对路径、Windows 路径都当成卷名 —— 改为只认真正的具名卷
    - UFW 规则的参数顺序此前是 `ufw allow <proto> <port> <src>`，
      正确形式是 `ufw allow proto to port [from src]`；
      并补上端口范围（1–65535、起始不大于结束）校验
    - 正则的 `x`（扩展）模式此前未实现 —— 新增 `applyExtendedMode()`
      预处理：字符类之外的空白忽略、`#` 注释剔除
    - JSON 对比此前按**字面量**比较，`1` 与 `1.0` 被判为不同 ——
      改为按数值比较，字符串仍保留引号语义
  - **前端交互**：
    - 请求超时不覆盖响应体读取：服务端已返回、客户端却在读体时超时。
      改为把读取纳入超时区间
    - 二进制通道（`callToolBinary`）此前不带访客标识头，
      与普通通道口径不一致 —— 改为合并 `visitorHeaders()`
    - 命令面板未屏蔽输入法组合输入：中文输入法选词时按 `Ctrl+K` 会误触发 —— 改为屏蔽
    - 代码编辑器把 `Tab` 键完全吞掉，键盘用户无法离开输入框 ——
      改为可选的「Tab 捕获」模式，`Shift+Tab` 始终可逃出
    - 拖放区与文本文件区的 `<label>` 未真正渲染进 DOM，
      屏幕阅读器读不到控件名 —— 改为渲染出来
    - 「填入示例」在只有一个示例时不会触发填充 —— 改为同时 emit `fill(0)`
    - 自动运行的防抖定时器在条件不满足时仍会先清一次状态 ——
      改为先清定时器再判条件，触发时再复核一次
    - 目录加载失败时首页只剩空列表，没有任何提示 —— 改为报错并提供重试
    - 工具页懒加载失败时只剩空白页 —— 改为提示并提供重试（重新拉取组件与词条）
    - `localStorage` / `sessionStorage` 访问未捕获异常
      （隐私模式与配额用尽时抛错）—— 改为全部包在 try/catch 里
    - 错误文案只在首次渲染时翻译，切换语言后仍是旧语言 ——
      改为按当前 locale 重新计算
  - **前端工具页**：
    - 口令策略与权限计算器用零值表达「不需要该项」，
      与「显式要求不要该项」无法区分 ——
      后端改为 `*bool` / `*[]string`，前端同步按「未提供 / 显式关闭」区分
    - TOTP 的结果字段名与后端不一致（`remaining` / `uri` / `valid`），
      摘要区一直显示空值 —— 改为按真实响应重建 DTO
    - html-escape 的结果字段名错误（`entityCount` → `changedCount`）
    - 吊销列表（CRL）的「下次更新天数」控件此前**不参与请求** ——
      改为按当前时间换算成 RFC 3339 时间戳后提交
    - base64 / encoding-convert 对普通 UTF-8 文本套用 Base64 校验，
      中文被提示「Base64 非法」、英文被提示「Base64 有效」 ——
      改为只对真实传输格式校验
    - 文件分析与 Protobuf 解码的文件读取无版本保护，
      先选 A 再选 B 时 A 晚完成会覆盖 B；file-analyze 的读取还**无法取消** ——
      改为可取消 + 带版本号
    - Compose 生成的服务定义 JSON 非法时直接置空并继续请求，
      后端只能报告「缺少服务」—— 改为就地报错并不发请求
    - 加密、签名、ECDH、密钥转换的示例此前不填密钥，
      点了「填入示例」仍然缺必填项 —— 改为自带测试密钥，
      并保证算法与密钥**匹配**（Ed25519 示例原先挂着 RSA 私钥）
    - SSH 密钥生成的结果区只给私钥 —— 新增「公钥」页签
    - WebSocket 测试的 `onclose` 无条件覆盖终态，
      握手失败与日志全被隐藏 —— 改为记录「曾连接成功」与「握手失败」
    - 进制转换的「作为新输入」不回填源进制，
      下一次转换会把上一次的输出当成源进制再转一遍
    - Protobuf 编码器的产物是二进制编码，回填进字段 JSON 编辑区
      只会得到一份语法非法的 JSON —— 改为明确不支持回填

- **P3 改进（6 项）**：同一审查的 P3 批次
  - 命令面板的结果列表不滚动到当前项：键盘导航时高亮项可能不在视野内 ——
    改为滚动到可见区域，并在筛选变化时复位滚动位置
  - 结果区每次都强制平滑滚动到视野内 —— 改为**确实不在视野内**时才滚动，
    并单独判断 `prefers-reduced-motion`（CSS 偏好规则拦不住 JS 的平滑滚动）
  - 口令策略的隐私说明与实现不符（文案称口令不离开浏览器，
    实际是后端工具）—— 改为如实说明
  - SSH 密钥生成标了自动运行，改个注释也会重新生成密钥对 ——
    用户刚复制完旧公钥就拿到另一对密钥，故障现象是「密钥不可用」而非「密钥变了」。
    改为不自动运行
  - 文本差异要求两侧都非空，「与空基线对比」「删除整个文件」无法进行 ——
    改为只要求**不同时为空**
  - 搜索索引此前只按工具名做子串匹配，搜「脱敏」找不到「敏感数据脱敏」——
    改为共享索引 + 任务关键词表

## [0.9.0] - 2026-11-10（未发版）

### Added

- **统计体系（v0.9.0）**：匿名统计从「只落库」升级为「可读、可展示」
  - 新增 `0002` 迁移：`tool_calls` 增两个可空访客列（`visitor_key` / `ip_day_hash`），
    新增日聚合表 `stats_daily`、日访客去重表 `stats_daily_visitors` 与密钥表 `stats_secret`
  - 新增四个端点：
    - `GET /api/v1/stats/summary` —— 实时在线、今日与累计的浏览与访客、工具与分类数
    - `GET /api/v1/stats/trend` —— 近 24 小时（按小时）与近 30 天（按天）趋势
    - `GET /api/v1/stats/popular` —— 热门工具排行（新增 `viewers` 字段）
    - `GET /api/v1/stats/overview` —— 详情，**需** `X-Stats-Token`
  - `overview` **仅在**配置了 `TOOLBIT_STATS_TOKEN` 时注册；未配置时端点不存在（404）
  - Token 比较使用**常数时间**算法；详情端点 `Cache-Control: no-store`
  - 新增统计页 `/stats`：数字卡、趋势图、热门工具表格与口径说明
  - 新增实时活跃窗口（2 分钟滑动窗口，内存维护，**不落库**）
  - 新增**日聚合后台任务**：启动时回填历史日期，之后每分钟聚合当天与昨天（幂等）
  - 爬虫请求在内存中按 UA 特征过滤，UA 原文既不入库也不入日志
  - 新增依赖 `chart.js` v4.6.1（**唯一允许**的图表库，仅统计页使用；
    同步放开 `docs/standards/01-frontend.md` §11 的禁令，
    并新增「统计页 chunk < 120 KB gzip」预算）

### Changed

- **访客标识改为伪匿名值**：原先的访客哈希方案已替换为两层派生
  - `visitor_key = HMAC-SHA256(实例密钥, "visitor|" + 浏览器随机标识)[:16]` —— **不存原值**
  - `ip_day_hash = HMAC-SHA256(日盐, IP)[:16]`，日盐**按日轮换** → 跨日不可关联
  - 浏览器随机标识的**原值只留在浏览器**（`localStorage['toolbit.visitor']`）
  - `privacy.md` 如实披露：`visitor_key` 跨日稳定，**能看出「同一浏览器多天访问」**

### Fixed

- 聚合与趋势查询改走**独立的只读连接**：写入连接被限制为 1 条（SQLite 并发写能力有限），
  原先查询会阻塞统计写入

## [0.8.0] - 2026-11-09

部署产物与容器探活子命令：仓库从「文档声明了部署形态」变为「真的能构建、能跑」。

### Changed

- **工具目录改为运行期可装载，支持热重载**
  - 新增 `TOOLBIT_CATALOG_FILE`：设了就从外部文件装载（未设则用内嵌默认）；
    目录文件被**轮询**（2 秒粒度），改动 **≤2 秒生效**，无需重启或重新编译
  - 目录快照**不可变**，重载时整体替换 `atomic.Pointer[Snapshot]`；
    读者永远看不到「半更新」状态
  - 重载失败（文件不可读或 YAML 非法）时**保留旧配置**并记警告，
    一次误改不会让服务停摆；同一错误只告警一次，恢复时补一条恢复日志
  - 快照带**规范化内容哈希**（sha256 前 8 位）：注释与空白的调整不改变哈希，
    两次部署哈希相同即配置语义一致
  - 外部目录来源时目录响应改为 `Cache-Control: no-cache`，
    前端做条件请求（`If-None-Match`），禁用一个工具后入口即时消失
- **工具名称上提为静态元信息，消除三处名称副本**
  - 显示名此前散落三处：catalog 的 `name`/`nameEn`、per-tool 词条的 `name`、
    `Tool.vue` 里硬编码的 `name-en`；三者无任何一致性校验，
    已出现 4 处漂移（`crl-parse` / `jwk-xml-convert` / `cert-gen` / `gzip-deflate`）
  - 新增 `frontend/src/locales/<lang>/toolMeta.json`（slug → `{name, description}`），
    取代 `toolDescriptions.json`；由 i18n 静态装配
  - 新增 `frontend/src/tools/meta.ts`：`toolName` / `toolNames` / `toolDescription` /
    `categoryName`；不用 `t()` 是因为命令面板与全局搜索要**同时**拿到双语
  - per-tool 词条删除 `name`、`description` 与零引用的 `category`（10 → 7 字段）；
    104 个 `Tool.vue` 删除 `:name` 绑定与硬编码 `name-en`
- **工具目录瘦身**（**Breaking**：目录接口的响应结构变更）
  - 每工具字段 17 → 10：删除 `transport`、`requiresNetwork`、`i18nKey`、
    `name`、`nameEn`、`order`
  - `transport` 的信息本就存在于 `tools.Definition.SupportsMultipart()`，
    在 YAML 里再抄一份只会让两处可能漂移；删除后通道由**实现**决定，
    流式与纯前端工具由 `api` 内的 slug 集合标识
  - `order` 改由**文件内位置**推导：分类按出现次序，工具按分类内出现次序。
    YAML 从 1780 行降到 1100 行，移动条目即可改排序
  - 目录接口只下发前端实际消费的字段：`slug` / `category` / `order` / `enabled` /
    `maxBodyBytes` / `sensitive` / `autoRun` / `wide`；
    `rateClass` 与 `timeoutMs` 是纯服务端参数，也一并去掉
- **工具被禁用时前后端双重拦截**
  - 目录的 `enabled` 此前只有后端会看：前端不过滤，禁用后工具仍挂在侧栏、
    首页、搜索与命令面板里，点进去才报 `TOOL_DISABLED`
  - 前端新增 `visibleTools`（过滤 `enabled === false`），工具页对已禁用的 slug
    渲染「已下线」状态；后端补漏 `/v1/tools/nginx-config/directives` 的启用校验
- **新增「关于」弹窗**：页脚版本号与设置菜单均可打开
  - `/api/v1/meta` 补充 `catalog` 段：结构版本、工具总数与启用数、
    来源（embedded / file）、路径、规范化内容哈希、更新时间
  - 后端不可用时**降级**：只显示前端构建期版本并提示「服务信息不可用」
- **工具描述上提为静态 i18n 词条，卡片与折叠菜单的文案统一**
  - 描述从 per-tool 词条（`tools/<slug>.json`，运行期随工具 chunk 登记）**上提**到静态文件
  - 工具卡片此前在首页取不到描述（per-tool 词条尚未登记），第二行**回退显示英文名**；
    现在显示**当前语言的描述**
  - 工具卡片、折叠侧栏的悬浮子菜单、工具页标题下的描述**共用同一份数据**
    → 三处文案**逐字一致**
- **i18n 命名空间重整**（**Breaking**：仅影响前端内部 key，不影响 HTTP 契约）
  - `tool.json` → `toolCommon.json`，命名空间 `tool.*` → **`tools.common.*`**
  - `tools/<slug>.json` 的命名空间仍是 `tools.<slug>.*`，但其中的 `description` 字段已移除

- **证书 / CSR / CRL / 密钥解析新增 OpenSSL 风格文本视图，结果区改为多页签**
  - `csr-parse` 改为 **6 页签**（摘要 / 名称 / 公钥 / 扩展 / 文本视图 / CSR PEM），
    `crl-parse` 改为 **4 页签**（摘要 / 吊销条目 / 文本视图 / CRL PEM），
    `key-parse` 改为 **4 页签**（摘要 / 私钥参数 / 文本视图 / 规范化密钥）
  - 三个工具新增 `textView` 字段（`csr-parse` 与 `crl-parse` 另增 `pem`，
    `crl-parse` 另增 `version`）
  - 文本视图由 **Tongsuo 命令行工具**（`openssl`）生成，与
    `openssl x509|req|crl|pkey -text` **逐字一致**（含缩进与十六进制分组方式）
  - **`cert-parse` 的 `textView` 同步改为命令行工具输出**（**Breaking**：输出内容变更）——
    原先是服务端自行拼装的近似体例，主体行是斜杠形式（`/C=CN/O=...`），
    现在是逗号形式（`C=CN, O=...`）
  - 文本视图是**附加产物**：命令行工具不可用时该字段为空串并给出
    `CLI_UNAVAILABLE` 警告，结构化解析结果照常返回
  - 新增 `TOOLBIT_OPENSSL_BIN` 环境变量（默认 `/opt/tongsuo/bin/openssl`）；
    容器镜像现随附该可执行文件
  - 上游缺口登记为 I-29（`x509` / `asym` 缺 `X509_print` 等文本输出封装）
- **`ssl-check` 重构为多轮 TLS 扫描**（**Breaking**：WebSocket 帧与结果结构变更）
  - 从「单次握手 + 6 项检查」扩为**协议矩阵**（TLS 1.0–1.3 逐档探测）、
    **套件矩阵**（逐套件握手判定）、**协议特性**、**客户端握手模拟**（12 档画像）、
    **证书链全量分析**（与 `cert-chain-parse` 输出同构）与**四象限评级**
    （证书 / 协议 / 密钥交换 / 加密强度）
  - 首帧新增 `mode` `checks` `clients` `budgetMs`；`progress.total` 不再恒为 4，
    改为按启用的检查项动态计算，并新增 `progress.item`
  - 评级字母扩展为 `A+` `A` `A-` `B` `C` `D` `E` `F` `M` `T`，
    并引入**档位上限**（不可信 → `T`、主机名不匹配 → `M`、已吊销 → `F`、
    仅 TLS 1.0/1.1 → `B`、无 TLS 1.3 → `A`）
  - 不可测的项（OCSP 装订、会话恢复、安全重协商、TLS 压缩）一律标为 `unavailable`，
    **不**参与计分也**不**触发上限，与「不支持」严格区分
  - 流式会话总预算由 30 秒放宽到 180 秒；catalog 的 `timeoutMs` 由 30000 提到 120000
  - 当前架构见 [docs/architecture.md](docs/architecture.md#45-传输层backendinternaltlssvc)，契约见 [网络 API](docs/api/tools/network.md#ssl-check)
- **TLS 握手改由铜锁承担**：新增 `backend/internal/tlssvc` 作为**传输层**，
  与 `cryptosvc` / `pkisvc` 并列为仅有的三个可 `import tongsuo-go` 的包；
  `ssl-check` 与 `cert-chain-fetch` 不再用 Go 标准库 `crypto/tls` 握手
  - 换来的是 TLS 1.3 套件的**逐项裁剪**、ALPN / 密钥交换组 / 对端签名算法的可见性
  - `tlssvc` **不拨号**：只接受已建立的连接，出网与私网校验仍归 `netguard`
  - `netguard` 新增 `DialTCP`：一次解析、钉住 IP，后续多次握手复用同一地址
- **`tongsuo-go` 升级 v0.5.0 → v0.9.0**
  - `sym` 的 `Options.Padding` 自 v0.6.0 起对所有模式生效：流式模式只接受 `none`，
    本层在调用上游前折算，**对外契约不变**
- **工具拆分：速查表与 DNS 综合检测各拆成独立工具**（**Breaking**：API 路径变更）
  - `lookup-table` 拆成 **`common-ports`**（常用端口查询）、**`exit-code`**（退出码查询）、
    **`time-format`**（时间格式速查）：三个工具各带自己的数据集与契约测试，
    旧端点 `POST /api/v1/tools/lookup-table` **不再存在**
  - `dns-tester` 拆成 **`dns-whois`**（WHOIS 查询）、**`dnssec-check`**（DNSSEC 检测）、
    **`dns-ptr`**（PTR 反向解析）：旧端点 `POST /api/v1/tools/dns-tester` **不再存在**
  - 工具总数由 101 变为 104（`pdf-sign-verify` 本版移除，见下方 Removed）
- **查表类工具改为「键入即筛选」**：三个新工具与 `http-status` 保持一致 ——
  首屏列出全量条目，搜索词与服务分类筛选在**前端本地**完成，页面不再有「运行」按钮
- **输入面板与结果区视觉对齐**：`ToolPanel` 顶部加主色带，与 `ResultPanel` 一致，
  明确「这里是输入 / 这里是输出」
- **工具页正文收窄**：新增 `--tb-tool-w`（1120px），工具页正文比站点容器窄一档；
  首页与分类页仍按 `--tb-container-w`（1280px）排布
- **`timestamp` 改为多格式列表**：响应新增 `formats` 数组（Unix 四档、ISO 8601、
  RFC 3339 / 7231 / 2822、Excel 序列号、.NET ticks、Win32 FileTime、LDAP YMD、
  儒略日等 18 项），结果区逐行展示且每行可单独复制
- **`country-code` 增加大洲**：ISO 3166-1 数据集补 `continentZh` / `continentEn` 两列，
  国家名按「中文（英文）」显示，并新增「所属大洲」列；数据集版本升至 `2026-11`
- **UA 工具改名并重新定位**（**Breaking**：API 路径变更）
  - `ua-parser` → **`ua-header-parse`**，显示名改为「**UA 头解析**」：
    解析的是 **User-Agent 请求头**，标题与描述同步点明这一点
  - `header-generator` → **`ua-header-gen`**，显示名改为「**UA 头生成**」：
    以 **User-Agent 为核心**产出整组客户端请求头，与「UA 头解析」形成正向 / 反向一对
  - **旧端点不再存在**：`POST /api/v1/tools/ua-parser` 与 `POST /api/v1/tools/header-generator`
    一律返回 `TOOL_NOT_FOUND`，**不**保留别名
  - 两个工具从未发布过，因此未发布段中提及它们的历史条目一并改为最终名称
- **结果区全面结构化**：28 个此前把多字段压成 `key: value` 文本行的工具改为结构化展示
  - 新增三个共享组件并登记进 `docs/standards/01-frontend.md` §4.3：
    `DataTable`（多记录表格：列定义 + 行数据 + 逐行复制 + 滚动区）、
    `StatGrid`（少量关键指标的卡片网格）、`FilterChips`（可点选的筛选标签组）
  - **证书类（16 个）**：摘要用 `StatGrid` / `KeyValueTable`，多记录（证书链、吊销条目、
    CSR 请求扩展、各解析器、逐级校验明细）用 `DataTable`，PEM / DER / 十六进制等**产物**
    改走独立页签并保留全文复制
  - **密钥 / 加密类（5 个）**：`key-match`、`keygen`、`ecdh`、`symmetric-crypt`、`hash-calc`
    改为卡片 + 页签；`hash-calc` 的多算法摘要改为表格
  - **网络类（2 个）**：`ip-range-expand` 的摘要改为 `StatGrid`（模式 / 地址总数 /
    起止地址 / 网段数量 / 截断标记），网段与地址列表改为 `DataTable`；
    `device-headers` 的 UA 解析结果改为 `StatGrid`（浏览器 / 版本 / 系统 / 设备类型 /
    渲染引擎 / 是否爬虫），请求头列表改为 `DataTable`
  - **其它**：`caa-gen` 的 CAA 记录改为表格
  - `docs/standards/01-frontend.md` §10 新增硬规则：多字段结果**禁止**压成文本行，
    产物与摘要**必须**分离，页签选中项**禁止**持久化
- **产物展示统一到 `ProductText`，警告统一到 `WarningList`**
  - 新增 `ProductText`：标签行 + 复制 / 下载 + 可滚动的等宽文本块，供结果页签里的「产物」
    （密文、PEM、生成的配置、区域文件等）使用，取代各工具手写的 `<pre>` + 按钮组合
  - 新增 `WarningList`：单列等宽文本 + 逐条复制，供 `warnings` / `notes` / `hints` 使用，
    取代 `docker-compose-gen`、`nginx-config`、`firewall-rules`、`markdown-convert`、
    `docker-run-convert` 里各自的 `<ul>` 手写列表
  - 新增 `components/tool/summary.ts`：`buildSummary` 按字段清单生成 `StatGridItem[]`
    （支持 `a.b` 点路径、`mono`、`level` / `levelBy` / `booleanLevel`、`wide`），
    `listRows` 把字符串数组转成单列表格行；工具页不再手写 `label / value` 数组
  - 工具页里手写的 `class="detail"` / `detail__row` 结果列表**全部清零**：
    `StatGrid` / `KeyValueTable` / `DataTable` / `ProductText` 覆盖后，原始文本用 `hideText` 隐藏
  - 本轮改造的工具：`pfx-pack`、`pfx-change-password`、`p7b-pack`、`jwk-xml-convert`、
    `markdown-convert`、`markdown-preview`、`firewall-rules`（摘要 / 规则表 / 命令产物 / 提示四页签）、
    `url-codec`（查询参数明细改 `DataTable`）
- **表单控件宽度受控**
  - 单行控件不再撑满面板：`field__select` ≤ 240px、`field__number` ≤ 160px、
    `.field-row` 内字段默认 `flex: 0 1 240px`；新增 `.field--grow`（占满剩余空间）与
    `.field--narrow`（≤ 140px）；含文本域的字段自动占满整行
  - 顺手修正 16 处把 `ElInputNumber` 错标为 `field__select` 的类名
  - `docs/standards/01-frontend.md` §8.4 新增宽度约束条款
- **`RunBar` 支持多示例下拉**
  - 新增 `examples` 属性：长度 ≥ 2 时「填入示例」渲染为下拉菜单并 `emit('fill', index)`，
    只有一条时保持单击即填
  - 修正此前 `@example="fillExample(0)"` 把示例写死成第一条的问题：45 个多示例工具里
    已有 50 个工具接线（其中 33 个原本就写了 `fillExample(index)` 却从未收到过 index）
- **工具页补「复制链接」与敏感材料提示**
  - 标题行新增复制链接按钮（`useCopy` + `window.location.href`），复用既有 `copyLink` 词条位
  - catalog 中 `sensitive: true` 的 22 个工具，标题下方新增安全提示条：
    输入只在本次请求内使用、算完即丢、不保存不记录不回显。该字段此前已贯通前后端却从未渲染
- **结果区不再重复展示与表格等价的原始文本**
  - `ResultPanel` 新增 `hideText`：结果已由 `DataTable` / `StatGrid` 覆盖时不再渲染 `<pre>` 文本块，
    文本仍作复制 / 下载 / 回填的数据源
  - 首批应用：`mime-lookup`、`http-status`、`hash-calc`、`country-code`、`cn-regions`、
    `ip-range-expand`、`device-headers`（此前表格被上千行文本压在下方）
- **多记录结果补表格**：`mock-data`（类型 / 取值）、`archive-inspect`（条目清单）、
  `password-policy`（检查项）、`eml-parser`（头字段）、`regex-tester`（匹配列表，含捕获组列）、
  `color-convert`（各格式取值）由文本行 / 卡片改为 `DataTable`，摘要改 `StatGrid`
- **复制按钮改为图标式**：`CopyButton` 只保留图标，悬停 / 聚焦在**上方**显示 tooltip（固定「复制」），
  复制结果改由 `ElMessage` 轻提示（已复制 / 复制失败，连续复制合并计数），全站生效；
  `DataTable` 新增 `copyColumns`（多列内嵌复制，按钮贴值右侧）与 `badgeCopy`（点击彩色徽标即复制，不另加按钮），
  并取消尾部整行列；`http-status` 的状态码改为点击徽标复制，原因短语与含义各带内嵌复制按钮
- **HTTP 状态码按类别着色**
  - `DataTable` 新增 `cellLevels`（按单元格着色）与 `badges`（彩色胶囊标签，浅底 + 同色文字 + 同色描边，
    只用 `--tb-*` 语义令牌，不引入 `ElTag`）
  - `http-status` 的状态码以彩色标签呈现（1xx 灰 / 2xx 绿 / 3xx 蓝 / 4xx 橙 / 5xx 红）；
    废弃条目不整行标黄，改为整行次级文字并在说明里附「已废弃」
  - 类别筛选项去掉 `1xx` / `2xx` 之类的数字前缀，直接显示「信息 / 成功 / 重定向 / 客户端错误 / 服务端错误」
- **MIME 类型查询与 HTTP 状态码查询改为「默认全量列表 + 即时过滤」**
  - 后端 `mime-lookup` 请求改为 `{ query, category }`（都可省略，空 = 全量），
    响应改为列表 `{ query, category, entries[], total, dataVersion }`；
    `http-status` 允许空请求（`kind: "all"`）并新增 `category` 过滤
  - 匹配范围扩展到媒体类型、扩展名、历史别名、用途说明与顶层类型；精确命中排在最前
  - 前端首屏拉全量，搜索与类别筛选在**本地即时完成**（零延迟、无 loading 闪烁）
  - 新增 `useLiveFilter` 组合式（一次取数 + 本地筛选）与 `SearchField` 组件
    （自带字段标签、清空按钮、可选自动聚焦），并登记进
    `docs/standards/01-frontend.md` §2 与 §4.3
- **查表类工具改为「键入即筛选」**
  - `mime-lookup` 与 `http-status` **去掉整条运行栏**（运行 / 重置 / 填入示例），
    页面进入即取数，**键入**搜索词即时收敛，搜索框自带 X 一键清空
  - 进入页面**自动聚焦**搜索框，落地即可打字
  - 首屏取数**不再依赖** catalog 的 `autoRun`；`useAutoRun` 移除随之无人使用的
    `immediate` 选项（`useAutoRun` 仍用于「每次输入都打后端」的工具）
- **国家代码与中国行政区划改为「默认全量 + 即时筛选」**
  - `country-code` 与 `cn-regions` 去掉运行栏，改为 `useLiveFilter`、`SearchField`
    与 `FilterChips`：`country-code` 用**首字母 A–Z** 标签筛选，`cn-regions` 用
    **层级**（省级 / 地级 / 县级）标签筛选，标签上带当前条件下的条目数
  - `cn-regions` 的「限定省份」保留为独立输入框，同样在**前端本地**过滤
  - 后端 `cn-regions` 新增 `level` 请求字段（`province` \| `city` \| `district` \| `all`），
    缺省行为与响应结构**不变**；`level=all` 返回全部层级供前端一次性取回
  - 结果区用 `StatGrid`（命中条目 / 数据集条目数 / 数据集版本）+ `DataTable`
    （代码 / 名称 / 层级 / 所属省份 / 上级代码）呈现，代码列为可点击复制的彩色标签
- **修复 `DataTable` 滚动容器失效**
  - UnoCSS 的 `.table` 工具类是 `display: table`，而调用方普遍写
    `<DataTable class="table">`，导致外层变成 table 盒子：
    `max-height` 与 `overflow: auto` 双双失效，长表格会撑开整页而不再内部滚动
  - `DataTable` 的滚动容器改为显式 `display: block`（影响全部 20 个使用方，
    `http-status` 等页面同样从「撑开整页」变回「面板内滚动」）
- **DNS 查询改为多服务器对比**
  - 前端提供 8 家**预设**解析器（Cloudflare / Google / Quad9 / AliDNS / DNSPod /
    114DNS / OpenDNS 与 DoH 入口，多选）与**自定义**服务器逐台追加，合计上限 8 台；
    默认选中 Cloudflare、Google 与 AliDNS
  - 结果用页签呈现：**第一个页签是「汇总」**（成功 / 失败台数、最快 / 最慢、TTL 区间、
    **记录一致性差异表**），其后每台服务器一个页签（协议、耗时、记录表）
  - 后端各台服务器改为**并发**查询（上限 4 路，结果按下标回填保持顺序），
    8 台服务器可在工具 20 秒预算内完成
- **CIDR 计算改为可视化**
  - 结果用页签呈现：**概览**（`StatGrid` 统计卡片 + 地址区间条 + 32/128 位前缀位图）
    与**子网**（标签网格，逐个可复制，超过 64 条折叠）
  - `cidr-calc` 与 `dns-lookup` 的 catalog `wide` 改为 `true`，宽屏下左右分栏展示
- **词条悬空键清理**：60 处 `t('tools.<slug>.<path>')` 引用原本在语言包中**查不到**，
  界面上直接显示原始键名（如 `tools.keygen.views.summary`）
  - 补齐 26 个**页签**词条（`asn1-view`、`cert-chain-fetch`、`cert-chain-repair`、
    `cert-gen`、`crl-gen`、`csr-gen`、`keygen`、`ocsp-request`、`p7b-extract`、
    `pfx-parse`），`keygen` 的 `views` 从误放的 `options.views` 提升到顶层
  - 补齐 34 处**既有**悬空键（`password-policy`、`totp`、`ssh-keygen`、
    `html-escape`、`ip-range-expand`、`color-convert` 等），并把 3 处指向错键名的
    代码改到正确键上
  - 新增 `frontend/src/i18n/usage.test.ts`：逐个校验工具页的**字面量**键引用在
    语言包中真实存在，防止悬空键再次进入主干
- **二维码工具页（`qr-code`）重构**：结果区从「一坨 SVG 源码」改为「预览优先」
  - 生成模式：结果区用页签呈现——**预览**（白底大图 + PNG 下载）与 **SVG 源码**；
    摘要用 `StatGrid` 给出模块边长、模块像素边长、图片边长与纠错级别
  - 识别模式：上传后显示缩略图、文件名与大小；识别结果可**「作为新输入」**回填到生成输入
  - 前景色 / 背景色改用 `ElColorPicker` 取色器（仍可手输十六进制），非法值即时提示；
    输入区补上此前写了却从未渲染的尺寸、静默区与纠错级别说明，以及内容字节计数
  - 切换操作时清空上一次的结果与页签
  - catalog 的 `wide` 改为 `true`：宽屏下输入在左、二维码在右
- **`DownloadButton` 支持二进制下载**：新增可选 `base64` 入参（与 `content` 二选一），
  二进制产物（PNG 等）不必再绕道文本下载；解码逻辑抽到
  `frontend/src/components/tool/base64.ts` 并附单元测试
- **证书详情改为按浏览器内置证书查看器的形态重排，一个页签只讲一件事**
  - `cert-parse` 的摘要拆成 **7 个页签**（摘要 / 名称与用途 / 标识与指纹 / 公钥 / 扩展 /
    文本视图 / 证书PEM），证书链的详情弹窗用同一套分区（6 个，无「文本视图」），
    共享组件 `CertDetailTabs` + `CertDetail` + `CertExtensions`
  - 摘要页新增**有效期区间**、**SHA-256 指纹**、**公钥**三张卡片（长值整行展示）
  - 链上每张证书都能单独复制 PEM；详情弹窗加宽到 `min(1100px, 92vw)`
  - 「证书原文」改名「证书PEM」（上传的是 DER 时「原文」不准确），并加复制按钮
  - 页签选中项**不持久化**：换一张证书即回到第一个页签
- **证书详情不再把同一份数据展示两遍**
  - **证书策略**只保留在「扩展」页签的扩展清单里，「标识与指纹」页签不再重复渲染策略表
    （同一份 CP / CPS 与用户通告此前在两个页签各显示一遍）
  - 删除「扩展」页签里的**关键扩展**小节：它只是「全部扩展」按 `critical` 过滤出的子集，
    而扩展表已经用**关键**列标注过；现在「扩展」页签只有一张完整表格
  - 「名称与用途」页签内的区块标题改为「备用名与用途」，与页签标题不再一字不差地重复
  - 连带删除 `keyExtensions()`、`KEY_EXTENSIONS`、`KeyExtensionEntry` 与 `tool.cert.ext.*`
    共 11 个词条，以及 7 个随之失去引用的 `tool.cert.*` 词条
- **证书里的十六进制一律大写**
  - 根因：`hexUpper` 内部直接调 `hex.EncodeToString`，**实际输出小写**（与函数名不符），
    于是序列号、签名值、扩展值、指纹在不同页签里大小写混排
  - 现在**标识符、扩展值、`signatureHex`、各级指纹、公钥指纹、SPKI** 全部大写；
    指纹过去是小写，**破坏性**变更，调用方若按小写比较需自行归一
  - 口径写进 [docs/api/tools/certificates.md](docs/api/tools/certificates.md)：「十六进制的大小写」
- **扩展密钥用途改为 `{ name, oid }` 结构**
  - **破坏性**：`extendedKeyUsage` 由 `string[]` 改为对象数组；「无该扩展」仍编码为 `null`
  - 根因：上游对**未在 OpenSSL 对象库登记**的用途只回一个点分 OID（对象库止于
    `1.3.6.1.5.5.7.3.32`），此前这类用途只能显示成一串数字，且分不清哪部分是名称
  - 后端改为**从扩展的原始 DER 解出 OID**（`extKeyUsageOIDs`）再与上游名称按序配对；
    上游把 OID 原样回吐时，改查 `ekuOIDNames`（按 IANA 注册表补 `.33`–`.45` 共 13 个短名，
    如 `.36` → `documentSigning`）
  - 前端删除自带的 OID → 名称映射表，**显示名以后端为准**；`tool.cert.eku.*` 由 7 条补到 39 条
    （IPSec 四类、`secureShellClient/Server`、`sendRouter` 系列、CMC 三类、`cmKGA`、
    `id-kp-bgpsec-router`、`id-kp-BrandIndicatorforMessageIdentification`、
    `documentSigning`、`jwt`、`rpcTLSClient/Server` 等）
  - 名字列在两边都查不到时显示 `-`（OID 由相邻列给出），不再把同一串数字在相邻两列各写一遍
  - 契约测试新增一例：`extendedKeyUsage = serverAuth, clientAuth, 1.3.6.1.5.5.7.3.36`
    ⇒ 第三条 `name` 为 `documentSigning`、`oid` 保留原值
- **密钥用途改为单列「名称（位掩码）」**：`数字签名（0x80）`、`密钥加密（0x20）` 一行一条，
  替代此前的「名称列 + 十六进制列」；位置与掩码的对应关系抽成 `KU_BIT_HEX` 常量表
- **指纹算法改为复选框**：下拉多选改成一排复选框；`cert-chain-parse` 同步支持多算法
  - **破坏性**：`cert-chain-parse` 响应里 `chain[].fingerprintSha256` **删除**，
    改为 `chain[].fingerprints[]`（`{ algorithm, value }`）
  - `cert-chain-parse` 请求新增 `fingerprints`（不传时只算 SHA-256）
- **剩余天数保留 1 位小数**：不足 10 天时显示「9.6 天」而不是「9 天」
  - **破坏性**：`validity.daysRemaining` 由 `int` 改为 **浮点**（保留 1 位）
  - 服务端「续期建议」文案与前端页面**统一口径**（不足 10 天保留 1 位，否则截断）
- **「判断时刻」不再需要「设为当前时间」按钮**：留空即按当前时间，
  按钮换成「清除」（清空 = 回到当前时间）；两处 `time.Now()` 的取时刻口径也统一了
- **整链 PEM 按 RFC 7468 严格形式拼接**：块间**恰好一个换行、没有空行**，
  末尾一个换行；此前每块已带结尾换行再 `join('\n')`，多出一个空行
  - 解析侧本来就收两种写法（RFC 7468 §2 要求忽略空白），因此**输入**时块间空行可有可无
  - 依据写进 [docs/standards/03-crypto.md](docs/standards/03-crypto.md) §8.7

### Removed

- **移除 `pdf-sign-verify`（PDF 签名校验）**：工具总数 -1（105 → 104）
  - 该工具只在 catalog 里登记，前后端**均未实现**（前端无组件，后端端点返回
    `NOT_IMPLEMENTED`），是「目录里有、实现没有」的僵尸条目 → 本版**移除**
  - 同步删除 catalog 条目、后端注册注释、前端图标与色调登记、双语词条与文档
- **移除 `lookup-table`（速查表查询）**：工具总数 -1（拆分后净 +2）
  - 一个工具里混装「端口 / 退出码 / 时间戳格式」三类互不相关的速查数据，
    只能靠下拉框切换类别，既不符合「一个工具做一件事」，也让列表展示无从谈起
  - 拆成 `common-ports` / `exit-code` / `time-format` 三个工具：端口条目补上服务分类
    （Web、邮件、文件传输、远程登录、数据库与缓存等 9 类），时间格式的示例值按
    同一时刻 `2026-10-29T12:00:00Z` **重新校准**（原数据里 Unix 值与儒略日等
    互相矛盾）
  - 同步删除后端实现与单测、契约测试数据、catalog 条目、前端模块与双语词条
- **移除 `dns-tester`（DNS 多记录测试）**：工具总数 -1（拆分后净 +2）
  - whois、DNSSEC、PTR 是三件互不相干的事，却挤在一个「检测项」下拉框里，
    每次只用到其中一件
  - 拆成 `dns-whois` / `dnssec-check` / `dns-ptr` 三个工具：每个工具只保留自己需要的
    输入字段（WHOIS 收域名或地址，DNSSEC 只收域名，PTR 收地址或域名）
  - 同步删除后端实现与单测、契约测试数据、catalog 条目、前端模块与双语词条
- **移除 `device-headers`（请求头生成与 UA 解析）**：能力拆分为 `ua-header-parse` 与
  `ua-header-gen` 两个工具，原 slug 与端点不再存在
- **移除 `ip-range-expand`（IP 段展开）**：工具总数 -1
  - 其三个模式中，「地址转 CIDR」与「CIDR 转地址」**完全重复** `cidr-calc` 已有的
    范围反推与首末地址，且两套实现各写一份「最长前缀不越界」的贪心算法，
    长期各改各的；只有「逐地址展开」是 `cidr-calc` 缺失的能力
  - 「逐地址展开」作为 `cidr-calc` 的 **`expand` 选项**并入：请求新增 `expand` 与 `limit`，
    响应新增 `addresses` / `addressCount` / `truncated`，两种输入方式都可用
  - 合并后**顺带修正三处不一致**：展开现支持 IPv6（原工具仅 IPv4）、
    地址总数改用十进制字符串（原工具超出范围时静默返回 `0`）、
    非法网段统一报 `INVALID_CIDR`（原工具报 `INVALID_FIELD`）
  - 同步删除后端实现与单测、契约测试数据、catalog 条目、前端模块与双语词条；
    网络分类由 11 个工具变为 10 个
  - 候选与取舍理由保留在 [docs/tool-candidates.md](docs/tool-candidates.md) §2
- **移除 `wifi-qr`（访客 WiFi 二维码）**：工具总数 -1
  - 该工具与 `qr-code` 的生成能力完全重叠，且结果区会**明文回显**含网络口令的
    `WIFI:T:…;S:…;P:…;` 载荷；访客网络应改用 `qr-code` 生成，避免口令在页面上长期可见
  - 同步删除后端实现与单测、契约测试数据、catalog 条目、前端模块与双语词条；
    数据分类由 14 个工具变为 13 个
  - 候选与取舍理由保留在 [docs/tool-candidates.md](docs/tool-candidates.md) §2
- **移除 `cert-lifecycle`（证书生命周期）**：工具总数 -1
  - 其「有效期区间 / 剩余天数 / 到期倒计时」与 `cert-parse` 摘要页**完全重叠**，
    且两处 `daysRemaining` 的口径（小数化、警告期阈值）长期各改各的
  - 同步删除后端实现与单测、契约测试数据、catalog 条目、前端模块、示例与双语词条，
    并清理 `docs/tools.md` / `docs/api/tools/certificates.md` 的条目与函数清单

### Fixed

- **`cidr-calc` 对 IPv4-mapped IPv6 前缀（`::ffff:a.b.c.d/120`）给出地址族不一致的结果**：
  `network` 与 `firstAddress` 走 16 字节形式（`::ffff:192.168.1.0`），
  `lastAddress` 却走 4 字节形式（`192.168.1.255`），两者无法互相比较
  - 根因：大整数与地址的互转函数在还原时做了 `Unmap`，
    而 `AsSlice` 对 4-in-6 地址返回 16 字节，两者**不再互逆**
  - 互转函数改为不做 `Unmap`，地址族的归一化统一在输入边界完成；
    新增单测断言首末地址与展开列表首末项一致
- **`cert-parse` 与 `cert-chain-parse` 的结果区整片空白**（白屏）
  - 根因：上游在**扩展缺失**时返回 `nil`（`SAN` / `KeyUsage` / `ExtendedKeyUsage`），
    DTO 原样透传 ⇒ JSON 里是 `null`；前端 `CertDetail` 直接读 `.length`，
    `null.length` 抛 TypeError ⇒ **整个组件渲染失败**
  - 三处崩溃点全部修掉：`CertDetail` 模板、`cert-parse` 的 `resultText`（复制 / 下载的数据源）、
    以及 `policies[].cpsUris.join()`（有策略扩展但无 CPS 的证书必崩）
  - 前端类型同步声明为**可空**（`T[] | null`）+ 统一的 `toList()` 归一化，
    TypeScript 编译器强制每个使用点判空，漏一处直接编译失败
  - 契约口径写进 [docs/api/tools/certificates.md](docs/api/tools/certificates.md)：
    「已查询、确认没有该项」编码成 `null`，结构性字段恒为 `[]`
- `ua-header-parse` 修正 **iOS 的 UA 串被误判为 macOS**：iPhone / iPad 的 UA 串含
  `like Mac OS X`，原判定顺序先匹配 `Mac OS X`，导致系统名与版本都取错；
  现在 iPhone / iPad 优先判定，系统版本取 `18_1` 这种下划线写法
- `DataTable` 的**长地址列会被压成竖排单字**：单元格默认 `overflow-wrap: anywhere`，
  浏览器于是认为该列可以窄到只剩一个字符（`dns-servers` 的「地址」列只剩 57px，
  IPv6 与 DoH 端点根本显示不全）；新增列级 `nowrap` 选项，`dns-servers` 的地址列
  改为禁止换行
- `dns-servers` 在**宽屏下显示不全**：页面此前强制左右分栏，结果区只拿到一半宽度，
  表格放不下只能横向裁切；改为**整幅宽度**（去掉分栏），表格与卡片都完整可见
- `device-headers` **完全不可用**：前端把 `customHeaders` 当作**字符串**下发，而后端
  的类型是 `map[string]string`，每次调用都返回 `INVALID_FIELD`；现在前端按
  「每行一条 `名称: 值`」解析成对象后再提交
- `ip-range-expand` 的响应字段名与后端不符（前端写 `cidr` / `total`，后端实际返回
  `cidrs` / `count`），页面的网段与地址总数一直显示为空
- `ip-range-expand` 与 `device-headers` 在结果区显示与可见内容不一致时不再出现
  「（空结果）」：复制文本改为按实际模式取值
- `dns-lookup` 的**「记录一致性」在只有一台服务器时误报「存在差异」**：一致性比较要
  至少两台**查询成功**的服务器才有可比对象，不足两台时报「不适用」；查询失败的服务器
  不参与比较（否则会把「超时」误报成「记录缺失」）
- `dns-lookup` 的**单台服务器页签会串台**：页签标识原本用服务器地址，而同一个地址既有
  明文 UDP 又有 TCP 通道（如 `1.1.1.1:53`），两个页签撞在一起、点第二个却显示第一台的结果；
  标识改为按下标生成，页签标题与差异列表带上协议以示区分
- `dns-lookup` 的**大应答会被截断**：查询未通告 EDNS0，上游按历史上的 512 字节上限切分应答
  （多条 A/AAAA 与长 TXT 会被切掉），记录数偏少、跨服务器比对因此出现「假差异」；
  现在通告 4096 字节 EDNS0 缓冲、UDP 接收缓冲同步放大，应答仍被截断时回退 TCP 取完整结果
- `dns-lookup` 的 IPv6 服务器地址被截成「[2606」这样的半个地址；短名解析改为先去掉
  方括号再截端口
- `dns-lookup` 的**同一协议 + 同一地址会被重复查询**（自定义服务器与预设撞车时）；
  下发前按「协议 + 地址」去重

### Added

- **`cidr-calc` 新增「展开地址列表」**：把网段或地址区间逐个展开成地址清单
  - 请求新增 `expand`（布尔）与 `limit`（展开上限，默认 1024、最大 4096）；
    响应新增 `addresses`（地址列表）、`addressCount`（区间地址总数，十进制字符串）
    与 `truncated`（是否因超出上限而截断）
  - 网段模式下展开该网段的**全部**地址（含网络地址与广播地址），
    范围模式下展开 `start`..`end` 闭区间
  - 前端新增「地址」结果页签，逐条可复制；概览页签补充地址总数与截断标记
  - 该能力原属已移除的 `ip-range-expand`，合并后**顺带支持 IPv6**
    （原工具仅 IPv4），且地址总数改用十进制字符串（原工具超出范围时静默返回 `0`）
  - 展开是逐地址枚举，大网段会耗尽内存与响应体，因此按 `limit` 截断并标记
- **新增 OID 查询工具 `oid-lookup`（证书类）**：按对象标识符浏览 **OID 树**，
  查官方名称、说明与来源，并按名称或中文关键词检索（工具总数 +1）
  - **数据来源全部为官方**：IANA SMI / PKIX / S-MIME 注册表、IETF RFC、ITU-T X.660 与
    GM/T / GB/T 标准；第三方 OID 站点只用于人工核对，**不**作为数据来源
  - 数据集是**内置快照**，运行时不联网；收录约 1160 个节点，
    覆盖 PKIX、PKCS、S/MIME、X.509 扩展、国密与 SNMP 主分支
  - **全量中文覆盖**：每个节点都有中文名与中文说明（官方英文名与说明同时保留），
    由数据集完整性测试强制校验
  - 后端按 OID **懒加载**子树并分页；前端左侧可展开树、右侧节点详情（路径 / 说明 /
    来源 / 子节点），输入 OID 自动定位并铺开整条路径
  - 未收录但语法合法的 OID **不是错误**：返回 `200` 与「最近已收录祖先」
  - 新增生成器 `scripts/oid/gen-oid-dataset.mjs`：`--check` 校验已提交数据集与源表一致，
    `--offline` 用本地缓存生成
  - `DataTable` 新增可选的整行可点击（`clickable` + `row-click`），
    用于「子节点表格 → 选中该节点」这类行内导航

- **新增两个 Protobuf 工具**（工具总数 +2，累计 **102**）
  - **`protobuf-decoder`（Protobuf 解码器）**：解析 protobuf 二进制数据
    - **线格式模式**（默认）：按 protobuf 二进制线格式解析出字段号、线类型与取值，
      给出字段树、JSON 视图与可选的十六进制转储
    - **按 `.proto` 描述模式**：填入描述文件与顶层消息名后，还原出字段名、声明类型、
      嵌套结构与 protojson，并统计无法识别的字段数
    - 长度分隔字段的语义靠启发式判断：先按可打印 UTF-8 文本处理，否则尝试按嵌套消息
      解析，都不成立时给出十六进制预览
    - 嵌套深度（默认 32 层）与字段总数（默认 10000）双上限；超出时结果**截断**并标记
      `truncated`，不报错
    - 支持导入二进制文件（自动按 Base64 填入）
  - **`protobuf-encoder`（Protobuf 编码器）**：生成 protobuf 二进制数据
    - **按字段规格**：字段号、语义类型（`int32` / `sint32` / `fixed32` / `string` /
      `bytes` / `message` 等 17 种）、值与字节编码，输出 Base64 / 十六进制 / Base64URL
    - **按 protojson**：填入 `.proto` 描述与 JSON 内容即可编码
    - 字段输入支持**表格**与 **JSON 文本**两种编辑形态，随时切换并自动互相同步；
      嵌套消息在表格里通过子字段行表达
    - 字段值一律按字符串传递：JavaScript 的数字只有 53 位精度，64 位整数会丢精度
  - 新增错误码 `INVALID_PROTOBUF`（线格式畸形、描述文件编译失败、protojson 与描述不匹配）
  - 新增依赖：`github.com/bufbuild/protocompile v0.14.1`；
    `google.golang.org/protobuf v1.36.10` 由间接依赖提升为直接依赖
    （`adds: github.com/bufbuild/protocompile v0.14.1`）

- **新增工具 `docker-run-convert`（docker run 与 Compose 互转）**：`docker run` 命令与
  Compose 配置**双向转换**（工具总数 +1）
  - 方向 `runToCompose`（默认）/ `composeToRun`，另提供严格模式开关
  - 命令方向覆盖名称、端口、环境变量、卷、网络、重启策略、入口点、工作目录、用户、
    主机名、特权、cap、标签、tmpfs、设备、内存与 CPU；支持组合短参与 `--flag=value` 写法
  - Compose 方向按**服务顺序**输出 `docker run` 命令，端口的长短格式都吃
  - 未支持的参数与 Compose 键**只列名字**、**不回显取值**（避免泄漏 `-e` 里的口令）；
    严格模式下改为直接报 `INVALID_FIELD`
  - 纯文本转换：不连接守护进程，也不拉取镜像
- **拆分 `device-headers` 为两个工具**：原「请求头生成与 UA 解析」承担两件事，
  现按职责拆开（工具总数 +1）
  - **`ua-header-parse`（UA 头解析）**：只做 UA 串的**反向**解析，输出浏览器、浏览器版本、
    操作系统、系统版本、设备类型（桌面 / 移动 / 平板 / 爬虫）与渲染引擎；
    输入为空返回 `MISSING_FIELD`，超过 1024 字符返回 `INVALID_FIELD`
  - **`ua-header-gen`（UA 头生成）**：只做**正向**生成，按平台（Chrome / Firefox /
    Safari / Edge / Android / iOS / curl）与版本产出完整请求头，并支持追加自定义请求头；
    自定义请求头按名称字典序输出，顺序稳定
  - 两者都**不出网**：识别规则与模板都是内置快照，不查在线 UA 数据库
- **新增工具 `dns-servers`（DNS 服务器大全）**：常用公共 DNS 的端点目录，
  **纯查表、不出网**
  - 内置 24 家服务商（中国大陆 7 家、亚太 2 家、全球 15 家）、187 个端点的快照；
    每个 IP 同时给出 **UDP** 与 **TCP** 两条，另列 **DoT**（853）与 **DoH**（443）端点
  - 支持按搜索词（服务商中文名 / 英文品牌名 / 地址）、地区、协议与地址族**叠加**筛选，
    键入即时收敛
  - 地址可逐行复制；每行另有「实测」入口，跳转到 `dns-lookup` 并**预填**该端点的
    协议与地址，可直接发起真实查询
  - `DataTable` 新增可选的**行尾链接**能力（`DataTableRow.to` + `actionLabel`），
    其余调用方不受影响
- **`dns-lookup` 的服务器预设扩充为五组**：主用、备用、**TCP 通道**、**DoT 加密**、
  **DoH 加密**；新增 Quad9 备用、AdGuard、DNSPod 备用与各加密端点等预设
  - `dns-lookup` 现支持读取 URL 预填参数（`proto` + `addr`，或 `preset`），
    预填会**覆盖**默认预选以避开「一次最多 8 台」的上限，应用后清掉查询参数

- **`base64` 支持标准变体与 URL 安全变体互转**：新增 `operation: convert`
  - 请求新增 `targetVariant`（`standard` \| `url`，默认 `url`）；
    `variant` 在 `convert` 下可取 `auto`，按输入用到的字符自动判断来源变体
  - 转换在**字节层面**完成：先按来源变体解出字节，再按目标变体重新编码，中间的字节不丢失；
    忽略换行、空白与 `=` 填充
  - 两组字母表混用（既含 `+`/`/` 又含 `-`/`_`）返回 `INVALID_BASE64`；
    `convert` 的输入传输编码只接受 `utf8`
  - 前端参数区新增「目标变体」下拉与**反向转换按钮**（把当前结果作为新输入再转一次，
    标准 → URL 安全 → 标准一键来回），切换操作时自动归一化互斥选项
    （`auto` 变体与 `hex` 输入编码只在各自适用的操作下出现）
  - 补 6 个单元测试用例、3 个契约测试用例、14 个前端表单纯函数用例与双语词条

- 工具目录扩容（工具总数 72 → **98**），新增 **26 个工具**，覆盖十个分类：
  - **文本类**（5）：`text-diff`（文本行级与 JSON 结构化差异对比）、`regex-validate`（只校验正则语法并给出错误位置）、
    `regex-build`（由结构化选项拼装正则并逐段释义）、`data-mask`（手机号 / 证件号 / 邮箱等敏感数据脱敏）、
    `text-stats`（字数、行数与字符构成统计）
  - **数据类**（8）：`id-validator`（身份证 / 信用代码 / 手机号 / 银行卡校验位计算）、`csv-convert`（CSV 与 JSON 互转）、
    `json-to-types`（由 JSON 样本生成 TypeScript / Go / Rust / Java 类型定义）、`mock-data`（按字段类型生成假数据）、
    `archive-inspect`（ZIP / TAR / GZIP 条目清单，含解压体积上限）、`file-analyze`（按魔数识别文件类型并给出摘要）、
    `wifi-qr`（访客 WiFi 接入二维码）、`id-generator`（UUID / ULID / 雪花 ID / NanoID 统一生成）
  - **系统类**（4）：`nginx-config`（全局与站点双模式配置生成）、`firewall-rules`（ufw / firewalld / iptables / nftables 规则生成）、
    `docker-compose-gen`（由服务定义生成 Compose 配置）、`lookup-table`（端口、退出码与时间戳格式速查）
  - **网络类**（2）：`device-headers`（按平台生成客户端请求头，并反向解析 User-Agent）、`ip-range-expand`（IP 段与 CIDR 互转及批量展开）
  - **格式化 / 编码 / 文档类**（3）：`color-convert`（颜色格式转换与 WCAG 对比度检查）、`html-escape`（HTML 实体编解码）、
    `markdown-convert`（Markdown 与 HTML 互转）
  - **加密 / 证书 / 密钥类**（4）：`password-policy`（口令策略合规检查）、`totp`（TOTP 生成与校验，附 RFC 6238 标准向量）、
    `cert-lifecycle`（证书有效期区间与到期倒计时）、`ssh-keygen`（OpenSSH 格式密钥对与 SHA256 指纹）
  - 新工具**零新依赖**：全部复用既有依赖树（含 `goldmark`、`golang.org/x/net/html`、`go-qrcode` 与 `tongsuo-go`）
  - 每个新工具均有**正例 + 反例**单元测试与**契约测试数据**；`totp` 另附 RFC 6238 标准向量，
    `ssh-keygen` 另附 OpenSSH 格式往返校验
  - 前端新增 26 个工具页（含共享组件复用）与齐备的双语词条（`zh-CN` / `en-US` key 集合一致）

- 新增两个**网络类**工具（工具总数 70 → 72），均**不出网**、纯查表：
  - `mime-lookup`（MIME 类型查询）：按扩展名查 MIME 媒体类型，或按媒体类型反查常用扩展名；
    接受 `png` / `.png` / `report.pdf` 与 `image/png`，媒体类型带参数时自动去掉参数；
    历史别名（如 `image/x-png`）归一到规范类型；未收录**不是**错误，返回 `matched: false`
  - `http-status`（HTTP 状态码查询）：按状态码（`100`–`599`）查原因短语与含义，
    或按关键字检索（同时匹配原因短语、中文说明与类别中文名，`not found` / `重定向` 都能用）；
    落在区间内但未收录的状态码仍给出所属类别，越界返回 `INVALID_FIELD` 且不回显输入
  - 两者的数据集是**内置快照**（`backend/internal/tools/network/dataset/*.csv`），
    **不**读取系统 MIME 数据库、**不**联网，响应带 `dataVersion` 便于追溯
  - 前端新增 `frontend/src/tools/network/mime-lookup` 与 `frontend/src/tools/network/http-status`，
    双语词条齐备（`zh-CN` / `en-US` key 集合一致）
- 设置面板新增「清理缓存」：一键恢复默认配置
  - 按 `toolbit.` 前缀删除语言、主题、主色、侧栏、分栏比例、收藏与最近使用，
    同时清空本源 Cache Storage；同域其他应用的存储不受影响
  - 两步操作（点「清理缓存」展开确认区，再点「清理并重载」），避免误触丢收藏
  - 清理后重新加载页面，页面上残留的工具输入与分栏比例一并复位
  - 顺带修正：首屏未把持久化的语言应用到 i18n，刷新后界面语言会回到简体中文
- 品牌标识（Toolbit 徽标）：矢量重绘，贴合品牌名语义
  - 图形为「T 型手柄 + 六角批头」：`T` 既是首字母，也构成 T 型螺丝刀轮廓；
    底端尖头六角是批头（bit），合起来正好是「Tool + Bit」
  - `frontend/public/favicon.svg` 为唯一矢量源；`favicon-32.png` / `favicon.ico` /
    `apple-touch-icon.png` 均由它生成，不手工维护第二套图形
  - `frontend/src/components/common/BrandMark.vue`：顶栏品牌标识组件，内联 SVG
  - 配色走新增的 `--tb-brand-from` / `--tb-brand-to` / `--tb-brand-fg` 令牌，
    **固定靛蓝**，不随主色切换 —— 徽标是品牌锚点
  - 顶栏原有的 `◆` 占位字符与 `.header__logo` 样式一并移除
- `deployments/Dockerfile`：四阶段构建（`tongsuo` → `frontend` → `backend` → `runtime`）
  - Tongsuo 8.4.0 在镜像内编译安装到 `/opt/tongsuo`（`--libdir=lib64 shared enable-ntls`），
    安装路径与 `tongsuo-go` 的 cgo 指令、rpath 严格一致
  - 源码包先按 sha256 校验再解包；基础镜像固定 digest
  - 运行镜像基于 `debian:bookworm-slim`，非 root（UID 10001），含 CA 证书与时区数据，
    只带二进制 + `/app/web` + Tongsuo 运行库，**不**含 Go / Node / 编译工具链
- `deployments/docker-compose.yml`：单容器编排，命名卷 `toolbit-data`、
  `cap_drop: ALL`、`no-new-privileges`、内存上限、日志轮转、`STOPSIGNAL SIGTERM`
- `deployments/.env.example`：16 个 `TOOLBIT_*` 与 6 个编排变量的默认值模板（无任何密钥）
- `.dockerignore`：排除依赖、构建产物、文档、测试与密钥
- `toolbit healthcheck` 子命令（`backend/cmd/toolbit/healthcheck.go`）：
  探 `http://127.0.0.1:<TOOLBIT_ADDR 端口>/readyz`，3 秒超时，非 200 退出 1、未知子命令退出 2，
  不输出响应体与配置值 —— 兑现 `docs/api/admin.md` §9.1 早已写明的契约
- Makefile 新增 `docker-build` / `docker-up` / `docker-smoke` / `docker-logs` / `docker-ps` /
  `docker-shell` / `docker-down` / `docker-clean`
- 前端体验改版：设计令牌、全局检索与工具页交互的一次性改造
  - 12 组主色预设（明暗双套 × 5 令牌），可在设置面板切换；
    语义色（`success` / `warning` / `danger` / `info`）**保持固定不随主色漂移**
  - 主色对比度门禁 `scripts/check-accent.mjs`：52 项 WCAG 对比度校验（阈值 4.5:1）、
    色板与令牌一致性校验、语义色漂移校验；已接入 `make lint`
  - 命令面板：`Ctrl/⌘ + K` 全局唤起，覆盖 70 个工具、10 个分类与 3 个内建页，
    中英文名任一命中即匹配，支持 `↑` `↓` 选择、`Enter` 打开、`Esc` 关闭、Tab 焦点陷阱
  - 全局快捷键：`/` 聚焦搜索、`?` 打开快捷键说明、`Alt+↑/↓` 在最近使用中切换
  - 全屏切换：顶栏按钮经 Fullscreen API 进入 / 退出全屏，不改 URL、不写存储
    （原「专注模式」靠 `?focus=1` 隐藏侧栏，与折叠侧栏按钮职责重叠，已移除）
  - 顶栏三段式布局：品牌贴左并与侧栏菜单对齐、搜索在视口内居中且加长、
    全屏 / 主题 / 设置图标贴右边缘
  - 侧栏字号整体上调：菜单项 14 → 15px，图标胶囊 26 → 28px，侧栏宽 260 → 272px
  - 工具页「使用说明 / 常见问题」改为标题即折叠开关，默认展开
  - 工具页双栏：仅 `wide` 工具在视口 ≥1280 时左右分栏，分隔条可拖拽，比例记忆在 `localStorage`
  - 双栏两列改为**等高**，并去掉左栏的内部滚动条（内容超出时由页面滚动）
  - 侧栏分固定区 / 滚动区：快捷入口、分类标题与过滤框固定，只有分类列表滚动
  - 过滤框下移到分类标题之下（它只筛分类下的工具）；分类标题右侧新增一键收起 / 展开全部
  - 分类下每个工具项右侧新增收藏星标（淡出，hover / 已收藏时可见，与工具页收藏同源）
  - 结果区结论徽章（通过 / 未通过 / 风险 / 未知）与网络类工具的汇总统计条
  - 结果区「作为新输入」按钮：把结果回填输入区（仅内存，不写任何存储）
  - 输入即时校验：纯前端语法检查（JSON / 十六进制 / Base64 / UUID），不发起网络请求
  - 可点击的快速参考面板：正则元字符、cron 表达式、进制写法一键填入
  - 共享组件补齐 10 个：`SensitiveInput` `FileTextInput` `JsonViewer` `ByteView`
    `Asn1Tree` `CertChainTable` `CertDetailDialog` `KeyValueTable` `DownloadButton`
    `ProgressStream`
  - 结果多视图页签：`json-format` 支持「原文 / 结构化」双视图
  - `autoRun` 死字段接通：22 个纯本地工具在参数变更后自动运行（400ms 防抖），
    敏感、出网与高成本工具一律不开启
  - `ssl-check` 综合评级（A+ / A / B / C / T）与逐项检查清单
  - 单元测试：命令面板 9 条、主色偏好 9 条、SSL 评级规则 7 条
- 侧栏导航改版：可扫读的图标轨道与悬浮子菜单
  - 折叠态收成图标轨道：分类只显示图标（不再显示两字缩写）；展开 / 收起带 180ms 宽度过渡，
    顶部标题与过滤框用 `grid-template-rows` `0fr`→`1fr` 同步收高，不再一跳到位；
    顶栏左段随侧栏同宽过渡，折叠按钮不会瞬移
  - 折叠态悬浮或聚焦分类图标弹出子菜单（`Teleport` 到 `body`，按视口坐标定位并做上下边界校正），
    列出该分类全部工具并展示一句话描述，悬停轨道与菜单之间留 120ms 关闭延迟
  - 悬浮子菜单的描述按需加载：`frontend/src/tools/toolDescriptions.ts` 用 `import.meta.glob`
    读取既有 `locales/<lang>/tools/<slug>.json`，只在悬浮某个分类时加载该分类的词条，
    不复制文案、不进初始包
  - 展开态工具项补齐图标：`frontend/src/tools/toolIcons.ts` 按 slug 登记，未知 slug 回落分类图标
  - 工具项 hover / 选中底色覆盖**整行**（含收藏按钮）；收藏星标 14 → 16px，工具页标题旁 17 → 20px
  - 分类子项去掉左侧引导竖线并整体左移；修掉「全部工具」在任意工具页都被判为激活（`/` 是路径前缀）
  - 工具页面包屑改为「首页 / 分类 / 工具名」，中间层可点回分类页
  - 顶栏品牌去掉「70 个 IT 工具」副标题，品牌名放大到 24px、徽标 28 → 30px
  - 顶栏伸缩按钮换成带方向的面板图标（`panel-collapse` / `panel-expand`）：展开态指向左（收起）、
    收起态指向右（展开）；窄屏抽屉同理
  - 「快捷」与「分类」两组之间加分隔线并留出组间距（`space-3` 上边距）；轨道态分隔线收窄为图标宽度
- 顶栏新增 GitHub 入口：项目仓库图标（实心剪影）新标签页打开，悬浮提示两行
  （「GitHub 仓库」+「项目开源，可用 Docker 在局域网内自行部署，数据不出内网」）；
  地址统一取 `frontend/src/config/site.ts` 的 `REPO_URL`，不另写死链接

### Changed（界面与视觉）

- `dns-servers` 支持**显示模式切换**：默认**卡片模式**（一家服务商一张卡，卡内按地址族
  列出端点，同一地址的 UDP / TCP 合并成一行），可切到**列表模式**（逐行成表，便于按列
  比对与整行复制）；两种视图共用同一套筛选条件，切换只影响呈现

- 图标改为**彩色**：不再统一成一个主色，改为每个分类、每个工具各有各的色调
  - 新增 **12 组固定色调**令牌 `--tb-tone-<名>` / `--tb-tone-<名>-soft`
    （`tokens.css`，明暗两套），与主色（`--tb-primary`）**正交**：主色负责交互高亮，
    色调负责图标识别
  - 新增映射表 `frontend/src/tools/tones.ts`（`CATEGORY_TONES` 分类 → 色调、
    `TOOL_TONES` 工具 → 色调，未登记时回落到所属分类）
  - 生效范围：工具卡片、分类标题、侧栏分类胶囊与工具项、分类页标题、工具页标题
  - `scripts/check-accent.mjs` 门禁扩展：新增色调对底色的 **4.5:1 对比度**校验，
    并校验色调**不随主色漂移**（12 组 / 24 项）
- 首页「全部工具」改为**按分类分组**展示：每个分类一节，组标题**可点击**进入该分类的
  工具列表页（`CategoryHeader` → 路由 `category`）；搜索时同样保持分组结构
  - 新增组件 `frontend/src/components/discovery/CategoryHeader.vue`，
    移除 `CategoryCard.vue`（其职责由分组标题承接）
  - 分类页标题增加带色调的分类图标胶囊

- `password-gen` 增强：新增**策略模板**（长度 / 字符类 / 排除项）、可发音口令与助记词口令，
  排除易混淆字符集（`I` `l` `O` `0` `1`）
- `jwt-codec` 增强：新增**非对称签名验证**（`RS256` / `RS384` / `RS512` / `PS256` / `PS384` / `PS512` / `ES256` / `ES384`），
  并输出签名算法与密钥匹配结论

- 部署产物目录由文档中的 `deploy/` 统一为 **`deployments/`**（`AGENTS.md`、
  `docs/architecture.md`、`README.md`、`.gitignore` 同步）
- `Makefile`：`docker-build` 目标补进文件头「常用目标」清单；该目标现在同样会在缺
  `deployments/.env` 时用模板生成一份，并在结束时回显构建出的镜像名
  （`docs/deploy.md` §1.1 与 §8 同步）
- 容器内路径口径统一：前端产物 `/app/web`、统计库 `/app/data/toolbit.db`
  （原先 `deploy.md` 写 `/app/web` + `stats.db`，`architecture.md` 写 `/app/wwwroot` + `toolbit.db`）
- `docs/standards/08-deploy.md`：阶段表、基础镜像选型、Tongsuo `--libdir=lib64` 约定、
  digest 固定口径、探针实现方式、compose 位置与禁止清单更新
- `docs/deploy.md`：Docker 章节改写为 `make docker-up` 为主线，补编排变量表与容器故障排查项
- `docs/api/admin.md` §9.1：补充探针地址来源、退出码与输出约束
- 字号体系整体上调一档（正文基准 14px → 15px），全站硬编码字号清零
- 工具卡片增加分类图标锚点，hover 响应主色并预取对应 chunk
- 侧栏 ≤900px 从「整块隐藏」改为抽屉；新增内联过滤框与筛选后的空分组清理
- 页面标题随路由更新（此前全部页面标题恒为静态 "Toolbit"）
- FAQ 与使用说明改为可折叠；`ToolPanel` 无参数时不再渲染空标题
- `KeyInput` 的口令输入改用 `SensitiveInput`，默认遮蔽并提供显示切换
- 首屏防闪烁：`index.html` 的 `<head>` 内联脚本在 Vue 之前应用已保存的主题与主色
- 新增 `noscript` 兜底；新增两枚 `theme-color` meta
- `CopyButton` 新增 `size` 属性，支持表格内的紧凑场景
- Element Plus 主色梯度改为由 `--tb-primary` 经 `color-mix()` 派生，不再写死

### 新增的本地存储键

- `toolbit.split`：工具页左右分栏的比例（`0.25` ~ `0.75`），属界面偏好
- `toolbit.view.dns-servers`：DNS 服务器目录的显示模式（`card` / `list`），属界面偏好

> 工具输入、密钥、证书与历史结果**一律不写**任何浏览器存储（见 [docs/privacy.md](docs/privacy.md) §5）。

## [0.7.0] - 2026-10-29

网络探测：出网能力就继，SSRF 防护全覆盖。
**新增 7 个工具**（累计 43 个已实现），`ct-search` 本版未实现。

本版引入统一的出网防护层 `netguard`，并把 `ssl-check` 做成 WebSocket 流式端点。

### Added

- 出网防护层 `backend/internal/netguard/`
  - 私网 / 回环 / 链路本地 / `0.0.0.0/8` / 运营商级 NAT / 文档与保留网段全部拦截
  - IPv4-mapped IPv6（`::ffff:127.0.0.1`）先还原再判定，无法绕过
  - 建连使用**已校验的 IP**（防 DNS rebinding），不二次解析
  - 端口白名单固定为 43 / 53 / 80 / 443 / 853，用户无法指定任意端口
  - 重定向逐跳校验，最多 3 跳；禁用环境代理
  - `TOOLBIT_NETWORK_ALLOWLIST` 支持精确主机名与 `*.suffix`
- 工具 `cidr-calc`：网段计算、地址范围反推、按前缀拆分；IPv6 大数以十进制字符串表达
- 工具 `dns-lookup`：`udp` / `tcp` / `dot` / `doh` 四种协议，逐服务器结果与耗时
- 工具 `dns-tester`：RDAP 优先、whois（TCP 43）回退；DNSSEC 逐级 DS 检查；PTR + 正向复核
- 工具 `ssl-check`：WebSocket 流式 TLS 探测，四个阶段的进度帧
- 工具 `cert-chain-fetch`：只呈现服务端实发链，附链摘要与验证结论
- 工具 `domain-verify`：`dns-txt` / `dns-cname` / `http-file` 三种方式
- 工具 `websocket-test`：浏览器原生直连，**无**后端端点
- WebSocket 端点 `GET /api/v1/tools/ssl-check/stream`
  - 首帧 5 秒超时、心跳 30 秒、空闲 60 秒兜底、总预算 30 秒
  - 同 IP 同时最多 1 条连接，超出在升级前返回 `429`
  - 关闭码：`1000` / `1008` / `1011`
- 前端 8 个工具页与 16 份双语词条；流式页面自带四态状态机
- 契约测试数据 5 份；`netguard` 与网络工具层单元测试

### Changed

- catalog 传输方式校正
  - `ssl-check` → `transport: websocket`（此前误标为 `json`）
  - `websocket-test` → `transport: client`（与「纯前端」的定义对齐）
  - `cert-chain-fetch` → `transport: json`，请求体上限降到 1 MiB
- 分发器按 `transport` 分流：`client` 工具返回 `404`，`websocket` 工具的 JSON 通道返回 `405`
- 端口**白名单**判定从字段校验下移到 `netguard`：字段层只校验范围，越界端口返回
  `SSRF_BLOCKED`，策略只有一个事实来源
- `toolset.Definitions` 需要注入出网守卫，进程入口与 API 测试共用同一份装配

### Fixed

- 修正若干工具在边界输入下的行为：CSV 转换方向此前调反、IP 区间倒置未被拒、
  CIDR 聚合产出多余网段、HTML 转 Markdown 丢失正文、Markdown 递归参数传递错误
- `totp` 在未显式指定 `digits` / `period` 时被误拒（校验早于默认值填充）
- `ssh-keygen` 的 RSA 私钥因 ASN.1 结构多出一个字段而无法解析

- `cidr-calc` 的地址族字段此前返回位宽（32/128），改为 `4` / `6`

### Known limitations

- `ct-search` **未实现**：公开证书透明度日志查询服务没有稳定 SLA，
  catalog 保留登记，调用返回 `NOT_IMPLEMENTED`
- TLS 客户端使用 Go 的 `crypto/tls`：仅限出网探测，链验证仍走 `pkisvc.VerifyChain`
  （条款见 `docs/standards/03-crypto.md`）
- 本地信任库可能缺失：`ssl-check` 届时只能判定链内自洽，
  响应里用 `verified` / `implicitTrust` 显式区分
- 系统解析器（`/etc/resolv.conf`）属运维配置，不做私网校验；
  用户自定义的 DNS 服务器仍要过出网防护
- TLS 1.3 的密码套件无法通过配置裁剪

---

## [0.6.0] - 2026-10-29

PKI 生成、吊销与容器：能签发证书、处理吊销，并读写 PKCS#12 / PKCS#7 容器。
**新增 12 个工具**（累计 36 个已实现）。

本版把 `pkisvc` 从「X.509 只读侧」扩展到**写侧**：CSR / 证书 / CRL 签发、
离线吊销判定、OCSP 请求与响应、PKCS#12 与 PKCS#7 容器。

### Added

- PKI 服务层新增 8 个文件（`backend/internal/pkisvc/`）
  - `certgen.go`：DN 构造（`TryAdd` 白名单）、随机序列号、
    **分步构建**的证书签发（`NewCertificate` → `Set*` → `Add*` → `Sign`）
  - `csrgen.go`：CSR 生成（`NewEmptyCertificateRequest` 分步构建）
  - `crlgen.go`：CRL 签发与吊销原因码白名单（拒绝保留值 7）
  - `revocation.go`：`RevocationList` 句柄与 `CheckRevocation`（**先验签后判定**）
  - `ocsp.go`：OCSP 请求生成与响应解析（含可选验签）
  - `pkcs12.go`：打包 / 解析 / 改密；口令错误按**操作名**判别
  - `pkcs7.go`：证书袋打包与提取
  - `store.go`：信任库句柄（每请求新建）
- 工具 `csr-gen`：PKCS#10 请求，按证书类型预设 KU / EKU
- 工具 `cert-gen`：自签或 CA 签发，SKID / AKID 自动补齐
- 工具 `crl-gen`：CA 签发 CRL，原因码白名单
- 工具 `revocation-check`：离线吊销判定（未验签时只报 `unverified`）
- 工具 `ocsp-request` / `ocsp-response`：OCSP 请求与响应（可选 `trustedRoots` 验签）
- 工具 `pfx-pack` / `pfx-parse` / `pfx-change-password`：PKCS#12 容器
- 工具 `p7b-pack` / `p7b-extract`：PKCS#7 证书袋
- 工具 `caa-gen`：CAA 记录生成（纯字符串拼装，不进 `pkisvc`）
- 前端 12 个工具页与 24 份双语词条；夹具 `frontend/src/tools/certificates/fixtures-v060.ts`
  （一次性生成的**测试密钥**，非真实密钥）
- 契约测试数据 12 份；服务层与工具层单元测试各新增一批用例
- 生成脚本 `scripts/gen-v060-fixtures.sh` / `gen-v060-contracts.py` / `gen-v060-web-fixtures.py`

### Changed

- **契约扩展**（只加**可选**字段）
  - `revocation-check` 新增 `issuer`（提供时先验签）、`atTime`
  - `ocsp-response` 新增 `trustedRoots`，响应新增 `signatureVerified`
- **契约收窄**
  - `cert-gen.templateCert` **只**复用公钥与有效期，**不**拷贝扩展
  - `crl-gen.revoked[]` **只**接受证书，去掉「按序列号吊销」选项
  - `revocation-check` 的 `status` 新增 `unverified` 取值；未验签时**绝不**返回 `good`
- 新增警告码 `CRL_UNVERIFIED`
- 路线图：`docs/roadmap.md` §9 全部任务勾选，§9.3 补 M-T9 – M-T12

### Fixed

- 口令错误判别不再依赖 OpenSSL 错误栈文本：该栈在成功调用后不会清空，
  同进程内前一次失败的条目会覆盖本次原因，导致「容器损坏」被误报成「口令错误」

### Known limitations

- `cert-gen.templateCert` **不拷贝扩展**：上游读证书只能拿到扩展 DER，
  没有「按 DER 添加扩展」的入口（见 `docs/upstream/tongsuo-go-issues.md` I-19）
- `crl-gen` **无法按序列号吊销**：上游 `CRLBuilder.Revoke` 只接受证书对象（见 I-20）
- 上游的便捷签发入口会**立即签名**，签名后 `Add*` 被「已签名锁」拒绝（见 I-21）；
  Toolbit 因此固定走分步构建
- `pfx-change-password` **只**支持本库打包的容器：上游 `PKCS12_newpass`
  无法对外部实现产出的容器改密（见 I-22）
- `p7b-pack` / `p7b-extract` **只做证书袋**：上游 PKCS#7 尚无签名 / 加密（见 I-11）
- 序列号上限 8 字节：上游用 `int64` 承载（与 I-18 同源），超出返回 `SERIAL_INVALID`
- `ocsp-response` 未提供 `trustedRoots` 时**不验签**，只解读响应内容

---

## [0.5.0] - 2026-10-29

PKI 解析与链验证：能读懂证书，并能判定一条链是否可信。
**新增 8 个工具**（累计 24 个已实现）。

本版把 `pkisvc` 从「密钥与格式」扩展到完整的 **X.509 只读侧**：
证书 / CSR / CRL 解析、链排序、链验证、链修复与 ASN.1 展开。

### Added

- PKI 服务层新增 8 个文件（`backend/internal/pkisvc/`）
  - `cert.go`：证书加载与解析、PEM / DER / base64 / hex 四种输入；
    主体 / 签发者 / 有效期 / 扩展 / SAN / KU / EKU / SKID / AKID；
    指纹支持 `MD5` / `SHA1` / `SHA256` / `SHA384` / `SHA512` / `SM3`
  - `pemder.go`：PEM 块拆分、类型过滤（cert / key / csr / crl）、PEM ↔ DER 互转
  - `csr.go`：CSR 解析与自签名校验；SAN 由扩展手工解析
  - `asn1.go`：DER 展开为 TLV 树 + 十六进制转储；调用上游**之前**自测深度 / 节点 / 体积
  - `chain.go`：AKID → SKID 优先的链排序与链拆分
  - `chainverify.go`：逐层验证、域名匹配、`X509_V_ERR_*` 结构化错误项
  - `chainrepair.go`：从中间证书与受信任根里补链
  - `crl.go`：CRL 解析（签发者 / 时间窗 / 编号 / 吊销条目）
- 工具 `cert-parse`：证书详情、有效性状态、指纹、原始 DER
- 工具 `csr-parse`：主体、SAN、公钥、扩展、挑战口令**存在性**、自签名校验结果
- 工具 `pem-der`：PEM ↔ DER 互转、标签识别、块数
- 工具 `asn1-view`：DER 结构树 + 十六进制转储（catalog 标记 `wide`）
- 工具 `cert-chain-parse`：链排序、是否已排序、是否缺根、是否自签名
- 工具 `cert-chain-verify`：链可信性、错误列表、逐张证书结论、域名匹配、隐含信任锚标志
- 工具 `cert-chain-repair`：补全缺失的中间证书（纯本地）
- 工具 `crl-parse`：CRL 签发者、时间窗、签名算法、编号、吊销条目
- 共享输入类型 `backend/internal/tools/pembundle.go`：`tools.PemBundle`，
  与 `KeyInput` 共用同一套传输层解码逻辑
- 前端 8 个工具页与 16 份双语词条；共享组件
  `CertTextInput.vue`（证书族输入）与 `CodeEditor.vue`（**自渲染**只读树 / hex 视图）
- 测试夹具 `backend/testdata/fixtures/pki/`（自签根 CA + 中间 CA + 叶证书 + CSR + CRL）
  与生成脚本 `scripts/gen-pki-fixtures.sh`；**不含任何私钥**
- 契约测试数据 8 份；服务层与工具层单元测试各 1 个文件

### Changed

- **契约扩展**（只加**可选**字段，不改已有字段语义）
  - `cert-chain-repair` 新增 `intermediates`
  - `cert-chain-verify` 的 `trustedRoots` 语义明确为「受信任根列表」
  - `cert-parse` 的 `fingerprints` 扩展为**全部**哈希算法
- `cert-chain-parse` 的 `ordered: false` **只**表示输入需要重排，**不是**错误
- `asn1-view` 的请求体上限由 8 MB 降为 **1 MB**（DER 展开的内存放大）
- 契约测试与 501 用例改为**从 `toolset.Definitions()` 推导**，
  新增工具时不再需要手改测试清单
- 路线图：`docs/roadmap.md` §8 全部任务勾选；§8.3 补 L-T9 – L-T11 三条技术决策

### Fixed

- `backend/internal/api` 的「未实现工具返回 501」用例改用**推导**出来的未实现 slug，
  避免新工具落地后用例失效

### Known limitations

- `cert-chain-verify` **没有系统信任根可用**：上游未暴露默认信任库
  （见 `docs/upstream/tongsuo-go-issues.md` I-17）。
  未传入受信任根时，链内的自签名根被当作**隐含信任锚**，
  此时 `valid: true` **只**说明链内自洽；响应里的 `implicitTrust` 标出这种情况
- `csr-parse` 的 CSR 句柄**无法显式释放**：上游 `CertificateRequest` 没有公开的
  `Close()`（见 I-15），只能依赖 `finalizer` —— v0.5.0 唯一一处句柄释放例外
- `crl-parse` 的吊销序列号**超过 64 位时输出空字符串**：上游用 64 位整数承载序列号，
  超长时溢出为 `-1`（见 I-18），工具**不**输出溢出的错误值
- `asn1-view` 的深度 / 节点上限由 **Toolbit 侧**测量实现（上游 `asn1.Parse`
  无上限参数，见 I-16）；契约约定的 64 层 / 10000 节点不变
- CSR 的 SAN 由扩展**手工**解析（上游未暴露 `SAN()` 方法），只覆盖
  email / DNS / URI / IP / RegisteredID 五类
- 证书签发、吊销判定、OCSP、PKCS 容器均在 v0.6.0 范围，本版**不含**

## [0.4.0] - 2026-10-29

密钥管理：交付密钥全生命周期（生成 → 转换 → 解析 → 运算 → 配对）。
**新增 6 个工具**（累计 16 个已实现）。

本版同时建立 v0.4.0 – v0.6.0 共用的底座：新增 `pkisvc` 密码学层与
`toolset` 工具装配层，把「密码学原语」与「密钥 / PKI 结构」分开。

### Added

- PKI 服务层 `backend/internal/pkisvc/`：密钥与 **PKI 领域**
  - `Generate`：RSA / SM2 / EC / Ed25519 / Ed448 / X25519 / X448；
    公钥是**独立持有**的句柄，可与私钥分别释放
  - `Convert`：PKCS#1 / PKCS#8 / SPKI / DER / PEM 互转；
    DER 源靠**试加载**识别编码，加密私钥转换后**保持加密**
  - `Inspect`：算法、类型、位数、曲线、公钥指纹（SPKI DER 的 SHA-256）与 RSA 私钥参数
  - `EncryptPrivateKey` / `DecryptPrivateKey` / `ChangePassphrase` / `ExtractPublicKey`
  - `Match`：私钥 ↔ 公钥 / 证书，依据公钥指纹判定
  - `JWKFromPEM` / `PEMFromJWK` / `XMLFromPEM` / `PEMFromXML`：RFC 7517 与 .NET `RSAKeyValue`
- 工具 `keygen`：7 种算法；`privateFormat` 支持 `pkcs8` / `pkcs1`；
  可选用口令加密私钥（AES-256-CBC / DES-EDE3-CBC）；生成走重操作信号量
- 工具 `key-convert`：格式互转 + 源密钥识别（算法 / 编码 / 是否加密 / 位数 / 曲线）
- 工具 `key-parse`：密钥元信息、RSA 私钥参数与规范化 PEM
- 工具 `key-ops`：加密、解密、提取公钥、修改口令
- 工具 `key-match`：私钥 ↔ 公钥 / 证书配对检测，给出双方公钥指纹
- 工具 `jwk-xml-convert`：JWK / PEM / XML 三向互转
- 工具装配层 `backend/internal/toolset/`：汇总各分类 `Definitions()`，
  进程入口与 API 测试共用；测试守住 slug 唯一与 catalog 登记
- 共享输入类型 `backend/internal/tools/bytes.go` `keyinput.go`：
  `tools.Bytes` 与 `tools.KeyInput`，各工具包用类型别名复用
- 前端 6 个工具页与 12 份双语词条；共享夹具 `frontend/src/tools/keys/fixtures.ts`
  （一次性生成的**测试密钥**，非真实密钥）
- 契约测试数据 6 份；服务层与工具层单元测试各 1 个文件

### Changed

- **架构**：新增 `backend/internal/pkisvc` 作为**第二个**允许 `import tongsuo-go` 的层；
  `AGENTS.md` §4.1 与 `docs/architecture.md` 的依赖图同步更新
- **依赖守卫**：`.golangci.yml` 的 `depguard` 规则由「仅 cryptosvc」改为
  「cryptosvc + pkisvc」双白名单；`no-stdlib-crypto` 新增 `crypto/x509` 禁令
- **catalog**：`revocation-check` 由 `rateClass: network` + `requiresNetwork: true`
  改为 `standard` + `false`——其契约自 v0.1.0 起就是**离线**的「证书 + CRL」判定
- **路线图**：`docs/roadmap.md` 新增 §6.8「v0.4.0 起的跨版本公共基座」，
  并把 §7 / §8 / §9 细化为与 v0.3.0 同构的可执行计划（交付物 / 技术决策 /
  分阶段任务表 / 完成标准 / 不在本版范围 / 风险）

### Fixed

- `backend/internal/api` 的两处「未实现工具返回 501」用例改用仍未实现的工具
  （`cert-parse` / `cert-chain-fetch`），避免 `keygen` 落地后用例失效

### Known limitations

- `keygen` 的 `count` 字段**当前只支持 1**：响应结构只能表达一把密钥，
  批量生成需要新增响应字段（属破坏性契约变更），已在
  `docs/api/tools/keys.md` 与 `docs/roadmap.md` §7.7 双处登记
- `keygen` 的 `publicFormat: pkcs1` 与 `key-convert` 的公钥 → `pkcs1`
  **暂不支持**：上游 `tongsuo-go` 缺 PKCS#1 公钥的导出 / 加载入口
  （见 `docs/upstream/tongsuo-go-issues.md` I-14）
- `jwk-xml-convert` 的 JWK 侧**只支持 RSA 与 EC**（上游无 OKP，见 I-12），
  XML 侧**只支持 RSA**（见 I-13）
- `p7b-pack` / `p7b-extract`（v0.6.0）**只做证书袋**：上游 PKCS#7 尚无签名 / 加密（见 I-11）

## [0.3.1] - 2026-10-28

密码学文件工具：交付 `sm4-file-crypt`，让大文件加解密可用。
**新增 1 个工具**（累计 10 个已实现）。

本版打通 multipart 通道：此前分发器只认 JSON，
既无法接收表单，也无法返回二进制流。

### Added

- 文件容器 `backend/internal/cryptosvc/tbfc.go`：`TBFC` 分块 GCM 容器
  - 头（22 字节）：magic `TBFC`(4) + version(1) + flags(1) + chunkSize(4) + baseNonce(12)
  - 块：`length`(4) + ciphertext + `tag`(16)；`length = 0` 表示结束
  - 分块 nonce：`baseNonce[0:8] || uint32be(chunkIndex)`
  - AAD：`容器头 || uint32be(chunkIndex)`，同时绑定容器头与块索引
  - 流式读写，内存占用约 2×chunkSize，与文件大小无关
- multipart 通道 `backend/internal/tools/multipart.go`
  - `MultipartRequest` / `MultipartResult` / `MultipartHandler`
  - `MultipartForm`：把 `multipart.Reader` 的顺序读取包装成「先收小字段、再收文件」
  - `SanitizeFilename` / `ContentDisposition`：文件名来自客户端，**不可信**，必须清洗
- 分发器分流 `backend/internal/api/dispatch_multipart.go`
  - 按 catalog 的 `transport` 分流：`multipart` 走表单 + 二进制流通道
  - 二进制响应不套信封，警告改走 `X-Warnings` 响应头
  - 失败时**仍返回 JSON 信封**：错误在响应头发出之前就能确定
- 工具 `sm4-file-crypt`：TBFC 容器，分块 GCM，100 MB 上限
  - 解密**先同步**校验容器头与第一块：密钥不对、容器被篡改、不是容器
    这三类错误因此返回干净的 JSON 错误，而不是「200 + 被截断的下载」
- 前端 `callToolBinary`：multipart 请求 + 二进制响应，带上传进度
- 共享组件 `FileDropZone`：点击选择 + 拖放，单文件
- 工具页 `sm4-file-crypt`：操作、密钥、基础 nonce、分块大小与拖放区；结果以「下载」给出
- 组合式函数 `useFileToolRun`：与 `useToolRun` 同构，但结果是二进制文件，额外提供上传进度
- 契约测试执行器支持 multipart 分支；契约数据落在 `backend/testdata/contract/sm4-file-crypt.json`

### Changed

- 密码学规范 `docs/standards/03-crypto.md` §11 重写：容器格式逐字节落档，
  补「首块预校验」「multipart 顺序约束」两节
- 加密 API 契约 `docs/api/tools/crypto.md`：`sm4-file-crypt` 章节按实现重写，
  含容器格式与错误码表
- 通用 API 契约 `docs/api/README.md`：`X-Warnings` 的格式明确为 JSON 数组；
  §8 补 `transport` 分流；§4.5 与 §12.4 补「文件必须是最后一个 part」
- 架构文档 `docs/architecture.md`：§4.1 双通道、§4.2 两种工具形态、§4.3 补文件容器
- 路线图 `docs/roadmap.md`：v0.3.1 补齐 8 项任务清单与完成标准

### 破坏性变更

- multipart 工具的**文件部分必须是最后一个 part**：客户端必须先发所有普通字段，
  最后再发文件。服务端读到文件后就无法回头取后面的字段
- multipart 工具的**失败响应仍是 JSON 信封**，不是二进制流；
  客户端必须按 `Content-Type` 分流

## [0.3.0] - 2026-10-28

密码学核心：国密能力就绪，建立 `cryptosvc` 服务层与句柄生命周期规范。
**新增 7 个工具**（累计 9 个已实现）。

### Added

- 密码学服务层 `backend/internal/cryptosvc/`：**唯一**允许 import `tongsuo-go` 的层，所有密码学运算在此转调 Tongsuo
  - `Session` 句柄作用域：LIFO 释放、`Close` 幂等、警告累积、重操作信号量（≤ 2）、orphan 记录
  - Session 经 `ctx` 传递，**不**改变 `tools.Handler` 签名
  - `Digest` / `MAC` / `SymEncrypt` / `SymDecrypt` / `Sign` / `Verify` / `AsymEncrypt` / `AsymDecrypt` / `ECDHSharedSecret` / `ECDHDerive` / `RandomBytes` 服务方法
  - 底层错误统一映射为 `toolerr` 错误码，不回显底层英文文本
  - 密钥封装 `PrivateKey` / `PublicKey`：显式 `Close`，源缓冲用后清零
- 编码服务层 `backend/internal/codecsvc/`：utf8 / hex / base64 / base64url 归一化与 PEM / DER 识别
- 加密类工具 `backend/internal/tools/crypto/`：
  - `hash-calc` —— SM3 / MD5 / SHA1 / SHA224 / SHA256 / SHA384 / SHA512 多算法摘要，弱哈希告警
  - `hmac-gen` —— HMAC-SM3 与 HMAC-SHA 系列
  - `password-gen` —— CSPRNG 密码生成，拒绝采样避免模偏差，附带熵估算
  - `symmetric-crypt` —— SM4 / AES，ECB / CBC / CTR / OFB / CFB / GCM，GCM 自动生成 nonce 并回传
  - `signature` —— SM2 / RSA / ECDSA / Ed25519 / Ed448 签名与验签
  - `asymmetric-crypt` —— SM2 / RSA 公私钥加解密
  - `ecdh` —— P-256 / P-384 / P-521 / X25519 / X448 协商 + HKDF 派生
- 前端 7 个加密工具页 `frontend/src/tools/crypto/`，含共享 `KeyInput` 组件（密钥只存于组件局部状态，**不**写浏览器存储）
- 双语词条：7 个工具的 `zh-CN` / `en-US` 十项字段全覆盖；词条一致性测试改为用 `import.meta.glob` 自动收集，新增工具无需再改测试
- 契约测试执行器 `backend/internal/api/contract_test.go`：遍历 `backend/testdata/contract/*.json` 校验状态码、错误码、响应数据与警告
- 上游能力缺口登记 `docs/upstream/tongsuo-go-issues.md`：10 条缺口的现象 / 期望 / 验收标准 / 下游影响
- CGO 构建基线：`Makefile` 新增 `check-tongsuo`，`CGO_CFLAGS` / `CGO_LDFLAGS` 指向 `/opt/tongsuo`，以 rpath 固定运行期库路径

### Changed

- 密码学规范 `docs/standards/03-crypto.md`：新增 §1.1 运算归属、对称加解密的「算法 × 模式 × 填充」支持矩阵、签名结构预校验规则、GCM nonce 回传约定
- 架构文档 `docs/architecture.md`：§4.3 服务层改为与实现一致的包级函数清单；新增关键决策 D11「密码学运算只转调，不自研」
- 加密 API 契约 `docs/api/tools/crypto.md`：逐字段对齐实现，新增算法支持矩阵与实现状态列
- 产品文档 `docs/tools.md`：加密章节新增状态列，移除未实现算法的承诺
- 路线图 `docs/roadmap.md`：v0.3.0 补齐 6 个阶段的任务清单与验收标准；新增 v0.3.1（`sm4-file-crypt`）
- 工程门禁 `.golangci.yml`：新增 `depguard` 规则 `no-stdlib-crypto`，禁止在 `cryptosvc` 之外导入标准库密码学包
- 协作契约 `AGENTS.md`：新增不变量 §4.15（密码学运算一律经 `cryptosvc` 转调）、两条禁止项与上游 issue 登记流程

### 破坏性变更

- 加密类 API 契约按实际实现收敛，**删除**以下尚未实现的承诺：
  - `symmetric-crypt`：`DES` / `3DES` 算法；AES 的 `OFB` / `CFB` 模式；AES 的 `zero` / `none` 填充
  - `asymmetric-crypt`：`ECIES` 算法；请求参数 `sm2Order` / `sm2Prefix04` / `sm2Format`（SM2 输出恒为 `C1C3C2` + `04` 前缀 + 裸格式）
  - `signature`：请求参数 `format` / `saltLength`；响应中的 `format` 字段（签名值改为 Base64 字符串）
  - `hmac-gen`：算法名改为 `HMAC-SM3` / `HMAC-SHA256` 等带前缀形式；移除文件输入
- `sm4-file-crypt` **未在本版交付**，端点返回 `501 NOT_IMPLEMENTED`，顺延至 v0.3.1
- `tongsuo-go` 能力缺口不做兜底：`DES` / `3DES` / `ECIES` / SM2 压缩点密文 / RSA-PSS 的 DER 形式**均不可用**，缺口登记在上游 issue 文档

### 依赖

- adds: `github.com/blue-cloud-net/tongsuo-go` v0.5.0

## [0.2.1] - 2026-10-28

前端骨架：让 v0.2.0 的后端链路在浏览器里跑起来。**不新增工具**。

### Added

- 前端工程脚手架（Vite 6 + Vue 3.5 + TypeScript 5.7 + Pinia + vue-router + vue-i18n + UnoCSS），Element Plus **按组件路径**引入
- 设计令牌与布局：`tokens.css` / `base.css` / `element-overrides.css`，`header` / `nav` / `main` / `footer` 地标齐备，「跳到主内容」链接可用
- API 客户端 `frontend/src/api/client.ts`：统一拆信封、`AbortController` 取消、超时归一化（`TIMEOUT`）、非 JSON 响应归为 `INVALID_RESPONSE`
- 目录 store 与发现页：首页 70 个入口 + 10 个分类、中英文名搜索、分类页、404
- 工具页骨架 `ToolPageLayout` / `ToolPanel` / `RunBar` / `ResultPanel` / `ErrorAlert` / `CopyButton` / `EncodingSelect`，四态齐备，`aria-live` 播报，`Ctrl` / `⌘ + Enter` 运行
- `base64` 与 `number-base` 两个工具页，含示例数据与「填入示例 → 运行 → 复制」全链路
- 双语词条：`zh-CN` 与 `en-US` 全覆盖（含 81 个错误码与警告码）
- 侧栏导航：`全部工具` / `最近使用` / `我的收藏` 三个特殊快捷入口，分类可折叠并展开工具列表
- 侧栏可折叠成图标轨道（仅图标 + 分类首两字），状态持久化；分类全部展开后菜单超出视口时**侧栏内部滚动且隐藏滚动条**
- 顶栏：主题切换改为图标按钮；语言与「跟随系统」收进设置菜单（Esc 关闭、点击外部关闭、关闭后焦点回到触发器）
- 工具页标题行新增收藏星标；新增 `/recent` 与 `/favorites` 两个页面
- 布局：侧栏为整列直通到底部（贴住视口底、带右边框），页脚只占内容列；页脚文案居中，含数据说明、版权、Apache-2.0 许可证、版本号（链接到发布记录）与 GitHub 仓库链接
- 站点常量集中在 `frontend/src/config/site.ts`（仓库地址、发布地址、版本号、版权年份），组件内不再写死
- 主题（`system` / `light` / `dark`）与语言切换，持久化并同步 `<html lang>`
- 体积预算脚本 `scripts/check-budget.mjs`：初始 JS < 250 KB（gzip）、单工具 chunk < 40 KB（gzip）
- `Makefile` 新增 `lint-web` / `test-web` / `build-web` / `check-budget`，并纳入 `verify`

### 依赖

- adds: `vue` 3.5.44
- adds: `vue-router` 4.6.4
- adds: `pinia` 3.0.4
- adds: `vue-i18n` 11.4.16
- adds: `element-plus` 2.14.7
- adds: `vite` 6.4.1
- adds: `vitest` 3.2.7
- adds: `unocss` 66.12.0

## [0.2.0] - 2026-10-28

后端骨架与基础设施。**不含任何前端产物**，前端骨架见 `v0.2.1`。

### Added

- 仓库拆分为两个独立构建单元：`backend/`（独立 Go 模块 `github.com/blue-cloud-net/Toolbit/backend`）与 `frontend/`（pnpm 项目）
- 工具目录内嵌：`backend/catalog/embed.go` 以 `//go:embed` 携带 `tools.yaml`，`internal/catalog` 负责解析与六类一致性校验
- 错误框架 `internal/toolerr`：67 个错误码 + 14 个警告码的注册表、统一 `Error` 类型与 `toolerr.From` 归一化
- 配置 `internal/config`：16 个 `TOOLBIT_*` 环境变量，非法值 fail-fast 且错误信息不含变量值
- 响应信封与中间件 `internal/httpx`：统一信封、requestId 透传与校验、安全响应头、访问日志、Body 限制、跨站校验、panic 恢复
- HTTP 分发器 `internal/api`：按 10 步顺序校验的统一端点、目录端点（`ETag` 协商）、限流（按 `rateClass` 五档分桶）、运维端点
- 统计落库 `internal/stats`：版本化迁移、异步批量写入、队列满丢弃计数、每日保留期清理
- 静态资源服务 `internal/webui`：缓存头、SPA 回退、路径穿越拦截、`/api/*` JSON 404
- 工具实现：`base64` 与 `number-base` 两个编码类工具，含契约测试数据
- 进程入口 `backend/cmd/toolbit/main.go`：配置装配、`SIGTERM` 优雅退出
- 工程门禁：`Makefile`（`make verify`）、`.golangci.yml`、`.editorconfig`

### Changed

- 重构路线图：[docs/roadmap.md](docs/roadmap.md) 拆分为 19 节，版本序列新增 `v0.2.1`（前端骨架）与 `v0.9.0`（统计体系），原「质量与硬化」顺延为 `v0.10.0+`
- `v0.2.0` 收敛为纯后端骨架（17 个 Issue 级任务），前端工作整体移入 `v0.2.1`
- 新增 `v0.9.0` 统计体系章节（9 个 Issue 级任务），涵盖访客标识、日聚合、公开统计端点与统计页

### 破坏性变更

- 目录布局：后端代码由仓库根移入 `backend/`，`catalog/tools.yaml` 移入 `backend/catalog/`，前端目录由 `web/` 改为 `frontend/`
- Go module 路径改为 `github.com/blue-cloud-net/Toolbit/backend`
- 68 个尚未实现的工具返回 `501 NOT_IMPLEMENTED`（catalog 仍返回全部 70 条）

### 依赖

- adds: `github.com/gin-gonic/gin` v1.12.0
- adds: `gopkg.in/yaml.v3` v3.0.1
- adds: `modernc.org/sqlite` v1.39.0
- adds: `golang.org/x/time` v0.12.0

## [0.1.0] - 2026-10-27

首个开发版本，仅包含工程地基与文档体系，工具尚未上线。

### Added

- 仓库骨架：`backend/cmd/toolbit`、`backend/internal/{api,catalog,codecsvc,cryptosvc,httpx,netguard,stats,toolerr,tools,webui}`、`frontend/`、`deploy/`、`catalog/`
- 文档体系：[README](README.md)、[AGENTS](AGENTS.md)、[架构总览](docs/architecture.md)、[开发规范](docs/standards/00-intro.md)、[API 契约](docs/api/README.md)、[工具规格](docs/tools.md)、[路线图](docs/roadmap.md)
- 工具目录 `backend/catalog/tools.yaml`：登记 70 个工具的分类、传输方式、限流档位与限额
- CI 工作流骨架：`ci`（lint / test）、`builder`（构建 Tongsuo 基础镜像）、`docker`（多架构镜像推 GHCR）
- 文档校验：Markdown lint、相对链接检查、catalog / 错误码 / 环境变量覆盖率检查

[0.3.1]: https://github.com/blue-cloud-net/Toolbit/compare/v0.3.0...v0.3.1
[0.3.0]: https://github.com/blue-cloud-net/Toolbit/compare/v0.2.1...v0.3.0
[0.2.1]: https://github.com/blue-cloud-net/Toolbit/compare/v0.2.0...v0.2.1
[0.2.0]: https://github.com/blue-cloud-net/Toolbit/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/blue-cloud-net/Toolbit/releases/tag/v0.1.0
