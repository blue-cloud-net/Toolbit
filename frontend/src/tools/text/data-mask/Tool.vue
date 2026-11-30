<script setup lang="ts">
/**
 * 敏感数据脱敏工具页。
 *
 * 输入只存在于组件局部状态；离开页面即丢弃，**不写**任何浏览器存储。
 */
import { ElCheckbox } from 'element-plus/es/components/checkbox/index'
import 'element-plus/es/components/checkbox/style/css'
import { ElCheckboxGroup } from 'element-plus/es/components/checkbox/index'
import 'element-plus/es/components/checkbox/style/css'
import { ElInput } from 'element-plus/es/components/input/index'
import 'element-plus/es/components/input/style/css'
import { ElInputNumber } from 'element-plus/es/components/input-number/index'
import 'element-plus/es/components/input-number/style/css'
import { ElOption, ElSelect } from 'element-plus/es/components/select/index'
import 'element-plus/es/components/select/style/css'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'

import DataTable, { type DataTableColumn, type DataTableRow } from '@/components/tool/DataTable.vue'
import ProductText from '@/components/tool/ProductText.vue'
import ResultPanel, { type ResultView } from '@/components/tool/ResultPanel.vue'
import RunBar from '@/components/tool/RunBar.vue'
import StatGrid from '@/components/tool/StatGrid.vue'
import ToolPageLayout from '@/components/tool/ToolPageLayout.vue'
import ToolPanel from '@/components/tool/ToolPanel.vue'
import { buildSummary } from '@/components/tool/summary'
import { useAutoRun } from '@/composables/useAutoRun'
import { useToolRun } from '@/composables/useToolRun'
import { EXAMPLES } from '@/tools/text/data-mask/example'

/** 一处脱敏记录。 */
interface MaskMatch {
  /** 脱敏类型。 */
  type: string
  /** 命中次数。 */
  count: number
  /** 脱敏样例。 */
  sample: string
}

/** 后端 data-mask 工具的响应。 */
interface DataMaskResult {
  /** 脱敏后的文本。 */
  masked: string
  /** 各类脱敏统计。 */
  matches: MaskMatch[]
  /** 脱敏总数。 */
  total: number
}

/** 常见问题条目。 */
interface FaqItem {
  q: string
  a: string
}

const { t, tm } = useI18n()

const text = ref('手机号 13800138000，邮箱 user@example.com，身份证 110101199003072516')
const types = ref<string[]>([])
const position = ref('keepHead')
const keepCount = ref(3)

const { state, data, meta, error, run: execute, reset: resetRun } = useToolRun<DataMaskResult>({
  slug: 'data-mask',
})

const running = computed(() => state.value === 'loading')

/** 是否具备运行条件：待脱敏的文本不能为空。 */
const canRun = computed(() => text.value.trim() !== '')

/** 摘要卡片：1 项关键字段。 */
const stats = computed(() =>
  buildSummary(
    data.value as unknown as Record<string, unknown> | null,
    [
      { key: 'total', label: t('tools.data-mask.results.total') },
    ],
    { yes: t('common.states.yes'), no: t('common.states.no') },
  ),
)

/** 明细表格列定义（第 1 组）。 */
const tableColumns0 = computed<DataTableColumn[]>(() => [
  { key: 'type', label: t('tools.data-mask.results.matchType'), mono: true },
  { key: 'count', label: t('tools.data-mask.results.matchCount'), align: 'right' },
  { key: 'sample', label: t('tools.data-mask.results.matchSample'), mono: true },
])

/** 明细表格行（第 1 组）。 */
const tableRows0 = computed<DataTableRow[]>(() =>
  (data.value?.matches ?? []).map((item) => ({
    key: ((m) => m.type)(item),
    cells: ((m) => ({ type: m.type, count: String(m.count), sample: m.sample }))(item),
  })),
)

/** 结果页签：摘要 / 产物。 */
const views = computed<ResultView[]>(() => [
  { id: 'summary' },
  { id: 'masked' },
])

/** 当前页签；默认停在「摘要」。 */
const activeView = ref('summary')

/** 结论徽章：命中数量。 */
const verdict = computed(() => {
  if (!data.value) {
    return null
  }
  return data.value.total > 0
    ? { level: 'warning' as const, label: `${data.value.total}` }
    : { level: 'success' as const, label: t('tools.data-mask.results.total') }
})

