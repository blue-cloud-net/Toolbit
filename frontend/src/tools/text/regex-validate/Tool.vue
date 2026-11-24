<script setup lang="ts">
/**
 * 正则表达式校验工具页。
 *
 * 输入只存在于组件局部状态；离开页面即丢弃，**不写**任何浏览器存储。
 *
 * 服务端只回稳定码（`messageCode` / 建议 `code`）与**数值**行列位置，
 * 文案由 `regexShared.ts` 映射到 i18n 词条。
 */
import { ElCheckbox } from 'element-plus/es/components/checkbox/index'
import 'element-plus/es/components/checkbox/style/css'
import { ElCheckboxGroup } from 'element-plus/es/components/checkbox/index'
import 'element-plus/es/components/checkbox/style/css'
import { ElInput } from 'element-plus/es/components/input/index'
import 'element-plus/es/components/input/style/css'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'

import DataTable, { type DataTableColumn, type DataTableRow } from '@/components/tool/DataTable.vue'
import ResultPanel from '@/components/tool/ResultPanel.vue'
import RunBar from '@/components/tool/RunBar.vue'
import StatGrid, { type StatGridItem } from '@/components/tool/StatGrid.vue'
import ToolPageLayout from '@/components/tool/ToolPageLayout.vue'
import ToolPanel from '@/components/tool/ToolPanel.vue'
import { useAutoRun } from '@/composables/useAutoRun'
import { useToolRun } from '@/composables/useToolRun'
import { EXAMPLES } from '@/tools/text/regex-validate/example'
import {
  type RegexError,
  type RegexPosition,
  type RegexSuggestion,
  dialectText,
  messageCodeText,
  offsetText,
  positionText,
  priorityText,
  suggestionText,
} from '@/tools/text/regexShared'

/** 后端 regex-validate 工具的响应。 */
interface RegexValidateResult {
  /** 是否合法。 */
  valid: boolean
  /** 正则方言。 */
  dialect: string
  /** 生效的标志。 */
  flags: string[]
  /** 语法错误。 */
  error: RegexError | null
  /** 改进建议。 */
  suggestions: RegexSuggestion[]
  /** 捕获组数量。 */
  captureGroups: number
}

/** 常见问题条目。 */
interface FaqItem {
  q: string
  a: string
}

const { t, tm } = useI18n()

const pattern = ref('^[a-z]+$')
const flags = ref<string[]>([])

const { state, data, meta, error, run: execute, reset: resetRun } = useToolRun<RegexValidateResult>({
  slug: 'regex-validate',
})

const running = computed(() => state.value === 'loading')

/** 错误类型的本地化文案。 */
const errorCodeLine = computed(() => {
  const text = messageCodeText(data.value?.error)
  return text ? t(text.key, text.params) : ''
})

/** 错误位置的本地化文案。 */
const errorPositionLine = computed(() => {
  const err = data.value?.error
  if (!err) {
    return ''
  }
  const pos: RegexPosition | null = err.position
  const text = positionText(pos)
  if (text) {
    return t(text.key, text.params)
  }
  return t(offsetText(err.offset).key)
})

/** 结果文本：错误类型与位置；合法时为空串。 */
const resultText = computed(() => {
  if (!data.value?.error) {
    return ''
  }
  return [errorCodeLine.value, errorPositionLine.value].filter((line) => line !== '').join(' ')
})

/** 结论徽章：是否合法。 */
const verdict = computed(() => {
  if (!data.value) {
    return null
  }
  return data.value.valid
    ? { level: 'success' as const, label: t('tools.regex-validate.results.valid') }
    : { level: 'danger' as const, label: t('tools.regex-validate.results.invalid') }
})

/** 摘要卡片。 */
const summaryItems = computed<StatGridItem[]>(() => {
  const result = data.value
  if (!result) {
    return []
  }
  const items: StatGridItem[] = [
    {
      label: t('tools.regex-validate.results.dialect'),
      value: t(dialectText(result.dialect).key),
      mono: true,
    },
    {
      label: t('tools.regex-validate.results.valid'),
      value: result.valid
        ? t('tools.regex-validate.results.valid')
        : t('tools.regex-validate.results.invalid'),
      level: result.valid ? 'success' : 'danger',
    },
    {
      label: t('tools.regex-validate.results.captureGroups'),
      value: String(result.captureGroups),
      mono: true,
    },
  ]
  if (result.error) {
    items.push({
      label: t('tools.regex-validate.results.messageCode'),
      value: errorCodeLine.value,
      level: 'danger',
      wide: true,
    })
    items.push({
      label: t('tools.regex-validate.results.position'),
      value: errorPositionLine.value,
      mono: true,
      wide: true,
    })
  }
  return items
})

