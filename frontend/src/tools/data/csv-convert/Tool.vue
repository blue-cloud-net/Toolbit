<script setup lang="ts">
/**
 * CSV 转换工具页。
 *
 * 输入只存在于组件局部状态；离开页面即丢弃，**不写**任何浏览器存储。
 */
import { ElCheckbox } from 'element-plus/es/components/checkbox/index'
import 'element-plus/es/components/checkbox/style/css'
import { ElInput } from 'element-plus/es/components/input/index'
import 'element-plus/es/components/input/style/css'
import { ElOption, ElSelect } from 'element-plus/es/components/select/index'
import 'element-plus/es/components/select/style/css'
import { ElSwitch } from 'element-plus/es/components/switch/index'
import 'element-plus/es/components/switch/style/css'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'

import DataTable from '@/components/tool/DataTable.vue'
import ProductText from '@/components/tool/ProductText.vue'
import ResultPanel, { type ResultView } from '@/components/tool/ResultPanel.vue'
import RunBar from '@/components/tool/RunBar.vue'
import StatGrid from '@/components/tool/StatGrid.vue'
import ToolPageLayout from '@/components/tool/ToolPageLayout.vue'
import ToolPanel from '@/components/tool/ToolPanel.vue'
import { buildSummary } from '@/components/tool/summary'
import { useAutoRun } from '@/composables/useAutoRun'
import { useToolRun } from '@/composables/useToolRun'
import { EXAMPLES } from '@/tools/data/csv-convert/example'
import {
  CUSTOM_DELIMITER_PRESET,
  DELIMITER_PRESETS,
  buildColumnSpec,
  previewTable,
  type DelimiterPreset,
} from '@/tools/data/csv-convert/csvColumns'

/** 后端 csv-convert 工具的响应。 */
interface CSVConvertResult {
  /** 转换方向。 */
  operation: string
  /** 转换结果。 */
  output: string
  /** 数据行数。 */
  rowCount: number
  /** 列数。 */
  columnCount: number
  /** 列名。 */
  columns: string[]
  /** 结果预览（最多 20 行）。 */
  preview: {
    /** 预览列名。 */
    columns: string[]
    /** 预览数据行。 */
    rows: string[][]
  }
}

/** 常见问题条目。 */
interface FaqItem {
  q: string
  a: string
}

const { t, tm } = useI18n()

const operation = ref('csvToJson')
const input = ref('name,age\nAlice,30\nBob,25')
const delimiterPreset = ref<DelimiterPreset>('comma')
const customDelimiter = ref(',')
const hasHeader = ref(true)
const pretty = ref(false)
const transpose = ref(false)
const trimSpace = ref(false)
const strictQuotes = ref(false)
const columnSelect = ref('')
const columnOrder = ref('')
const columnRename = ref('')
const columnDrop = ref('')

const { state, data, meta, error, run: execute, reset: resetRun } = useToolRun<CSVConvertResult>({
  slug: 'csv-convert',
})

const running = computed(() => state.value === 'loading')

/** 是否具备运行条件：待转换的表格内容不能为空。 */
const canRun = computed(() => input.value.trim() !== '')

/** 是否处于自定义分隔符预设。 */
const customDelimiterEnabled = computed(() => delimiterPreset.value === CUSTOM_DELIMITER_PRESET)

/** 预览表格：列名取 preview.columns，行取 preview.rows。 */
const preview = computed(() => previewTable(data.value?.preview.columns ?? [], data.value?.preview.rows ?? []))

/** 摘要卡片：3 项关键字段。 */
const stats = computed(() =>
  buildSummary(
    data.value as unknown as Record<string, unknown> | null,
    [
      { key: 'rowCount', label: t('tools.csv-convert.results.rowCount') },
      { key: 'columnCount', label: t('tools.csv-convert.results.columnCount') },
      { key: 'columns', label: t('tools.csv-convert.results.columns'), format: (v) => (Array.isArray(v) ? v.join(', ') : ''), wide: true },
    ],
    { yes: t('common.states.yes'), no: t('common.states.no') },
  ),
)

