/**
 * 二维码场景的前端纯逻辑。
 *
 * 只做「表单 ↔ 请求」的映射：
 *
 *   - 把场景字段整理成后端要的 `scenario` 结构（`kind` + `fields`）；
 *   - 把后端解析出的场景还原成表单初值。
 *
 * 载荷的拼装与转义（WIFI 分隔符、vCard 折行、`smsto:` / `mailto:` / `geo:` 前缀）
 * 一律由服务端完成，见 `backend/internal/tools/data/qrscenario.go`——
 * 前端不参与计算，避免两端规则不一致。
 */

/** 场景类型（与服务端 `qrScenarioSpecs` 一致）。 */
export const SCENARIO_KINDS = ['url', 'wifi', 'vcard', 'sms', 'email', 'geo', 'text'] as const

/** 场景类型。 */
export type QRScenarioKind = (typeof SCENARIO_KINDS)[number]

/** 场景结构：请求里的 `scenario` 与响应里的 `scenario` 同形。 */
export interface QRScenario {
  /** 场景类型。 */
  kind: string
  /** 场景字段。 */
  fields?: Record<string, string>
}

/** 解码结果的类别（含无法识别）。 */
export const CONTENT_KINDS = ['url', 'wifi', 'vcard', 'sms', 'email', 'geo', 'text', 'unknown'] as const

/** 解码结果的类别。 */
export type QRContentKind = (typeof CONTENT_KINDS)[number]

/**
 * 界面的内容类型。
 *
 * `text` 是自由文本，走请求的 `text` 字段；
 * 其余是字段化场景，走 `scenario` 结构。
 */
export const CONTENT_MODES = ['text', 'url', 'wifi', 'vcard', 'sms', 'email', 'geo'] as const

/** 界面的内容类型。 */
export type QRContentMode = (typeof CONTENT_MODES)[number]

/** 场景字段的控件类型。 */
export type QRScenarioFieldType = 'text' | 'textarea' | 'password' | 'enum' | 'switch'

/** 场景字段的规格。 */
export interface QRScenarioFieldSpec {
  /** 字段名（请求 `fields` 的键）。 */
  key: string
  /** 控件类型。 */
  type: QRScenarioFieldType
  /** 是否必填。 */
  required: boolean
  /** 枚举字段的可选值。 */
  options?: readonly string[]
  /** 表单初值。 */
  initial: string
}

/**
 * 各场景的字段规格。
 *
 * 必填项与服务端 `qrScenarioSpecs` 一致；服务端是最终裁判，
 * 前端只是提前拦下明显不完整的输入。
 */
export const SCENARIO_FIELD_SPECS: Record<QRScenarioKind, readonly QRScenarioFieldSpec[]> = {
  url: [{ key: 'url', type: 'text', required: true, initial: '' }],
  wifi: [
    { key: 'ssid', type: 'text', required: true, initial: '' },
    { key: 'password', type: 'password', required: false, initial: '' },
    {
      key: 'encryption',
      type: 'enum',
      required: true,
      options: ['WPA', 'WEP', 'nopass'],
      initial: 'WPA',
    },
    { key: 'hidden', type: 'switch', required: false, initial: 'false' },
  ],
  vcard: [
    { key: 'name', type: 'text', required: true, initial: '' },
    { key: 'phone', type: 'text', required: false, initial: '' },
    { key: 'email', type: 'text', required: false, initial: '' },
    { key: 'org', type: 'text', required: false, initial: '' },
    { key: 'title', type: 'text', required: false, initial: '' },
    { key: 'url', type: 'text', required: false, initial: '' },
  ],
  sms: [
    { key: 'phone', type: 'text', required: true, initial: '' },
    { key: 'message', type: 'textarea', required: true, initial: '' },
  ],
  email: [
    { key: 'email', type: 'text', required: true, initial: '' },
    { key: 'subject', type: 'text', required: false, initial: '' },
    { key: 'body', type: 'textarea', required: false, initial: '' },
  ],
  geo: [
    { key: 'lat', type: 'text', required: true, initial: '' },
    { key: 'lon', type: 'text', required: true, initial: '' },
    { key: 'altitude', type: 'text', required: false, initial: '' },
  ],
  text: [{ key: 'text', type: 'textarea', required: true, initial: '' }],
}

/** 场景类型是否受支持。 */
export function isScenarioKind(value: string): value is QRScenarioKind {
  return (SCENARIO_KINDS as readonly string[]).includes(value)
}

/** 解码结果的类别是否受支持。 */
export function isContentKind(value: string): value is QRContentKind {
  return (CONTENT_KINDS as readonly string[]).includes(value)
}

/** 新建一份场景表单的初值。 */
export function emptyScenarioFields(kind: QRScenarioKind): Record<string, string> {
  const fields: Record<string, string> = {}
  for (const spec of SCENARIO_FIELD_SPECS[kind]) {
    fields[spec.key] = spec.initial
  }
  return fields
}

/**
 * 把表单整理成请求里的场景结构。
 *
 * 未填写的字段（含未填的必填项）一律不提交，
 * 由服务端给出精确的缺失字段提示。
 */
export function buildScenarioRequest(
  kind: QRScenarioKind,
  fields: Record<string, string>,
): { kind: QRScenarioKind; fields: Record<string, string> } {
  const out: Record<string, string> = {}
  for (const spec of SCENARIO_FIELD_SPECS[kind]) {
    const value = fields[spec.key] ?? ''
    if (value === '') {
      continue
    }
    out[spec.key] = value
  }
  return { kind, fields: out }
}

/** 找出第一个未填写的必填字段；都填好了返回 null。 */
export function missingRequiredField(
  kind: QRScenarioKind,
  fields: Record<string, string>,
): string | null {
  for (const spec of SCENARIO_FIELD_SPECS[kind]) {
    if (!spec.required) {
      continue
    }
    if ((fields[spec.key] ?? '').trim() === '') {
      return spec.key
    }
  }
  return null
}

/**
 * 场景类型 → 界面的内容类型。
 *
 * 纯文本场景仍走 `text` 模式（载荷与自由文本一致）；
 * 不认识的类型返回 null。
 */
export function scenarioToMode(kind: string): QRContentMode | null {
  if (kind === 'text') {
    return 'text'
  }
  if (isScenarioKind(kind)) {
    return kind
  }
  return null
}

/**
 * 把服务端返回的场景还原成表单初值。
 *
 * 不认识的字段被丢弃；枚举与开关字段按受支持的取值归一，
 * 避免把服务端的异常值带进表单。
 */
export function scenarioToFields(
  kind: QRScenarioKind,
  fields: Record<string, string> | undefined,
): Record<string, string> {
  const out = emptyScenarioFields(kind)
  if (!fields) {
    return out
  }
  for (const spec of SCENARIO_FIELD_SPECS[kind]) {
    const value = fields[spec.key]
    if (typeof value !== 'string' || value === '') {
      continue
    }
    if (spec.type === 'enum') {
      if (spec.options?.includes(value)) {
        out[spec.key] = value
      }
      continue
    }
    if (spec.type === 'switch') {
      out[spec.key] = value === 'true' ? 'true' : 'false'
      continue
    }
    out[spec.key] = value
  }
  return out
}
