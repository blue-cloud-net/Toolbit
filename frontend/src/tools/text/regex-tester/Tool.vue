<script setup lang="ts">
/**
 * 正则测试工具页。
 *
 * 输入只存在于组件局部状态；离开页面即丢弃，**不写**任何浏览器存储。
 *
 * 方言、方言差异、目标语言字面量与正反例测试集都由服务端计算：
 * 页面只负责把**稳定码**翻译成文案（见 `regexShared.ts`）。
 */
import { ElButton } from 'element-plus/es/components/button/index'
import 'element-plus/es/components/button/style/css'
import { ElCheckbox } from 'element-plus/es/components/checkbox/index'
import 'element-plus/es/components/checkbox/style/css'
import { ElInput } from 'element-plus/es/components/input/index'
import 'element-plus/es/components/input/style/css'
import { ElInputNumber } from 'element-plus/es/components/input-number/index'
import 'element-plus/es/components/input-number/style/css'
import { ElOption, ElSelect } from 'element-plus/es/components/select/index'
import 'element-plus/es/components/select/style/css'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'

import CodeEditor from '@/components/tool/CodeEditor.vue'
import DataTable, { type DataTableColumn, type DataTableRow } from '@/components/tool/DataTable.vue'
import QuickReference from '@/components/tool/QuickReference.vue'
import ResultPanel, { type ResultView } from '@/components/tool/ResultPanel.vue'
import RunBar from '@/components/tool/RunBar.vue'
import StatGrid, { type StatGridItem } from '@/components/tool/StatGrid.vue'
import ToolPageLayout from '@/components/tool/ToolPageLayout.vue'
import ToolPanel from '@/components/tool/ToolPanel.vue'
import WarningList from '@/components/tool/WarningList.vue'
import { useToolRun } from '@/composables/useToolRun'
import { EXAMPLES } from '@/tools/text/regex-tester/example'
import {
  type RegexError,
  type RegexLiteral,
  type RegexNote,
  type RegexTestCase,
  type RegexTestCaseResult,
  canAddTestCase,
  dialectNoteText,
  dialectText,
  expectationOptions,
  expectationText,
  languageText,
  literalNoteText,
  messageCodeText,
  offsetText,
  positionText,
  withAddedTestCase,
  withRemovedTestCase,
  withUpdatedTestCase,
} from '@/tools/text/regexShared'

/** 一条匹配。 */
interface RegexMatch {
  /** 匹配在原文中的起始字节偏移。 */
  index: number
  /** 匹配的文本。 */
  text: string
  /** 匹配所在行号，从 1 开始。 */
  line: number
  /** 匹配所在字符列号，从 1 开始。 */
  column: number
  /** 捕获组内容；未参与匹配的组为空串。 */
  groups: string[]
  /** 捕获组的命名。 */
  names?: Record<string, string>
}

/** 后端 regex-tester 工具的响应。 */
interface RegexTesterResult {
  /** 实际使用的正则。 */
  pattern: string
  /** 正则方言；固定为 RE2。 */
  dialect: string
  /** 方言差异说明。 */
  dialectNotes: RegexNote[]
  /** 目标语言字面量。 */
  literals: RegexLiteral[]
  /** 表达式是否可用。 */
  valid: boolean
  /** 语法错误；可用时为 null。 */
  error: RegexError | null
  /** 匹配列表。 */
  matches: RegexMatch[]
  /** 匹配总数。 */
  count: number
  /** 是否因上限截断。 */
  truncated: boolean
  /** 用例结果。 */
  cases: RegexTestCaseResult[]
  /** 通过用例数。 */
  passed: number
  /** 失败用例数。 */
  failed: number
}

/** 常见问题条目。 */
interface FaqItem {
  q: string
  a: string
}

const { t, tm } = useI18n()

/** 受支持的标志。 */
const FLAGS = ['i', 'm', 's', 'x'] as const

/** 匹配条数上限，与服务端保持一致。 */
const MAX_MATCH_LIMIT = 1000

const pattern = ref('')
const input = ref('')
const flags = ref<string[]>([])
const maxMatches = ref(0)
const groupNames = ref('')
const testCases = ref<RegexTestCase[]>([])

const {
  state,
  data,
  meta,
  error,
  run: execute,
  reset: resetRun,
  bindInput,
  useAsInput,
} = useToolRun<RegexTesterResult>({
  slug: 'regex-tester',
})

