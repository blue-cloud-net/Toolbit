/**
 * 目标平台需要的文件清单。
 *
 * 证书类工具的产出最终要落到具体服务器上，而各平台要的**文件不一样**：
 * nginx 要一条拼好的链加私钥，Apache 要证书与链两个文件分开放，
 * IIS 只认一个 .pfx。本模块给出这张对照表。
 *
 * 表里只放**稳定数据**（平台标识、文件名、角色）；
 * 名称与说明由前端词条按当前语言渲染（`tools.common.platforms.*`）。
 */

/** 支持的目标平台。 */
export type PlatformId = 'nginx' | 'apache' | 'tomcat' | 'iis' | 'java'

/** 文件在证书材料里的角色。 */
export type MaterialRole =
  | 'leaf'
  | 'intermediates'
  | 'root'
  | 'bundle'
  | 'privateKey'
  | 'container'

/** 一个要交付给平台的文件。 */
export interface PlatformFile {
  /** 文件名（占位名；平台允许改名）。 */
  name: string
  /** 文件角色。 */
  role: MaterialRole
  /** 是否必需；可选文件说明缺失也能跑。 */
  required: boolean
}

/** 一个平台的材料要求。 */
export interface PlatformMaterial {
  /** 平台标识。 */
  id: PlatformId
  /** 平台名称的词条键。 */
  labelKey: string
  /** 需要的文件，按交付顺序排列。 */
  files: PlatformFile[]
  /** 证书链顺序说明的词条键。 */
  chainOrderKey: string
  /** 平台注意事项的词条键。 */
  noteKey: string
}

/** 词条键前缀。 */
const PREFIX = 'tools.common.platforms.'

/** 平台材料对照表。 */
export const PLATFORM_MATERIALS: readonly PlatformMaterial[] = [
  {
    id: 'nginx',
    labelKey: `${PREFIX}platforms.nginx`,
    files: [
      { name: 'fullchain.pem', role: 'bundle', required: true },
      { name: 'privkey.pem', role: 'privateKey', required: true },
    ],
    chainOrderKey: `${PREFIX}chainOrder.nginx`,
    noteKey: `${PREFIX}notes.nginx`,
  },
  {
    id: 'apache',
    labelKey: `${PREFIX}platforms.apache`,
    files: [
      { name: 'SSLCertificateFile.pem', role: 'leaf', required: true },
      { name: 'SSLCertificateChainFile.pem', role: 'intermediates', required: true },
    ],
    chainOrderKey: `${PREFIX}chainOrder.apache`,
    noteKey: `${PREFIX}notes.apache`,
  },
  {
    id: 'tomcat',
    labelKey: `${PREFIX}platforms.tomcat`,
    files: [
      { name: 'keystore.p12', role: 'container', required: true },
    ],
    chainOrderKey: `${PREFIX}chainOrder.tomcat`,
    noteKey: `${PREFIX}notes.tomcat`,
  },
  {
    id: 'iis',
    labelKey: `${PREFIX}platforms.iis`,
    files: [
      { name: 'site.pfx', role: 'container', required: true },
    ],
    chainOrderKey: `${PREFIX}chainOrder.iis`,
    noteKey: `${PREFIX}notes.iis`,
  },
  {
    id: 'java',
    labelKey: `${PREFIX}platforms.java`,
    files: [
      { name: 'keystore.p12', role: 'container', required: true },
    ],
    chainOrderKey: `${PREFIX}chainOrder.java`,
    noteKey: `${PREFIX}notes.java`,
  },
]

/** 全部平台标识。 */
export const PLATFORM_IDS: readonly PlatformId[] = PLATFORM_MATERIALS.map(
  (item) => item.id,
)

/**
 * 取某个平台的材料要求。
 *
 * 未知平台返回 undefined：调用方要把「不认识这个平台」显示成
 * 空缺，而不是编一个默认平台出来。
 */
export function materialsFor(id: string): PlatformMaterial | undefined {
  return PLATFORM_MATERIALS.find((item) => item.id === id)
}

/** 取平台名称的词条键。 */
export function platformLabelKey(id: string): string {
  const material = materialsFor(id)
  return material ? material.labelKey : ''
}

/** 取文件角色说明的词条键。 */
export function roleLabelKey(role: MaterialRole): string {
  return `${PREFIX}roles.${role}`
}
