/**
 * 图标集装载（Iconify 离线模式）。
 *
 * 图标来自 **Iconify** 生态：<https://iconify.design/>。
 * 选用的两套图标风格一致 —— 24×24 网格、纯描边（stroke 2）、圆角端点：
 *
 *   - `lucide` —— 主用，ISC 许可
 *   - `tabler` —— 补齐 Lucide 缺的领域图标（ASN.1 / Protobuf / HTML 等），MIT 许可
 *
 * **不引入图标字体、不联网取图**：图标数据随包打进产物，
 * 渲染时只读本地集合（`@iconify/vue/offline`），因此离线可用。
 *
 * 只装载实际用到的图标：全量 JSON 约 2 MB，会击穿体积预算（初始 JS < 250 KB）。
 * 裁剪由 `scripts/gen-icon-data.mjs` 在构建前完成，产物是本目录下的
 * `icon-data.json`；图标名清单见 `frontend/src/tools/toolIcons.ts`。
 */
import { addCollection } from '@iconify/vue/offline'

import iconData from './icon-data.json'

/** `addCollection` 需要的集合类型。 */
type IconCollection = Parameters<typeof addCollection>[0]

/** 装载用到的图标集。 */
const COLLECTIONS = [iconData.lucide, iconData.tabler] as unknown as IconCollection[]

/** 已装载标记：模块只初始化一次。 */
let loaded = false

/**
 * 装载图标集（幂等）。
 *
 * 只在浏览器端调用：SSR / Node 环境没有 DOM，装了也用不上。
 */
export function loadIconSets(): void {
  if (loaded) {
    return
  }
  loaded = true
  for (const collection of COLLECTIONS) {
    addCollection(collection)
  }
}