const faq = computed<FaqItem[]>(() => tm('tools.data-mask.faq') as FaqItem[])

/** 运行当前输入。 */
function run(): void {
  if (text.value.trim() === '') {
    return
  }
  void execute({
    text: text.value,
    types: types.value,
    position: position.value,
    keepCount: keepCount.value,
  })
}

// 输入变化后自动运行（catalog 的 autoRun 为 true 时生效）。
useAutoRun({
  slug: 'data-mask',
  run,
  watch: [text, types, position, keepCount],
  enabled: () => canRun.value,
})

/** 重置表单与结果。 */
function reset(): void {
  text.value = '手机号 13800138000，邮箱 user@example.com，身份证 110101199003072516'
  types.value = []
  position.value = 'keepHead'
  keepCount.value = 3
  resetRun()
}

/** 填入指定示例。 */
function fillExample(index: number): void {
  const example = EXAMPLES[index]
  if (!example) {
    return
  }
  text.value = example.text
  resetRun()
}
</script>

<template>
  <ToolPageLayout
    slug="data-mask"
  >
    <template #panel>
      <ToolPanel>
        <template #input>
          <label class="field field--grow">
            <span class="field__label">{{ t('tools.data-mask.fields.text') }}</span>
            <ElInput
              v-model="text"
              class="field__input tb-mono"
              type="textarea"
              :rows="6"
              autocomplete="off"
              :aria-label="t('tools.data-mask.fields.text')"
            />
          </label>

          <p class="field__hint">
            {{ t('tools.data-mask.hints.text') }}
          </p>
        </template>

        <template #options>
          <div class="field field--grow">
            <span class="field__label">{{ t('tools.data-mask.fields.types') }}</span>
            <ElCheckboxGroup
              v-model="types"
              class="field__checkgroup"
              :aria-label="t('tools.data-mask.fields.types')"
            >
              <ElCheckbox value="phone">
                {{ t('tools.data-mask.types.phone') }}
              </ElCheckbox>
              <ElCheckbox value="idCard">
                {{ t('tools.data-mask.types.idCard') }}
              </ElCheckbox>
              <ElCheckbox value="bankCard">
                {{ t('tools.data-mask.types.bankCard') }}
              </ElCheckbox>
              <ElCheckbox value="email">
                {{ t('tools.data-mask.types.email') }}
              </ElCheckbox>
              <ElCheckbox value="name">
                {{ t('tools.data-mask.types.name') }}
              </ElCheckbox>
              <ElCheckbox value="ip">
                {{ t('tools.data-mask.types.ip') }}
              </ElCheckbox>
            </ElCheckboxGroup>
          </div>

          <label class="field">
            <span class="field__label">{{ t('tools.data-mask.fields.position') }}</span>
            <ElSelect
              v-model="position"
              class="field__select"
              :aria-label="t('tools.data-mask.fields.position')"
            >
              <ElOption
                :label="t('tools.data-mask.options.position.keepHead')"
                value="keepHead"
              />
              <ElOption
                :label="t('tools.data-mask.options.position.keepTail')"
                value="keepTail"
              />
              <ElOption
                :label="t('tools.data-mask.options.position.keepBoth')"
                value="keepBoth"
              />
              <ElOption
                :label="t('tools.data-mask.options.position.hash')"
                value="hash"
              />
            </ElSelect>
          </label>

          <label class="field">
            <span class="field__label">{{ t('tools.data-mask.fields.keepCount') }}</span>
            <ElInputNumber
              v-model="keepCount"
              class="field__select"
              :min="0"
              :max="32"
              :aria-label="t('tools.data-mask.fields.keepCount')"
            />
          </label>
        </template>

        <template #footer>
          <RunBar
            :running="running"
            :disabled="!canRun"
            :examples="EXAMPLES"
            :slug="'data-mask'"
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
        :verdict="verdict"
        :views="views"
        :title="t('tools.data-mask.results.masked')"
        @retry="run"
      >
        <template #view="{ viewId }">
          <template v-if="viewId === 'summary' && data">
            <StatGrid :items="stats" />

            <DataTable
              v-if="tableRows0.length > 0"
              class="table"
              :columns="tableColumns0"
              :rows="tableRows0"
              :copy-column="'sample'"
            />
          </template>

          <ProductText
            v-else-if="viewId === 'masked' && data"
            :label="t('tools.data-mask.views.masked')"
            :content="String(data.masked ?? '')"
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
