<script setup lang="ts">
/**
 * CSR 生成工具页。
 *
 * 两档**详细程度**：
 *
 * - **基础**：只放最常用的几项（用途预设、主体、备用名、密钥参数）；
 * - **高级**：全功能 —— 由证书导出、完整 DN、密钥用途 / 扩展用途 /
 *   基本约束、挑战口令、私钥加密。
 *
 * 基础模式**不提交**高级字段，由服务端按 `certType` 推导默认值
 * （见 `backend/internal/tools/pki/csrgen.go`），因此两档的产物一致。
 *
 * 私钥与主体信息只存在于组件局部状态；离开页面即丢弃，
 * **不写**任何浏览器存储（AGENTS.md §4.11）。
 */
import { ElButton } from 'element-plus/es/components/button/index'
import 'element-plus/es/components/button/style/css'
import { ElCheckbox } from 'element-plus/es/components/checkbox/index'
import 'element-plus/es/components/checkbox/style/css'
import { ElInput } from 'element-plus/es/components/input/index'
import 'element-plus/es/components/input/style/css'
import { ElInputNumber } from 'element-plus/es/components/input-number/index'
import 'element-plus/es/components/input-number/style/css'
import { ElOption, ElOptionGroup, ElSelect } from 'element-plus/es/components/select/index'
import 'element-plus/es/components/select/style/css'
import { ElRadioButton, ElRadioGroup } from 'element-plus/es/components/radio/index'
import 'element-plus/es/components/radio/style/css'
import { computed, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'

import { fetchCSRPresets } from '@/api/client'
import FilterChips, { type FilterChipOption } from '@/components/tool/FilterChips.vue'
import KeyInput from '@/components/tool/KeyInput.vue'
import KeyValueTable, { type KeyValueRow } from '@/components/tool/KeyValueTable.vue'
import MaterialInput from '@/components/tool/MaterialInput.vue'
import ProductText from '@/components/tool/ProductText.vue'
import ResultPanel, { type ResultView } from '@/components/tool/ResultPanel.vue'
import RunBar from '@/components/tool/RunBar.vue'
import SensitiveInput from '@/components/tool/SensitiveInput.vue'
import StatGrid, { type StatGridItem } from '@/components/tool/StatGrid.vue'
import ToolPageLayout from '@/components/tool/ToolPageLayout.vue'
import ToolPanel from '@/components/tool/ToolPanel.vue'
import { useToolRun } from '@/composables/useToolRun'
import type {
  CSRGenMode,
  CSRGenResult,
  CSRDigestCatalog,
  CSRPreset,
  SANEntry,
  SANType,
} from '@/types/csr'
import { DEFAULT_EXAMPLE } from '@/tools/certificates/csr-gen/example'
import { resolveDigestOptions } from '@/tools/certificates/csr-gen/digestOptions'
import { buildAlgorithmGroups, isPQCAlgorithm } from '@/tools/pqcAlgorithms'

/** 常见问题条目。 */
interface FaqItem {
  q: string
  a: string
}

/** 详细程度。 */
type Detail = 'basic' | 'advanced'

/**
 * 算法下拉的分组（传统 / 后量子签名）。
 *
 * X25519 / X448 不能签名，ML-KEM 只能密钥封装，同样不能签名，故不列。
 */
const ALGORITHM_GROUPS = buildAlgorithmGroups(
  ['EC', 'RSA', 'SM2', 'Ed25519', 'Ed448'],
  false,
)
/** EC 曲线。 */
const EC_CURVES = ['P-256', 'P-384', 'P-521']
/** RSA 位数。 */
const RSA_BITS = [1024, 2048, 3072, 4096]
/** 预设标识兜底顺序（接口不可用时仍能渲染下拉框）。 */
const PRESET_FALLBACK_IDS = ['server', 'client', 'email', 'code-signing', 'ca', 'intermediate-ca']
/** 主体备用名类型顺序。 */
const SAN_TYPES: SANType[] = ['dns', 'ip', 'email', 'uri', 'registeredId']
/** 密钥用途可选位。 */
const KEY_USAGE_OPTIONS = [
  'critical',
  'digitalSignature',
  'nonRepudiation',
  'keyEncipherment',
  'dataEncipherment',
  'keyAgreement',
  'keyCertSign',
  'cRLSign',
  'encipherOnly',
  'decipherOnly',
]
/** 扩展密钥用途可选值。 */
const EXT_KEY_USAGE_OPTIONS = [
  'serverAuth',
  'clientAuth',
  'codeSigning',
  'emailProtection',
  'timeStamping',
  'ocspSigning',
  'anyExtendedKeyUsage',
]
/** 私钥加密算法。 */
const CIPHERS = ['AES-256-CBC', 'DES-EDE3-CBC']

/** 主体 DN 的全部字段（值与请求字段名一致）。 */
const DN_FIELDS = [
  'cn',
  'o',
  'ou',
  'c',
  'st',
  'l',
  'serialNumber',
  'emailAddress',
  'title',
  'dc',
] as const

/** 主体 DN 的请求字段名。 */
const DN_REQUEST_KEYS: Record<(typeof DN_FIELDS)[number], string> = {
  cn: 'CN',
  o: 'O',
  ou: 'OU',
  c: 'C',
  st: 'ST',
  l: 'L',
  serialNumber: 'serialNumber',
  emailAddress: 'emailAddress',
  title: 'title',
  dc: 'DC',
}

/** 「新建密钥」模式下的主体默认值。 */
const DEFAULT_DN: Record<(typeof DN_FIELDS)[number], string> = {
  cn: 'csr.example.com',
  o: 'Toolbit Test',
  ou: '',
  c: 'CN',
  st: '',
  l: '',
  serialNumber: '',
  emailAddress: '',
  title: '',
  dc: '',
}

const { t, tm } = useI18n()

/** 详细程度。 */
const detail = ref<Detail>('basic')
/** 是否为高级模式。 */
const advanced = computed(() => detail.value === 'advanced')

/** 生成方式。 */
const mode = ref<CSRGenMode>('new')
/** 用途预设。 */
const certType = ref('server')
/** 源证书（from-cert 模式）。 */
const certificate = ref('')
const certificateFormat = ref('auto')
/** 主体 DN。 */
const dn = ref<Record<(typeof DN_FIELDS)[number], string>>({ ...DEFAULT_DN })
/** 主体备用名。 */
const sans = ref<SANEntry[]>([{ type: 'dns', value: 'csr.example.com' }])
/** 挑战口令。 */
const challengePassword = ref('')

/** 密钥参数。 */
const keyAlgorithm = ref('EC')
const keyCurve = ref('P-256')
const keyBits = ref(2048)

/** 签名摘要；空串表示按密钥类型自动选择。 */
const digest = ref('')

/** 是否使用已有私钥。 */
const useExisting = ref(false)
const existingKey = ref('')
const existingFormat = ref('pem')
const existingPassphrase = ref('')

/** 基本约束。 */
const isCa = ref(false)
const pathLen = ref(-1)
/** 密钥用途。 */
const keyUsages = ref<string[]>(['critical', 'digitalSignature', 'keyEncipherment'])
const extKeyUsages = ref<string[]>(['serverAuth'])

/** 私钥输出加密。 */
const privateKeyPassphrase = ref('')
const privateKeyCipher = ref('AES-256-CBC')

/** 已加载的预设。 */
const presets = ref<CSRPreset[]>([])
/** 签名摘要目录。 */
const digestCatalog = ref<CSRDigestCatalog>({ all: [], byAlgorithm: {} })

const {
  state,
  data,
  meta,
  error,
  run: execute,
  reset: resetRun,
} = useToolRun<CSRGenResult>({ slug: 'csr-gen' })

const running = computed(() => state.value === 'loading')

/** 当前预设（未加载时为 null）。 */
const currentPreset = computed<CSRPreset | null>(
  () => presets.value.find((preset) => preset.id === certType.value) ?? null,
)

/** 下拉框里的预设标识；接口不可用时回落到静态顺序。 */
const presetIDs = computed<string[]>(() =>
  presets.value.length > 0 ? presets.value.map((preset) => preset.id) : PRESET_FALLBACK_IDS,
)

/** 曲线候选：SM2 固定国密曲线，EC 用 NIST 曲线。 */
const curveOptions = computed<string[]>(() => (keyAlgorithm.value === 'SM2' ? ['SM2'] : EC_CURVES))

/** 密钥用途标签。 */
const keyUsageChips = computed<FilterChipOption[]>(() =>
  KEY_USAGE_OPTIONS.map((value) => ({
    value,
    label: t(`tools.csr-gen.options.ku.${value}`),
  })),
)

/** 扩展密钥用途标签。 */
const extKeyUsageChips = computed<FilterChipOption[]>(() =>
  EXT_KEY_USAGE_OPTIONS.map((value) => ({
    value,
    label: t(`tools.csr-gen.options.eku.${value}`),
  })),
)

/** from-cert 模式下必须提供源证书与配对私钥。 */
const runnable = computed(() => {
  if (mode.value === 'from-cert') {
    return certificate.value !== '' && existingKey.value !== ''
  }
  // 勾了「使用已有私钥」就必须真的填一把，否则服务端会报缺少密钥。
  if (useExisting.value) {
    return existingKey.value !== ''
  }
  return true
})

/** 拉取预设：失败时保持空列表，界面回落到静态标识。 */
onMounted(() => {
  void loadPresets()
})

/** 拉取预设定值。 */
async function loadPresets(): Promise<void> {
  try {
    const result = await fetchCSRPresets()
    presets.value = result.data.presets
    digestCatalog.value = result.data.digests
    applyPreset(certType.value)
  } catch {
    presets.value = []
  }
}

/** 当前密钥算法可用的摘要（兼容性与密钥类型绑定，由后端给出）。 */
const digestOptions = computed<string[]>(() => {
  // 「使用已有私钥」时算法未知：给出全集，由服务端在解析后判定兼容性。
  if (useExisting.value) {
    return digestCatalog.value.all
  }
  // 映射里没有该算法才回退全集；**空数组**表示该算法没有摘要概念，
  // 不能回退（否则 ML-DSA / Ed25519 会错误地显示全部摘要）。
  return resolveDigestOptions(digestCatalog.value, keyAlgorithm.value)
})

/** 是否是后量子签名算法（ML-DSA / SLH-DSA）。 */
const isPQC = computed(() => isPQCAlgorithm(keyAlgorithm.value))

/**
 * 切换密钥算法时校正摘要。
 *
 * 摘要与密钥类型绑定（SM2 只接受 SM3、Ed25519 / Ed448 没有摘要概念），
 * 换了算法后原摘要可能不再可用。
 */
watch([keyAlgorithm, digestOptions], () => {
  if (digest.value === '') {
    return
  }
  if (!digestOptions.value.includes(digest.value)) {
    digest.value = ''
  }
})

/** 应用预设的默认值。 */
function applyPreset(id: string): void {
  const preset = presets.value.find((item) => item.id === id)
  if (!preset) {
    return
  }
  keyAlgorithm.value = preset.keyAlgorithm
  keyCurve.value = preset.keyCurve || 'P-256'
  if (preset.keyBits > 0) {
    keyBits.value = preset.keyBits
  }
  isCa.value = preset.isCa
  pathLen.value = preset.pathLen
  keyUsages.value = [...preset.keyUsage]
  extKeyUsages.value = [...preset.extKeyUsage]
}

/** 预设下拉变化。 */
function onPresetChange(id: string): void {
  certType.value = id
  applyPreset(id)
}

/** 切换密钥算法时校正曲线与位数。 */
function onAlgorithmChange(): void {
  // 后量子算法的参数档位由算法名决定，不接受长度与曲线参数。
  if (isPQC.value) {
    keyCurve.value = ''
    keyBits.value = 0
    return
  }
  if (keyAlgorithm.value === 'SM2') {
    keyCurve.value = 'SM2'
    return
  }
  if (keyCurve.value === 'SM2' || !EC_CURVES.includes(keyCurve.value)) {
    keyCurve.value = 'P-256'
  }
  if (keyBits.value === 0) {
    keyBits.value = 2048
  }
}

/**
 * 取消「标记为 CA」时清掉路径长度。
 *
 * 路径长度只在 CA 证书上有意义；留着会写出「CA:FALSE + pathlen」这种
 * 自相矛盾的扩展。
 */
watch(isCa, (value) => {
  if (!value) {
    pathLen.value = -1
  }
})

/**
 * 生成方式切换时重置主体与备用名。
 *
 * 「由证书导出」下主体与备用名默认**留空**：留空表示沿用证书里的值，
 * 填了才覆盖同名项。若沿用新建模式的默认值，就会把证书的主体顶掉。
 */
watch(mode, (value) => {
  if (value === 'from-cert') {
    dn.value = Object.fromEntries(DN_FIELDS.map((field) => [field, ''])) as typeof dn.value
    sans.value = []
    useExisting.value = true
    return
  }
  dn.value = { ...DEFAULT_DN }
  sans.value = [{ type: 'dns', value: DEFAULT_DN.cn }]
  useExisting.value = false
})

/** 添加一条备用名。 */
function addSan(): void {
  sans.value = [...sans.value, { type: 'dns', value: '' }]
}

/** 删除一条备用名。 */
function removeSan(index: number): void {
  sans.value = sans.value.filter((_, i) => i !== index)
}

/** 结果页签：摘要 / CSR / 私钥 / 文本视图。 */
const views = computed<ResultView[]>(() => {
  const list: ResultView[] = [{ id: 'summary', label: t('tools.csr-gen.views.summary') }]
  list.push({ id: 'csr', label: t('tools.csr-gen.views.csr') })
  if ((data.value?.privateKeyPem ?? '') !== '') {
    list.push({ id: 'key', label: t('tools.csr-gen.views.key') })
  }
  if ((data.value?.textView ?? '') !== '') {
    list.push({ id: 'text', label: t('tools.csr-gen.views.text') })
  }
  return list
})

/** 当前页签。 */
const activeView = ref('summary')

/** 结果文本：结构化摘要 + 产物（全文复制 / 下载的数据源）。 */
const resultText = computed(() => {
  const result = data.value
  if (!result) {
    return ''
  }
  const head = [
    `${t('tools.csr-gen.results.subject')}: ${result.info.subjectText}`,
    `${t('tools.csr-gen.results.sans')}: ${sanText(result.info.sans) || '-'}`,
    `${t('tools.csr-gen.results.key')}: ${keyText(result)}`,
    `${t('tools.csr-gen.results.signatureValid')}: ${result.info.signatureValid}`,
    `${t('tools.csr-gen.results.fingerprint')}: ${result.info.fingerprintSha256}`,
    '',
    result.csrPem,
  ]
  if (result.privateKeyPem) {
    head.push('', result.privateKeyPem)
  }
  return head.join('\n')
})

const faq = computed<FaqItem[]>(() => tm('tools.csr-gen.faq') as FaqItem[])

/** 密钥的单行描述。 */
function keyText(result: CSRGenResult): string {
  return result.keyCurve ? `${result.keyType} ${result.keyCurve}` : `${result.keyType} ${result.keyBits}`
}

/** 备用名条目的单行描述。 */
function sanText(entries: SANEntry[]): string {
  return entries.map((entry) => `${entry.type}:${entry.value}`).join(', ')
}

/** 基本约束的单行描述。 */
function basicConstraintsText(value: CSRGenResult['info']['basicConstraints']): string {
  if (!value) {
    return '-'
  }
  if (!value.isCa) {
    return 'CA:FALSE'
  }
  return value.pathLen >= 0 ? `CA:TRUE, pathlen:${value.pathLen}` : 'CA:TRUE'
}

/** 摘要统计卡片。 */
const stats = computed<StatGridItem[]>(() => {
  const result = data.value
  if (!result) {
    return []
  }
  const items: StatGridItem[] = [
    { label: t('tools.csr-gen.results.subject'), value: result.info.subjectText, wide: true },
    { label: t('tools.csr-gen.results.key'), value: keyText(result) },
    {
      label: t('tools.csr-gen.results.signatureValid'),
      value: result.info.signatureValid ? t('tools.common.verdict.pass') : t('tools.common.verdict.fail'),
      level: result.info.signatureValid ? ('success' as const) : ('danger' as const),
    },
    { label: t('tools.csr-gen.results.fingerprint'), value: result.info.fingerprintSha256, wide: true },
    {
      label: t('tools.csr-gen.results.publicKeyFingerprint'),
      value: result.publicKeyFingerprint || '-',
      wide: true,
    },
    {
      label: t('tools.csr-gen.results.signatureAlgorithm'),
      value: result.info.signatureAlgorithm,
    },
  ]
  if (result.privateKeyFormat !== '') {
    items.push({
      label: t('tools.csr-gen.results.privateKeyFormat'),
      value: result.privateKeyFormat,
    })
  }
  return items
})

/** 摘要页签里的扩展信息。 */
const extensionRows = computed<KeyValueRow[]>(() => {
  const result = data.value
  if (!result) {
    return []
  }
  return [
    {
      label: t('tools.csr-gen.results.sans'),
      value: sanText(result.info.sans) || '-',
    },
    {
      label: t('tools.csr-gen.results.keyUsage'),
      value: result.info.keyUsage.join(', ') || '-',
    },
    {
      label: t('tools.csr-gen.results.extKeyUsage'),
      value: result.info.extendedKeyUsage.join(', ') || '-',
    },
    {
      label: t('tools.csr-gen.results.basicConstraints'),
      value: basicConstraintsText(result.info.basicConstraints),
    },
    {
      label: t('tools.csr-gen.results.digest'),
      value: result.digest || t('tools.csr-gen.options.digests.auto'),
    },
  ]
})

/** 提交的主体：基础模式只带 CN / O / 国家代码。 */
function subjectPayload(): Record<string, string> {
  const fields: (typeof DN_FIELDS)[number][] = advanced.value
    ? [...DN_FIELDS]
    : ['cn', 'o', 'c']
  const out: Record<string, string> = {}
  for (const field of fields) {
    const value = dn.value[field]
    if (value !== '') {
      out[DN_REQUEST_KEYS[field]] = value
    }
  }
  return out
}

/**
 * 基本约束是否需要显式提交。
 *
 * 与预设的默认值一致时**不**提交，由服务端按 `certType` 推导；
 * 用户改过才显式提交（此时显式值优先于预设）。
 */
function basicConstraintsOverride(): Record<string, unknown> | null {
  if (!advanced.value) {
    return null
  }
  const preset = currentPreset.value
  if (preset && preset.isCa === isCa.value && preset.pathLen === pathLen.value) {
    return null
  }
  return { isCa: isCa.value, pathLen: pathLen.value }
}

/**
 * 密钥参数载荷。
 *
 * 后量子算法的参数档位由算法名决定，**不接受**长度与曲线参数，
 * 因此这类算法只提交算法名。
 */
function keyPayload(): Record<string, unknown> {
  const payload: Record<string, unknown> = { type: keyAlgorithm.value }
  if (!isPQC.value) {
    payload.bits = keyBits.value
    payload.curve = keyCurve.value
  }
  return payload
}

/** 运行当前输入。 */
function run(): void {
  const payload: Record<string, unknown> = {
    mode: mode.value,
    certType: certType.value,
    subject: subjectPayload(),
    key: keyPayload(),
    sans: sans.value.filter((entry) => entry.value !== ''),
  }
  if (advanced.value) {
    payload.challengePassword = challengePassword.value
    payload.privateKeyPassphrase = privateKeyPassphrase.value
    payload.privateKeyCipher = privateKeyCipher.value
    // 预设未加载时省去用途字段，让服务端按 certType 推导默认值，避免前后端默认值分叉。
    if (presets.value.length > 0) {
      payload.keyUsages = keyUsages.value
      payload.extKeyUsages = extKeyUsages.value
    }
    const override = basicConstraintsOverride()
    if (override) {
      payload.basicConstraints = override
    }
  }
  if (digest.value !== '') {
    payload.digest = digest.value
  }
  if (useExisting.value) {
    payload.existingPrivateKey = {
      data: existingKey.value,
      format: existingFormat.value,
      passphrase: existingPassphrase.value,
    }
  }
  if (mode.value === 'from-cert') {
    payload.certificate = { data: certificate.value, format: certificateFormat.value }
  }
  void execute(payload)
}

/** 重置表单与结果。 */
function reset(): void {
  detail.value = 'basic'
  mode.value = 'new'
  certificate.value = ''
  certificateFormat.value = 'auto'
  dn.value = { ...DEFAULT_DN }
  sans.value = [{ type: 'dns', value: DEFAULT_DN.cn }]
  challengePassword.value = ''
  keyAlgorithm.value = 'EC'
  keyCurve.value = 'P-256'
  keyBits.value = 2048
  digest.value = ''
  useExisting.value = false
  existingKey.value = ''
  existingFormat.value = 'pem'
  existingPassphrase.value = ''
  isCa.value = false
  pathLen.value = -1
  keyUsages.value = ['critical', 'digitalSignature', 'keyEncipherment']
  extKeyUsages.value = ['serverAuth']
  privateKeyPassphrase.value = ''
  privateKeyCipher.value = 'AES-256-CBC'
  certType.value = 'server'
  applyPreset('server')
  resetRun()
}

/** 填入示例。 */
function fillExample(): void {
  reset()
  useExisting.value = true
  existingKey.value = DEFAULT_EXAMPLE.existingKey
  dn.value.cn = DEFAULT_EXAMPLE.cn
  dn.value.o = ''
  sans.value = [{ type: 'dns', value: DEFAULT_EXAMPLE.cn }]
  challengePassword.value = ''
}
</script>

<template>
  <ToolPageLayout
    slug="csr-gen"
    wide
  >
    <template #panel>
      <ToolPanel>
        <template #input>
          <div class="field-row">
            <label class="field">
              <span class="field__label">{{ t('tools.csr-gen.fields.uiMode') }}</span>
              <ElRadioGroup
                v-model="detail"
                class="field__select"
                :aria-label="t('tools.csr-gen.fields.uiMode')"
              >
                <ElRadioButton value="basic">
                  {{ t('tools.csr-gen.options.uiModes.basic') }}
                </ElRadioButton>
                <ElRadioButton value="advanced">
                  {{ t('tools.csr-gen.options.uiModes.advanced') }}
                </ElRadioButton>
              </ElRadioGroup>
            </label>

            <label class="field">
              <span class="field__label">{{ t('tools.csr-gen.fields.certType') }}</span>
              <ElSelect
                :model-value="certType"
                class="field__select"
                :aria-label="t('tools.csr-gen.fields.certType')"
                @update:model-value="onPresetChange"
              >
                <ElOption
                  v-for="id in presetIDs"
                  :key="id"
                  :label="t(`tools.csr-gen.options.presets.${id}`)"
                  :value="id"
                />
              </ElSelect>
            </label>
          </div>

          <p class="field__hint">
            {{ t('tools.csr-gen.hints.uiMode') }}
          </p>

          <template v-if="advanced">
            <label class="field">
              <span class="field__label">{{ t('tools.csr-gen.fields.mode') }}</span>
              <ElRadioGroup
                v-model="mode"
                class="field__select"
                :aria-label="t('tools.csr-gen.fields.mode')"
              >
                <ElRadioButton value="new">
                  {{ t('tools.csr-gen.options.modes.new') }}
                </ElRadioButton>
                <ElRadioButton value="from-cert">
                  {{ t('tools.csr-gen.options.modes.from-cert') }}
                </ElRadioButton>
              </ElRadioGroup>
            </label>

            <MaterialInput
              v-if="mode === 'from-cert'"
              v-model="certificate"
              v-model:format="certificateFormat"
              :label="t('tools.csr-gen.fields.certificate')"
              slug="csr-gen"
            />

            <p class="field__hint">
              {{ t('tools.csr-gen.hints.mode') }}
            </p>
          </template>

          <h3 class="group__title">
            {{ t('tools.csr-gen.sections.subject') }}
          </h3>

          <div class="field-row">
            <label class="field field--grow">
              <span class="field__label">{{ t('tools.csr-gen.fields.cn') }}</span>
              <ElInput
                v-model="dn.cn"
                class="field__input"
                spellcheck="false"
                autocomplete="off"
              />
            </label>
            <label class="field field--grow">
              <span class="field__label">{{ t('tools.csr-gen.fields.org') }}</span>
              <ElInput
                v-model="dn.o"
                class="field__input"
                spellcheck="false"
                autocomplete="off"
              />
            </label>
            <label class="field field--narrow">
              <span class="field__label">{{ t('tools.csr-gen.fields.country') }}</span>
              <ElInput
                v-model="dn.c"
                class="field__input"
                maxlength="2"
                spellcheck="false"
                autocomplete="off"
              />
            </label>
          </div>

          <template v-if="advanced">
            <div class="field-row">
              <label class="field field--grow">
                <span class="field__label">{{ t('tools.csr-gen.fields.ou') }}</span>
                <ElInput
                  v-model="dn.ou"
                  class="field__input"
                  spellcheck="false"
                  autocomplete="off"
                />
              </label>
              <label class="field field--grow">
                <span class="field__label">{{ t('tools.csr-gen.fields.state') }}</span>
                <ElInput
                  v-model="dn.st"
                  class="field__input"
                  spellcheck="false"
                  autocomplete="off"
                />
              </label>
              <label class="field field--grow">
                <span class="field__label">{{ t('tools.csr-gen.fields.locality') }}</span>
                <ElInput
                  v-model="dn.l"
                  class="field__input"
                  spellcheck="false"
                  autocomplete="off"
                />
              </label>
            </div>

            <div class="field-row">
              <label class="field field--grow">
                <span class="field__label">{{ t('tools.csr-gen.fields.emailAddress') }}</span>
                <ElInput
                  v-model="dn.emailAddress"
                  class="field__input"
                  spellcheck="false"
                  autocomplete="off"
                />
              </label>
              <label class="field field--grow">
                <span class="field__label">{{ t('tools.csr-gen.fields.title') }}</span>
                <ElInput
                  v-model="dn.title"
                  class="field__input"
                  spellcheck="false"
                  autocomplete="off"
                />
              </label>
              <label class="field field--grow">
                <span class="field__label">{{ t('tools.csr-gen.fields.serialNumber') }}</span>
                <ElInput
                  v-model="dn.serialNumber"
                  class="field__input"
                  spellcheck="false"
                  autocomplete="off"
                />
              </label>
              <label class="field field--narrow">
                <span class="field__label">{{ t('tools.csr-gen.fields.dc') }}</span>
                <ElInput
                  v-model="dn.dc"
                  class="field__input"
                  spellcheck="false"
                  autocomplete="off"
                />
              </label>
            </div>
          </template>

          <h3 class="group__title">
            {{ t('tools.csr-gen.sections.san') }}
          </h3>

          <div class="san-list">
            <div
              v-for="(entry, index) in sans"
              :key="index"
              class="san-row"
            >
              <ElSelect
                v-model="entry.type"
                class="san-row__type"
                :aria-label="t('tools.csr-gen.fields.sanType')"
              >
                <ElOption
                  v-for="type in SAN_TYPES"
                  :key="type"
                  :label="t(`tools.csr-gen.options.sanTypes.${type}`)"
                  :value="type"
                />
              </ElSelect>
              <ElInput
                v-model="entry.value"
                class="san-row__value"
                spellcheck="false"
                autocomplete="off"
                :aria-label="t('tools.csr-gen.fields.sanValue')"
              />
              <ElButton
                text
                type="danger"
                :aria-label="t('tools.csr-gen.fields.removeSan')"
                @click="removeSan(index)"
              >
                ×
              </ElButton>
            </div>
            <ElButton
              text
              type="primary"
              @click="addSan"
            >
              {{ t('tools.csr-gen.fields.addSan') }}
            </ElButton>
          </div>

          <p class="field__hint">
            {{ t('tools.csr-gen.hints.san') }}
          </p>
        </template>

        <template #options>
          <h3 class="group__title">
            {{ t('tools.csr-gen.sections.key') }}
          </h3>

          <div class="field-row">
            <label class="field">
              <span class="field__label">{{ t('tools.csr-gen.fields.algorithm') }}</span>
              <ElSelect
                v-model="keyAlgorithm"
                class="field__select"
                :aria-label="t('tools.csr-gen.fields.algorithm')"
                @change="onAlgorithmChange"
              >
                <ElOptionGroup
                  v-for="group in ALGORITHM_GROUPS"
                  :key="group.key"
                  :label="t(`tools.csr-gen.options.algorithmGroups.${group.key}`)"
                >
                  <ElOption
                    v-for="name in group.algorithms"
                    :key="name"
                    :label="t(`tools.csr-gen.options.algorithms.${name}`)"
                    :value="name"
                  />
                </ElOptionGroup>
              </ElSelect>
            </label>
            <label
              v-if="keyAlgorithm === 'EC' || keyAlgorithm === 'SM2'"
              class="field"
            >
              <span class="field__label">{{ t('tools.csr-gen.fields.curve') }}</span>
              <ElSelect
                v-model="keyCurve"
                class="field__select"
                :aria-label="t('tools.csr-gen.fields.curve')"
              >
                <ElOption
                  v-for="name in curveOptions"
                  :key="name"
                  :label="name"
                  :value="name"
                />
              </ElSelect>
            </label>
            <label
              v-if="keyAlgorithm === 'RSA'"
              class="field"
            >
              <span class="field__label">{{ t('tools.csr-gen.fields.bits') }}</span>
              <ElSelect
                v-model="keyBits"
                class="field__select"
                :aria-label="t('tools.csr-gen.fields.bits')"
              >
                <ElOption
                  v-for="bits in RSA_BITS"
                  :key="bits"
                  :label="String(bits)"
                  :value="bits"
                />
              </ElSelect>
            </label>
            <label class="field">
              <span class="field__label">{{ t('tools.csr-gen.fields.digest') }}</span>
              <ElSelect
                v-model="digest"
                class="field__select"
                :aria-label="t('tools.csr-gen.fields.digest')"
              >
                <ElOption
                  :label="t('tools.csr-gen.options.digests.auto')"
                  value=""
                />
                <ElOption
                  v-for="name in digestOptions"
                  :key="name"
                  :label="name"
                  :value="name"
                />
              </ElSelect>
            </label>
          </div>

          <p
            v-if="advanced"
            class="field__hint"
          >
            {{ t('tools.csr-gen.hints.digest') }}
          </p>

          <ElCheckbox
            v-model="useExisting"
            class="field__checkbox"
            :disabled="mode === 'from-cert'"
          >
            {{ t('tools.csr-gen.fields.useExisting') }}
          </ElCheckbox>

          <KeyInput
            v-if="useExisting || mode === 'from-cert'"
            v-model="existingKey"
            v-model:format="existingFormat"
            v-model:passphrase="existingPassphrase"
            :label="t('tools.csr-gen.fields.existingPrivateKey')"
            :formats="['auto', 'pem', 'der', 'base64', 'hex']"
            show-passphrase
          />

          <template v-if="advanced">
            <h3 class="group__title">
              {{ t('tools.csr-gen.sections.extensions') }}
            </h3>

            <div class="field">
              <span class="field__label">{{ t('tools.csr-gen.fields.keyUsages') }}</span>
              <FilterChips
                :selected="keyUsages"
                :options="keyUsageChips"
                :aria-label="t('tools.csr-gen.fields.keyUsages')"
                @update:selected="(value: string[]) => (keyUsages = value)"
              />
            </div>

            <div class="field">
              <span class="field__label">{{ t('tools.csr-gen.fields.extKeyUsages') }}</span>
              <FilterChips
                :selected="extKeyUsages"
                :options="extKeyUsageChips"
                :aria-label="t('tools.csr-gen.fields.extKeyUsages')"
                @update:selected="(value: string[]) => (extKeyUsages = value)"
              />
            </div>

            <div class="field-row">
              <ElCheckbox v-model="isCa">
                {{ t('tools.csr-gen.fields.isCa') }}
              </ElCheckbox>
              <label class="field field--narrow">
                <span class="field__label">{{ t('tools.csr-gen.fields.pathLen') }}</span>
                <ElInputNumber
                  v-model="pathLen"
                  class="field__number"
                  :min="-1"
                  :max="16"
                  :step="1"
                  :aria-label="t('tools.csr-gen.fields.pathLen')"
                />
              </label>
            </div>

            <label class="field">
              <span class="field__label">{{ t('tools.csr-gen.fields.challengePassword') }}</span>
              <SensitiveInput
                v-model="challengePassword"
                :label="t('tools.csr-gen.fields.challengePassword')"
              />
            </label>

            <h3 class="group__title">
              {{ t('tools.csr-gen.sections.privateKey') }}
            </h3>

            <div class="field-row">
              <label class="field field--grow">
                <span class="field__label">{{ t('tools.csr-gen.fields.privateKeyPassphrase') }}</span>
                <SensitiveInput
                  v-model="privateKeyPassphrase"
                  :label="t('tools.csr-gen.fields.privateKeyPassphrase')"
                />
              </label>
              <label class="field">
                <span class="field__label">{{ t('tools.csr-gen.fields.privateKeyCipher') }}</span>
                <ElSelect
                  v-model="privateKeyCipher"
                  class="field__select"
                  :aria-label="t('tools.csr-gen.fields.privateKeyCipher')"
                  :disabled="privateKeyPassphrase === ''"
                >
                  <ElOption
                    v-for="cipher in CIPHERS"
                    :key="cipher"
                    :label="t(`tools.csr-gen.options.cipher.${cipher}`)"
                    :value="cipher"
                  />
                </ElSelect>
              </label>
            </div>

            <p class="field__hint">
              {{ t('tools.csr-gen.hints.passphrase') }}
            </p>
          </template>

          <p
            v-else
            class="field__hint"
          >
            {{ t('tools.csr-gen.hints.basic') }}
          </p>
        </template>

        <template #footer>
          <RunBar
            :running="running"
            :disabled="!runnable"
            @run="run"
            @reset="reset"
            @example="fillExample"
          />
        </template>
      </ToolPanel>
    </template>

    <template #result>
      <ResultPanel
        v-model:active-view="activeView"
        :state="state"
        :text="resultText"
        :meta="meta"
        :error="error"
        :title="t('tools.csr-gen.results.output')"
        :views="views"
        hide-text
        @retry="run"
      >
        <template #view="{ viewId }">
          <template v-if="viewId === 'summary'">
            <StatGrid :items="stats" />
            <KeyValueTable :rows="extensionRows" />
          </template>

          <ProductText
            v-else-if="viewId === 'csr' && data"
            :label="t('tools.csr-gen.results.csr')"
            :content="data.csrPem"
            filename="csr.pem"
            mime="application/x-pem-file"
          />

          <ProductText
            v-else-if="viewId === 'key' && data"
            :label="t('tools.csr-gen.results.keyPem')"
            :content="data.privateKeyPem"
            filename="private-key.pem"
            mime="application/x-pem-file"
          />

          <ProductText
            v-else-if="viewId === 'text' && data"
            :label="t('tools.csr-gen.results.textView')"
            :content="data.textView"
            filename="csr.txt"
          />
        </template>
      </ResultPanel>
    </template>

    <template #usage>
      <p class="prose">
        {{ t('tools.csr-gen.description') }}
      </p>
    </template>

    <template #faq>
      <dl class="faq">
        <template
          v-for="item in faq"
          :key="item.q"
        >
          <dt class="faq__q">
            {{ item.q }}
          </dt>
          <dd class="faq__a">
            {{ item.a }}
          </dd>
        </template>
      </dl>
    </template>
  </ToolPageLayout>
</template>

<style scoped>
.group__title {
  margin: var(--tb-space-3) 0 var(--tb-space-2);
  font-size: var(--tb-font-sm);
  font-weight: 600;
  color: var(--tb-text-secondary);
}

.san-list {
  display: flex;
  flex-direction: column;
  gap: var(--tb-space-2);
}

.san-row {
  display: flex;
  gap: var(--tb-space-2);
  align-items: center;
}

.san-row__type {
  width: 9rem;
  flex: none;
}

.san-row__value {
  flex: 1;
  min-width: 0;
}
</style>
