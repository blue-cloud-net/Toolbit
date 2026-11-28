<script setup lang="ts">
/**
 * 国际化域名转换工具页。
 *
 * 输入只存在于组件局部状态：离开页面即丢弃，**不写**任何浏览器存储。
 */
import { ElInput } from 'element-plus/es/components/input/index'
import 'element-plus/es/components/input/style/css'
import { ElOption, ElSelect } from 'element-plus/es/components/select/index'
import 'element-plus/es/components/select/style/css'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'

import DataTable, { type DataTableColumn, type DataTableRow } from '@/components/tool/DataTable.vue'
import ProductText from '@/components/tool/ProductText.vue'
import ResultPanel, { type ResultView } from '@/components/tool/ResultPanel.vue'
import RunBar from '@/components/tool/RunBar.vue'
import StatGrid, { type StatGridItem } from '@/components/tool/StatGrid.vue'
import ToolPageLayout from '@/components/tool/ToolPageLayout.vue'
import ToolPanel from '@/components/tool/ToolPanel.vue'
import { useAutoRun } from '@/composables/useAutoRun'
import { useToolRun } from '@/composables/useToolRun'

import { DEFAULT_EXAMPLE, EXAMPLES } from './example'

/** 转换方向。 */
type Direction = 'auto' | 'toAscii' | 'toUnicode'

/** IDNA 配置。 */
type Profile = 'uts46' | 'transitional' | 'registration'

/** 严重级别。 */
type Severity = 'error' | 'warn' | 'info'

/** 一个标签的转换结果。 */
interface IDNLabel {
  index: number
  unicode: string
  ascii: string
  changed: boolean
  scripts: string[]
}

/** 一个问题。 */
interface IDNFinding {
  code: string
  severity: Severity
  labelIndex: number
  scripts: string[]
}

/** 后端 idn-convert 工具的响应。 */
interface IDNConvertResult {
  input: string
  direction: Direction
  profile: Profile
  output: string
  valid: boolean
  labels: IDNLabel[]
  findings: IDNFinding[]
}

/** 常见问题条目。 */
interface FaqItem {
  q: string
  a: string
}

const { t, tm } = useI18n()

const input = ref(DEFAULT_EXAMPLE.input)
const direction = ref<Direction>(DEFAULT_EXAMPLE.direction as Direction)
const profile = ref<Profile>(DEFAULT_EXAMPLE.profile as Profile)

const { state, data, meta, error, run: execute, reset: resetRun } = useToolRun<IDNConvertResult>({
  slug: 'idn-convert',
})

const running = computed(() => state.value === 'loading')

/** 转换方向选项。 */
const directionOptions: Direction[] = ['auto', 'toAscii', 'toUnicode']

/** IDNA 配置选项。 */
const profileOptions: Profile[] = ['uts46', 'transitional', 'registration']

/** 原始 JSON（作为「原文」视图）。 */
const rawJson = computed(() => (data.value ? JSON.stringify(data.value, null, 2) : ''))

/** 常见问题。 */
const faq = computed<FaqItem[]>(() => tm('tools.idn-convert.faq') as FaqItem[])

/** 结果页签：摘要 / 标签 / 问题 / 原文。 */
const views = computed<ResultView[]>(() => [
  { id: 'summary', label: t('tools.idn-convert.views.summary') },
  { id: 'labels', label: t('tools.idn-convert.views.labels') },
  { id: 'findings', label: t('tools.idn-convert.views.findings') },
  { id: 'raw', label: t('tools.idn-convert.views.raw') },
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
      label: t('tools.idn-convert.results.output'),
      value: result.output || '—',
      wide: true,
      // 转换结果本身就是用户要拿走的东西，复制按钮放在它旁边。
      copyable: result.output !== '',
    },
    {
      label: t('tools.idn-convert.results.direction'),
      value: t(`tools.idn-convert.options.direction.${result.direction}`),
    },
    {
      label: t('tools.idn-convert.results.profile'),
      value: t(`tools.idn-convert.options.profile.${result.profile}`),
    },
    {
      label: t('tools.idn-convert.results.valid'),
      value: result.valid ? t('common.states.yes') : t('common.states.no'),
      level: result.valid ? 'success' : 'danger',
    },
  ]
})

/** 标签表格列定义。 */
const labelColumns = computed<DataTableColumn[]>(() => [
  { key: 'index', label: t('tools.idn-convert.results.index'), mono: false },
  { key: 'unicode', label: t('tools.idn-convert.results.unicode') },
  { key: 'ascii', label: t('tools.idn-convert.results.ascii') },
  {
    key: 'changed',
    label: t('tools.idn-convert.results.changed'),
    mono: false,
  },
  { key: 'scripts', label: t('tools.idn-convert.results.scripts') },
])

