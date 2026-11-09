/**
 * 与后端 catalog DTO 对齐的类型。
 *
 * 字段名必须与 `backend/internal/api/catalog_handler.go` 逐字一致。
 *
 * 目录**不含**显示名与描述：它们属于前端 i18n 词条
 * （`frontend/src/locales/<lang>/toolMeta.json`），见 `src/tools/meta.ts`。
 */

/** 工具目录响应。 */
export interface CatalogResponse {
  version: number
  categories: CategoryMeta[]
  tools: ToolMeta[]
}

/** 分类展示元信息。 */
export interface CategoryMeta {
  slug: string
  order: number
  icon: string
}

/** 工具展示元信息。 */
export interface ToolMeta {
  slug: string
  category: string
  order: number
  enabled: boolean
  maxBodyBytes: number
  sensitive: boolean
  autoRun: boolean
  wide: boolean
}

/** 限流档位（仅服务端使用，不随目录下发）。 */
export type RateClass = 'light' | 'standard' | 'heavy' | 'file' | 'network'
