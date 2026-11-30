<script setup lang="ts">
/**
 * 文本差异对比工具页。
 *
 * 输入只存在于组件局部状态；离开页面即丢弃，**不写**任何浏览器存储。
 */
import { ElInput } from 'element-plus/es/components/input/index'
import 'element-plus/es/components/input/style/css'
import { ElOption, ElSelect } from 'element-plus/es/components/select/index'
import 'element-plus/es/components/select/style/css'
import { ElCheckbox } from 'element-plus/es/components/checkbox/index'
import 'element-plus/es/components/checkbox/style/css'
import { ElInputNumber } from 'element-plus/es/components/input-number/index'
import 'element-plus/es/components/input-number/style/css'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'

import DiffView, { type DiffLine as DiffViewLine, type DiffHunk } from '@/components/tool/DiffView.vue'
import ResultPanel, { type ResultView } from '@/components/tool/ResultPanel.vue'
import RunBar from '@/components/tool/RunBar.vue'
import StatGrid from '@/components/tool/StatGrid.vue'
import ToolPageLayout from '@/components/tool/ToolPageLayout.vue'
import ToolPanel from '@/components/tool/ToolPanel.vue'
import { buildSummary } from '@/components/tool/summary'
import { useAutoRun } from '@/composables/useAutoRun'
import { useToolRun } from '@/composables/useToolRun'
import { EXAMPLES } from '@/tools/text/text-diff/example'
import { diffMarker, ignoreLabelKeys } from '@/tools/text/text-diff/diffModel'

/** 一行差异。 */
interface DiffLine {
  /** 操作类型：equal / insert / delete。 */
  op: string
  /** 基准侧行号。 */
  leftLineNum: number
  /** 对比侧行号。 */
  rightLineNum: number
  /** 行内容。 */
  text: string
}

/** 一处结构化差异。 */
interface DiffChange {
  /** 结构化路径。 */
  path: string
  /** 操作类型。 */
  op: string
  /** 基准侧的值。 */
  left: string
  /** 对比侧的值。 */
  right: string
}

/** 差异统计。 */
interface DiffStat {
  /** 新增行数。 */
  added: number
  /** 删除行数。 */
  removed: number
  /** 未变行数。 */
  unchanged: number
  /** 结构化差异条数。 */
  changes: number
  /** 差异块数量。 */
  hunks: number
}

/** 一处差异块。 */
interface DiffHunkPayload {
  /** 基准侧起始行号。 */
  leftStart: number
  /** 对比侧起始行号。 */
  rightStart: number
  /** 块内行。 */
  lines: DiffLine[]
}

/** 后端 text-diff 工具的响应。 */
interface TextDiffResult {
  /** 实际使用的对比模式。 */
  mode: string
  /** 两侧是否完全一致。 */
  identical: boolean
  /** 行级差异。 */
  lines: DiffLine[]
  /** 结构化差异。 */
  changes: DiffChange[]
  /** 实际生效的忽略规则（服务端回执）。 */
  appliedIgnore: string[]
  /** 差异块。 */
  hunks: DiffHunkPayload[]
  /** 未包含在任何差异块中的未变行数。 */
  omittedLines: number
  /** 差异统计。 */
  stat: DiffStat
}

/** 常见问题条目。 */
interface FaqItem {
  q: string
  a: string
}

const { t, tm } = useI18n()

const mode = ref('text')
const left = ref('line A\nline B\nline C')
const right = ref('line A\nline B\nline D')
const ignoreWhitespace = ref(false)
const ignoreCase = ref(false)
const ignoreBlankLines = ref(false)
const contextLines = ref(3)

const { state, data, meta, error, run: execute, reset: resetRun } = useToolRun<TextDiffResult>({
  slug: 'text-diff',
})

const running = computed(() => state.value === 'loading')

/** 结果文本：行级差异或结构化差异。 */
const resultText = computed(() => {
  if (!data.value) {
    return ''
  }
  if (data.value.mode === 'json') {
    return data.value.changes
      .map((change) => `${change.op}\t${change.path}\t${change.left} → ${change.right}`)
      .join('\n')
  }
  return data.value.lines
    .map((line) => {
      const marker = diffMarker(line.op)
      return `${marker} ${line.text}`
    })
    .join('\n')
})