const faq = computed<FaqItem[]>(() => tm('tools.regex-validate.faq') as FaqItem[])

/** 建议表格列定义。 */
const suggestionColumns = computed<DataTableColumn[]>(() => [
  { key: 'suggestion', label: t('tools.regex-validate.results.suggestion') },
  { key: 'code', label: t('tools.regex-validate.results.suggestionCode'), mono: true },
  { key: 'priority', label: t('tools.regex-validate.results.suggestionPriority') },
])

/** 建议表格行：文案按稳定码组装，后端不下发散文。 */
const suggestionRows = computed<DataTableRow[]>(() =>
  (data.value?.suggestions ?? []).map((suggestion, index) => {
    const text = suggestionText(suggestion)
    return {
      key: `${index}-${suggestion.code}`,
      cells: {
        suggestion: t(text.key, text.params),
        code: suggestion.code,
        priority: t(priorityText(suggestion.priority).key),
      },
      cellLevels: { priority: suggestion.priority === 'high' ? 'danger' : 'muted' },
    }
  }),
)

/** 运行当前输入。 */
function run(): void {
  if (pattern.value.trim() === '') {
    return
  }
  void execute({ pattern: pattern.value, flags: flags.value })
}

// 输入变化后自动运行（catalog 的 autoRun 为 true 时生效）。
useAutoRun({
  slug: 'regex-validate',
  run,
  watch: [pattern, flags],
  enabled: () => pattern.value.trim() !== '',
})

/** 重置表单与结果。 */
function reset(): void {
  pattern.value = '^[a-z]+$'
  flags.value = []
  resetRun()
}

/** 填入指定示例。 */
function fillExample(index: number): void {
  const example = EXAMPLES[index]
  if (!example) {
    return
  }
  pattern.value = example.pattern
  resetRun()
}
</script>

<template>
  <ToolPageLayout
    slug="regex-validate"
  >
    <template #panel>
      <ToolPanel>
        <template #input>
          <label class="field field--grow">
            <span class="field__label">{{ t('tools.regex-validate.fields.pattern') }}</span>
            <ElInput
              v-model="pattern"
              class="field__input tb-mono"
              autocomplete="off"
              placeholder="^[a-z]+$"
              :aria-label="t('tools.regex-validate.fields.pattern')"
              @keydown.enter.prevent="run"
            />
          </label>

          <div class="field field--grow">
            <span class="field__label">{{ t('tools.regex-validate.fields.flags') }}</span>
            <ElCheckboxGroup
              v-model="flags"
              class="field__checkgroup"
              :aria-label="t('tools.regex-validate.fields.flags')"
            >
              <ElCheckbox value="i">
                {{ t('tools.regex-validate.options.flags.i') }}
              </ElCheckbox>
              <ElCheckbox value="m">
                {{ t('tools.regex-validate.options.flags.m') }}
              </ElCheckbox>
              <ElCheckbox value="s">
                {{ t('tools.regex-validate.options.flags.s') }}
              </ElCheckbox>
              <ElCheckbox value="x">
                {{ t('tools.regex-validate.options.flags.x') }}
              </ElCheckbox>
            </ElCheckboxGroup>
          </div>

          <p class="field__hint">
            {{ t('tools.regex-validate.hints.pattern') }}
          </p>
        </template>

        <template #footer>
          <RunBar
            :running="running"
            :examples="EXAMPLES"
            :slug="'regex-validate'"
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
        :verdict="verdict"
        :title="t('tools.regex-validate.results.error')"
        hide-text
        @retry="run"
      >
        <template #extra>
          <StatGrid :items="summaryItems" />

          <p
            v-if="suggestionRows.length === 0"
            class="hint-line"
          >
            {{ t('tools.regex-validate.results.noSuggestions') }}
          </p>
          <DataTable
            v-else
            class="table"
            :columns="suggestionColumns"
            :rows="suggestionRows"
            :copy-column="'suggestion'"
          />
        </template>
      </ResultPanel>
    </template>

    <template #usage>
      <p class="prose">
        {{ t('tools.regex-validate.hints.dialect') }}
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
.hint-line {
  margin: var(--tb-space-2) 0 0;
  font-size: var(--tb-font-xs);
  color: var(--tb-text-secondary);
}

.table {
  margin-top: var(--tb-space-3);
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
