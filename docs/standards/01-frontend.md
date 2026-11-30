# 前端规范

> 状态：Draft ｜ 适用版本：v0.13.0 ｜ 最后更新：2026-11-23

适用目录：`frontend/`。

---

## 1. 技术栈与版本

- Vue 3.5（`<script setup>` + Composition API，**禁止** Options API）
- TypeScript 6.0，`strict: true`
- Vite 8
- Element Plus 2.14（**按需引入**，不整体引入）
- Pinia 4 / vue-router 5 / vue-i18n 11
- UnoCSS 66
- chart.js 4（**唯一允许的图表库**，仅统计页使用，见 §11）
- Node 22 LTS，pnpm 12

> TypeScript 当前锁定 6.x；升级主版本前必须验证 `vue-tsc`、ESLint 与构建兼容性，并通过 `make verify`。具体依赖以 `package.json` 与锁文件为准。
>
> Element Plus 的引入方式：
>
> - 允许按组件路径显式引入（`element-plus/es/components/button/index`）；
> - 允许经 `unplugin-vue-components` 的 `ElementPlusResolver` 自动引入；
> - **禁止**从 `element-plus` 根 barrel 或 `element-plus/es` 根入口引入 ——
>   实测会把整包打进 chunk（766 KB / 242 KB gzip），直接击穿体积预算。

新增依赖必须在 PR 描述中写明 `adds: <pkg> <version>` 与引入理由。

---

## 2. 目录结构

```text
frontend/src/
├── api/            # 与后端通信的唯一入口
├── components/
│   ├── common/     # AppIcon / BrandMark / ShortcutHelp
│   ├── layout/     # Header / Sidebar / Footer / SettingsMenu
│   ├── discovery/  # ToolCard / CategoryHeader
│   ├── search/     # SearchTrigger / CommandPalette
│   └── tool/       # 工具页专用共享组件（见下方清单）
├── composables/    # use* 组合式函数
├── config/         # accents.ts（主色预设的唯一真源）
├── layouts/        # DefaultLayout
├── locales/        # zh-CN/ 与 en-US/ 目录（common.json、home.json、tool.json、errors.json、tools/<slug>.json）
├── router/
├── stores/         # catalog / prefs
├── styles/         # tokens.css / element-overrides.css / base.css / forms.css
├── tools/<category>/<slug>/{index.ts,Tool.vue,example.ts}
├── types/          # 与后端 DTO 对齐的类型
└── views/          # 路由级页面组件
```

**共享组件清单（`components/tool/`）**

`Asn1Tree` `Base64FileInput` `ByteView` `CertChainTable` `CertDetail`
`CertDetailDialog` `CertDetailTabs` `CodeEditor` `CodeViewer` `CopyButton`
`DownloadButton` `EmptyState` `EncodingSelect` `ErrorAlert` `FileDropZone`
`FileTextInput` `JsonViewer` `KeyInput` `KeyValueTable` `LoadingSkeleton`
`MaterialInput` `ProgressStream` `QuickReference` `ResultPanel` `RunBar`
`SearchField` `SensitiveInput` `ToolPageLayout` `ToolPanel` `ValidityTrack`
`ValidationHint`

**组合式函数清单（`composables/`）**

`useAutoRun` `useCommandPalette` `useFileToolRun` `useGlobalHotkeys`
`useLiveFilter` `useToolRun` `useValidation`

**共享纯函数模块（`components/tool/`）**

`base64`（Base64 → 字节数组，供 `DownloadButton` 下载二进制产物）

**必须**

- 工具组件只放在 `frontend/src/tools/<category>/<slug>/`；
- 跨工具复用的组件放 `frontend/src/components/tool/`，**禁止**在工具目录内建「公共」组件；
- 与后端 DTO 对齐的类型放 `frontend/src/types/`，**禁止**在组件内重复定义请求/响应结构。

---

## 3. 命名

| 对象 | 约定 | 示例 |
| --- | --- | --- |
| 组件文件 | PascalCase | `ToolCard.vue`、`ResultPanel.vue` |
| 组合式函数 | `useXxx` | `useTheme.ts`、`useToolRun.ts` |
| Store | 小写单数或 `xxxStore` | `catalog.ts`、`prefs.ts` |
| 类型 | PascalCase + 语义后缀 | `ToolMeta`、`CertParseResult` |
| 常量 | SCREAMING_SNAKE | `MAX_FILE_BYTES` |
| CSS 变量 | `--tb-` 前缀 | `--tb-primary`、`--tb-bg` |
| i18n key | 点分层级 | `tools.symmetric-crypt.name` |

**禁止**在组件里出现中文标识符或拼音标识符。

---

## 4. 组件规范

### 4.1 通用

- **必须**为纯展示组件使用 `defineProps` + 类型化 props；禁止 `any`。
- **必须**提供 `aria-label` 或可见文本，图标按钮尤其如此。
- 交互元素**必须**可聚焦，焦点样式使用 `:focus-visible`。
- 列表**必须**使用语义标签（`ul/li`、`table`）或补齐 `role`。

### 4.2 工具页骨架

所有工具页**必须**复用同一骨架，不允许各写各的：

```text
ToolPageLayout
├── 标题行：图标 / 名称 / 描述 / 徽章 / 收藏 / 复制链接
├── ToolPanel
│   ├── 输入区（FieldRow / FileDropZone / KeyInput / MaterialInput ...）
│   ├── 参数区（按工具）
│   ├── RunBar：运行 / 重置 / 填入示例（示例 ≥ 2 条时降级为下拉菜单）
│   └── ResultPanel：idle / loading / success / error
└── 内容区：使用说明 / 输入输出说明 / FAQ / 相关工具 / 安全提示
```

- 标题行的**复制链接**按钮**必须**存在（`useCopy` + `window.location.href`），
  便于把工具页直接分享出去；**禁止**只靠地址栏复制。
- catalog 中 `sensitive: true` 的工具，标题下方**必须**渲染安全提示条
  （`tool.security.title` / `tool.security.body`）：写明「输入只在本次请求内使用、
  算完即丢、不保存不记录不回显」。该提示由 `ToolPageLayout` 统一渲染，
  工具页**禁止**各自再写一份。