/** 差异视图用的行数据。 */
const diffLines = computed<DiffViewLine[]>(() =>
  (data.value?.lines ?? []).map((line) => ({
    op: line.op as DiffViewLine['op'],
    leftLineNum: line.leftLineNum,
    rightLineNum: line.rightLineNum,
    text: line.text,
  })),
)

/** 差异视图用的区块数据。 */
const diffHunks = computed<DiffHunk[]>(() =>
  (data.value?.hunks ?? []).map((hunk) => ({
    leftStart: hunk.leftStart,
    rightStart: hunk.rightStart,
    lines: hunk.lines.map((line) => ({
      op: line.op as DiffViewLine['op'],
      leftLineNum: line.leftLineNum,
      rightLineNum: line.rightLineNum,
      text: line.text,
    })),
  })),
)

/** 实际生效的忽略规则文案（服务端回执）。 */
const appliedIgnoreLabels = computed(() =>
  ignoreLabelKeys(data.value?.appliedIgnore ?? []).map((key) => t(key)),
)

/** 摘要卡片：4 项关键字段。 */
const stats = computed(() =>
  buildSummary(
    data.value as unknown as Record<string, unknown> | null,
    [
      { key: 'stat.added', label: t('tools.text-diff.results.added') },
      { key: 'stat.removed', label: t('tools.text-diff.results.removed') },
      { key: 'stat.unchanged', label: t('tools.text-diff.results.unchanged') },
      { key: 'stat.changes', label: t('tools.text-diff.results.changes') },
    ],
    { yes: t('common.states.yes'), no: t('common.states.no') },
  ),
)

/** 结果页签：摘要 / 差异明细。 */
const views = computed<ResultView[]>(() => [
  { id: 'summary' },
  { id: 'diff' },
])

/** 当前页签；默认停在「摘要」。 */
const activeView = ref('summary')

/** 结论徽章：两侧是否一致。 */
const verdict = computed(() => {
  if (!data.value) {
    return null
  }
  return data.value.identical
    ? { level: 'success' as const, label: t('tools.text-diff.results.identical') }
    : { level: 'warning' as const, label: t('tools.text-diff.results.added') }
})

const faq = computed<FaqItem[]>(() => tm('tools.text-diff.faq') as FaqItem[])

/** 运行当前输入。 */
function run(): void {
  // ⚠️ **允许一侧为空**：
  // 「把新文件与空基线对比」「删除整个文件」是常见场景，
  // 两侧都为空则没有可比的内容，直接返回。
  if (left.value === '' && right.value === '') {
    return
  }
  void execute({
    mode: mode.value,
    left: { data: left.value },
    right: { data: right.value },
    ignoreWhitespace: ignoreWhitespace.value,
    ignoreCase: ignoreCase.value,
    ignoreBlankLines: ignoreBlankLines.value,
    contextLines: contextLines.value,
  })
}

// 输入变化后自动运行（catalog 的 autoRun 为 true 时生效）。
useAutoRun({
  slug: 'text-diff',
  run,
  watch: [mode, left, right, ignoreWhitespace, ignoreCase, ignoreBlankLines, contextLines],
  enabled: () => mode.value === 'text'
    ? left.value !== '' || right.value !== ''
    : left.value !== '' && right.value !== '',
})

/** 重置表单与结果。 */
function reset(): void {
  mode.value = 'text'
  left.value = 'line A\nline B\nline C'
  right.value = 'line A\nline B\nline D'
  ignoreWhitespace.value = false
  ignoreCase.value = false
  ignoreBlankLines.value = false
  contextLines.value = 3
  resetRun()
}

/** 填入指定示例。 */
function fillExample(index: number): void {
  const example = EXAMPLES[index]
  if (!example) {
    return
  }
  mode.value = example.mode
  left.value = example.left
  right.value = example.right
  resetRun()
}
</script>

