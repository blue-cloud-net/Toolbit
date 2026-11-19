<script setup lang="ts">
/**
 * JSON Schema 校验工具页。
 *
 * 输入只存在于组件局部状态：离开页面即丢弃，**不写**任何浏览器存储。
 */
import { ElCheckbox } from 'element-plus/es/components/checkbox/index'
import 'element-plus/es/components/checkbox/style/css'
import { ElInputNumber } from 'element-plus/es/components/input-number/index'
import 'element-plus/es/components/input-number/style/css'
import { ElOption, ElSelect } from 'element-plus/es/components/select/index'
import 'element-plus/es/components/select/style/css'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'

import CodeEditor from '@/components/tool/CodeEditor.vue'
import DataTable, { type DataTableColumn, type DataTableRow } from '@/components/tool/DataTable.vue'
import ProductText from '@/components/tool/ProductText.vue'
import ResultPanel, { type ResultView } from '@/components/tool/ResultPanel.vue'
import RunBar from '@/components/tool/RunBar.vue'
import StatGrid, { type StatGridItem } from '@/components/tool/StatGrid.vue'
import ToolPageLayout from '@/components/tool/ToolPageLayout.vue'
import ToolPanel from '@/components/tool/ToolPanel.vue'
import { useAutoRun } from '@/composables/useAutoRun'
import { useToolRun } from '@/composables/useToolRun'
import { useValidation } from '@/composables/useValidation'

import { DEFAULT_EXAMPLE, EXAMPLES } from './example'

/** 方言选项。 */
type Draft = 'auto' | 'draft7' | '2019-09' | '2020-12'

/** 一条校验失败明细。 */
interface JSONSchemaViolation {
  instancePath: string
  schemaPath: string
  keyword: string
  params: Record<string, unknown>
}

/** 后端 json-schema-validate 工具的响应。 */
interface JSONSchemaValidateResult {
  valid: boolean
  requestedDraft: Draft
  dialect: string
  dialectSource: string
  errors: JSONSchemaViolation[]
  errorCount: number
  truncated: boolean
  stats: {
    schemaBytes: number
    instanceBytes: number
  }
}

/** 常见问题条目。 */
interface FaqItem {
  q: string
  a: string
}

const { t, tm } = useI18n()

const schema = ref(DEFAULT_EXAMPLE.schema)
const instance = ref(DEFAULT_EXAMPLE.instance)
const draft = ref<Draft>(DEFAULT_EXAMPLE.draft as Draft)
const assertFormat = ref(DEFAULT_EXAMPLE.assertFormat)
const maxErrors = ref(DEFAULT_EXAMPLE.maxErrors)

const { state, data, meta, error, run: execute, reset: resetRun } = useToolRun<JSONSchemaValidateResult>({
  slug: 'json-schema-validate',
})

const running = computed(() => state.value === 'loading')

/** 方言选项。 */
const draftOptions: Draft[] = ['auto', 'draft7', '2019-09', '2020-12']

/** 输入的纯前端 JSON 语法检查；不发请求、不写存储。 */
const { validation: schemaValidation } = useValidation(schema, { format: 'json' })
const { validation: instanceValidation } = useValidation(instance, { format: 'json' })

/** 原始 JSON（作为「原文」视图）。 */
const rawJson = computed(() => (data.value ? JSON.stringify(data.value, null, 2) : ''))

/** 结果文本：结论摘要。 */
const resultText = computed(() => {
  const result = data.value
  if (!result) {
    return ''
  }
  const head = result.valid
    ? t('tools.json-schema-validate.results.passed')
    : t('tools.json-schema-validate.results.failed', { count: result.errorCount })
  return [head, ...result.errors.map((item) => `${item.instancePath || '/'} ${item.keyword}`)].join('\n')
})

/** 常见问题。 */
const faq = computed<FaqItem[]>(() => tm('tools.json-schema-validate.faq') as FaqItem[])

/** 结果页签：摘要 / 明细 / 原文。 */
const views = computed<ResultView[]>(() => [
  { id: 'summary' },
  { id: 'errors' },
  { id: 'raw' },
])

/** 当前页签。 */
const activeView = ref('summary')

/** 摘要卡片。 */
const stats = computed<StatGridItem[]>(() => {
  const result = data.value
  if (!result) {
    return []
  }
  return [
    {
      label: t('tools.json-schema-validate.results.validity'),
      value: result.valid ? t('tools.json-schema-validate.results.passed') : t('common.states.no'),
      level: result.valid ? 'success' : 'danger',
    },
    { label: t('tools.json-schema-validate.results.dialect'), value: result.dialect },
    {
      label: t('tools.json-schema-validate.results.dialectSource'),
      value:
        result.dialectSource === '$schema'
          ? t('tools.json-schema-validate.results.dialectSourceSchema')
          : t('tools.json-schema-validate.results.dialectSourceDefault'),
    },
    { label: t('tools.json-schema-validate.results.errorCount'), value: String(result.errorCount) },
    {
      label: t('tools.json-schema-validate.results.truncated'),
      value: result.truncated ? t('common.states.yes') : t('common.states.no'),
      level: result.truncated ? 'warning' : 'muted',
    },
    {
      label: t('tools.json-schema-validate.results.size'),
      value: t('tools.json-schema-validate.results.sizeValue', {
        schema: result.stats.schemaBytes,
        instance: result.stats.instanceBytes,
      }),
      wide: true,
    },
  ]
})

