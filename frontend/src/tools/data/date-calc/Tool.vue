<script setup lang="ts">
/**
 * 日期计算工具页。
 *
 * 输入只存在于组件局部状态；离开页面即丢弃，**不写**任何浏览器存储。
 */
import { ElInput } from 'element-plus/es/components/input/index'
import 'element-plus/es/components/input/style/css'
import { ElInputNumber } from 'element-plus/es/components/input-number/index'
import 'element-plus/es/components/input-number/style/css'
import { ElOption, ElSelect } from 'element-plus/es/components/select/index'
import 'element-plus/es/components/select/style/css'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'

import ResultPanel from '@/components/tool/ResultPanel.vue'
import RunBar from '@/components/tool/RunBar.vue'
import StatGrid from '@/components/tool/StatGrid.vue'
import ToolPageLayout from '@/components/tool/ToolPageLayout.vue'
import ToolPanel from '@/components/tool/ToolPanel.vue'
import { buildSummary } from '@/components/tool/summary'
import { useAutoRun } from '@/composables/useAutoRun'
import { useToolRun } from '@/composables/useToolRun'
import { EXAMPLES } from '@/tools/data/date-calc/example'
import type { DateOperation, DateUnit } from '@/tools/data/date-calc/example'

/** 后端 date-calc 工具的响应。 */
interface DateCalcResult {
  /** 结果日期（`add` / `sub`）。 */
  resultDate?: string
  /** 相差天数（`diff`）。 */
  diffDays: number
  /** 工作日数（`workdays`）。 */
  workdays: number
}

/** 常见问题条目。 */
interface FaqItem {
  q: string
  a: string
}

const { t, tm } = useI18n()

const operation = ref<DateOperation>('diff')
const dateA = ref('2024-01-01')
const dateB = ref('2024-01-31')
const days = ref(10)
const unit = ref<DateUnit>('day')
const holidays = ref('')

const { state, data, meta, error, run: execute, reset: resetRun } = useToolRun<DateCalcResult>({
  slug: 'date-calc',
})

const running = computed(() => state.value === 'loading')

/** 结果文本：按操作取对应字段。 */
const resultText = computed(() => {
  const result = data.value
  if (!result) {
    return ''
  }
  if (operation.value === 'add' || operation.value === 'sub') {
    return result.resultDate ?? ''
  }
  if (operation.value === 'workdays') {
    return String(result.workdays)
  }
  return String(result.diffDays)
})

/** 摘要卡片：3 项关键字段。 */
const stats = computed(() =>
  buildSummary(
    data.value as unknown as Record<string, unknown> | null,
    [
      { key: 'resultDate', label: t('tools.date-calc.results.resultDate') },
      { key: 'diffDays', label: t('tools.date-calc.results.diffDays') },
      { key: 'workdays', label: t('tools.date-calc.results.workdays') },
    ],
    { yes: t('common.states.yes'), no: t('common.states.no') },
  ),
)

/** 是否需要结束日期。 */
const needsDateB = computed(
  () => operation.value === 'diff' || operation.value === 'workdays',
)

/** 是否需要增减数量。 */
const needsDays = computed(() => operation.value === 'add' || operation.value === 'sub')

/** 是否具备运行条件：起止日期必填，增减数量操作才需要日期。 */
const canRun = computed(() => {
  if (dateA.value.trim() === '') {
    return false
  }
  if (needsDateB.value && dateB.value.trim() === '') {
    return false
  }
  return true
})

const faq = computed<FaqItem[]>(() => tm('tools.date-calc.faq') as FaqItem[])

/** 解析整数输入；非法时返回 undefined。 */
function parseIntOrUndefined(raw: number): number | undefined {
  return Number.isFinite(raw) ? Math.trunc(raw) : undefined
}

/** 解析节假日列表。 */
function parseHolidays(): string[] {
  return holidays.value
    .split('\n')
    .map((line) => line.trim())
    .filter((line) => line !== '')
}

/** 运行当前输入。 */
function run(): void {
  const payload: Record<string, unknown> = {
    operation: operation.value,
    dateA: dateA.value,
  }
  if (needsDateB.value) {
    payload.dateB = dateB.value
  }
  if (needsDays.value) {
    payload.days = parseIntOrUndefined(days.value) ?? 0
    payload.unit = unit.value
  }
  if (operation.value === 'workdays') {
    payload.holidays = parseHolidays()
  }
  void execute(payload)
}

/** 输入变化后自动运行（catalog 的 autoRun 为 true 时生效）。 */
useAutoRun({
  slug: 'date-calc',
  run,
  watch: [operation, dateA, dateB, days, unit, holidays],
  enabled: () => canRun.value,
})

/** 重置表单与结果。 */
function reset(): void {
  operation.value = 'diff'
  dateA.value = '2024-01-01'
  dateB.value = '2024-01-31'
  days.value = 10
  unit.value = 'day'
  holidays.value = ''
  resetRun()
}