/** 结果区的「作为新输入」：把结果回填到主输入框（仅内存，不写存储）。 */
bindInput((text) => {
  input.value = text
})

const running = computed(() => state.value === 'loading')

/** 结果文本：每行一条匹配文本。 */
const resultText = computed(() => (data.value?.matches ?? []).map((m) => m.text).join('\n'))

/** 是否具备运行条件：正则与待匹配文本都不能为空。 */
const canRun = computed(() => pattern.value.trim() !== '' && input.value.trim() !== '')

/** 匹配列表。 */
const matches = computed<RegexMatch[]>(() => data.value?.matches ?? [])

/** 用例结果。 */
const caseResults = computed<RegexTestCaseResult[]>(() => data.value?.cases ?? [])

/** 捕获组名称，按顺序对应第 1、2 … 组。 */
const groupNameList = computed(() =>
  groupNames.value
    .split(',')
    .map((name) => name.trim())
    .filter((name) => name !== ''),
)

/** 匹配条数上限；空值或越界都归一到服务端允许的范围。 */
const maxMatchesValue = computed(() => {
  const value = Number(maxMatches.value)
  if (!Number.isFinite(value) || value <= 0) {
    return 0
  }
  return Math.min(Math.trunc(value), MAX_MATCH_LIMIT)
})

/** 方言差异文案（已本地化）。 */
const dialectNoteLines = computed(() =>
  (data.value?.dialectNotes ?? []).map((note) => {
    const text = dialectNoteText(note)
    return t(text.key, text.params)
  }),
)

/** 摘要卡片。 */
const summaryItems = computed<StatGridItem[]>(() => {
  const result = data.value
  if (!result) {
    return []
  }
  const items: StatGridItem[] = [
    {
      label: t('tools.regex-tester.results.dialect'),
      value: t(dialectText(result.dialect).key),
      mono: true,
    },
    {
      label: t('tools.regex-tester.results.validity'),
      value: result.valid ? t('tools.regex-tester.results.valid') : t('tools.regex-tester.results.invalid'),
      level: result.valid ? 'success' : 'danger',
    },
    { label: t('tools.regex-tester.results.count'), value: String(result.count), mono: true },
    { label: t('tools.regex-tester.results.passed'), value: String(result.passed), mono: true },
    {
      label: t('tools.regex-tester.results.failed'),
      value: String(result.failed),
      mono: true,
      level: result.failed > 0 ? 'danger' : 'muted',
    },
  ]
  const codeText = messageCodeText(result.error)
  if (codeText) {
    items.push({
      label: t('tools.regex-tester.results.errorCode'),
      value: t(codeText.key, codeText.params),
      level: 'danger',
      wide: true,
    })
  }
  const pos = positionText(result.error?.position)
  if (result.error) {
    items.push({
      label: t('tools.regex-tester.results.errorPosition'),
      value: pos ? t(pos.key, pos.params) : t(offsetText(result.error.offset).key),
      mono: true,
      wide: true,
    })
  }
  return items
})

/** 字面量表格列。 */
const literalColumns = computed<DataTableColumn[]>(() => [
  { key: 'language', label: t('tools.regex-tester.results.literalLanguage') },
  { key: 'literal', label: t('tools.regex-tester.results.literalText'), mono: true },
  { key: 'note', label: t('tools.regex-tester.results.literalNote') },
])

/** 字面量表格行。 */
const literalRows = computed<DataTableRow[]>(() =>
  (data.value?.literals ?? []).map((item) => {
    const note = literalNoteText(item.note)
    return {
      key: item.language,
      cells: {
        language: t(languageText(item.language).key),
        literal: item.literal,
        note: note ? t(note.key, note.params) : '',
      },
    }
  }),
)

/** 用例结果表格列。 */
const caseColumns = computed<DataTableColumn[]>(() => [
  { key: 'name', label: t('tools.regex-tester.results.caseName') },
  { key: 'input', label: t('tools.regex-tester.results.caseInput'), mono: true },
  { key: 'expect', label: t('tools.regex-tester.results.caseExpect') },
  { key: 'actual', label: t('tools.regex-tester.results.caseActual') },
  { key: 'result', label: t('tools.regex-tester.results.caseResult') },
])