/** 明细表格列定义。 */
const errorColumns = computed<DataTableColumn[]>(() => [
  { key: 'instancePath', label: t('tools.json-schema-validate.results.instancePath') },
  { key: 'schemaPath', label: t('tools.json-schema-validate.results.schemaPath') },
  { key: 'keyword', label: t('tools.json-schema-validate.results.keyword') },
  { key: 'params', label: t('tools.json-schema-validate.results.params') },
])

/** 明细表格行。 */
const errorRows = computed<DataTableRow[]>(() =>
  (data.value?.errors ?? []).map((item, index) => ({
    key: `error-${index}`,
    cells: {
      instancePath: item.instancePath || '/',
      schemaPath: item.schemaPath || '/',
      keyword: item.keyword,
      params: formatParams(item.params),
    },
  })),
)

/** 把关键字参数渲染成一行文本。 */
function formatParams(params: Record<string, unknown>): string {
  return Object.entries(params)
    .map(([key, value]) => `${key}=${Array.isArray(value) ? value.join('|') : String(value)}`)
    .join('  ')
}

/** 是否可以运行。 */
const canRun = computed(() => schema.value.trim() !== '' && instance.value.trim() !== '')

/** 执行校验。 */
function run(): void {
  void execute({
    schema: schema.value,
    instance: instance.value,
    draft: draft.value,
    assertFormat: assertFormat.value,
    maxErrors: maxErrors.value,
  })
}

useAutoRun({
  slug: 'json-schema-validate',
  run,
  watch: [schema, instance, draft, assertFormat, maxErrors],
  enabled: () => schema.value.trim() !== '' && instance.value.trim() !== '',
})

/** 填入示例。 */
function fillExample(index: number): void {
  const example = EXAMPLES[index] ?? DEFAULT_EXAMPLE
  schema.value = example.schema
  instance.value = example.instance
  draft.value = example.draft as Draft
  assertFormat.value = example.assertFormat
  maxErrors.value = example.maxErrors
  resetRun()
}

/** 重置表单与结果。 */
function reset(): void {
  schema.value = DEFAULT_EXAMPLE.schema
  instance.value = DEFAULT_EXAMPLE.instance
  draft.value = DEFAULT_EXAMPLE.draft as Draft
  assertFormat.value = DEFAULT_EXAMPLE.assertFormat
  maxErrors.value = DEFAULT_EXAMPLE.maxErrors
  resetRun()
}
</script>

<template>
  <ToolPageLayout
    slug="json-schema-validate"
  >
    <template #panel>
      <ToolPanel>
        <template #input>
          <label class="field">
            <span class="field__label">{{ t('tools.json-schema-validate.fields.schema') }}</span>
            <CodeEditor
              v-model="schema"
              :max-rows="14"
              :validation="schemaValidation"
              :placeholder="t('tools.json-schema-validate.fields.schemaPlaceholder')"
            />
          </label>

          <label class="field">
            <span class="field__label">{{ t('tools.json-schema-validate.fields.instance') }}</span>
            <CodeEditor
              v-model="instance"
              :max-rows="10"
              :validation="instanceValidation"
              :placeholder="t('tools.json-schema-validate.fields.instancePlaceholder')"
            />
          </label>

          <label class="field">
            <span class="field__label">{{ t('tools.json-schema-validate.fields.draft') }}</span>
            <ElSelect
              v-model="draft"
              class="field__input"
            >
              <ElOption
                v-for="option in draftOptions"
                :key="option"
                :label="t(`tools.json-schema-validate.options.draft.${option}`)"
                :value="option"
              />
            </ElSelect>
          </label>

          <label class="field field--inline">
            <ElCheckbox v-model="assertFormat">
              {{ t('tools.json-schema-validate.fields.assertFormat') }}
            </ElCheckbox>
          </label>

          <label class="field">
            <span class="field__label">{{ t('tools.json-schema-validate.fields.maxErrors') }}</span>
            <ElInputNumber
              v-model="maxErrors"
              class="field__input"
              :min="1"
              :max="200"
              :step="10"
            />
          </label>

          <p class="field__hint">
            {{ t('tools.json-schema-validate.hints.draft') }}
          </p>
        </template>

        <template #footer>
          <RunBar
            :running="running"
            :disabled="!canRun"
            :examples="EXAMPLES"
            slug="json-schema-validate"
            @run="run"
            @reset="reset"
            @fill="fillExample"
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
        :title="t('tools.json-schema-validate.results.validity')"
        :views="views"
        download-filename="json-schema-validate.json"
        download-mime="application/json;charset=utf-8"
        @retry="run"
      >
        <template #view="{ viewId }">
          <template v-if="viewId === 'summary' && data">
            <StatGrid :items="stats" />
          </template>

          <DataTable
            v-else-if="viewId === 'errors'"
            class="table"
            :columns="errorColumns"
            :rows="errorRows"
            :copy-column="'instancePath'"
          />

          <ProductText
            v-else-if="viewId === 'raw'"
            :label="t('tools.json-schema-validate.results.raw')"
            :content="rawJson"
            filename="json-schema-validate.json"
            mime="application/json;charset=utf-8"
          />
        </template>
      </ResultPanel>
    </template>

    <template #usage>
      <p class="prose">
        {{ t('tools.json-schema-validate.hints.format') }}
      </p>
      <p class="prose">
        {{ t('tools.json-schema-validate.hints.remote') }}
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
.table {
  margin-top: var(--tb-space-3);
}
</style>