/** 标签表格行。 */
const labelRows = computed<DataTableRow[]>(() =>
  (data.value?.labels ?? []).map((label) => ({
    key: `label-${label.index}`,
    cells: {
      index: String(label.index),
      unicode: label.unicode,
      ascii: label.ascii,
      changed: label.changed ? t('common.states.yes') : t('common.states.no'),
      scripts: label.scripts.join(', '),
    },
  })),
)

/** 问题表格列定义。 */
const findingColumns = computed<DataTableColumn[]>(() => [
  { key: 'severity', label: t('tools.idn-convert.results.severity'), mono: false },
  { key: 'code', label: t('tools.idn-convert.results.code') },
  { key: 'label', label: t('tools.idn-convert.results.label'), mono: false },
  { key: 'detail', label: t('tools.idn-convert.results.detail') },
])

/** 问题表格行。 */
const findingRows = computed<DataTableRow[]>(() =>
  (data.value?.findings ?? []).map((finding, index) => ({
    key: `finding-${index}`,
    cells: {
      severity: t(`tools.idn-convert.severity.${finding.severity}`),
      code: finding.code,
      label: finding.labelIndex >= 0 ? String(finding.labelIndex) : '—',
      detail: t(`tools.idn-convert.finding.${finding.code}`),
    },
  })),
)

/** 是否可以运行。 */
const canRun = computed(() => input.value.trim() !== '')

/** 执行转换。 */
function run(): void {
  void execute({
    input: input.value.trim(),
    direction: direction.value,
    profile: profile.value,
  })
}

useAutoRun({
  slug: 'idn-convert',
  run,
  watch: [input, direction, profile],
  enabled: () => input.value.trim() !== '',
})

/** 填入示例。 */
function fillExample(index: number): void {
  const example = EXAMPLES[index] ?? DEFAULT_EXAMPLE
  input.value = example.input
  direction.value = example.direction as Direction
  profile.value = example.profile as Profile
  resetRun()
}

/** 重置表单与结果。 */
function reset(): void {
  input.value = DEFAULT_EXAMPLE.input
  direction.value = DEFAULT_EXAMPLE.direction as Direction
  profile.value = DEFAULT_EXAMPLE.profile as Profile
  resetRun()
}
</script>

<template>
  <ToolPageLayout
    slug="idn-convert"
  >
    <template #panel>
      <ToolPanel>
        <template #input>
          <label class="field">
            <span class="field__label">{{ t('tools.idn-convert.fields.input') }}</span>
            <ElInput
              v-model="input"
              class="field__input"
              spellcheck="false"
              autocomplete="off"
              placeholder="bücher.example.com"
            />
          </label>

          <label class="field">
            <span class="field__label">{{ t('tools.idn-convert.fields.direction') }}</span>
            <ElSelect
              v-model="direction"
              class="field__input"
            >
              <ElOption
                v-for="option in directionOptions"
                :key="option"
                :label="t(`tools.idn-convert.options.direction.${option}`)"
                :value="option"
              />
            </ElSelect>
          </label>

          <label class="field">
            <span class="field__label">{{ t('tools.idn-convert.fields.profile') }}</span>
            <ElSelect
              v-model="profile"
              class="field__input"
            >
              <ElOption
                v-for="option in profileOptions"
                :key="option"
                :label="t(`tools.idn-convert.options.profile.${option}`)"
                :value="option"
              />
            </ElSelect>
          </label>

          <p class="field__hint">
            {{ t('tools.idn-convert.hints.direction') }}
          </p>
        </template>

        <template #footer>
          <RunBar
            :running="running"
            :disabled="!canRun"
            :examples="EXAMPLES"
            slug="idn-convert"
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
        :meta="meta"
        :error="error"
        :title="t('tools.idn-convert.results.output')"
        :views="views"
        @retry="run"
      >
        <template #view="{ viewId }">
          <template v-if="viewId === 'summary' && data">
            <StatGrid :items="stats" />
          </template>

          <DataTable
            v-else-if="viewId === 'labels'"
            class="table"
            :columns="labelColumns"
            :rows="labelRows"
            :copy-column="'ascii'"
          />

          <DataTable
            v-else-if="viewId === 'findings'"
            class="table"
            :columns="findingColumns"
            :rows="findingRows"
          />

          <ProductText
            v-else-if="viewId === 'raw'"
            :label="t('tools.idn-convert.results.raw')"
            :content="rawJson"
            filename="idn-convert.json"
            mime="application/json;charset=utf-8"
          />
        </template>
      </ResultPanel>
    </template>

    <template #usage>
      <p class="prose">
        {{ t('tools.idn-convert.hints.profile') }}
      </p>
      <p class="prose">
        {{ t('tools.idn-convert.hints.mixed') }}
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