- `RunBar` 的 `examples` 为**数据源**：长度 ≥ 2 时「填入示例」渲染为 `ElDropdown`
  并 `emit('fill', index)`，只有一条时才保留单击即填。
  **禁止**把多示例工具的示例写死成只填第一条（`@example="fillExample(0)"`）。

- 布局默认**单列上下**；catalog 中标记 `wide: true` 的工具在视口 ≥1280 时切换为左右分栏。
- 双栏时两列**等高**，且列内不设滚动条 —— 内容超出时由页面整体滚动。
- 工具页的「使用说明」与「常见问题」**默认展开**，标题本身即折叠开关（不再单列一个「展开 / 收起」按钮）。
- 侧栏分「固定区」与「滚动区」：快捷入口、分类标题、过滤框固定不动，**只有分类列表滚动**。
  过滤框只筛分类下的工具，因此置于分类标题下方；分类标题右侧提供一键收起 / 展开全部。
- 分类下的每个工具项右侧提供收藏按钮（淡出，hover / 已收藏时可见），星标状态与工具页标题旁的收藏一致。
- 工具项的 hover 与选中底色**必须**覆盖整行（含收藏按钮），不得只染链接部分。
- 分类下的工具项**必须**带图标：图标表是 `frontend/src/tools/toolIcons.ts`（按 slug 登记，
  未登记时回落到所属分类图标）；分类图标仍来自 catalog 的 `icon` 字段。
- 图标颜色**必须**按分类 / 工具取各自的色调，**禁止**统一成一个主色；
  色调表是 `frontend/src/tools/tones.ts`（见 §8.6）。
- 分类展开后的子项相对分类项缩进一级（**不画**引导竖线），层级靠子项自己的图标与缩进体现。
- 折叠态**必须**收成图标轨道（分类显示图标，不显示文字缩写），宽度变化带过渡；
  折叠时顶部标题 / 过滤框同步收高，不得整块瞬间消失。
- 顶栏的侧栏伸缩按钮**必须**用带方向的面板图标（指向动作结果：展开态指向左、收起态指向右），
  **禁止**再用汉堡图标 —— 汉堡表达「打开菜单」，无法区分收起与展开。
- 「快捷」与「分类」两组之间**必须**有分隔线与组间距，不得只用标题文字分隔。
- 折叠态悬浮或聚焦分类图标**必须**弹出子菜单：按视口坐标定位（`Teleport` 到 `body`，
  避免被侧栏 `overflow` 裁掉），列出该分类全部工具并显示一句话描述。
  描述**按需加载**，来源是既有 `locales/<lang>/tools/<slug>.json`，**禁止**另建一份文案。
- 工具页面包屑格式为「首页 / 分类 / 工具名」，中间层可点回分类页。
- 首页的「全部工具」**必须**按分类分组展示，组标题**必须**可点击进入该分类的工具列表页
  （`CategoryHeader` → 路由 `category`）；搜索时同样保持分组结构。
- 顶栏右段固定为 GitHub、全屏、主题、设置四个入口；GitHub 是**外链**
  （新标签页 + `rel="noopener noreferrer"`），地址取 `frontend/src/config/site.ts` 的 `REPO_URL`，
  悬浮提示**必须**说明「可自部署」（局域网 Docker 部署、数据不出内网）。
- 顶栏的主题按钮**必须**在「跟随系统 → 浅色 → 深色」三态间循环，
  图标分别用显示器 / 太阳 / 月亮并反映**当前**模式。
  两态快切（浅色 ↔ 深色）一旦点过就再也回不到「跟随系统」，
  手机上等于把用户锁死在固定主题。
- **窄屏（≤640px）顶栏必须收敛**：只保留品牌图标、搜索、主题、设置；
  品牌文字、GitHub 外链与全屏按钮**必须隐藏**。四入口全留会把品牌名挤成
  「蓝云工…」，且 GitHub 链接页脚已有、浏览器全屏在移动端意义有限。
- 移动端运行按钮**必须**吸底。
- **窄屏（≤640px）表单标题行必须允许换行**：字段名**禁止**被压成竖排单字
  （「证」「书」各占一行），放不下时整行换行；「格式」等下拉**必须**独占一行并铺满宽度，
  避免窄屏上溢出面板或只剩一个很小的点按目标（见 `MaterialInput` 的 `.material-input__head`）。
- 「一次取回全量、之后纯本地检索」的工具页（查表类）**不设** `RunBar`：
  页面进入即取数，键入即筛选，没有需要触发的动作。
  这类页面**必须**用 `useLiveFilter` + `SearchField`：
  - `SearchField` 自带字段标签、`<label>` 包裹与清空按钮，进入页面**必须**聚焦（`autofocus`）；
  - 筛选在**前端本地**完成，**禁止**每次输入都打后端；
  - 此类页面**不注册** `Ctrl/⌘ + Enter` 运行快捷键。

### 4.3 共享组件清单

