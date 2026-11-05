<script setup lang="ts">
/**
 * Crontab 表达式生成工具页。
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

import ProductText from '@/components/tool/ProductText.vue'
import QuickReference from '@/components/tool/QuickReference.vue'
import ResultPanel, { type ResultView } from '@/components/tool/ResultPanel.vue'
import RunBar from '@/components/tool/RunBar.vue'
import StatGrid from '@/components/tool/StatGrid.vue'
import ToolPageLayout from '@/components/tool/ToolPageLayout.vue'
import ToolPanel from '@/components/tool/ToolPanel.vue'
import { buildSummary } from '@/components/tool/summary'
import { useAutoRun } from '@/composables/useAutoRun'
import { useToolRun } from '@/composables/useToolRun'
import { EXAMPLES, type CronPreset } from '@/tools/system/crontab-generator/example'

/** 一次触发时间。 */
interface CronOccurrence {
  /** 触发时刻（RFC 3339）。 */
  time: string
}

/** 后端 crontab-generator 工具的响应。 */
interface CrontabGeneratorResult {
  /** 五段式表达式。 */
  expression: string
  /** 表达式的人类可读描述。 */
  description: string
  /** 接下来的触发时间。 */
  occurrences: CronOccurrence[]
  /** 使用的时区。 */
  timezone: string
}

/** 常见问题条目。 */
interface FaqItem {
  q: string
  a: string
}

const { t, tm } = useI18n()

/** 受支持的预设；顺序与服务端一致。 */
const PRESETS: readonly CronPreset[] = [
  'every-minute',
  'every-5-minutes',
  'hourly',
  'daily',
  'weekly',
  'monthly',
  'yearly',
]

/** 预览次数上限，与服务端保持一致。 */
const MAX_COUNT = 10

const preset = ref<CronPreset | ''>('daily')
const minute = ref('0')
const hour = ref('0')
const dayOfMonth = ref('*')
const month = ref('*')
const dayOfWeek = ref('*')
const timezone = ref('UTC')
const count = ref(5)

const { state, data, meta, error, run: execute, reset: resetRun } = useToolRun<CrontabGeneratorResult>(
  { slug: 'crontab-generator' },
)

const running = computed(() => state.value === 'loading')

/** 结果文本：生成的表达式。 */
const resultText = computed(() => data.value?.expression ?? '')

/** 摘要卡片：2 项关键字段。 */
const stats = computed(() =>
  buildSummary(
    data.value as unknown as Record<string, unknown> | null,
    [
      { key: 'description', label: t('tools.crontab-generator.results.description') },
      { key: 'timezone', label: t('tools.crontab-generator.results.timezone') },
    ],
    { yes: t('common.states.yes'), no: t('common.states.no') },
  ),
)

/** 结果页签：摘要 / 产物。 */
const views = computed<ResultView[]>(() => [
  { id: 'summary', label: t('tools.crontab-generator.views.summary') },
  { id: 'expression', label: t('tools.crontab-generator.views.expression') },
])

/** 当前页签；默认停在「摘要」。 */
const activeView = ref('summary')

/** 接下来的触发时间。 */
const occurrences = computed<CronOccurrence[]>(() => data.value?.occurrences ?? [])

/** 是否使用自定义字段。 */
const custom = computed(() => preset.value === '')

/** 预览次数；空值或越界都归一到服务端允许的范围。 */
const countValue = computed(() => {
  const value = Number(count.value)
  if (!Number.isFinite(value) || value <= 0) {
    return 5
  }
  return Math.min(Math.trunc(value), MAX_COUNT)
})

const faq = computed<FaqItem[]>(() => tm('tools.crontab-generator.faq') as FaqItem[])

/** 预设项的显示文案。 */
function presetLabel(value: CronPreset | ''): string {
  const key = value === '' ? 'custom' : value
  return t(`tools.crontab-generator.options.preset.${key}`)
}

/** 运行当前输入。 */
function run(): void {
  void execute({
    preset: preset.value,
    minute: minute.value,
    hour: hour.value,
    dayOfMonth: dayOfMonth.value,
    month: month.value,
    dayOfWeek: dayOfWeek.value,
    timezone: timezone.value,
    count: countValue.value,
  })
}

/** 输入变化后自动运行（catalog 的 autoRun 为 true 时生效）。 */
/** 快速参考条目：点击后填入输入框。 */
const quickRefItems = [
    { label: '每分钟', value: '*' },
    { label: '每小时的第 0 分钟', value: '0' },
    { label: '每 15 分钟', value: '*/15' },
    { label: '每小时的第 30 分钟', value: '30' },
    { label: '每天 0 点', value: '0 0 * * *' },
    { label: '每天中午 12 点', value: '0 12 * * *' },
    { label: '每周一 9 点', value: '0 9 * * 1' },
    { label: '每月 1 号 0 点', value: '0 0 1 * *' },
  ]

/** 把速查条目填入输入框。 */
function applyQuickRef(value: string): void {
  minute.value = value
}

useAutoRun({
  slug: 'crontab-generator',
  run,
  watch: [preset, minute, hour, dayOfMonth, month, dayOfWeek, timezone, count],
})

/** 重置表单与结果。 */
function reset(): void {
  preset.value = 'daily'
  minute.value = '0'
  hour.value = '0'
  dayOfMonth.value = '*'
  month.value = '*'
  dayOfWeek.value = '*'
  timezone.value = 'UTC'
  count.value = 5
  resetRun()
}