/** 填入指定示例。 */
function fillExample(index: number): void {
  const example = EXAMPLES[index]
  if (!example) {
    return
  }
  operation.value = example.operation
  dateA.value = example.dateA
  dateB.value = example.dateB
  days.value = example.days
  unit.value = example.unit
  holidays.value = example.holidays.join('\n')
  resetRun()
}
</script>

<template>
  <ToolPageLayout
    slug="date-calc"
  >
    <template #panel>
      <ToolPanel>
        <template #input>
          <label class="field">
            <span class="field__label">{{ t('tools.date-calc.fields.dateA') }}</span>
            <ElInput
              v-model="dateA"
              class="field__input tb-mono"
              autocomplete="off"
              placeholder="2024-01-01"
              :aria-label="t('tools.date-calc.fields.dateA')"
            />
          </label>

          <label class="field">
            <span class="field__label">{{ t('tools.date-calc.fields.dateB') }}</span>
            <ElInput
              v-model="dateB"
              class="field__input tb-mono"
              autocomplete="off"
              placeholder="2024-01-31"
              :aria-label="t('tools.date-calc.fields.dateB')"
            />
          </label>

          <p class="field__hint">
            {{ t('tools.date-calc.hints.dateA') }}
          </p>
        </template>

        <template #options>
          <div class="field-row">
            <label class="field">
              <span class="field__label">{{ t('tools.date-calc.fields.operation') }}</span>
              <ElSelect
                v-model="operation"
                class="field__select"
                :aria-label="t('tools.date-calc.fields.operation')"
              >
                <ElOption
                  :label="t('tools.date-calc.options.operation.diff')"
                  value="diff"
                />
                <ElOption
                  :label="t('tools.date-calc.options.operation.add')"
                  value="add"
                />
                <ElOption
                  :label="t('tools.date-calc.options.operation.sub')"
                  value="sub"
                />
                <ElOption
                  :label="t('tools.date-calc.options.operation.workdays')"
                  value="workdays"
                />
              </ElSelect>
            </label>

            <label
              v-if="needsDays"
              class="field"
            >
              <span class="field__label">{{ t('tools.date-calc.fields.days') }}</span>
              <ElInputNumber
                v-model="days"
                class="field__number tb-mono"
                :step="1"
                :aria-label="t('tools.date-calc.fields.days')"
              />
            </label>

            <label
              v-if="needsDays"
              class="field"
            >
              <span class="field__label">{{ t('tools.date-calc.fields.unit') }}</span>
              <ElSelect
                v-model="unit"
                class="field__select"
                :aria-label="t('tools.date-calc.fields.unit')"
              >
                <ElOption
                  :label="t('tools.date-calc.options.unit.day')"
                  value="day"
                />
                <ElOption
                  :label="t('tools.date-calc.options.unit.week')"
                  value="week"
                />
                <ElOption
                  :label="t('tools.date-calc.options.unit.month')"
                  value="month"
                />
                <ElOption
                  :label="t('tools.date-calc.options.unit.year')"
                  value="year"
                />
              </ElSelect>
            </label>
          </div>

          <p
            v-if="needsDays"
            class="field__hint"
          >
            {{ t('tools.date-calc.hints.unit') }}
          </p>

          <label
            v-if="operation === 'workdays'"
            class="field"
          >
            <span class="field__label">{{ t('tools.date-calc.fields.holidays') }}</span>
            <ElInput
              v-model="holidays"
              type="textarea"
              class="field__textarea tb-mono"
              :rows="3"
              spellcheck="false"
              placeholder="2024-01-01"
              :aria-label="t('tools.date-calc.fields.holidays')"
            />
          </label>
          <p
            v-if="operation === 'workdays'"
            class="field__hint"
          >
            {{ t('tools.date-calc.hints.holidays') }}
          </p>
        </template>

        <template #footer>
          <RunBar
            :running="running"
            :disabled="!canRun"
            :examples="EXAMPLES"
            :slug="'date-calc'"
            @run="run"
            @reset="reset"
            @fill="fillExample"
          />
        </template>
      </ToolPanel>
    </template>

    <template #result>
      <ResultPanel
        :state="state"
        :text="resultText"
        :meta="meta"
        :error="error"
        :title="t('tools.date-calc.results.output')"
        hide-text
        @retry="run"
      >
        <template
          v-if="data"
          #extra
        >
          <StatGrid :items="stats" />
        </template>
      </ResultPanel>
    </template>

    <template #usage>
      <p class="prose">
        {{ t('tools.date-calc.hints.output') }}
      </p>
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




.prose {
  margin: 0;
  font-size: var(--tb-font-sm);
  color: var(--tb-text-secondary);
}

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