| 组件 | 用途 |
| --- | --- |
| `EncodingSelect` | utf8 / hex / base64 / base64url 切换 |
| `SensitiveInput` | 遮蔽 + 显示切换（密钥、口令） |
| `KeyInput` | 私钥 / 公钥输入，自动识别 PEM/DER |
| `MaterialInput` | **通用**材料输入框，供所有以 PEM 文本承载的材料共用（证书 / CSR / CRL / P7B / PFX …）：**两个互斥入口**，一屏只渲染一个面板——「上传文件」（大拖放区）与「粘贴文本」（纯文本框），用分段控件（`ElRadioGroup` + `ElRadioButton`）切换，右侧是「格式」下拉；**禁止**做成「文本框上叠一个浮层 + 隐藏开关」——那种布局要靠「点哪儿都收起」的隐式规则维持，容易出现状态不闭环；文件选择用 Element Plus 的 `ElUpload`（拖放模式）作拖放区，拖入时嗅探 PEM / DER / base64 / 十六进制并自动切换格式，导入成功后自动切到「粘贴文本」面板；已导入文件显示为胶囊标签；`append` 让多文件追加成 bundle，`slug` 让体积上限取工具目录登记的请求体限额 |
| `FileTextInput` | 文件或文本二选一 |
| `FileDropZone` | 拖拽上传区，含大小与类型提示 |
| `CodeEditor` | 等宽多行编辑（Tab 处理、折行开关、可选行号）；行号是编辑框内的**窄轨**，与输入区共用同一外框，**禁止**做成并列的独立盒子。**必须**通过 `defineExpose` 暴露 `focusPosition(line, column)`、`getSelection()`、`replaceSelection(text)` 三个方法，供「定位并选中错误区间」「从结果回填输入」使用 |
| `SearchField` | 键入即筛选的搜索框（自带标签、清空按钮、可选自动聚焦） |
| `JsonViewer` | 折叠树形 JSON 展示；**必须**通过 `defineEmits` 发出 `copy-path` 与 `copy-value`（携带节点路径与节点值），供「复制 JSONPath」「复制该节点值」使用 |
| `ByteView` | 十六进制转储 |
| `Asn1Tree` | ASN.1 结构树 |
| `CertChainTable` | 证书链梯（叶 → 根的竖向链：角色徽标、有效期、剩余天数、指纹、连接诊断与详情入口；断链点就地标出） |
| `CertDetail` | 证书详情的**单区**展示：按 `section` 渲染一个区（摘要 / 名称与用途 / 标识与指纹 / 公钥 / 扩展 / 证书PEM） |
| `CertDetailDialog` | 证书详情弹窗（内容由 `CertDetailTabs` 渲染，弹窗只管开关与尺寸） |
| `CertDetailTabs` | 证书详情的分区页签容器（弹窗内用；分区与 `cert-parse` 结果区一致） |
| `ValidityTrack` | 有效期时间轴（按剩余天数推算已过去的比例，语义色仅 success / warning / danger） |
| `KeyValueTable` | 键值对展示（逐字段复制、语义色、可选 `hint` / `mono`） |
| `StatGrid` | 少量关键指标的卡片网格（网段、掩码、耗时、成败台数）；`copyable` 让卡片自带「复制该值」，长值用 `wide` 跨整行 |
| `ProductText` | **产物**文本展示：顶部一行标题 + 复制 / 下载，下方等宽文本块（超高可滚动）。供结果区的「产物」使用——密文、PEM、十六进制、生成的区域文件等**本质就是文本**的内容，**禁止**硬拆成表格 |
| `WarningList` | 警告 / 提示列表（单列等宽文本）。结果区里的 `warnings` / `notes` / `hints` 一律走它，**禁止**再手写 `<ul>`。提示是**给人读的说明**、不是产物，默认**不**逐条复制；确需逐条复制时显式传 `copyable` |
| `summary.ts`（工具函数） | `buildSummary(source, fields, { yes, no })` 按字段清单生成 `StatGridItem[]`（支持 `a.b` 点路径、`mono`、`level` / `levelBy` / `booleanLevel`、`wide`）；`listRows(values, key)` 把字符串数组转成单列表格行 |
| `DataTable` | 多记录列表表格（列定义 + 行数据 + 逐行复制 + 滚动区 + 语义色 / 彩色标签）；`copyColumns` 指定内嵌复制列（按钮贴值右侧，`copyColumn` 仍然兼容），`badgeCopy` 指定「点击徽标即复制」的列，`nowrap` 指定**禁止换行**的列，`breakAt` 指定**断行分隔符**（显示层插入零宽空格，复制仍为原文），`minWidth` 指定列宽下限；`clickable` 让整行可点击（触发 `row-click`，行获得 `role="button"` 与键盘焦点），用于「表格 → 选中该条目」这类行内导航 |
| `CopyButton` / `DownloadButton` | 复制（**图标式**，tooltip 固定为「复制」，结果用 `ElMessage` 提示） / 下载（文本走 `content`，**二进制产物**如 PNG 走 `base64`，解码逻辑见 `components/tool/base64.ts`） |
| `EmptyState` / `ErrorAlert` / `LoadingSkeleton` | 状态展示 |
| `ProgressStream` | 流式进度（ssl-check） |
| `DiffView` | 差异视图（`text-diff` 等）：统一 / 并排双视图、行号列、hunk 列表、上一处 / 下一处差异导航、**单侧为空**时的显式标注；窄屏（≤640px）自动由并排堆叠为统一 |
| `NextStepCard` | 「下一步」卡片：显示目标工具名、**推荐原因**与待交接字段预览；点击后**必须**先弹确认对话框，用户确认才跳转 |

**禁止**在工具组件内重复实现上述能力。

> `DataTable` 的滚动容器**必须**保持 `display: block`。UnoCSS 的 `.table` 工具类是
> `display: table`，调用方写 `<DataTable class="table">` 时会命中它；
> 若滚动容器跟着变成 table 盒子，`max-height` 与 `overflow: auto` 会同时失效，
> 长表格将撑开整页而不再在面板内滚动。
>
> `DataTable` 的**地址 / URL 列必须置 `nowrap`**。单元格默认 `overflow-wrap: anywhere`，
> 浏览器会认为该列可以窄到只剩一个字符，于是长地址被压成竖排单字（实测「地址」列
> 只剩 57px，IPv6 与 DoH 端点完全显示不全）。
>
> **窄屏（≤640px）的表格必须可读**：单元格最小宽度兜底（默认 `5.5rem`），
> 断行改为 `overflow-wrap: break-word` —— 长内容在语义分隔处折行，
> 而不是在字符中间硬断（竖排拆字的根因）。表格若仍宽于面板，
> 由滚动容器**横向滚动**承接，不裁切。
>
> **语义分隔处需要断行时必须声明 `breakAt`**：填入分隔符（如 `/`）后，
> 该字符后插入**零宽空格**（U+200B）作为断点。零宽空格**只影响显示**，
> 复制出去的一律是原文（`rawCellText`）。关键列另可用 `minWidth` 给可读宽度下限。

