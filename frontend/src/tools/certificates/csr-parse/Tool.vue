<script setup lang="ts">
/**
 * CSR 解析工具页。
 *
 * CSR 内容只存在于组件局部状态；离开页面即丢弃，
 * **不写**任何浏览器存储（AGENTS.md §4.11）。
 *
 * 结果区分六个页签：摘要 / 名称 / 公钥 / 扩展 / 文本视图 / CSR PEM；
 * 默认停在「摘要」，产物（文本视图、PEM）各自独立成页签。
 */
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'

import MaterialInput from '@/components/tool/MaterialInput.vue'
import DataTable, { type DataTableColumn, type DataTableRow } from '@/components/tool/DataTable.vue'
import KeyValueTable, { type KeyValueRow } from '@/components/tool/KeyValueTable.vue'
import ProductText from '@/components/tool/ProductText.vue'
import ResultPanel, { type ResultView } from '@/components/tool/ResultPanel.vue'
import RunBar from '@/components/tool/RunBar.vue'
import StatGrid, { type StatGridItem } from '@/components/tool/StatGrid.vue'
import ToolPageLayout from '@/components/tool/ToolPageLayout.vue'
import ToolPanel from '@/components/tool/ToolPanel.vue'
import { useToolRun } from '@/composables/useToolRun'
import { DEFAULT_EXAMPLE } from '@/tools/certificates/csr-parse/example'

/** 后端 csr-parse 工具的响应。 */
interface CSRParseResult {
  subject: { field: string; value: string }[]
  subjectText: string
  sans: { type: string; value: string }[]
  publicKey: { algorithm: string; bits: number; curve: string }
  signatureAlgorithm: string
  signatureAlgorithmOid: string
  extensions: {
    nid: number
    oid: string
    name: string
    critical: boolean
    value: string
  }[]
  fingerprintSha256: string
  challengePasswordPresent: boolean
  signatureValid: boolean
  pem: string
  textView: string
}

/** 常见问题条目。 */
interface FaqItem {
  q: string
  a: string
}

const { t, tm } = useI18n()

/** 备用名条目的单行描述。 */
function sanText(entries: { type: string; value: string }[]): string {
  return entries.map((entry) => `${entry.type}:${entry.value}`).join(', ')
}

const csr = ref('')
const csrFormat = ref('auto')

const {
  state,
  data,
  meta,
  error,
  run: execute,
  reset: resetRun,
  bindInput,
  useAsInput,
} = useToolRun<CSRParseResult>({ slug: 'csr-parse' })

/**
 * 结果区的「作为新输入」：把 **CSR PEM** 回填到主输入框（仅内存，不写存储）。
 *
 * 回填的是 PEM 而不是结果摘要：摘要不是可解析的材料，
 * 回填后应当能直接再次解析。
 */
bindInput(() => {
  csr.value = data.value?.pem ?? ''
})

const running = computed(() => state.value === 'loading')

/** 结果页签：摘要 / 名称 / 公钥 / 扩展 / 文本视图 / CSR PEM。 */
const views = computed<ResultView[]>(() => [
  { id: 'summary', label: t('tools.csr-parse.views.summary') },
  { id: 'names', label: t('tools.csr-parse.views.names') },
  { id: 'publicKey', label: t('tools.csr-parse.views.publicKey') },
  { id: 'extensions', label: t('tools.csr-parse.views.extensions') },
  { id: 'text', label: t('tools.csr-parse.views.text') },
  { id: 'pem', label: t('tools.csr-parse.views.pem') },
])

/** 当前页签；默认停在「摘要」。 */
const activeView = ref('summary')

/** 结果文本：结构化摘要 + 产物（全文复制 / 下载的数据源）。 */
const resultText = computed(() => {
  const result = data.value
  if (!result) {
    return ''
  }
  const head = [
    `${t('tools.csr-parse.results.subject')}: ${result.subjectText}`,
    `${t('tools.csr-parse.results.publicKey')}: ${result.publicKey.algorithm} ${result.publicKey.bits}`,
    `${t('tools.csr-parse.results.signatureAlgorithm')}: ${result.signatureAlgorithm}`,
    `${t('tools.csr-parse.results.signatureValid')}: ${result.signatureValid}`,
    `${t('tools.csr-parse.results.fingerprint')}: ${result.fingerprintSha256}`,
    `${t('tools.csr-parse.results.challengePassword')}: ${result.challengePasswordPresent}`,
  ]
  if (result.sans.length > 0) {
    head.push(`${t('tools.csr-parse.results.sans')}: ${sanText(result.sans)}`)
  }
  if (result.extensions.length > 0) {
    head.push('')
    head.push(t('tools.csr-parse.results.extensions'))
    for (const ext of result.extensions) {
      head.push(`  ${ext.name || ext.oid}${ext.critical ? ' (critical)' : ''}: ${ext.value}`)
    }
  }
  if (result.textView) {
    head.push('')
    head.push(t('tools.csr-parse.views.text'))
    head.push(result.textView)
  }
  return head.join('\n')
})

const faq = computed<FaqItem[]>(() => tm('tools.csr-parse.faq') as FaqItem[])

