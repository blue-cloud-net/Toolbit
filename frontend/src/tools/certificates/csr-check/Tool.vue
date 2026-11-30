<script setup lang="ts">
/**
 * CSR 体检工具页。
 *
 * CSR 只含公钥与签名，不含私钥；输入只存在于组件局部状态，
 * **不写**任何浏览器存储（AGENTS.md §4.11）。
 */
import { ElOption, ElSelect } from 'element-plus/es/components/select/index'
import 'element-plus/es/components/select/style/css'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'

import DataTable, {
  type DataTableColumn,
  type DataTableRow,
  type DataTableCellLevel,
} from '@/components/tool/DataTable.vue'
import KeyValueTable, { type KeyValueRow } from '@/components/tool/KeyValueTable.vue'
import MaterialInput from '@/components/tool/MaterialInput.vue'
import ResultPanel, { type ResultView, type Verdict } from '@/components/tool/ResultPanel.vue'
import RunBar from '@/components/tool/RunBar.vue'
import StatGrid, { type StatGridItem } from '@/components/tool/StatGrid.vue'
import ToolPageLayout from '@/components/tool/ToolPageLayout.vue'
import ToolPanel from '@/components/tool/ToolPanel.vue'
import { useToolRun } from '@/composables/useToolRun'
import type { CSRCheck, CSRCheckLevel, CSRCheckResult } from '@/types/csr'
import { DEFAULT_EXAMPLE } from '@/tools/certificates/csr-check/example'

/** 常见问题条目。 */
interface FaqItem {
  q: string
  a: string
}

/** 预设标识兜底顺序。 */
const PRESET_FALLBACK_IDS = ['server', 'client', 'email', 'code-signing', 'ca', 'intermediate-ca']

const { t, tm, te } = useI18n()

/** 待体检的 CSR。 */
const csr = ref('')
const csrFormat = ref('auto')
/** 预期用途；空串表示不比对。 */
const expectedType = ref('')

const {
  state,
  data,
  meta,
  error,
  run: execute,
  reset: resetRun,
} = useToolRun<CSRCheckResult>({ slug: 'csr-check' })

const running = computed(() => state.value === 'loading')

/** 等级 → 语义色。 */
const LEVEL_TONES: Record<CSRCheckLevel, DataTableCellLevel> = {
  pass: 'success',
  warn: 'warning',
  fail: 'danger',
}

/** 结果页签：摘要 / 体检明细 / 请求信息。 */
const views = computed<ResultView[]>(() => [
  { id: 'summary', label: t('tools.csr-check.views.summary') },
  { id: 'checks', label: t('tools.csr-check.views.checks') },
  { id: 'details', label: t('tools.csr-check.views.details') },
])

/** 当前页签。 */
const activeView = ref('summary')

/** 等级文案。 */
function levelLabel(level: CSRCheckLevel): string {
  return t(`tools.csr-check.options.levels.${level}`)
}

/** 规则名称。 */
function ruleLabel(id: string): string {
  const key = `tools.csr-check.rules.${id}.label`
  return te(key) ? t(key) : id
}

/** 结论说明：优先用本地化文案，缺失时回落到后端英文兜底。 */
function detailText(check: CSRCheck): string {
  const key = `tools.csr-check.rules.${check.id}.${check.level}`
  return te(key) ? t(key) : check.message
}

/** 总体结论。 */
const verdict = computed<Verdict | null>(() => {
  const summary = data.value?.summary
  if (!summary) {
    return null
  }
  if (summary.fail > 0) {
    return { level: 'danger', label: t('tools.csr-check.results.fail') }
  }
  if (summary.warn > 0) {
    return { level: 'warning', label: t('tools.csr-check.results.warn') }
  }
  return { level: 'success', label: t('tools.csr-check.results.pass') }
})

/** 计数卡片。 */
const stats = computed<StatGridItem[]>(() => {
  const summary = data.value?.summary
  if (!summary) {
    return []
  }
  return [
    { label: t('tools.csr-check.results.pass'), value: String(summary.pass), level: 'success' },
    { label: t('tools.csr-check.results.warn'), value: String(summary.warn), level: 'warning' },
    { label: t('tools.csr-check.results.fail'), value: String(summary.fail), level: 'danger' },
  ]
})

/** 明细表列。 */
const checkColumns = computed<DataTableColumn[]>(() => [
  { key: 'level', label: t('tools.csr-check.results.level') },
  { key: 'rule', label: t('tools.csr-check.results.rule') },
  { key: 'detail', label: t('tools.csr-check.results.detail') },
])

