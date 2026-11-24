/**
 * csvColumns 纯函数测试：列名解析、重命名映射与预览表格拼装。
 */
import { describe, expect, it } from 'vitest'

import {
  DELIMITER_PRESETS,
  buildColumnSpec,
  parseColumnList,
  parseRenameMap,
  previewTable,
} from '@/tools/data/csv-convert/csvColumns'

describe('csvColumns', () => {
  it('分隔符预设与服务端一致', () => {
    expect([...DELIMITER_PRESETS]).toEqual(['comma', 'tab', 'semicolon', 'pipe', 'custom'])
  })

  it('解析逗号分隔的列名', () => {
    expect(parseColumnList('name, age')).toEqual(['name', 'age'])
  })

  it('列名解析兼容全角逗号与换行', () => {
    expect(parseColumnList('name，age\nid')).toEqual(['name', 'age', 'id'])
  })

  it('列名解析丢弃空白项与重复项', () => {
    expect(parseColumnList('name, ,age,name')).toEqual(['name', 'age'])
    expect(parseColumnList('   ')).toEqual([])
  })

  it('解析重命名映射', () => {
    expect(parseRenameMap('name=姓名, age=年龄')).toEqual({ name: '姓名', age: '年龄' })
  })

  it('重命名按第一个等号切分', () => {
    expect(parseRenameMap('a=b=c')).toEqual({ a: 'b=c' })
  })

  it('格式不合法的重命名条目被丢弃', () => {
    expect(parseRenameMap('=x,y=,a=b')).toEqual({ a: 'b' })
    expect(parseRenameMap('no-equals')).toEqual({})
  })

  it('四个文本域合成列处理规格', () => {
    expect(buildColumnSpec({ select: 'a,b', order: 'b', rename: 'a=alpha', drop: 'c' })).toEqual({
      select: ['a', 'b'],
      order: ['b'],
      rename: { a: 'alpha' },
      drop: ['c'],
    })
  })

  it('预览表格用列名做列标识', () => {
    const table = previewTable(['name', 'age'], [['alice', '30']])
    expect(table.columns).toEqual([
      { key: 'name', label: 'name' },
      { key: 'age', label: 'age' },
    ])
    expect(table.rows).toEqual([{ key: 'row-0', cells: { name: 'alice', age: '30' } }])
  })

  it('预览表格用列序号兜底空列名', () => {
    const table = previewTable([''], [['x']])
    expect(table.columns[0]?.key).toBe('column1')
    expect(table.rows[0]?.cells.column1).toBe('x')
  })

  it('预览表格补齐缺列的单元格', () => {
    const table = previewTable(['a', 'b'], [['1']])
    expect(table.rows[0]?.cells).toEqual({ a: '1', b: '' })
  })

  it('预览表格对重名列只保留最后一列', () => {
    const table = previewTable(['a', 'a'], [['1', '2']])
    expect(table.columns).toEqual([{ key: 'a', label: 'a' }])
    expect(table.rows[0]?.cells).toEqual({ a: '2' })
  })
})
