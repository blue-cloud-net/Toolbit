/**
 * 平台材料清单的**渲染视图模型**。
 *
 * `platformMaterials.ts` 给的是静态对照表（平台 → 文件 / 角色 / 顺序）；
 * 本模块把它拼成「选中平台 → 可以直接渲染的文件清单」，
 * 是**纯函数**：同样的输入永远得到同样的输出，不依赖组件状态，便于单测。
 *
 * 视图模型里只放**词条键**，文案由前端词条按当前语言渲染
 * （`tools.common.platforms.*`），因此本模块不含任何语言相关文本。
 */

import {
  materialsFor,
  roleLabelKey,
  type PlatformId,
} from '@/tools/certificates/platformMaterials'

/** 文件清单里的一行。 */
export interface PlatformMaterialRow {
  /** 文件名（占位名）。 */
  name: string
  /** 角色说明的词条键。 */
  roleKey: string
  /** 是否必需。 */
  required: boolean
}

/** 一个平台的可渲染视图模型。 */
export interface PlatformMaterialView {
  /** 平台标识。 */
  id: PlatformId
  /** 平台名称的词条键。 */
  labelKey: string
  /** 文件清单（按交付顺序）。 */
  files: PlatformMaterialRow[]
  /** 证书链顺序说明的词条键。 */
  chainOrderKey: string
  /** 平台注意事项的词条键。 */
  noteKey: string
}

/**
 * 拼出某个平台的渲染视图模型。
 *
 * 未知平台返回 undefined：调用方要把「不认识这个平台」显示成空缺，
 * 而不是编一个默认平台出来。
 */
export function platformMaterialView(id: string): PlatformMaterialView | undefined {
  const material = materialsFor(id)
  if (!material) {
    return undefined
  }
  return {
    id: material.id,
    labelKey: material.labelKey,
    files: material.files.map((file) => ({
      name: file.name,
      roleKey: roleLabelKey(file.role),
      required: file.required,
    })),
    chainOrderKey: material.chainOrderKey,
    noteKey: material.noteKey,
  }
}

/**
 * 列出某个平台要交付的文件名（按交付顺序）。
 *
 * 未知平台返回空数组。
 */
export function platformFileNames(id: string): string[] {
  return (platformMaterialView(id)?.files ?? []).map((file) => file.name)
}
