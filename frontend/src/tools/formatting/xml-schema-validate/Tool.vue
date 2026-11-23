<script setup lang="ts">
/**
 * XML / XSD 校验工具页。
 *
 * 输入只存在于组件局部状态：离开页面即丢弃，**不写**任何浏览器存储。
 */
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
import { useToolRun } from '@/composables/useToolRun'

import { DEFAULT_EXAMPLE, EXAMPLES } from './example'

/** XSD 版本。 */
type XSDVersion = '1.0' | '1.1'

/** 一条校验失败明细。 */
interface XMLSchemaViolation {
  code: string
  message: string
  path: string
  line: number
  column: number
}

/** 后端 xml-schema-validate 工具的响应。 */
interface XMLSchemaValidateResult {
  valid: boolean
  version: string
  errors: XMLSchemaViolation[]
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
const version = ref<XSDVersion>(DEFAULT_EXAMPLE.version)
const maxErrors = ref(DEFAULT_EXAMPLE.maxErrors)

const { state, data, meta, error, run: execute, reset: resetRun } = useToolRun<XMLSchemaValidateResult>({
  slug: 'xml-schema-validate',
})

const running = computed(() => state.value === 'loading')

/** 版本选项。 */
const versionOptions: XSDVersion[] = ['1.0', '1.1']

/** 原始响应（作为「原文」视图）。 */
const rawJson = computed(() => (data.value ? JSON.stringify(data.value, null, 2) : ''))

/** 结果文本：结论摘要。 */
const resultText = computed(() => {
  const result = data.value
  if (!result) {
    return ''
  }
  const head = result.valid
    ? t('tools.xml-schema-validate.results.passed')
    : t('tools.xml-schema-validate.results.failed', { count: result.errorCount })
  return [head, ...result.errors.map((item) => `${item.path || '/'} ${item.code}`)].join('\n')
})

/** 常见问题。 */
const faq = computed<FaqItem[]>(() => tm('tools.xml-schema-validate.faq') as FaqItem[])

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
      label: t('tools.xml-schema-validate.results.validity'),
      value: result.valid ? t('tools.xml-schema-validate.results.passed') : t('common.states.no'),
      level: result.valid ? 'success' : 'danger',
    },
    { label: t('tools.xml-schema-validate.results.version'), value: result.version },
    { label: t('tools.xml-schema-validate.results.errorCount'), value: String(result.errorCount) },
    {
      label: t('tools.xml-schema-validate.results.truncated'),
      value: result.truncated ? t('common.states.yes') : t('common.states.no'),
      level: result.truncated ? 'warning' : 'muted',
    },
    {
      label: t('tools.xml-schema-validate.results.size'),
      value: t('tools.xml-schema-validate.results.sizeValue', {
        schema: result.stats.schemaBytes,
        instance: result.stats.instanceBytes,
      }),
      wide: true,
    },
  ]
})

/** 明细表格列定义。 */
const errorColumns = computed<DataTableColumn[]>(() => [
  { key: 'code', label: t('tools.xml-schema-validate.results.code') },
  { key: 'path', label: t('tools.xml-schema-validate.results.path') },
  { key: 'position', label: t('tools.xml-schema-validate.results.position') },
  { key: 'message', label: t('tools.xml-schema-validate.results.reason') },
])

/** 明细表格行。 */
const errorRows = computed<DataTableRow[]>(() =>
  (data.value?.errors ?? []).map((item, index) => ({
    key: `error-${index}`,
    cells: {
      code: item.code,
      path: item.path || '/',
      position: item.line ? `${item.line}:${item.column}` : '',
      message: item.message,
    },
  })),
)

/** 是否可以运行。 */
const canRun = computed(() => schema.value.trim() !== '' && instance.value.trim() !== '')

/** 执行校验。 */
function run(): void {
  void execute({
    schema: schema.value,
    instance: instance.value,
    version: version.value,
    maxErrors: maxErrors.value,
  })
}

/** 填入示例。 */
function fillExample(index: number): void {
  const example = EXAMPLES[index] ?? DEFAULT_EXAMPLE
  schema.value = example.schema
  instance.value = example.instance
  version.value = example.version
  maxErrors.value = example.maxErrors
  resetRun()
}

/** 重置表单与结果。 */
function reset(): void {
  schema.value = DEFAULT_EXAMPLE.schema
  instance.value = DEFAULT_EXAMPLE.instance
  version.value = DEFAULT_EXAMPLE.version
  maxErrors.value = DEFAULT_EXAMPLE.maxErrors
  resetRun()
}
</script>

<template>
  <ToolPageLayout
    slug="xml-schema-validate"
    wide
  >
    <template #panel>
      <ToolPanel>
        <template #input>
          <label class="field">
            <span class="field__label">{{ t('tools.xml-schema-validate.fields.schema') }}</span>
            <CodeEditor
              v-model="schema"
              :max-rows="14"
              :placeholder="t('tools.xml-schema-validate.fields.schemaPlaceholder')"
            />
          </label>

          <label class="field">
            <span class="field__label">{{ t('tools.xml-schema-validate.fields.instance') }}</span>
            <CodeEditor
              v-model="instance"
              :max-rows="10"
              :placeholder="t('tools.xml-schema-validate.fields.instancePlaceholder')"
            />
          </label>

          <div class="field-row">
            <label class="field">
              <span class="field__label">{{ t('tools.xml-schema-validate.fields.version') }}</span>
              <ElSelect
                v-model="version"
                class="field__select"
                :aria-label="t('tools.xml-schema-validate.fields.version')"
              >
                <ElOption
                  v-for="option in versionOptions"
                  :key="option"
                  :label="option"
                  :value="option"
                />
              </ElSelect>
            </label>

            <label class="field">
              <span class="field__label">{{ t('tools.xml-schema-validate.fields.maxErrors') }}</span>
              <ElInputNumber
                v-model="maxErrors"
                class="field__input"
                :min="1"
                :max="200"
                :step="10"
              />
            </label>
          </div>

          <p class="field__hint">
            {{ t('tools.xml-schema-validate.hints.security') }}
          </p>
        </template>

        <template #footer>
          <RunBar
            :running="running"
            :disabled="!canRun"
            :examples="EXAMPLES"
            slug="xml-schema-validate"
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
        :title="t('tools.xml-schema-validate.results.validity')"
        :views="views"
        download-filename="xml-schema-validate.json"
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
            :copy-column="'code'"
          />

          <ProductText
            v-else-if="viewId === 'raw'"
            :label="t('tools.xml-schema-validate.results.raw')"
            :content="rawJson"
            filename="xml-schema-validate.json"
            mime="application/json;charset=utf-8"
          />
        </template>
      </ResultPanel>
    </template>

    <template #faq>
      <dl class="faq">
        <template
          v-for="(item, index) in faq"
          :key="index"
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
.faq {
  margin: 0;
  font-size: var(--tb-font-sm);
}

.faq__q {
  margin-top: var(--tb-space-2);
  font-weight: 600;
  color: var(--tb-text);
}

.faq__a {
  margin: var(--tb-space-1) 0 0;
  color: var(--tb-text-secondary);
}
</style>
