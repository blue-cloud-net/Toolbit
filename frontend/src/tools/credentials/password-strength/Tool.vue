<script setup lang="ts">
/**
 * 口令强度评估工具页。
 *
 * 输入只存在于组件局部状态；离开页面即丢弃，
 * **不写**任何浏览器存储（AGENTS.md §4.11）。
 */
import { ElInput } from 'element-plus/es/components/input/index'
import 'element-plus/es/components/input/style/css'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'

import DataTable, { type DataTableColumn, type DataTableRow } from '@/components/tool/DataTable.vue'
import ResultPanel, { type ResultView } from '@/components/tool/ResultPanel.vue'
import RunBar from '@/components/tool/RunBar.vue'
import SensitiveInput from '@/components/tool/SensitiveInput.vue'
import StatGrid, { type StatGridItem } from '@/components/tool/StatGrid.vue'
import ToolPageLayout from '@/components/tool/ToolPageLayout.vue'
import ToolPanel from '@/components/tool/ToolPanel.vue'
import { useToolRun } from '@/composables/useToolRun'
import { EXAMPLES } from '@/tools/credentials/password-strength/example'
import type { PasswordStrengthResult, StrengthPattern } from '@/types/credentials'

/** 常见问题条目。 */
interface FaqItem {
  q: string
  a: string
}

const { t, tm } = useI18n()

const password = ref('')
const userInputs = ref('')

const { state, data, meta, error, run: execute, reset: resetRun } = useToolRun<PasswordStrengthResult>(
  { slug: 'password-strength' },
)

const running = computed(() => state.value === 'loading')
const faq = computed<FaqItem[]>(() => tm('tools.password-strength.faq') as FaqItem[])

/** 等级 → 语义色。 */
const LEVEL_LEVELS: Record<string, StatGridItem['level']> = {
  very_weak: 'danger',
  weak: 'danger',
  fair: 'warning',
  strong: 'success',
  very_strong: 'success',
}

/** 猜测量级：把以 10 为底的对数转成「约 10^N 次猜测」。 */
function guessesText(value: number | undefined): string {
  if (typeof value !== 'number') {
    return '-'
  }
  if (value < 6) {
    return `10^${value.toFixed(1)}`
  }
  return `10^${Math.round(value)}`
}

/** 破解耗时：把以 10 为底的对数（秒）转成人话。 */
function durationText(log10Seconds: number): string {
  const seconds = 10 ** log10Seconds
  if (seconds < 60) {
    return t('tools.password-strength.results.seconds', { value: Math.round(seconds) })
  }
  const minutes = seconds / 60
  if (minutes < 60) {
    return t('tools.password-strength.results.minutes', { value: Math.round(minutes) })
  }
  const hours = minutes / 60
  if (hours < 24) {
    return t('tools.password-strength.results.hours', { value: Math.round(hours) })
  }
  const days = hours / 24
  if (days < 365) {
    return t('tools.password-strength.results.days', { value: Math.round(days) })
  }
  const years = days / 365
  if (years < 1000) {
    return t('tools.password-strength.results.years', { value: Math.round(years) })
  }
  return t('tools.password-strength.results.centuries', { value: Math.round(years / 100) })
}

/** 摘要卡片：等级、猜测量级与模型分数。 */
const stats = computed<StatGridItem[]>(() => {
  if (!data.value) {
    return []
  }
  return [
    {
      label: t('tools.password-strength.results.level'),
      value: t(`tools.password-strength.options.levels.${data.value.level}`),
      level: LEVEL_LEVELS[data.value.level] ?? 'muted',
    },
    {
      label: t('tools.password-strength.results.guesses'),
      value: guessesText(data.value.guessesLog10),
    },
    {
      label: t('tools.password-strength.results.score'),
      value: String(data.value.score),
    },
  ]
})

/** 结果页签：摘要 / 模式 / 场景。 */
const views = computed<ResultView[]>(() => [
  { id: 'summary', label: t('tools.password-strength.views.summary') },
  { id: 'patterns', label: t('tools.password-strength.views.patterns') },
  { id: 'scenarios', label: t('tools.password-strength.views.scenarios') },
])

/** 当前页签；默认停在「摘要」。 */
const activeView = ref('summary')

/** 模式表：位置、类型与猜测量级；**不显示**匹配到的原文。 */
const patternColumns = computed<DataTableColumn[]>(() => [
  { key: 'type', label: t('tools.password-strength.results.patternType') },
  { key: 'position', label: t('tools.password-strength.results.patternPosition') },
  { key: 'guesses', label: t('tools.password-strength.results.patternGuesses') },
])

/** 模式行。 */
const patternRows = computed<DataTableRow[]>(() =>
  (data.value?.patterns ?? []).map((pattern: StrengthPattern, index: number) => ({
    key: `${index}-${pattern.type}-${pattern.start}`,
    cells: {
      type: t(`tools.password-strength.options.patternTypes.${pattern.type}`),
      position: `${pattern.start + 1}–${pattern.end}`,
      guesses: guessesText(pattern.guessesLog10),
    },
  })),
)

/** 场景表：攻击假设、速率与耗时。 */
const scenarioColumns = computed<DataTableColumn[]>(() => [
  { key: 'scenario', label: t('tools.password-strength.results.scenario') },
  { key: 'rate', label: t('tools.password-strength.results.rate') },
  { key: 'time', label: t('tools.password-strength.results.time') },
])