/** 填入指定示例。 */
function fillExample(index: number): void {
  const example = EXAMPLES[index]
  if (!example) {
    return
  }
  preset.value = example.preset
  minute.value = example.minute
  hour.value = example.hour
  dayOfMonth.value = example.dayOfMonth
  month.value = example.month
  dayOfWeek.value = example.dayOfWeek
  timezone.value = example.timezone
  count.value = example.count
  resetRun()
}
</script>

<template>
  <ToolPageLayout
    slug="crontab-generator"
    :name="t('tools.crontab-generator.name')"
    name-en="Crontab Generator"
  >
    <template #panel>
      <ToolPanel>
        <template #input>
          <label class="field">
            <span class="field__label">{{ t('tools.crontab-generator.fields.preset') }}</span>
            <ElSelect
              v-model="preset"
              class="field__select"
              :aria-label="t('tools.crontab-generator.fields.preset')"
            >
              <ElOption
                v-for="item in PRESETS"
                :key="item"
                :label="presetLabel(item)"
                :value="item"
              />
              <ElOption
                :label="presetLabel('')"
                value=""
              />
            </ElSelect>
          </label>

          <p class="field__hint">
            {{ t('tools.crontab-generator.hints.preset') }}
          </p>
        </template>

        <template #options>
          <fieldset
            class="field"
            :disabled="!custom"
          >
            <legend class="field__label">
              {{ t('tools.crontab-generator.fields.fields') }}
            </legend>

            <div class="field-row">
              <label class="field">
                <span class="field__label">{{ t('tools.crontab-generator.fields.minute') }}</span>
                <ElInput
                  v-model="minute"
                  class="field__input tb-mono"
                  autocomplete="off"
                  :aria-label="t('tools.crontab-generator.fields.minute')"
                />
              </label>

              <label class="field">
                <span class="field__label">{{ t('tools.crontab-generator.fields.hour') }}</span>
                <ElInput
                  v-model="hour"
                  class="field__input tb-mono"
                  autocomplete="off"
                  :aria-label="t('tools.crontab-generator.fields.hour')"
                />
              </label>

              <label class="field">
                <span class="field__label">{{ t('tools.crontab-generator.fields.dayOfMonth') }}</span>
                <ElInput
                  v-model="dayOfMonth"
                  class="field__input tb-mono"
                  autocomplete="off"
                  :aria-label="t('tools.crontab-generator.fields.dayOfMonth')"
                />
              </label>

              <label class="field">
                <span class="field__label">{{ t('tools.crontab-generator.fields.month') }}</span>
                <ElInput
                  v-model="month"
                  class="field__input tb-mono"
                  autocomplete="off"
                  :aria-label="t('tools.crontab-generator.fields.month')"
                />
              </label>

              <label class="field">
                <span class="field__label">{{ t('tools.crontab-generator.fields.dayOfWeek') }}</span>
                <ElInput
                  v-model="dayOfWeek"
                  class="field__input tb-mono"
                  autocomplete="off"
                  :aria-label="t('tools.crontab-generator.fields.dayOfWeek')"
                />
              </label>
            </div>
          </fieldset>
          <p class="field__hint">
            {{ t('tools.crontab-generator.hints.fields') }}
          </p>

          <div class="field-row">
            <label class="field">
              <span class="field__label">{{ t('tools.crontab-generator.fields.timezone') }}</span>
              <ElInput
                v-model="timezone"
                class="field__input tb-mono"
                autocomplete="off"
                placeholder="UTC"
                :aria-label="t('tools.crontab-generator.fields.timezone')"
              />
            </label>

            <label class="field">
              <span class="field__label">{{ t('tools.crontab-generator.fields.count') }}</span>
              <ElInputNumber
                v-model="count"
                class="field__input"
                :min="1"
                :max="MAX_COUNT"
                :aria-label="t('tools.crontab-generator.fields.count')"
              />
            </label>
          </div>

          <p class="field__hint">
            {{ t('tools.crontab-generator.hints.timezone') }}
          </p>
        </template>

        <template #footer>
          <RunBar
            :running="running"
            :examples="EXAMPLES"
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
        :views="views"
        :title="t('tools.crontab-generator.results.expression')"
        @retry="run"
      >
        <template #view="{ viewId }">
          <template v-if="viewId === 'summary' && data">
            <StatGrid :items="stats" />

            <div
              v-if="occurrences.length > 0"
              class="occurrences"
            >
              <span class="occurrences__label">
                {{ t('tools.crontab-generator.results.occurrences') }}
              </span>
              <ol class="occurrences__list">
                <li
                  v-for="(item, index) in occurrences"
                  :key="index"
                  class="occurrences__item tb-mono"
                >
                  {{ item.time }}
                </li>
              </ol>
            </div>
          </template>

          <ProductText
            v-else-if="viewId === 'expression' && data"
            :label="t('tools.crontab-generator.views.expression')"
            :content="String(data.expression ?? '')"
          />
        </template>
      </ResultPanel>
    </template>

    <template #reference>
      <QuickReference
        :title="t('tools.common.sections.reference')"
        :items="quickRefItems"
        :insert="applyQuickRef"
      />
    </template>

    <template #usage>
      <p class="prose">
        {{ t('tools.crontab-generator.hints.output') }}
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




.occurrences {
  margin-top: var(--tb-space-3);
}

.occurrences__label {
  font-size: var(--tb-font-xs);
  color: var(--tb-text-tertiary);
}

.occurrences__list {
  margin: var(--tb-space-1) 0 0;
  padding-left: var(--tb-space-4);
  font-size: var(--tb-font-sm);
}

.occurrences__item {
  color: var(--tb-text-secondary);
}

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