---

## 5. 状态管理

- **Pinia** 只放**跨路由共享**的状态：`catalog`、`prefs`（主题、主色、语言、侧栏折叠、收藏、最近）。
- **禁止**把工具的输入内容放进 Pinia 或任何全局 store。
- **收藏与最近使用只存 slug 列表**（`toolbit.favorites` / `toolbit.recent`），最近使用上限 12 条；**禁止**在其中附带任何输入、结果或时间戳以外的元数据。
- 所有写入 `localStorage` / `sessionStorage` 的键**必须**以 `toolbit.` 为前缀：设置面板的「清理缓存」按前缀批量删除，前缀不符的键不会被清理。
- 「清理缓存」**必须**二次确认，**必须**在清理后重新加载页面，让分栏比例等页面内状态一并回到默认。
- 工具内部状态用 `ref` / `reactive` / `computed` 局部管理。
- 组合式函数**必须**在卸载时清理副作用（定时器、事件监听、AbortController）。
- **跨工具交接只允许走内存**：由 `frontend/src/tools/handoff.ts` 这个专用 store 暂存**用户已确认**的字段。
  - 交接数据**禁止**写入 `localStorage` / `sessionStorage` / IndexedDB，也**禁止**进入 URL 查询串；
  - 字段**必须**走白名单（未登记的字段一律丢弃），暂存有 TTL（默认 60 s），**命中即清**；
  - 暂存**只服务于一次跳转**：跳往交接目标的那一次跳转保留暂存，离开来源工具路由去往别处时**必须**清除暂存；
  - 目标工具通过 `frontend/src/composables/useHandoff.ts` 在 `setup` 期消费一次，
    **只预填参数，不自动运行**——是否发起请求由用户决定。

---

## 6. API 调用

- 后端通信**只能**经过 `frontend/src/api/client.ts`。
- **禁止**在组件内直接 `fetch` / `XMLHttpRequest`。
- 客户端**必须**统一拆信封：读 `code` / `data` / `error` / `meta`，并把 `error.code` 映射为本地化文案。
- 请求**必须**携带 `AbortController`；组件卸载或用户重跑时**必须**中止上一次请求。
- 文件类工具用 `FormData`；二进制响应走 `blob()`。

---

## 7. 国际化

- **禁止**在模板或脚本中硬编码面向用户的文案。
- 文案一律走 `t('key')`；`zh-CN` 与 `en-US` **必须**成对存在。
- 工具文案 key 固定为 `tools.<slug>.*`，字段（**必须**与 [../i18n.md §4](../i18n.md) 一致）：

  | 字段 | 类型 | 说明 |
  | --- | --- | --- |
  | `name` | string | 工具名 |
  | `category` | string | 分类名（与 catalog 一致） |
  | `actions` | object | 操作按钮文案（键 = `operation` 取值） |
  | `fields` | object | 输入字段标签（键 = 请求字段名） |
  | `options` | object | 下拉 / 分组选项文案 |
  | `results` | object | 结果区标题与说明 |
  | `examples` | array | 示例数据（对应工具的 `example.ts`） |
  | `hints` | object | 字段级提示与安全提示 |
  | `faq` | `{q,a}[]` | 2–3 条常见问题 |

- 工具页通用 chrome 的 key 固定为 `tools.common.*`（原 `tool.*`）。
- **工具名称与描述单独放** `toolMeta.json`（`tools.<slug>.name` / `tools.<slug>.description`），
  **禁止**在 `tools/<slug>.json` 里再放一份 —— 详见 [../i18n.md §4.1](../i18n.md)。
- **名称与描述必须静态可得。** 工具卡片与折叠侧栏的悬浮子菜单在进入工具页**之前**
  就要显示它们，而 per-tool 词条那时尚未登记 → **禁止**依赖运行期登记的词条。
  侧栏 / 卡片 / 搜索 / 命令面板 / 工具页**共用同一份数据**（`src/tools/meta.ts`），
  保证各处文案逐字一致。
- 插值使用 `t('key', { n })` 形式，**禁止**字符串拼接。
- **引用的键必须真实存在。** 工具页里 `t('tools.<slug>.<path>')` 的字面量引用，
  **必须**在语言包中能查到，否则界面会直接显示原始键名。`frontend/src/i18n/usage.test.ts`
  会逐个校验这条规则，**禁止**绕过（改用变量拼 key 只会把问题藏起来）。
- 页签名（`ResultPanel` 的 `views`）**必须**放在语言包**顶层**的 `views` 分组，
  **禁止**塞进 `options`——放错层级时 `t()` 取不到，界面会显示原始键名。
  `views` 的**每个 `id`** 都**必须**有对应词条，即使该工具只有两个分区（两个分区平铺、不显示页签标题），
  词条仍然**必须**存在——`views` 是结果分区的**唯一声明**。
- 详见 [docs/i18n.md](../i18n.md)。

---

## 8. 样式与主题

### 8.1 设计令牌

所有颜色、间距、圆角、字号**必须**来自 `frontend/src/styles/tokens.css` 的 CSS 变量，**禁止**在组件里写死十六进制颜色。

| 组 | 变量 |
| --- | --- |
| 主色 | `--tb-primary` / `-hover` / `-active` / `-soft` / `-contrast` |
| 背景 | `--tb-bg` / `--tb-bg-elevated` / `--tb-bg-sunken` |
| 边框 | `--tb-border` / `--tb-border-strong` |
| 文字 | `--tb-text` / `--tb-text-secondary` / `--tb-text-tertiary` |
| 语义 | `--tb-success` / `--tb-warning` / `--tb-danger` / `--tb-info` |
| 品牌标识 | `--tb-brand-from` / `--tb-brand-to` / `--tb-brand-fg` |

- 浅色：`--tb-bg` = `#F7F8FA`、elevated `#FFFFFF`、border `#E5E7EB`、
  text `#111827 / #4B5563 / #6B7280`