/** 用例结果表格行。 */
const caseRows = computed<DataTableRow[]>(() =>
  caseResults.value.map((item, index) => ({
    key: `${index}-${item.name}`,
    cells: {
      name: item.name,
      input: item.input,
      expect: t(expectationText(item.expect).key),
      actual: item.matched ? t('tools.regex-tester.results.hit') : t('tools.regex-tester.results.miss'),
      result: item.passed
        ? t('tools.regex-tester.results.casePassed')
        : t('tools.regex-tester.results.caseFailed'),
    },
    cellLevels: { result: item.passed ? 'success' : 'danger' },
  })),
)

const faq = computed<FaqItem[]>(() => tm('tools.regex-tester.faq') as FaqItem[])

/** 结果页签：摘要 / 匹配 / 用例 / 字面量。 */
const views = computed<ResultView[]>(() => [
  { id: 'summary', label: t('tools.regex-tester.views.summary') },
  { id: 'matches', label: t('tools.regex-tester.views.matches') },
  { id: 'cases', label: t('tools.regex-tester.views.cases') },
  { id: 'literals', label: t('tools.regex-tester.views.literals') },
])

/** 当前页签；默认停在「摘要」。 */
const activeView = ref('summary')

/** 表格列定义。 */
const matchColumns = computed<DataTableColumn[]>(() => [
  { key: 'no', label: t('tools.regex-tester.results.no'), mono: true, align: 'right' },
  { key: 'position', label: t('tools.regex-tester.results.position'), mono: true },
  { key: 'offset', label: t('tools.regex-tester.results.offset'), mono: true, align: 'right' },
  { key: 'text', label: t('tools.regex-tester.results.matchText'), mono: true },
  { key: 'groups', label: t('tools.regex-tester.results.groups'), mono: true },
])

/** 表格行；捕获组多组时按「组名=值」拼在一列。 */
const matchRows = computed<DataTableRow[]>(() =>
  matches.value.map((match, index) => ({
    key: String(index),
    cells: {
      no: String(index + 1),
      position: `${match.line}:${match.column}`,
      offset: String(match.index),
      text: match.text,
      groups: match.groups
        .map((group, groupIndex) => `${groupLabel(groupIndex)}=${group || '—'}`)
        .join('; '),
    },
  })),
)

/** 切换某个标志。 */
function toggleFlag(name: string): void {
  const index = flags.value.indexOf(name)
  if (index >= 0) {
    flags.value.splice(index, 1)
  } else {
    flags.value.push(name)
  }
}

/** 捕获组标签：优先用组名，否则用序号。 */
function groupLabel(index: number): string {
  const name = groupNameList.value[index]
  if (name !== undefined) {
    return name
  }
  return t('tools.regex-tester.results.groupIndex', { index: index + 1 })
}

/** 追加一条用例。 */
function addCase(): void {
  testCases.value = withAddedTestCase(testCases.value)
}

/** 删除指定用例。 */
function removeCase(index: number): void {
  testCases.value = withRemovedTestCase(testCases.value, index)
}

/** 更新用例字段。 */
function updateCase(index: number, patch: Partial<RegexTestCase>): void {
  testCases.value = withUpdatedTestCase(testCases.value, index, patch)
}

/**
 * 快速参考条目：点击后填入输入框。
 *
 * 标签取自 i18n 词条（不硬编码中文），切换语言立即生效。
 *
 * 量词（`+` `?` `*`）**单独使用不构成合法表达式**：
 * 把整个表达式替换成一个孤立量词必然报语法错误。
 * 因此它们标为**只读参考**（不可点击），只解释含义。
 */
const quickRefItems = computed(() => [
  { label: t('tools.regex-tester.quick.anyChar'), value: '.' },
  { label: t('tools.regex-tester.quick.digit'), value: '\\d' },
  { label: t('tools.regex-tester.quick.nonDigit'), value: '\\D' },
  { label: t('tools.regex-tester.quick.wordChar'), value: '\\w' },
  { label: t('tools.regex-tester.quick.spaceChar'), value: '\\s' },
  { label: t('tools.regex-tester.quick.lineStart'), value: '^' },
  { label: t('tools.regex-tester.quick.lineEnd'), value: '$' },
  { label: t('tools.regex-tester.quick.alternation'), value: '|' },
  { label: t('tools.regex-tester.quick.group'), value: '()' },
  {
    label: t('tools.regex-tester.quick.quantifierOnePlus'),
    value: '+',
    disabled: true,
    hint: t('tools.regex-tester.quick.quantifierHint'),
  },
  {
    label: t('tools.regex-tester.quick.quantifierOptional'),
    value: '?',
    disabled: true,
    hint: t('tools.regex-tester.quick.quantifierHint'),
  },
  {
    label: t('tools.regex-tester.quick.quantifierZeroPlus'),
    value: '*',
    disabled: true,
    hint: t('tools.regex-tester.quick.quantifierHint'),
  },
])