/** 摘要统计卡片。 */
const stats = computed<StatGridItem[]>(() => {
  const result = data.value
  if (!result) {
    return []
  }
  return [
    {
      label: t('tools.csr-parse.results.publicKey'),
      value: `${result.publicKey.algorithm} ${result.publicKey.bits}`,
    },
    { label: t('tools.csr-parse.results.signatureAlgorithm'), value: result.signatureAlgorithm },
    {
      label: t('tools.csr-parse.results.signatureValid'),
      value: result.signatureValid ? t('tools.common.verdict.pass') : t('tools.common.verdict.fail'),
      level: result.signatureValid ? ('success' as const) : ('danger' as const),
    },
    {
      label: t('tools.csr-parse.results.challengePassword'),
      value: result.challengePasswordPresent ? t('common.states.yes') : t('common.states.no'),
    },
  ]
})

/** 明细行（主体 DN、指纹、备用名等长值）。 */
const detailRows = computed<KeyValueRow[]>(() => {
  const result = data.value
  if (!result) {
    return []
  }
  return [
    { label: t('tools.csr-parse.results.subject'), value: result.subjectText },
    { label: t('tools.csr-parse.results.fingerprint'), value: result.fingerprintSha256 },
    { label: t('tools.csr-parse.results.sans'), value: sanText(result.sans) || '-' },
  ]
})

/** 「名称」页签：主体 RDN 条目。 */
const subjectRows = computed<KeyValueRow[]>(() => {
  const result = data.value
  if (!result) {
    return []
  }
  const rows: KeyValueRow[] = result.subject.map((entry) => ({
    label: entry.field,
    value: entry.value,
  }))
  rows.push({
    label: t('tools.csr-parse.results.subjectText'),
    value: result.subjectText,
  })
  return rows
})

/** 「公钥」页签：公钥元信息与备用名。 */
const publicKeyRows = computed<KeyValueRow[]>(() => {
  const result = data.value
  if (!result) {
    return []
  }
  const rows: KeyValueRow[] = [
    { label: t('tools.csr-parse.results.algorithm'), value: result.publicKey.algorithm },
    { label: t('tools.csr-parse.results.bits'), value: String(result.publicKey.bits) },
  ]
  if (result.publicKey.curve) {
    rows.push({ label: t('tools.csr-parse.results.curve'), value: result.publicKey.curve })
  }
  rows.push({
    label: t('tools.csr-parse.results.sans'),
    value: sanText(result.sans) || '-',
  })
  return rows
})

/** 请求扩展表格列定义。 */
const extensionColumns = computed<DataTableColumn[]>(() => [
  { key: 'name', label: t('tools.csr-parse.results.extensionName'), mono: true },
  { key: 'oid', label: t('tools.csr-parse.results.extensionOid'), mono: true },
  { key: 'critical', label: t('tools.csr-parse.results.extensionCritical') },
  { key: 'value', label: t('tools.csr-parse.results.extensionValue'), mono: true },
])

/** 请求扩展表格行。 */
const extensionRows = computed<DataTableRow[]>(() =>
  (data.value?.extensions ?? []).map((ext, index) => ({
    key: `${ext.oid}-${index}`,
    cells: {
      name: ext.name || ext.oid,
      oid: ext.oid,
      critical: ext.critical ? t('common.states.yes') : t('common.states.no'),
      value: ext.value,
    },
  })),
)

/** 运行当前输入。 */
function run(): void {
  void execute({
    input: { data: csr.value, format: csrFormat.value },
  })
}

/** 重置表单与结果。 */
function reset(): void {
  csr.value = ''
  csrFormat.value = 'auto'
  resetRun()
}

/** 填入示例。 */
function fillExample(): void {
  csr.value = DEFAULT_EXAMPLE.csr
  csrFormat.value = 'auto'
  resetRun()
}
</script>

<template>
  <ToolPageLayout
    slug="csr-parse"
  >
    <template #panel>
      <ToolPanel>
        <template #input>
          <MaterialInput
            v-model="csr"
            v-model:format="csrFormat"
            :label="t('tools.csr-parse.fields.csr')"
          />
        </template>

        <template #footer>
          <RunBar
            :running="running"
            :disabled="csr.trim() === ''"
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
        :title="t('tools.csr-parse.results.info')"
        :views="views"
        :use-as-input="useAsInput"
        hide-text
        @retry="run"
      >
        <template #view="{ viewId }">
          <template v-if="viewId === 'summary'">
            <StatGrid :items="stats" />
            <KeyValueTable :rows="detailRows" />
          </template>

          <KeyValueTable
            v-else-if="viewId === 'names'"
            :rows="subjectRows"
          />

          <KeyValueTable
            v-else-if="viewId === 'publicKey'"
            :rows="publicKeyRows"
          />

          <DataTable
            v-else-if="viewId === 'extensions'"
            :columns="extensionColumns"
            :rows="extensionRows"
            :copy-column="'value'"
            :empty="t('tools.csr-parse.results.noExtensions')"
          />

          <ProductText
            v-else-if="viewId === 'text' && data"
            :label="t('tools.csr-parse.views.text')"
            :content="data.textView"
            filename="csr.txt"
          />

          <ProductText
            v-else-if="viewId === 'pem' && data"
            :label="t('tools.csr-parse.views.pem')"
            :content="data.pem"
            filename="csr.pem"
            mime="application/x-pem-file"
          />
        </template>
      </ResultPanel>
    </template>

    <template #usage>
      <p class="prose">
        {{ t('tools.csr-parse.description') }}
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