- 深色：`--tb-bg` = `#0B0F17`、elevated `#111827`、sunken `#0F1520`、border `#1F2937`、
  text `#E5E7EB / #9CA3AF / #7D8799`
- **三级文字色同样承载真实文案**（计数、空态、次要操作），
  因此**必须**满足 WCAG AA 的 4.5:1，不得为了「更淡」而牺牲可读性：
  浅色 `#6B7280` 在 `--tb-bg` 上 4.55:1、卡片白底 4.83:1；
  深色 `#7D8799` 在 `--tb-bg` 上 5.29:1、`--tb-bg-elevated` 上 4.90:1。
  纯装饰性元素（分隔线、禁用态描边）才可低于该阈值。

### 8.2 主题

- 模式：`system` / `light` / `dark`，默认 `system`，浅色优先。
- 切换**必须**即时生效并持久化（`toolbit.theme`）。
- **必须**监听系统主题变化并实时跟随。
- **必须**同步 `<meta name="theme-color">`：移动端浏览器用它给地址栏 / 底部工具条上色，
  取值必须跟随**站内实际生效**的主题，而不是系统主题 ——
  用户把主题固定成深色而系统仍是浅色时，地址栏若按系统取色，
  就会出现「浅色地址栏 + 深色页面」的割裂。该 meta 只保留**一个**，
  由 `index.html` 的首屏脚本与 `prefs.applyTheme()` 同步改写。
- **必须**声明 `viewport-fit=cover`，并用 `env(safe-area-inset-*)` 让出刘海与手势条：
  顶栏 `padding-top`、吸底运行栏 `padding-bottom`、页末 `body` 底部内边距。
  非刘海设备的 inset 恒为 0，桌面布局不受影响。

### 8.3 主色

- 共 12 组预设：靛蓝 `#4F46E5`（默认）、蓝 `#2563EB`、GitLab 蓝 `#1F75CB`、天蓝 `#0369A1`、
  青绿 `#0F766E`、绿 `#15803D`、黄绿 `#4D7C0F`、琥珀 `#B45309`、橙 `#C2410C`、
  玫红 `#E11D48`、紫 `#7C3AED`、石墨 `#475569`。
- **禁止**提供任意 HEX 取色。
- 每组预设**必须**提供明暗两套令牌（`--tb-primary` / `-hover` / `-active` / `-soft` / `-contrast`），
  由 `:root[data-accent]` 与 `:root[data-theme='dark'][data-accent]` 两个作用域定义。
- 运行时写入 `--el-color-primary` 及 `light-3/5/7/8/9`、`dark-2`，使 Element Plus 组件跟随；
  派生值**必须**用 `color-mix()` 从 `--tb-primary` 计算，不得写死。
- 语义色（`success` / `warning` / `danger` / `info`）**必须**保持固定，**不随主色漂移** ——
  语义色承载状态语义，与品牌无关。
- 预设色**必须**通过 4.5:1 对比度校验（`scripts/check-accent.mjs` 门禁，检查明暗两套共 52 项）。
- 图标色调（§8.6）**必须**同样通过 4.5:1 对比度校验，且**不得随主色漂移**（同一门禁一并校验）。

### 8.4 其他

- 字体：系统无衬线（PingFang SC / Microsoft YaHei / Segoe UI）；等宽 `ui-monospace / Menlo / Consolas`。
- 字号（`--tb-font-*`）：11 / 13 / 14 / 15（基准）/ 16 / 18 / 20 / 24 / 30。
  **禁止**在组件里硬编码字号（§8.1）。
- 间距（`--tb-space-*`）：4 / 8 / 12 / 16 / 20 / 24 / 32 / 40 / 48。
- 圆角（`--tb-radius-*`）：6（控件）/ 10（卡片）/ 14（面板）/ 999（胶囊）。
- 阴影（`--tb-shadow-sm/md/lg`）：元素与浮层的层次依据，**禁止**硬编码 `box-shadow`。
- 断点约定：640 / 768 / 900 / 1024 / 1280 / 1536；
  **禁止**出现未登记的魔法数字。
- 动效：150–200ms `ease-out`；**必须**响应 `prefers-reduced-motion`。
- **表单控件宽度必须受控**（`styles/forms.css`），**禁止**让单行控件撑满面板：
  - `field__select` 上限 240px、`field__number` 上限 160px；
  - `.field-row` 内的字段默认 `flex: 0 1 240px`、上限 240px；
  - 需要占满剩余空间的字段加 `.field--grow`（`flex: 1 1 320px`，不限上限）；
    窄字段（端口号、位数、选项开关）加 `.field--narrow`（上限 140px）；
  - 含 `.field__textarea` 的字段自动占满整行（`flex-basis: 100%`）。
  多行文本、代码块、材料输入是**天然占满整行**的例外，不得收窄。

### 8.5 品牌标识

- 徽标图形**必须**是矢量（`frontend/public/favicon.svg` + `frontend/src/components/common/BrandMark.vue`），
  **禁止**使用位图、图标字体或外链图片。
- 图形语义**必须**贴合品牌名「蓝云工具箱」：**蓝云 + 扳手** ——
  云是「蓝云」，扳手是「工具」；两者交叠，就是一只工具箱。
- 配色**必须**走 `--tb-brand-*` 令牌，**固定靛蓝**，**不随主色（§8.3）切换** ——
  徽标是品牌锚点，在任意主色与明暗主题下都保持同一识别度。
- 栅格产物（`favicon-32.png` / `favicon.ico` / `apple-touch-icon.png` / `app-icon-512.png`）
  **必须**由同一份矢量源生成，**禁止**手工维护两套图形。
- 字形路径**必须**以 `<g transform>` 缩放平移，**禁止**把缩放烘进 path 坐标 ——
  烘进去会让圆角与笔画在换尺寸时走样。
- 徽标底板**必须**是独立的 `<rect rx>`，**禁止**把底板与字形并进同一条路径 ——
  否则圆角外的背景会被描成白边。
- `index.html` **必须**声明 `rel="icon"`（SVG + PNG）与 `rel="apple-touch-icon"`。

