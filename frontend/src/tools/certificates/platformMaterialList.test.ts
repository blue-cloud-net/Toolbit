import { describe, expect, it } from 'vitest'

import { PLATFORM_IDS } from './platformMaterials'
import {
  platformFileNames,
  platformMaterialView,
} from './platformMaterialList'

describe('platformMaterialList', () => {
  it('为每个平台拼出文件清单', () => {
    for (const id of PLATFORM_IDS) {
      const view = platformMaterialView(id)
      expect(view).toBeDefined()
      expect(view?.id).toBe(id)
      expect(view?.files.length ?? 0).toBeGreaterThan(0)
    }
  })

  it('文件清单带角色词条键', () => {
    const nginx = platformMaterialView('nginx')
    expect(nginx?.files.map((file) => file.roleKey)).toEqual([
      'tools.common.platforms.roles.bundle',
      'tools.common.platforms.roles.privateKey',
    ])
  })

  it('文件名按交付顺序给出', () => {
    expect(platformFileNames('apache')).toEqual([
      'SSLCertificateFile.pem',
      'SSLCertificateChainFile.pem',
    ])
    expect(platformFileNames('iis')).toEqual(['site.pfx'])
  })

  it('视图模型带链顺序与备注词条键', () => {
    const tomcat = platformMaterialView('tomcat')
    expect(tomcat?.chainOrderKey).toBe('tools.common.platforms.chainOrder.tomcat')
    expect(tomcat?.noteKey).toBe('tools.common.platforms.notes.tomcat')
  })

  it('未知平台返回空缺而不是默认平台', () => {
    expect(platformMaterialView('unknown')).toBeUndefined()
    expect(platformFileNames('unknown')).toEqual([])
  })

  it('同一输入总是得到同一结果', () => {
    expect(platformMaterialView('java')).toEqual(platformMaterialView('java'))
  })
})