/** 结果页签：摘要 / 产物。 */
const views = computed<ResultView[]>(() => [
  { id: 'summary' },
  { id: 'output' },
])

/** 当前页签；默认停在「摘要」。 */
const activeView = ref('summary')

const faq = computed<FaqItem[]>(() => tm('tools.csv-convert.faq') as FaqItem[])

/** 运行当前输入。 */
function run(): void {
  if (input.value.trim() === '') {
    return
  }
  void execute({
    operation: operation.value,
    input: input.value,
    delimiterPreset: delimiterPreset.value,
    delimiter: customDelimiterEnabled.value ? customDelimiter.value : '',
    hasHeader: hasHeader.value,
    pretty: pretty.value,
    transpose: transpose.value,
    trimSpace: trimSpace.value,
    strictQuotes: strictQuotes.value,
    columns: buildColumnSpec({
      select: columnSelect.value,
      order: columnOrder.value,
      rename: columnRename.value,
      drop: columnDrop.value,
    }),
  })
}

// 输入变化后自动运行（catalog 的 autoRun 为 true 时生效）。
useAutoRun({
  slug: 'csv-convert',
  run,
  watch: [
    operation,
    input,
    delimiterPreset,
    customDelimiter,
    hasHeader,
    pretty,
    transpose,
    trimSpace,
    strictQuotes,
    columnSelect,
    columnOrder,
    columnRename,
    columnDrop,
  ],
  enabled: () => canRun.value,
})

/** 重置表单与结果。 */
function reset(): void {
  operation.value = 'csvToJson'
  input.value = 'name,age\nAlice,30\nBob,25'
  delimiterPreset.value = 'comma'
  customDelimiter.value = ','
  hasHeader.value = true
  pretty.value = false
  transpose.value = false
  trimSpace.value = false
  strictQuotes.value = false
  columnSelect.value = ''
  columnOrder.value = ''
  columnRename.value = ''
  columnDrop.value = ''
  resetRun()
}

/** 填入指定示例。 */
function fillExample(index: number): void {
  const example = EXAMPLES[index]
  if (!example) {
    return
  }
  input.value = example.input
  resetRun()
}
</script>