### 8.6 图标色调

图标颜色是**展示层**选择，与主色（§8.3）**正交**：主色负责交互高亮（hover、选中、按钮），
色调负责图标识别。图标**禁止**统一成主色，**必须**每个分类、每个工具各有各的颜色。

- 色调共 12 组固定色板（浅色前景色）：
  靛蓝 `#4F46E5`、蓝 `#1D4ED8`、天蓝 `#0369A1`、青 `#0E7490`、青绿 `#0F766E`、绿 `#166534`、
  黄绿 `#3F6212`、琥珀 `#92400E`、橙 `#9A3412`、玫红 `#BE123C`、紫 `#7C3AED`、石墨 `#475569`。
- 每组提供两个令牌：`--tb-tone-<名>`（图标前景色）与 `--tb-tone-<名>-soft`（图标底色），
  明暗两套分别定义在 `tokens.css` 的 `:root` 与 `:root[data-theme='dark']`。
- 色调**固定**，**不随主色切换** —— 色调承载「这个图标是什么颜色」的身份信息，
  与品牌主色是两回事。
- 色调到分类 / 工具的映射表是 `frontend/src/tools/tones.ts`：
  - `CATEGORY_TONES` —— 分类 slug → 色调；
  - `TOOL_TONES` —— 工具 slug → 色调（未登记时回落到所属分类，再回落到 `slate`）。
- 组件**禁止**写死颜色值；用 `toneStyle(tone)` 把 `--tb-tone` / `--tb-tone-soft`
  绑定到 `:style`，再在样式里用 `var(--tb-tone)` 取色。
- 新增工具**必须**在 `TOOL_TONES` 登记色调，否则会沿用分类色，与同分类其他工具撞色。

### 8.6.1 Element Plus 样式接入

- 组件样式**必须**确认真的打进产物，不能只看「import 了 `style/css`」：
  Element Plus 的 `radio/style/css.mjs` **只**引了 `el-radio.css`，
  `el-radio-button.css` 不在其中 —— 不单独引入的话，
  分段控件（`ElRadioButton`）会退化成两个原生单选圆点。
  该文件在 `styles/element-overrides.css` 里**统一引入一次**。
- 主题变量覆盖**必须**写在 `:root:root` 作用域下（见本文件开头说明），
  否则会被 Element 自带的主题变量盖掉。
- 深色主题下控件描边**必须**用 `--tb-border-strong`：
  `--tb-border`（#1F2937）与卡片底色（#111827）只差几个色阶，
  输入框、下拉框、单选 / 复选框的边框会等于消失。
- **深色主题必须同时覆盖 Element 的「派生色」。** Element Plus 的深色变量表
  （`element-plus/theme-chalk/dark/css-vars.css`）在本项目**没有**引入，
  因此 `--el-color-error-light-9` 之类的浅色派生值在深色下仍是浅色：
  `ElAlert type="error"` 会出现一块**浅粉**底，`ElSkeleton` 用的 `--el-fill-color`
  也会是浅灰白块。
  `styles/element-overrides.css` 因此**必须**自行补齐：
  - `--el-fill-color`（骨架屏 / 填充块底色）指向 `--tb-bg-sunken`；
  - `success` / `warning` / `danger` / `error` / `info` 五族语义色的
    `light-3 / 5 / 7 / 8 / 9` 全部由 `color-mix()` 从 `--tb-<语义>` 现场派生
    （明色混白、深色混 `--tb-bg`），**禁止**留下浅色主题的常量。
  - 深色主题的**主按钮文字色**必须接 `--tb-primary-contrast`：
    深色主题的主色本身是浅色（`#a5b4fc`～`#fbbf24`），
    而 Element 的 `.el-button--primary` 把文字色写死为 `--el-color-white`（白字），
    白字压浅色主色只有 1.51:1（lime）～ 2.72:1（violet），远低于 AA 的 4.5:1。
    覆盖**必须**写在 `.el-button--primary` 上：写在 `:root` 上会把默认按钮的文字色一起改掉。
  - 主按钮的文字色覆盖**必须按变体分开**，三者底色完全不同：
    - **实心**（默认）：底色是主色本身（浅），文字接 `--tb-primary-contrast`（近黑）；
    - **plain（朴素）**：底色是主色的 10% 淡色（深色主题下近黑），
      文字必须是**主色本身**；悬浮时底色翻成主色（浅），文字才换成 `--tb-primary-contrast`；
    - **text / link**：底色透明，文字始终是主色本身。

    把三条写成一条（`--tb-primary-contrast` 无差别套给所有变体）会让 plain 按钮变成
    「近黑字压近黑底」（对比度 1.0:1，文字彻底不可见，只有悬浮时底色变浅才显形），
    text / link 变体同样会在深色下消失。
    `scripts/check-accent.mjs` 的第 6、7 项**必须**守住这条规则。

### 8.7 图标来源

- 图标**必须**来自 **Iconify** 生态（<https://iconify.design/>），经 `@iconify/vue` 的**离线**
  入口（`@iconify/vue/offline`）渲染；**禁止**再手写内联 path 图标表。
- 图标集**必须**风格一致：24×24 网格、纯描边、圆角端点。当前为 `lucide`（主用，ISC）
  与 `tabler`（补齐 Lucide 缺的领域图标，MIT），两者描边宽度均为 2。
- 图标名格式是 `图标集:图标名`（如 `lucide:key`），**必须**真实存在于对应图标集；
  不存在的名字**必须**在构建期失败，而不是渲染空白。
- 图标数据**必须**裁剪后随包发布：全量集合约 2 MB，会击穿体积预算（§11）。
  裁剪脚本是 `scripts/gen-icon-data.mjs`，产物为 `frontend/src/icons/icon-data.json`，
  由 `pnpm gen:icons` 生成。生成时机**统一**由 `frontend/vite.config.ts` 里的
  `iconDataPlugin` 触发（挂在 `configResolved`）：`dev` / `build` / `test`
  都加载同一份 vite 配置，因此三者自动共享这一个触发点，
  **禁止**再为每个命令各挂一个 `pre*` 钩子。