/** 把速查条目填入输入框。 */
function applyQuickRef(value: string): void {
  pattern.value = value
}

function run(): void {
  void execute({
    pattern: pattern.value,
    flags: flags.value,
    input: { data: input.value },
    maxMatches: maxMatchesValue.value,
    groupNames: groupNameList.value,
    testCases: testCases.value,
  })
}

/** 重置表单与结果。 */
function reset(): void {
  pattern.value = ''
  input.value = ''
  flags.value = []
  maxMatches.value = 0
  groupNames.value = ''
  testCases.value = []
  resetRun()
}

/** 填入指定示例。 */
function fillExample(index: number): void {
  const example = EXAMPLES[index]
  if (!example) {
    return
  }
  pattern.value = example.pattern
  input.value = example.input
  flags.value = [...example.flags]
  maxMatches.value = example.maxMatches
  groupNames.value = example.groupNames.join(', ')
  testCases.value = example.testCases.map((item) => ({ ...item }))
  resetRun()
}
</script>

<template>
  <ToolPageLayout
    slug="regex-tester"
  >
    <template #panel>
      <ToolPanel>
        <template #input>
          <label class="field">
            <span class="field__label">{{ t('tools.regex-tester.fields.pattern') }}</span>
            <CodeEditor
              v-model="pattern"
              :label="t('tools.regex-tester.fields.pattern')"
              :max-rows="4"
              @run="run"
            />
          </label>

          <label class="field">
            <span class="field__label">{{ t('tools.regex-tester.fields.input') }}</span>
            <CodeEditor
              v-model="input"
              :label="t('tools.regex-tester.fields.input')"
              :max-rows="12"
              @run="run"
            />
          </label>

          <p class="field__hint">
            {{ t('tools.regex-tester.hints.input') }}
          </p>
        </template>

        <template #options>
          <fieldset class="field">
            <legend class="field__label">
              {{ t('tools.regex-tester.fields.flags') }}
            </legend>
            <div class="flag-list">
              <ElCheckbox
                v-for="flag in FLAGS"
                :key="flag"
                class="field__checkbox"
                :model-value="flags.includes(flag)"
                @change="toggleFlag(flag)"
              >
                {{ t(`tools.regex-tester.options.flags.${flag}`) }}
              </ElCheckbox>
            </div>
          </fieldset>
          <p class="field__hint">
            {{ t('tools.regex-tester.hints.flags') }}
          </p>

          <div class="field-row">
            <label class="field">
              <span class="field__label">{{ t('tools.regex-tester.fields.maxMatches') }}</span>
              <ElInputNumber
                v-model="maxMatches"
                class="field__number"
                :min="0"
                :max="MAX_MATCH_LIMIT"
                :aria-label="t('tools.regex-tester.fields.maxMatches')"
              />
            </label>

            <label class="field">
              <span class="field__label">{{ t('tools.regex-tester.fields.groupNames') }}</span>
              <ElInput
                v-model="groupNames"
                class="field__input tb-mono"
                autocomplete="off"
                :aria-label="t('tools.regex-tester.fields.groupNames')"
              />
            </label>
          </div>

          <p class="field__hint">
            {{ t('tools.regex-tester.hints.maxMatches') }}
          </p>
          <p class="field__hint">
            {{ t('tools.regex-tester.hints.groupNames') }}
          </p>

          <div class="field">
            <span class="field__label">{{ t('tools.regex-tester.fields.testCases') }}</span>
            <div
              v-if="testCases.length > 0"
              class="case-list"
            >
              <div
                v-for="(item, index) in testCases"
                :key="index"
                class="case-row"
              >
                <ElInput
                  :model-value="item.name"
                  class="case-row__name"
                  autocomplete="off"
                  :placeholder="t('tools.regex-tester.fields.caseName')"
                  :aria-label="t('tools.regex-tester.fields.caseName')"
                  @update:model-value="updateCase(index, { name: String($event) })"
                />
                <ElInput
                  :model-value="item.input"
                  class="case-row__input tb-mono"
                  autocomplete="off"
                  :placeholder="t('tools.regex-tester.fields.caseInput')"
                  :aria-label="t('tools.regex-tester.fields.caseInput')"
                  @update:model-value="updateCase(index, { input: String($event) })"
                />
                <ElSelect
                  :model-value="item.expect"
                  class="case-row__expect"
                  :aria-label="t('tools.regex-tester.fields.caseExpect')"
                  @update:model-value="updateCase(index, { expect: String($event) })"
                >
                  <ElOption
                    v-for="expect in expectationOptions()"
                    :key="expect"
                    :label="t(expectationText(expect).key)"
                    :value="expect"
                  />
                </ElSelect>
                <ElButton
                  text
                  type="danger"
                  :aria-label="t('tools.regex-tester.actions.removeCase')"
                  @click="removeCase(index)"
                >
                  ×
                </ElButton>
              </div>
            </div>
            <ElButton
              text
              type="primary"
              :disabled="!canAddTestCase(testCases)"
              @click="addCase"
            >
              {{ t('tools.regex-tester.actions.addCase') }}
            </ElButton>
            <p class="field__hint">
              {{ t('tools.regex-tester.hints.testCases') }}
            </p>
          </div>
        </template>

        <template #footer>
          <RunBar
            :running="running"
            :disabled="!canRun"
            :examples="EXAMPLES"
            :slug="'regex-tester'"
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
        :copyable="false"
        :meta="meta"
        :error="error"
        :title="t('tools.regex-tester.results.matches')"
        :views="views"
        :use-as-input="useAsInput"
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
              {{ t('tools.regex-tester.results.noDialectNotes') }}
            </p>
            <WarningList
              v-else
              :items="dialectNoteLines"
              :label="t('tools.regex-tester.results.dialectNotes')"
            />
          </template>

          <template v-else-if="viewId === 'matches' && data">
            <p
              v-if="data.truncated"
              class="notice"
            >
              {{ t('tools.regex-tester.results.truncated') }}
            </p>
            <DataTable
              class="table"
              :columns="matchColumns"
              :rows="matchRows"
              :copy-column="'text'"
              :empty="t('tools.regex-tester.results.empty')"
            />
          </template>

          <template v-else-if="viewId === 'cases' && data">
            <p
              v-if="data.cases.length === 0"
              class="hint-line"
            >
              {{ t('tools.regex-tester.results.noCases') }}
            </p>
            <DataTable
              v-else
              class="table"
              :columns="caseColumns"
              :rows="caseRows"
              :copy-column="'input'"
            />
            <p class="hint-line">
              {{ t('tools.regex-tester.hints.cases') }}
            </p>
          </template>

          <template v-else-if="viewId === 'literals' && data">
            <DataTable
              class="table"
              :columns="literalColumns"
              :rows="literalRows"
              :copy-column="'literal'"
            />
            <p class="hint-line">
              {{ t('tools.regex-tester.hints.literals') }}
            </p>
          </template>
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
        {{ t('tools.regex-tester.hints.output') }}
      </p>
      <p class="prose">
        {{ t('tools.regex-tester.hints.dialect') }}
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
.flag-list {
  display: flex;
  flex-wrap: wrap;
  gap: var(--tb-space-2) var(--tb-space-4);
}

.case-list {
  display: flex;
  flex-direction: column;
  gap: var(--tb-space-2);
  margin-bottom: var(--tb-space-2);
}

.case-row {
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(0, 1.6fr) minmax(0, 10rem) auto;
  gap: var(--tb-space-2);
  align-items: center;
}

.case-row__name,
.case-row__input,
.case-row__expect {
  min-width: 0;
}

.notice {
  margin: var(--tb-space-2) 0 0;
  font-size: var(--tb-font-xs);
  color: var(--tb-warning);
}

.hint-line {
  margin: var(--tb-space-2) 0 0;
  font-size: var(--tb-font-xs);
  color: var(--tb-text-secondary);
}

.table {
  margin-top: var(--tb-space-3);
}

.prose {
  margin: 0 0 var(--tb-space-2);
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

@media (max-width: 720px) {
  .case-row {
    grid-template-columns: minmax(0, 1fr);
  }
}
</style>
