<script setup lang="ts">
/**
 * 正则表达式生成工具页。
 *
 * 输入只存在于组件局部状态；离开页面即丢弃，**不写**任何浏览器存储。
 *
 * 服务端逐段返回**稳定码 + 参数**（`code` / `params`），
 * 释义文案由 `regexShared.ts` 映射到 i18n 词条。
 */
import { ElCheckbox } from 'element-plus/es/components/checkbox/index'
import 'element-plus/es/components/checkbox/style/css'
import { ElCheckboxGroup } from 'element-plus/es/components/checkbox/index'
import 'element-plus/es/components/checkbox/style/css'
import { ElInput } from 'element-plus/es/components/input/index'
import 'element-plus/es/components/input/style/css'
import { ElInputNumber } from 'element-plus/es/components/input-number/index'
import 'element-plus/es/components/input-number/style/css'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'

import DataTable, { type DataTableColumn, type DataTableRow } from '@/components/tool/DataTable.vue'
import ProductText from '@/components/tool/ProductText.vue'
import ResultPanel, { type ResultView } from '@/components/tool/ResultPanel.vue'
import RunBar from '@/components/tool/RunBar.vue'
import StatGrid, { type StatGridItem } from '@/components/tool/StatGrid.vue'
import ToolPageLayout from '@/components/tool/ToolPageLayout.vue'
import ToolPanel from '@/components/tool/ToolPanel.vue'
import WarningList from '@/components/tool/WarningList.vue'
import { useAutoRun } from '@/composables/useAutoRun'
import { useToolRun } from '@/composables/useToolRun'
import { EXAMPLES } from '@/tools/text/regex-build/example'
import {
  type RegexError,
  type RegexNote,
  dialectNoteText,
  dialectText,
  messageCodeText,
  offsetText,
  partText,
  positionText,
} from '@/tools/text/regexShared'

/** 一段释义。 */
interface RegexPartExplain {
  /** 部件标识。 */
  part: string
  /** 表达式片段。 */
  fragment: string
  /** 释义稳定码。 */
  code: string
  /** 释义参数。 */
  params?: Record<string, unknown>
}

/** 后端 regex-build 工具的响应。 */
interface RegexBuildResult {
  /** 生成的表达式。 */
  pattern: string
  /** 是否合法。 */
  valid: boolean
  /** 正则方言。 */
  dialect: string
  /** 方言差异说明。 */
  dialectNotes: RegexNote[]
  /** 逐段释义。 */
  explanation: RegexPartExplain[]
  /** 校验错误。 */
  error: RegexError | null
  /** 捕获组数量。 */
  captureGroups: number
}

/** 常见问题条目。 */
interface FaqItem {
  q: string
  a: string
}

const { t, tm } = useI18n()

const parts = ref<string[]>(['digits'])
const prefix = ref('')
const suffix = ref('')
const minRepeat = ref(1)
const maxRepeat = ref(1)
const anchored = ref(false)

const { state, data, meta, error, run: execute, reset: resetRun } = useToolRun<RegexBuildResult>({
  slug: 'regex-build',
})

const running = computed(() => state.value === 'loading')

/** 是否具备运行条件：至少选择一个部件。 */
const canRun = computed(() => parts.value.length > 0)

/** 错误类型文案。 */
const errorCodeLine = computed(() => {
  const text = messageCodeText(data.value?.error)
  return text ? t(text.key, text.params) : ''
})

/** 错误位置文案。 */
const errorPositionLine = computed(() => {
  const err = data.value?.error
  if (!err) {
    return ''
  }
  const text = positionText(err.position)
  return text ? t(text.key, text.params) : t(offsetText(err.offset).key)
})