- **禁止**运行时访问 Iconify API —— 离线可用是硬要求。
- 统一出口是 `frontend/src/components/common/AppIcon.vue`：
  组件**禁止**直接内联 SVG path，**必须**经它渲染。
- 新增工具**必须**在 `frontend/src/tools/toolIcons.ts` 登记图标名，且**必须**与同分类其他工具不同 ——
  侧栏子项、折叠态悬浮菜单、首页 / 分类页的**工具卡片**、工具页标题都靠它区分条目。
- 工具卡片**必须**渲染**工具自己的**图标（`toolIcon(slug, 分类图标)`），**禁止**直接渲染分类图标 ——
  否则同一分类下的卡片会整片重复。分类图标只用于分类卡、分类页标题与折叠态轨道。
- 两个图标名**禁止**渲染出同一个图形：Iconify 的 alias 只是父图标的别名（如 `lucide:fingerprint`
  就是 `lucide:fingerprint-pattern` 的别名），挂到不同工具上看起来仍是同一个图标。
  由 `frontend/src/tools/toolIcons.test.ts` 按**渲染结果**校验（比较图形而非名字）。
- 图标裁剪脚本 `scripts/gen-icon-data.mjs` 只统计**代码里**的字符串字面量：
  注释与文档字符串里提到的图标名不是引用，既不进产物也不参与校验。

---

## 9. 表单与输入

- 标签**必须**与输入框关联（`el-form-item` 的 `label` + `for`）。
- 校验错误**必须**显示在字段附近，**禁止**只用 `el-message`。
- 数字输入**必须**限制范围与步长，并在 UI 上体现默认值。
- 密钥、口令类输入**必须**使用 `SensitiveInput`，默认遮蔽。
- **禁止**把任何工具输入写入 `localStorage` / `sessionStorage` / IndexedDB。
- `Ctrl/⌘ + Enter` 运行快捷键由 `RunBar` **统一**实现：它在 `window` 捕获阶段监听该组合键
  并 `stopPropagation()`，因此焦点在工具页任意控件（文本域、`CodeEditor`、普通输入框）内都有效，
  且一次按键只触发一次运行。
- 工具页**禁止**再各自绑定 `Ctrl/⌘ + Enter`，避免一次按键重复执行。
- 查表类工具（键入即筛选、纯本地过滤）**不设** `RunBar`，因此**不注册**该快捷键。
- **空白输入不打到后端。** 必填项为空（文本类用 `trim()` 判定）时，
  `RunBar` **必须**传 `:disabled`，让运行按钮与 `Ctrl/⌘ + Enter` 一起被挡住。
  `RunBar` 之外的**第三条触达路径**同样要拦：工具页若自带输入框上的
  `@keydown.enter`（`RunBar` 的快捷键监听在 window 捕获阶段，禁用时只是 `return`，
  **不会** `stopPropagation`），或该工具开了 `useAutoRun`，则 `run()` 首行**必须**
  再守一道（`if (!canRun.value) return`），`useAutoRun.enabled` **必须**同步判空。
  **禁止**把合法的 `0`、空枚举等误判为空白。
- `CodeEditor` 的 `Tab` 可插入缩进，但**必须**提供 `Shift+Tab` 离开及关闭 Tab 捕获的键盘路径和提示，禁止造成焦点陷阱。

---

## 10. 结果展示

- 结果区有四种状态：`idle` / `loading` / `success` / `error`。
- 成功后**必须**滚动到结果区，并通过 `aria-live` 播报结果摘要。
- 错误**必须**内联展示（`ErrorAlert`）：错误码 chip + 本地化文案 + 重试按钮；**禁止**只用弹窗。
- 结果**必须**提供复制；文件类结果**必须**提供下载并显示文件名与大小。
- **复制按钮按「值不值得整体复制」决定落点。** 结果整体**就是一个**值得整体复制的产物
  （一段密文、一份 PEM、一次转换的输出、一次证书链抓取）时，才在 `ResultPanel` 顶栏放复制
  （即传 `text`）；结果是由一堆指标 / 表格 / 明细拼成的**报告**时，**必须**把复制下沉到具体项
  ——`StatGrid` 的 `copyable` 卡、`DataTable` 的 `copy-column`、`KeyValueTable` 的逐行复制、
  `ProductText` 的复制——并用 `ResultPanel` 的 `copyable: false` 关掉顶栏复制。
  **同一份内容禁止在两处都出现复制按钮。**
- `meta.warnings` **必须**以醒目的非阻断提示展示（如 `INSECURE_ECB`）。
- **多字段结果禁止压成文本。** 少量字段（网段、掩码、指纹、结论……）**必须**用 `KeyValueTable`
  或 `StatGrid`；多条记录（证书链、吊销条目、DNS 记录、扩展、各解析器）**必须**用 `DataTable`
  或 `CertChainTable`。**禁止**在 `resultText` 里拼 `key: value` 行再把结构化信息塞进单一文本块。
- **摘要区分两段：短值进卡片，长值进明细表。** 指标多于 6 张、或值明显超出小卡片容量时，
  `StatGrid` 只保留**短值**（数量、布尔结论、枚举结论），其余（主体、签发者、有效期、
  错误列表、多值拼接）移进 `KeyValueTable` 明细表 —— 与 `CertDetail` 的摘要区同版式。
- **`StatGrid` 的长值必须标 `wide`。** 整串 User-Agent、IP 列表、地址列表、DN、时间串、
  多值逗号拼接等放进小卡片会被折成好几行；这类卡片标 `wide: true` 跨整行。
- **摘要与产物同页展示，不拆页签。** `ResultPanel` 的 `views` **≤ 2 个分区**时（常见的「摘要 + 产物」）
  **必须**平铺在同一页：摘要在上、产物在下；**禁止**为这两个分区开页签（结果一眼可见，不必来回切页签）。