/** 明细表行。 */
const checkRows = computed<DataTableRow[]>(() =>
  (data.value?.checks ?? []).map((check, index) => {
    const level = LEVEL_TONES[check.level]
    const rule = ruleLabel(check.id)
    return {
      key: `${check.id}-${index}`,
      badges: { level },
      cells: {
        level: levelLabel(check.level),
        rule: check.index >= 0 ? `${rule} #${check.index + 1}` : rule,
        detail: detailText(check),
      },
    }
  }),
)

/** 请求信息行。 */
const detailRows = computed<KeyValueRow[]>(() => {
  const result = data.value
  if (!result) {
    return []
  }
  return [
    { label: t('tools.csr-check.results.subject'), value: result.subjectText },
    {
      label: t('tools.csr-check.results.sans'),
      value:
        result.sans.map((entry) => `${entry.type}:${entry.value}`).join(', ') || '-',
    },
    {
      label: t('tools.csr-check.results.publicKey'),
      value: result.publicKey.curve
        ? `${result.publicKey.algorithm} ${result.publicKey.curve}`
        : `${result.publicKey.algorithm} ${result.publicKey.bits}`,
    },
    { label: t('tools.csr-check.results.signatureAlgorithm'), value: result.signatureAlgorithm },
    { label: t('tools.csr-check.results.fingerprint'), value: result.fingerprintSha256 },
  ]
})

/** 全文文本：结论逐条 + 请求信息。 */
const resultText = computed(() => {
  const result = data.value
  if (!result) {
    return ''
  }
  const lines = [
    `${t('tools.csr-check.results.subject')}: ${result.subjectText}`,
    `${t('tools.csr-check.results.fingerprint')}: ${result.fingerprintSha256}`,
    '',
  ]
  for (const check of result.checks) {
    lines.push(`[${levelLabel(check.level)}] ${ruleLabel(check.id)}: ${detailText(check)}`)
  }
  return lines.join('\n')
})

const faq = computed<FaqItem[]>(() => tm('tools.csr-check.faq') as FaqItem[])

/** 运行体检。 */
function run(): void {
  void execute({
    input: { data: csr.value, format: csrFormat.value },
    ...(expectedType.value === '' ? {} : { expectedType: expectedType.value }),
  })
}

/** 重置表单与结果。 */
function reset(): void {
  csr.value = ''
  csrFormat.value = 'auto'
  expectedType.value = ''
  resetRun()
}

/** 填入示例。 */
function fillExample(): void {
  reset()
  csr.value = DEFAULT_EXAMPLE.csr
  expectedType.value = 'server'
}
</script>

<template>
  <ToolPageLayout
    slug="csr-check"
  >
    <template #panel>
      <ToolPanel>
        <template #input>
          <MaterialInput
            v-model="csr"
            v-model:format="csrFormat"
            :label="t('tools.csr-check.fields.input')"
            slug="csr-check"
          />

          <label class="field">
            <span class="field__label">{{ t('tools.csr-check.fields.expectedType') }}</span>
            <ElSelect
              v-model="expectedType"
              class="field__select"
              :aria-label="t('tools.csr-check.fields.expectedType')"
            >
              <ElOption
                :label="t('tools.csr-check.options.expectedType.none')"
                value=""
              />
              <ElOption
                v-for="id in PRESET_FALLBACK_IDS"
                :key="id"
                :label="t(`tools.csr-check.options.presets.${id}`)"
                :value="id"
              />
            </ElSelect>
          </label>

          <p class="field__hint">
            {{ t('tools.csr-check.hints.expected') }}
          </p>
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
        :title="t('tools.csr-check.results.output')"
        :views="views"
        :verdict="verdict"
        download-filename="csr-check.txt"
        hide-text
        @retry="run"
      >
        <template #view="{ viewId }">
          <StatGrid
            v-if="viewId === 'summary'"
            :items="stats"
          />

          <DataTable
            v-else-if="viewId === 'checks'"
            :columns="checkColumns"
            :rows="checkRows"
            :empty="t('tools.csr-check.results.empty')"
          />

          <KeyValueTable
            v-else-if="viewId === 'details'"
            :rows="detailRows"
          />
        </template>
      </ResultPanel>
    </template>

    <template #usage>
      <p class="prose">
        {{ t('tools.csr-check.description') }}
      </p>
      <p class="prose">
        {{ t('tools.csr-check.hints.input') }}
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
