/**
 * scenario 纯函数测试：场景字段规格、表单 ↔ 请求映射与场景还原。
 */
import { describe, expect, it } from 'vitest'

import {
  CONTENT_MODES,
  SCENARIO_FIELD_SPECS,
  SCENARIO_KINDS,
  buildScenarioRequest,
  emptyScenarioFields,
  isScenarioKind,
  missingRequiredField,
  scenarioToFields,
  scenarioToMode,
} from '@/tools/data/qr-code/scenario'

describe('scenario', () => {
  it('场景类型清单与服务端一致', () => {
    expect([...SCENARIO_KINDS]).toEqual(['url', 'wifi', 'vcard', 'sms', 'email', 'geo', 'text'])
  })

  it('界面内容类型包含自由文本', () => {
    expect([...CONTENT_MODES]).toEqual(['text', 'url', 'wifi', 'vcard', 'sms', 'email', 'geo'])
  })

  it('识别受支持的场景类型', () => {
    expect(isScenarioKind('wifi')).toBe(true)
    expect(isScenarioKind('nope')).toBe(false)
  })

  it('Wi-Fi 场景的字段规格与后端一致', () => {
    const specs = SCENARIO_FIELD_SPECS.wifi
    expect(specs.map((spec) => spec.key)).toEqual(['ssid', 'password', 'encryption', 'hidden'])
    expect(specs.filter((spec) => spec.required).map((spec) => spec.key)).toEqual([
      'ssid',
      'encryption',
    ])
    expect(specs.find((spec) => spec.key === 'encryption')?.options).toEqual(['WPA', 'WEP', 'nopass'])
  })

  it('空表单带出枚举与开关的初值', () => {
    expect(emptyScenarioFields('wifi')).toEqual({
      ssid: '',
      password: '',
      encryption: 'WPA',
      hidden: 'false',
    })
  })

  it('请求场景只提交填过的字段', () => {
    const request = buildScenarioRequest('wifi', {
      ssid: 'Toolbit',
      password: '',
      encryption: 'WPA',
      hidden: 'false',
    })
    expect(request).toEqual({
      kind: 'wifi',
      fields: { ssid: 'Toolbit', encryption: 'WPA', hidden: 'false' },
    })
  })

  it('请求场景保留口令原文（由服务端负责转义）', () => {
    const request = buildScenarioRequest('wifi', {
      ssid: 'A;B',
      password: 'p@ss;w\\ord',
      encryption: 'WPA',
      hidden: 'true',
    })
    expect(request.fields.password).toBe('p@ss;w\\ord')
    expect(request.fields.ssid).toBe('A;B')
  })

  it('找出第一个未填的必填字段', () => {
    expect(missingRequiredField('geo', { lat: '', lon: '', altitude: '' })).toBe('lat')
    expect(missingRequiredField('geo', { lat: '1', lon: '', altitude: '' })).toBe('lon')
    expect(missingRequiredField('geo', { lat: '1', lon: '2', altitude: '' })).toBe(null)
  })

  it('纯文本场景归到自由文本模式', () => {
    expect(scenarioToMode('text')).toBe('text')
    expect(scenarioToMode('wifi')).toBe('wifi')
    expect(scenarioToMode('nope')).toBe(null)
  })

  it('服务端场景还原成表单初值', () => {
    expect(
      scenarioToFields('wifi', {
        ssid: 'Toolbit',
        password: 'secret',
        encryption: 'WEP',
        hidden: 'true',
      }),
    ).toEqual({
      ssid: 'Toolbit',
      password: 'secret',
      encryption: 'WEP',
      hidden: 'true',
    })
  })

  it('还原时丢弃未知字段并归一异常取值', () => {
    expect(
      scenarioToFields('wifi', {
        ssid: 'Toolbit',
        encryption: 'WPA3-Enterprise',
        hidden: 'yes',
        unknown: 'x',
      }),
    ).toEqual({
      ssid: 'Toolbit',
      password: '',
      encryption: 'WPA',
      hidden: 'false',
    })
  })

  it('还原时保留未出现在响应里的可选字段初值', () => {
    expect(scenarioToFields('sms', { phone: '10086', message: 'hi' })).toEqual({
      phone: '10086',
      message: 'hi',
    })
  })
})