- **三个及以上分区才用页签。** `ResultPanel` 的 `views` ≥ 3 时才渲染页签，页签标题取 `views[].label`，
  默认停在第一个分区。**平铺模式下 `label` 不参与渲染，可以省略**（`label` 是可选字段）；
  省略时页签回落到 `id`，所以 ≥ 3 分区的工具**必须**提供 `label`。
- **产物区用 `ProductText`，不要裸 `<pre>`。** `ProductText` 自带标签行与复制 / 下载按钮；
  只有确属「就是一段文本」时才直接写 `<pre class="product">`（如 HTML 预览这类需要保留原始排版的场景）。
- **摘要区的字段用 `summary.ts` 生成。** `buildSummary(data, fields, { yes, no })` 支持点路径取值与
  布尔值的语义色（`booleanLevel` / `levelBy`），**禁止**在工具页手写 `label / value` 数组再逐个判断空值。
- **警告与提示用 `WarningList`。** `warnings` / `notes` / `hints` 一律走它，
  **禁止**在结果区手写 `<ul>` 或 `class="detail"` 之类的自造列表。提示**默认不带复制按钮**
  （它是说明，不是产物）；确需逐条复制时显式传 `copyable`。
- **禁止自造结果列表布局。** 字段和值的结果列表统一使用
  `StatGrid` / `KeyValueTable` / `DataTable` / `ProductText`；新增工具**不得**再引入同类手写样式。
- **复制能力不得缩水，但「整体复制」不是默认项。** 结果确是单一产物时，`resultText`
  **必须**提供（顶栏复制 / 下载、`useAsInput` 回填都靠它）；结果只是报告时**不**传 `text`，
  复制改由具体项承担（见上文「复制按钮按值不值得整体复制决定落点」），
  此时**必须**确认结果区里至少有一处可复制该值（`ProductText` / `DataTable` 复制列 /
  `KeyValueTable` 行内复制 / `StatGrid` 的 `copyable`），**禁止**把工具的复制能力一并删掉。
- **结构化已覆盖的内容不再重复展示。** 结果以 `DataTable` / `KeyValueTable` / `StatGrid` 呈现且覆盖同样内容时，
  原始文本**必须**用 `ResultPanel` 的 `hideText` 隐藏（仍作复制 / 下载数据源）；
  **禁止**出现「一大段文本 + 下方表格」的堆叠。
- **语义色只能来自共享组件。** 取值范围是 `DataTable` 的 `cellLevels` / `row.level` / `badges` 与 `StatGrid` 的 `level`；
  需要「彩色标签」时用 `DataTable` 的 `badges`，**禁止**在工具页自造颜色（如 `#4caf50`），也**不引入** `ElTag`。
- 页签选中项**禁止**持久化（不写 `localStorage` / `sessionStorage`），刷新后回到默认页签。
- **下载必须覆盖文本与二进制两类产物。**
  - 文本产物走 `DownloadButton` 的 `content`，**必须**给出明确的文件名与 mime（如 `decoded.txt`、`chain.pem`）；
  - 顶栏下载的**正文与产物不是同一份内容**时（如「摘要 + 原始 JSON」），
    **必须**用 `ResultPanel` 的 `downloadContent` 给出真正的产物，
    **禁止**让下载到的是摘要却挂了产物的文件名与 mime；
  - 二进制产物**必须**提供下载：后端返回 base64，前端走 `DownloadButton` 的二进制通道（`components/tool/base64.ts`），
    **禁止**把二进制只渲染成文本而不给下载；
  - 解码出的字节**不是合法 UTF-8** 时，**禁止**用 `String(bytes)` 转换（会把字节替换成 `U+FFFD`），
    **必须**走后端 base64 通道以保证字节无损。

---

## 11. 性能预算

| 项 | 预算 |
| --- | --- |
| 初始 JS（gzip） | < 250 KB |
| 单工具 chunk（gzip） | < 40 KB |
| 统计页 chunk（gzip） | < 120 KB |
| 首屏可交互 | < 2 s（本地网络） |

- **必须**路由级懒加载。
- **必须**按分类拆 chunk（`manualChunks`）。
- **禁止**引入图标字体、Web 字体；图标只走 SVG（Iconify 离线集合，见 §8.7）。
- **图表库只允许 `chart.js` v4**，且仅用于统计页：
  - **只**注册折线（line）与柱状（bar）两种图表；
  - **必须**在统计页 chunk 内引入，**不得**进入初始 JS 或任何工具 chunk；
  - **禁止**引入第二个图表库。
- 工具卡片 hover **应当**预取对应 chunk。
- CI **必须**检查 `dist` 体积预算。

---

## 12. 可访问性

- **必须**提供 `header` / `nav` / `main` / `footer` 地标与「跳到主内容」链接。
- 命令面板与抽屉**必须**实现焦点陷阱与关闭后焦点返回。
- 搜索结果**必须**支持 `↑` `↓` 选择、`Enter` 打开、`Esc` 关闭。
- 所有图标按钮**必须**有 `aria-label`。
- 状态变更**必须**通过 `aria-live` 播报。
- 快捷键：`Ctrl/⌘ + K` 打开搜索、`Ctrl/⌘ + Enter` 运行、`Esc` 关闭、`/` 聚焦搜索。

---

## 13. 测试

- 组合式函数、工具组件、API 客户端**必须**有单测（Vitest + `@vue/test-utils`）。
- 组件测试**必须**覆盖：正常渲染、错误态、loading 态。
- **禁止**在测试中依赖真实网络；用 `vi.mock` 拦截 `api/client`。
- 端到端（Playwright）**必须**覆盖：全部工具路由可达、首页搜索→工具页→运行→复制链路、语言与主题切换。

---

## 14. 禁止清单

- ❌ Options API。
- ❌ `any`（除确有必要的外部类型断言）。
- ❌ 在组件内 `fetch`。
- ❌ 硬编码颜色值与用户可见文案。
- ❌ 把工具输入写入任何本地存储。
- ❌ 引入图表库 / 图标字体 / Web 字体。
- ❌ 复制外部项目的代码、样式或文案。
- ❌ 在本仓库任何文件中提及参考项目名称。