<template>
  <ToolPageLayout
    slug="text-diff"
  >
    <template #panel>
      <ToolPanel>
        <template #input>
          <label class="field">
            <span class="field__label">{{ t('tools.text-diff.fields.mode') }}</span>
            <ElSelect
              v-model="mode"
              class="field__select"
              :aria-label="t('tools.text-diff.fields.mode')"
            >
              <ElOption
                :label="t('tools.text-diff.options.mode.text')"
                value="text"
              />
              <ElOption
                :label="t('tools.text-diff.options.mode.json')"
                value="json"
              />
            </ElSelect>
          </label>

          <label class="field field--grow">
            <span class="field__label">{{ t('tools.text-diff.fields.left') }}</span>
            <ElInput
              v-model="left"
              class="field__input tb-mono"
              type="textarea"
              :rows="6"
              autocomplete="off"
              :aria-label="t('tools.text-diff.fields.left')"
            />
          </label>

          <label class="field field--grow">
            <span class="field__label">{{ t('tools.text-diff.fields.right') }}</span>
            <ElInput
              v-model="right"
              class="field__input tb-mono"
              type="textarea"
              :rows="6"
              autocomplete="off"
              :aria-label="t('tools.text-diff.fields.right')"
            />
          </label>

          <label
            v-if="mode === 'text'"
            class="field field--check"
          >
            <ElCheckbox
              v-model="ignoreWhitespace"
              :aria-label="t('tools.text-diff.fields.ignoreWhitespace')"
            >
              {{ t('tools.text-diff.fields.ignoreWhitespace') }}
            </ElCheckbox>
          </label>

          <label
            v-if="mode === 'text'"
            class="field field--check"
          >
            <ElCheckbox
              v-model="ignoreCase"
              :aria-label="t('tools.text-diff.fields.ignoreCase')"
            >
              {{ t('tools.text-diff.fields.ignoreCase') }}
            </ElCheckbox>
          </label>

          <label
            v-if="mode === 'text'"
            class="field field--check"
          >
            <ElCheckbox
              v-model="ignoreBlankLines"
              :aria-label="t('tools.text-diff.fields.ignoreBlankLines')"
            >
              {{ t('tools.text-diff.fields.ignoreBlankLines') }}
            </ElCheckbox>
          </label>

          <label
            v-if="mode === 'text'"
            class="field field--narrow"
          >
            <span class="field__label">{{ t('tools.text-diff.fields.contextLines') }}</span>
            <ElInputNumber
              v-model="contextLines"
              class="field__number"
              :min="0"
              :max="100"
              :step="1"
              :aria-label="t('tools.text-diff.fields.contextLines')"
            />
          </label>

          <p class="field__hint">
            {{ t('tools.text-diff.hints.mode') }}
          </p>
        </template>

        <template #footer>
          <RunBar
            :running="running"
            :disabled="left === '' && right === ''"
            :examples="EXAMPLES"
            :slug="'text-diff'"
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
        :verdict="verdict"
        :title="t('tools.text-diff.results.summary')"
        :views="views"
        download-filename="diff.txt"
        @retry="run"
      >
        <template #view="{ viewId }">
          <div
            v-if="viewId === 'summary' && data"
            class="summary"
          >
            <StatGrid :items="stats" />
            <div
              v-if="appliedIgnoreLabels.length > 0"
              class="summary__rules"
            >
              <span class="summary__rules-label">{{ t('tools.text-diff.results.ignore.title') }}</span>
              <ul class="summary__rules-list">
                <li
                  v-for="(label, index) in appliedIgnoreLabels"
                  :key="index"
                  class="summary__rule"
                >
                  {{ label }}
                </li>
              </ul>
            </div>
          </div>

          <DiffView
            v-else-if="viewId === 'diff' && data && data.mode === 'text'"
            :lines="diffLines"
            :hunks="diffHunks"
            :left-label="t('tools.text-diff.fields.left')"
            :right-label="t('tools.text-diff.fields.right')"
          />

          <pre
            v-else-if="viewId === 'diff' && data"
            class="result__output"
          ><code>{{ resultText }}</code></pre>
        </template>

        <template #extra>
          <p
            v-if="data && data.omittedLines > 0"
            class="summary__omitted"
          >
            {{ t('tools.text-diff.results.omittedLines', { count: data.omittedLines }) }}
          </p>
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