<template>
  <ToolPageLayout
    slug="csv-convert"
  >
    <template #panel>
      <ToolPanel>
        <template #input>
          <label class="field">
            <span class="field__label">{{ t('tools.csv-convert.fields.operation') }}</span>
            <ElSelect
              v-model="operation"
              class="field__select"
              :aria-label="t('tools.csv-convert.fields.operation')"
            >
              <ElOption
                :label="t('tools.csv-convert.options.operation.csvToJson')"
                value="csvToJson"
              />
              <ElOption
                :label="t('tools.csv-convert.options.operation.jsonToCsv')"
                value="jsonToCsv"
              />
            </ElSelect>
          </label>

          <label class="field field--grow">
            <span class="field__label">{{ t('tools.csv-convert.fields.input') }}</span>
            <ElInput
              v-model="input"
              class="field__input tb-mono"
              type="textarea"
              :rows="8"
              autocomplete="off"
              :aria-label="t('tools.csv-convert.fields.input')"
            />
          </label>
        </template>

        <template #options>
          <div class="field-row">
            <label class="field">
              <span class="field__label">{{ t('tools.csv-convert.fields.delimiterPreset') }}</span>
              <ElSelect
                v-model="delimiterPreset"
                class="field__select"
                :aria-label="t('tools.csv-convert.fields.delimiterPreset')"
              >
                <ElOption
                  v-for="preset in DELIMITER_PRESETS"
                  :key="preset"
                  :label="t(`tools.csv-convert.options.delimiterPreset.${preset}`)"
                  :value="preset"
                />
              </ElSelect>
            </label>

            <label class="field field--narrow">
              <span class="field__label">{{ t('tools.csv-convert.fields.customDelimiter') }}</span>
              <ElInput
                v-model="customDelimiter"
                class="field__input tb-mono"
                maxlength="1"
                autocomplete="off"
                :disabled="!customDelimiterEnabled"
                :aria-label="t('tools.csv-convert.fields.customDelimiter')"
              />
            </label>
          </div>

          <div class="field-row">
            <label class="field">
              <span class="field__label">{{ t('tools.csv-convert.fields.transpose') }}</span>
              <ElSwitch
                v-model="transpose"
                :aria-label="t('tools.csv-convert.fields.transpose')"
              />
            </label>

            <label class="field">
              <span class="field__label">{{ t('tools.csv-convert.fields.trimSpace') }}</span>
              <ElSwitch
                v-model="trimSpace"
                :aria-label="t('tools.csv-convert.fields.trimSpace')"
              />
            </label>

            <label class="field">
              <span class="field__label">{{ t('tools.csv-convert.fields.strictQuotes') }}</span>
              <ElSwitch
                v-model="strictQuotes"
                :aria-label="t('tools.csv-convert.fields.strictQuotes')"
              />
            </label>
          </div>

          <label class="field">
            <span class="field__label">{{ t('tools.csv-convert.fields.columnSelect') }}</span>
            <ElInput
              v-model="columnSelect"
              class="field__input tb-mono"
              autocomplete="off"
              :aria-label="t('tools.csv-convert.fields.columnSelect')"
            />
          </label>

          <label class="field">
            <span class="field__label">{{ t('tools.csv-convert.fields.columnOrder') }}</span>
            <ElInput
              v-model="columnOrder"
              class="field__input tb-mono"
              autocomplete="off"
              :aria-label="t('tools.csv-convert.fields.columnOrder')"
            />
          </label>

          <label class="field">
            <span class="field__label">{{ t('tools.csv-convert.fields.columnRename') }}</span>
            <ElInput
              v-model="columnRename"
              class="field__input tb-mono"
              type="textarea"
              :rows="2"
              autocomplete="off"
              :aria-label="t('tools.csv-convert.fields.columnRename')"
            />
          </label>

          <label class="field">
            <span class="field__label">{{ t('tools.csv-convert.fields.columnDrop') }}</span>
            <ElInput
              v-model="columnDrop"
              class="field__input tb-mono"
              autocomplete="off"
              :aria-label="t('tools.csv-convert.fields.columnDrop')"
            />
          </label>

          <label class="field field--check">
            <ElCheckbox
              v-model="hasHeader"
              :aria-label="t('tools.csv-convert.fields.hasHeader')"
            >
              {{ t('tools.csv-convert.fields.hasHeader') }}
            </ElCheckbox>
          </label>

          <label class="field field--check">
            <ElCheckbox
              v-model="pretty"
              :aria-label="t('tools.csv-convert.fields.pretty')"
            >
              {{ t('tools.csv-convert.fields.pretty') }}
            </ElCheckbox>
          </label>

          <p class="field__hint">
            {{ t('tools.csv-convert.hints.input') }}
          </p>
          <p class="field__hint">
            {{ t('tools.csv-convert.hints.delimiterPreset') }}
          </p>
          <p class="field__hint">
            {{ t('tools.csv-convert.hints.columns') }}
          </p>
        </template>

        <template #footer>
          <RunBar
            :running="running"
            :disabled="!canRun"
            :examples="EXAMPLES"
            :slug="'csv-convert'"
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
        :copyable="false"
        :meta="meta"
        :error="error"
        :views="views"
        :title="t('tools.csv-convert.results.output')"
        @retry="run"
      >
        <template #view="{ viewId }">
          <template v-if="viewId === 'summary' && data">
            <StatGrid :items="stats" />

            <p class="preview__label">
              {{ t('tools.csv-convert.results.preview') }}
            </p>
            <DataTable
              :columns="preview.columns"
              :rows="preview.rows"
              :empty="t('tools.csv-convert.results.previewEmpty')"
            />
          </template>

          <ProductText
            v-else-if="viewId === 'output' && data"
            :label="t('tools.csv-convert.views.output')"
            :content="String(data.output ?? '')"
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
/* 预览表格的标题行：与表格之间留一点呼吸。 */
.preview__label {
  margin: 0;
  font-size: var(--tb-font-xs);
  font-weight: 600;
  color: var(--tb-text-secondary);
}
</style>