/** 场景行。 */
const scenarioRows = computed<DataTableRow[]>(() =>
  (data.value?.scenarios ?? []).map((scenario) => ({
    key: scenario.id,
    cells: {
      scenario: t(`tools.password-strength.options.scenarios.${scenario.id}`),
      rate: `${scenario.guessesPerSecond.toExponential(0)}/s`,
      time: durationText(scenario.log10Seconds),
    },
  })),
)

/** 风险提示文案。 */
const warningItems = computed(() =>
  (data.value?.warnings ?? []).map(
    (code) => t(`tools.password-strength.options.warnings.${code}`),
  ),
)

/** 改进建议文案。 */
const suggestionItems = computed(() =>
  (data.value?.suggestions ?? []).map(
    (code) => t(`tools.password-strength.options.suggestions.${code}`),
  ),
)

/** 模型局限文案。 */
const limitationItems = computed(() =>
  (data.value?.model.limitations ?? []).map(
    (code) => t(`tools.password-strength.options.limitations.${code}`),
  ),
)

/**
 * 必填项是否缺失。
 *
 * 空白输入不该打到后端。
 */
const missingInput = computed(() => password.value.trim() === '')

/** 运行当前输入。 */
function run(): void {
  // 空白口令没有可评估的内容，不该打到后端。
  if (password.value.trim() === '') {
    return
  }
  const inputs = userInputs.value
    .split('\n')
    .map((line) => line.trim())
    .filter((line) => line !== '')
  void execute({ password: password.value, userInputs: inputs })
}

/** 重置表单与结果。 */
function reset(): void {
  password.value = ''
  userInputs.value = ''
  resetRun()
}

/** 填入示例。 */
function fillExample(index: number): void {
  const example = EXAMPLES[index]
  if (!example) {
    return
  }
  password.value = example.password
  userInputs.value = example.userInputs
  resetRun()
}
</script>

<template>
  <ToolPageLayout
    slug="password-strength"
  >
    <template #panel>
      <ToolPanel>
        <template #input>
          <label class="field">
            <span class="field__label">{{ t('tools.password-strength.fields.password') }}</span>
            <SensitiveInput
              v-model="password"
              :label="t('tools.password-strength.fields.password')"
            />
          </label>
          <p class="field__hint">
            {{ t('tools.password-strength.hints.password') }}
          </p>

          <label class="field">
            <span class="field__label">{{ t('tools.password-strength.fields.userInputs') }}</span>
            <ElInput
              v-model="userInputs"
              type="textarea"
              class="field__textarea tb-mono"
              :rows="3"
              spellcheck="false"
              autocomplete="off"
              :aria-label="t('tools.password-strength.fields.userInputs')"
            />
          </label>
          <p class="field__hint">
            {{ t('tools.password-strength.hints.userInputs') }}
          </p>
        </template>

        <template #footer>
          <RunBar
            :running="running"
            :disabled="missingInput"
            :missing-fields="t('tools.password-strength.fields.password')"
            :examples="EXAMPLES"
            slug="password-strength"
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
        :title="t('tools.password-strength.results.title')"
        :views="views"
        :copyable="false"
        @retry="run"
      >
        <template #view="{ viewId }">
          <template v-if="viewId === 'summary' && data">
            <StatGrid :items="stats" />

            <section
              v-if="warningItems.length > 0"
              class="section"
            >
              <h3 class="section__title">
                {{ t('tools.password-strength.views.warnings') }}
              </h3>
              <ul class="plain-list">
                <li
                  v-for="(item, index) in warningItems"
                  :key="index"
                >
                  {{ item }}
                </li>
              </ul>
            </section>

            <section
              v-if="suggestionItems.length > 0"
              class="section"
            >
              <h3 class="section__title">
                {{ t('tools.password-strength.views.suggestions') }}
              </h3>
              <ul class="plain-list">
                <li
                  v-for="(item, index) in suggestionItems"
                  :key="index"
                >
                  {{ item }}
                </li>
              </ul>
            </section>

            <section
              v-if="limitationItems.length > 0"
              class="section"
            >
              <h3 class="section__title">
                {{ t('tools.password-strength.views.limitations') }}
              </h3>
              <ul class="plain-list">
                <li
                  v-for="(item, index) in limitationItems"
                  :key="index"
                >
                  {{ item }}
                </li>
              </ul>
            </section>
          </template>

          <DataTable
            v-else-if="viewId === 'patterns' && data"
            class="table"
            :columns="patternColumns"
            :rows="patternRows"
            :empty="t('tools.password-strength.results.noPatterns')"
          />

          <DataTable
            v-else-if="viewId === 'scenarios' && data"
            class="table"
            :columns="scenarioColumns"
            :rows="scenarioRows"
            :empty="t('tools.password-strength.results.noScenarios')"
          />
        </template>
      </ResultPanel>
    </template>

    <template #usage>
      <p class="prose">
        {{ t('tools.password-strength.hints.privacy') }}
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
.section {
  margin-top: var(--tb-space-4);
}

.section__title {
  font-size: var(--tb-text-sm);
  font-weight: 600;
  margin: 0 0 var(--tb-space-2);
}

.plain-list {
  display: flex;
  flex-direction: column;
  gap: var(--tb-space-1);
  margin: 0;
  padding-left: var(--tb-space-4);
}
</style>
