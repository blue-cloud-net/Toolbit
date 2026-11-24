/**
 * CSV 列处理的纯函数。
 *
 * 只做**不依赖运行时的**解析与拼装：
 * 把文本域里的自由文本解析成后端要的列规格，把预览数据整理成表格结构。
 * 不做任何转换计算 —— 转换一律在后端完成。
 */

/** 分隔符预设（与服务端 `CSVDelimiterPresets` 一致）。 */
export const DELIMITER_PRESETS = ['comma', 'tab', 'semicolon', 'pipe', 'custom'] as const

/** 分隔符预设类型。 */
export type DelimiterPreset = (typeof DELIMITER_PRESETS)[number]

/** 自定义分隔符预设的标识。 */
export const CUSTOM_DELIMITER_PRESET: DelimiterPreset = 'custom'

/** 列处理规格（对应请求的 `columns` 字段）。 */
export interface CSVColumnSpec {
  /** 要保留的列名；为空表示保留全部列。 */
  select: string[]
  /** 期望的列顺序。 */
  order: string[]
  /** 旧列名 → 新列名。 */
  rename: Record<string, string>
  /** 要丢弃的列名。 */
  drop: string[]
}

/** 预览表格的一列。 */
export interface PreviewColumn {
  /** 列标识（同时是单元格在行对象里的键）。 */
  key: string
  /** 列标题。 */
  label: string
}

/** 预览表格的一行。 */
export interface PreviewRow {
  /** 行标识。 */
  key: string
  /** 各列文本；键与列的 `key` 对应。 */
  cells: Record<string, string>
}

/** 预览表格。 */
export interface PreviewTable {
  /** 列定义。 */
  columns: PreviewColumn[]
  /** 行数据。 */
  rows: PreviewRow[]
}

/**
 * 解析逗号分隔的列名列表。
 *
 * 兼容全角逗号与换行；空白项与重复项被丢弃。
 */
export function parseColumnList(text: string): string[] {
  const names: string[] = []
  const seen = new Set<string>()
  for (const chunk of text.split(/[,，\n]/)) {
    const name = chunk.trim()
    if (name === '' || seen.has(name)) {
      continue
    }
    seen.add(name)
    names.push(name)
  }
  return names
}

/**
 * 解析 `旧名=新名` 形式的重命名映射。
 *
 * 一行一条，也可用逗号分隔；按**第一个**等号切分，
 * 因此新名里可以继续带等号。格式不合法的条目被丢弃。
 */
export function parseRenameMap(text: string): Record<string, string> {
  const map: Record<string, string> = {}
  for (const chunk of text.split(/[\n,，]/)) {
    const line = chunk.trim()
    if (line === '') {
      continue
    }
    const index = line.indexOf('=')
    if (index <= 0) {
      continue
    }
    const from = line.slice(0, index).trim()
    const to = line.slice(index + 1).trim()
    if (from === '' || to === '') {
      continue
    }
    map[from] = to
  }
  return map
}

/** 四个文本域的原始内容。 */
export interface ColumnSpecInput {
  /** 选择列。 */
  select: string
  /** 列顺序。 */
  order: string
  /** 重命名映射。 */
  rename: string
  /** 丢弃列。 */
  drop: string
}

/** 把四个文本域的内容解析成列处理规格。 */
export function buildColumnSpec(input: ColumnSpecInput): CSVColumnSpec {
  return {
    select: parseColumnList(input.select),
    order: parseColumnList(input.order),
    rename: parseRenameMap(input.rename),
    drop: parseColumnList(input.drop),
  }
}

/**
 * 把预览数据整理成表格结构。
 *
 * 列名同时用作列标识与单元格键；列名为空时回落到列序号，
 * 避免出现空键导致的数据行互相覆盖。
 *
 * 表头可能有重名列（用户自己写的表头）：与服务端一致，
 * **同名列以最后一列为准** —— 重复的列只保留最后一列，
 * 免得表格出现重名键。
 */
export function previewTable(columns: string[], rows: string[][]): PreviewTable {
  const lastIndex = new Map<string, number>()
  columns.forEach((name, index) => lastIndex.set(name, index))

  const tableColumns: PreviewColumn[] = []
  const sourceIndexes: number[] = []
  columns.forEach((name, index) => {
    if (lastIndex.get(name) !== index) {
      return
    }
    tableColumns.push({ key: name === '' ? `column${index + 1}` : name, label: name })
    sourceIndexes.push(index)
  })

  const tableRows: PreviewRow[] = rows.map((row, rowIndex) => {
    const cells: Record<string, string> = {}
    tableColumns.forEach((column, position) => {
      cells[column.key] = row[sourceIndexes[position] ?? 0] ?? ''
    })
    return { key: `row-${rowIndex}`, cells }
  })

  return { columns: tableColumns, rows: tableRows }
}