/** 摘要卡片。 */
const summaryItems = computed<StatGridItem[]>(() => {
  const result = data.value
  if (!result) {
    return []
  }
  const items: StatGridItem[] = [
    {
      label: t('tools.regex-build.results.dialect'),
      value: t(dialectText(result.dialect).key),
      mono: true,
    },
    {
      label: t('tools.regex-build.results.validity'),
      value: result.valid ? t('tools.regex-build.results.valid') : t('tools.regex-build.results.error'),
      level: result.valid ? 'success' : 'danger',
    },
    {
      label: t('tools.regex-build.results.captureGroups'),
      value: String(result.captureGroups),
      mono: true,
    },
  ]
  if (result.error) {
    items.push({
      label: t('tools.regex-build.results.errorCode'),
      value: errorCodeLine.value,
      level: 'danger',
      wide: true,
    })
    items.push({
      label: t('tools.regex-build.results.error'),
      value: errorPositionLine.value,
      mono: true,
      wide: true,
    })
  }
  return items
})

/** 方言差异文案（已本地化）。 */
const dialectNoteLines = computed(() =>
  (data.value?.dialectNotes ?? []).map((note) => {
    const text = dialectNoteText(note)
    return t(text.key, text.params)
  }),
)

/** 明细表格列定义。 */
const explanationColumns = computed<DataTableColumn[]>(() => [
  { key: 'meaning', label: t('tools.regex-build.results.explainMeaning') },
  { key: 'fragment', label: t('tools.regex-build.results.explainFragment'), mono: true },
])

/** 明细表格行：释义按 `code` + `params` 组装。 */
const explanationRows = computed<DataTableRow[]>(() =>
  (data.value?.explanation ?? []).map((item, index) => {
    const text = partText(item.part)
    return {
      key: `${index}-${item.part}`,
      cells: {
        meaning: t(text.key, text.params),
        fragment: item.fragment,
      },
    }
  }),
)

/** 结果页签：摘要 / 产物。 */
const views = computed<ResultView[]>(() => [
  { id: 'summary', label: t('tools.regex-build.views.summary') },
  { id: 'pattern', label: t('tools.regex-build.views.pattern') },
])

/** 当前页签；默认停在「摘要」。 */
const activeView = ref('summary')

/** 结论徽章：表达式是否合法。 */
const verdict = computed(() => {
  if (!data.value) {
    return null
  }
  return data.value.valid
    ? { level: 'success' as const, label: t('tools.regex-build.results.valid') }
    : { level: 'danger' as const, label: t('tools.regex-build.results.error') }
})

const faq = computed<FaqItem[]>(() => tm('tools.regex-build.faq') as FaqItem[])

/** 运行当前输入。 */
function run(): void {
  void execute({
    parts: parts.value,
    prefix: prefix.value,
    suffix: suffix.value,
    quantifier: { min: minRepeat.value, max: maxRepeat.value },
    anchored: anchored.value,
  })
}

// 输入变化后自动运行（catalog 的 autoRun 为 true 时生效）。
useAutoRun({
  slug: 'regex-build',
  run,
  watch: [parts, prefix, suffix, minRepeat, maxRepeat, anchored],
  enabled: () => canRun.value,
})

/** 重置表单与结果。 */
function reset(): void {
  parts.value = ['digits']
  prefix.value = ''
  suffix.value = ''
  minRepeat.value = 1
  maxRepeat.value = 1
  anchored.value = false
  resetRun()
}

/** 填入指定示例。 */
function fillExample(index: number): void {
  const example = EXAMPLES[index]
  if (!example) {
    return
  }
  prefix.value = example.prefix
  resetRun()
}
</script>

