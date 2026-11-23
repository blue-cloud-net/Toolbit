/**
 * crontabModel 纯函数模型测试。
 *
 * 覆盖粘贴解析、宏展开、逐段高亮与「含义」组句；
 * 字段是否合法一律以服务端为准，这里只测展示逻辑。
 */
import { describe, expect, it } from 'vitest'

import {
  CRON_MACRO_REBOOT,
  describeCron,
  expandMacro,
  firstValidLine,
  highlightCronText,
  isCronFieldToken,
  macroOf,
  normalizeCronField,
  parseCronText,
  splitCronLine,
  toFieldParts,
} from '@/tools/system/crontab-generator/crontabModel'

describe('crontabModel 字段归一化', () => {
  it('去掉数字前导零', () => {
    expect(normalizeCronField('05')).toBe('5')
    expect(normalizeCronField('0')).toBe('0')
  })

  it('空白字段视为通配', () => {
    expect(normalizeCronField('  ')).toBe('*')
  })

  it('保留非数字字段', () => {
    expect(normalizeCronField('*/5')).toBe('*/5')
    expect(normalizeCronField('1-5')).toBe('1-5')
  })
})

describe('crontabModel 字段判定', () => {
  it('识别合法字段片段', () => {
    expect(isCronFieldToken('*')).toBe(true)
    expect(isCronFieldToken('0-30/2')).toBe(true)
    expect(isCronFieldToken('1,2,3')).toBe(true)
  })

  it('拒绝命令片段', () => {
    expect(isCronFieldToken('/usr/bin/backup.sh')).toBe(false)
    expect(isCronFieldToken('')).toBe(false)
  })
})

describe('crontabModel 宏', () => {
  it('识别支持的宏', () => {
    expect(macroOf('@daily')).toBe('@daily')
    expect(macroOf('@yearly')).toBe('@yearly')
  })

  it('拒绝未知宏', () => {
    expect(macroOf('@everysecond')).toBeNull()
    expect(macroOf('30 4 * * *')).toBeNull()
  })

  it('展开宏', () => {
    expect(expandMacro('@daily')).toBe('0 0 * * *')
    expect(expandMacro(CRON_MACRO_REBOOT)).toBeNull()
  })
})

describe('crontabModel 取有效行', () => {
  it('跳过空行与注释', () => {
    expect(firstValidLine('\n# comment\n30 4 * * *')).toBe('30 4 * * *')
  })

  it('全为空时返回空串', () => {
    expect(firstValidLine('\n# only comment\n')).toBe('')
  })
})

describe('crontabModel 拆行', () => {
  it('五段式没有命令', () => {
    expect(splitCronLine('30 4 * * *')).toEqual({ fields: ['30', '4', '*', '*', '*'], command: '' })
  })

  it('第六段是命令', () => {
    expect(splitCronLine('30 4 * * * /usr/bin/backup.sh')).toEqual({
      fields: ['30', '4', '*', '*', '*'],
      command: '/usr/bin/backup.sh',
    })
  })

  it('第六段仍是字段时按秒处理', () => {
    expect(splitCronLine('0 30 4 * * *')).toEqual({
      fields: ['0', '30', '4', '*', '*', '*'],
      command: '',
    })
  })

  it('字段不足时原样返回', () => {
    expect(splitCronLine('30 4')).toEqual({ fields: ['30', '4'], command: '' })
  })
})

describe('crontabModel 字段命名', () => {
  it('五段式字段名', () => {
    const parts = toFieldParts(['30', '4', '*', '*', '*'])
    expect(parts.map((item) => item.name)).toEqual([
      'minute',
      'hour',
      'dayOfMonth',
      'month',
      'dayOfWeek',
    ])
  })

  it('六段式首段是秒', () => {
    const parts = toFieldParts(['0', '30', '4', '*', '*', '*'])
    expect(parts[0]?.name).toBe('second')
    expect(parts[1]?.name).toBe('minute')
  })
})

describe('crontabModel 解析粘贴文本', () => {
  it('解析五段式加命令', () => {
    const parsed = parseCronText('30 4 * * * /usr/bin/backup.sh')
    expect(parsed.fields).toHaveLength(5)
    expect(parsed.fields[0]?.name).toBe('minute')
    expect(parsed.command).toBe('/usr/bin/backup.sh')
    expect(parsed.macro).toBe('')
  })

  it('解析宏', () => {
    const parsed = parseCronText('@daily')
    expect(parsed.macro).toBe('@daily')
    expect(parsed.fields).toHaveLength(5)
  })

  it('@reboot 没有字段', () => {
    const parsed = parseCronText('@reboot')
    expect(parsed.macro).toBe('@reboot')
    expect(parsed.fields).toHaveLength(0)
  })

  it('跳过注释行', () => {
    const parsed = parseCronText('# backup\n30 4 * * *')
    expect(parsed.fields).toHaveLength(5)
  })
})

describe('crontabModel 逐段高亮', () => {
  it('区分注释、表达式与命令', () => {
    const segments = highlightCronText('# note\n30 4 * * * /usr/bin/backup.sh')
    expect(segments.map((item) => item.type)).toEqual(['comment', 'expression', 'command'])
  })

  it('标记宏段', () => {
    const segments = highlightCronText('@daily')
    expect(segments[0]?.type).toBe('macro')
  })
})

describe('crontabModel 含义组句', () => {
  it('每分钟', () => {
    const parts = describeCron(toFieldParts(['*', '*', '*', '*', '*']))
    expect(parts.map((item) => item.key)).toEqual(['everyMinute', 'everyHour'])
  })

  it('带具体小时与日', () => {
    const parts = describeCron(toFieldParts(['30', '4', '15', '*', '*']))
    expect(parts).toEqual([
      { key: 'minute', params: { value: '30' } },
      { key: 'hour', params: { value: '4' } },
      { key: 'dayOfMonth', params: { value: '15' } },
    ])
  })

  it('没有字段时不给描述', () => {
    expect(describeCron([])).toEqual([])
  })
})
