import { describe, expect, it } from 'vitest'

import {
  PLATFORM_IDS,
  PLATFORM_MATERIALS,
  materialsFor,
  platformLabelKey,
  roleLabelKey,
} from './platformMaterials'

describe('platformMaterials', () => {
  it('覆盖五个目标平台', () => {
    expect([...PLATFORM_IDS].sort()).toEqual(
      ['apache', 'iis', 'java', 'nginx', 'tomcat'].sort(),
    )
  })

  it('nginx 要链与私钥两个文件', () => {
    const nginx = materialsFor('nginx')
    expect(nginx).toBeDefined()
    expect(nginx?.files.map((file) => file.name)).toEqual([
      'fullchain.pem',
      'privkey.pem',
    ])
    expect(nginx?.files.map((file) => file.role)).toEqual(['bundle', 'privateKey'])
  })

  it('Apache 把证书与链分成两个文件', () => {
    const apache = materialsFor('apache')
    expect(apache?.files.map((file) => file.role)).toEqual([
      'leaf',
      'intermediates',
    ])
  })

  it('容器型平台只要一个文件', () => {
    for (const id of ['tomcat', 'iis', 'java'] as const) {
      expect(materialsFor(id)?.files).toHaveLength(1)
    }
  })

  it('未知平台没有材料要求', () => {
    expect(materialsFor('unknown')).toBeUndefined()
    expect(platformLabelKey('unknown')).toBe('')
  })

  it('词条键按平台与角色给出', () => {
    expect(platformLabelKey('nginx')).toBe('tools.common.platforms.platforms.nginx')
    expect(roleLabelKey('bundle')).toBe('tools.common.platforms.roles.bundle')
  })

  it('每个平台都有链顺序与备注词条', () => {
    for (const material of PLATFORM_MATERIALS) {
      expect(material.chainOrderKey).toContain('chainOrder')
      expect(material.noteKey).toContain('notes')
    }
  })
})