<template>
  <ToolPageLayout
    slug="regex-build"
  >
    <template #panel>
      <ToolPanel>
        <template #input>
          <label class="field field--grow">
            <span class="field__label">{{ t('tools.regex-build.fields.prefix') }}</span>
            <ElInput
              v-model="prefix"
              class="field__input tb-mono"
              autocomplete="off"
              :aria-label="t('tools.regex-build.fields.prefix')"
              @keydown.enter.prevent="run"
            />
          </label>

          <label class="field field--grow">
            <span class="field__label">{{ t('tools.regex-build.fields.suffix') }}</span>
            <ElInput
              v-model="suffix"
              class="field__input tb-mono"
              autocomplete="off"
              :aria-label="t('tools.regex-build.fields.suffix')"
              @keydown.enter.prevent="run"
            />
          </label>
        </template>

        <template #options>
          <div class="field field--grow">
            <span class="field__label">{{ t('tools.regex-build.fields.parts') }}</span>
            <ElCheckboxGroup
              v-model="parts"
              class="field__checkgroup"
              :aria-label="t('tools.regex-build.fields.parts')"
            >
              <ElCheckbox value="anyChar">
                {{ t('tools.regex-build.options.parts.anyChar') }}
              </ElCheckbox>
              <ElCheckbox value="digits">
                {{ t('tools.regex-build.options.parts.digits') }}
              </ElCheckbox>
              <ElCheckbox value="letters">
                {{ t('tools.regex-build.options.parts.letters') }}
              </ElCheckbox>
              <ElCheckbox value="word">
                {{ t('tools.regex-build.options.parts.word') }}
              </ElCheckbox>
              <ElCheckbox value="space">
                {{ t('tools.regex-build.options.parts.space') }}
              </ElCheckbox>
              <ElCheckbox value="upper">
                {{ t('tools.regex-build.options.parts.upper') }}
              </ElCheckbox>
              <ElCheckbox value="lower">
                {{ t('tools.regex-build.options.parts.lower') }}
              </ElCheckbox>
              <ElCheckbox value="chinese">
                {{ t('tools.regex-build.options.parts.chinese') }}
              </ElCheckbox>
              <ElCheckbox value="hyphen">
                {{ t('tools.regex-build.options.parts.hyphen') }}
              </ElCheckbox>
              <ElCheckbox value="dot">
                {{ t('tools.regex-build.options.parts.dot') }}
              </ElCheckbox>
              <ElCheckbox value="at">
                {{ t('tools.regex-build.options.parts.at') }}
              </ElCheckbox>
              <ElCheckbox value="slash">
                {{ t('tools.regex-build.options.parts.slash') }}
              </ElCheckbox>
            </ElCheckboxGroup>
          </div>

          <label class="field">
            <span class="field__label">{{ t('tools.regex-build.fields.minRepeat') }}</span>
            <ElInputNumber
              v-model="minRepeat"
              class="field__select"
              :min="0"
              :max="100"
              :aria-label="t('tools.regex-build.fields.minRepeat')"
            />
          </label>

          <label class="field">
            <span class="field__label">{{ t('tools.regex-build.fields.maxRepeat') }}</span>
            <ElInputNumber
              v-model="maxRepeat"
              class="field__select"
              :min="-1"
              :max="100"
              :aria-label="t('tools.regex-build.fields.maxRepeat')"
            />
          </label>

          <label class="field field--check">
            <ElCheckbox
              v-model="anchored"
              :aria-label="t('tools.regex-build.fields.anchored')"
            >
              {{ t('tools.regex-build.fields.anchored') }}
            </ElCheckbox>
          </label>

          <p class="field__hint">
            {{ t('tools.regex-build.hints.parts') }}
          </p>
        </template>

        <template #footer>
          <RunBar
            :running="running"
            :disabled="!canRun"
            :examples="EXAMPLES"
            :slug="'regex-build'"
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
        :title="t('tools.regex-build.results.pattern')"
        hide-text
        @retry="run"
      >
        <template #view="{ viewId }">
          <template v-if="viewId === 'summary' && data">
            <StatGrid :items="summaryItems" />

            <p
              v-if="data.dialectNotes.length === 0"
              class="hint-line"
            >
              {{ t('tools.regex-build.results.noDialectNotes') }}
            </p>
            <WarningList
              v-else
              :items="dialectNoteLines"
              :label="t('tools.regex-build.results.dialectNotes')"
            />

            <DataTable
              v-if="explanationRows.length > 0"
              class="table"
              :columns="explanationColumns"
              :rows="explanationRows"
              :copy-column="'fragment'"
            />
          </template>

          <ProductText
            v-else-if="viewId === 'pattern' && data"
            :label="t('tools.regex-build.views.pattern')"
            :content="String(data.pattern ?? '')"
          />
        </template>
      </ResultPanel>
    </template>

    <template #usage>
      <p class="prose">
        {{ t('tools.regex-build.hints.dialect') }}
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
