<script setup lang="ts">
/**
 * HTML 格式化 工具页。
 *
 * 输入只存在于组件局部状态；离开页面即丢弃，**不写**任何浏览器存储。
 */
import { ElCheckbox } from 'element-plus/es/components/checkbox/index'
import 'element-plus/es/components/checkbox/style/css'
import { ElOption, ElSelect } from 'element-plus/es/components/select/index'
import 'element-plus/es/components/select/style/css'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'

import CodeEditor from '@/components/tool/CodeEditor.vue'
import ProductText from '@/components/tool/ProductText.vue'
import ResultPanel, { type ResultView } from '@/components/tool/ResultPanel.vue'
import RunBar from '@/components/tool/RunBar.vue'
import StatGrid from '@/components/tool/StatGrid.vue'
import ToolPageLayout from '@/components/tool/ToolPageLayout.vue'
import ToolPanel from '@/components/tool/ToolPanel.vue'
import { buildSummary, type SummaryField } from '@/components/tool/summary'
import { useAutoRun } from '@/composables/useAutoRun'
import { useToolRun } from '@/composables/useToolRun'
import { EXAMPLES } from '@/tools/formatting/html-format/example'

/** 后端 html-format 工具的响应。 */
interface HtmlFormatResult {
  output: string
  valid: boolean
  error?: SyntaxErrorInfo
  /** 提取出的纯文本；extract 动作才有。 */
  text?: string
  /** 跳过的脚本块数量。 */
  skippedScriptBlocks?: number
  /** 跳过的样式块数量。 */
  skippedStyleBlocks?: number
  /** 跳过的注释数量。 */
  skippedComments?: number
}

/** 语法错误的位置与原因。 */
interface SyntaxErrorInfo {
  line: number
  column: number
  message: string
}

/** 常见问题条目。 */
interface FaqItem {
  q: string
  a: string
}

/** 操作名；与后端 `action` 取值一致。 */
type Action = 'format' | 'minify' | 'validate' | 'extract'

/** 块分隔方式；与后端 `blockSeparator` 取值一致。 */
type BlockSeparator = 'blankLine' | 'newline' | 'space'

const { t, tm } = useI18n()

const input = ref('')
const action = ref<Action>('format')
const indent = ref(2)
const removeComments = ref(false)
const includeLinks = ref(false)
const blockSeparator = ref<BlockSeparator>('blankLine')
const preservePre = ref(false)

/** 当前是否是「提取文本」。 */
const isExtract = computed(() => action.value === 'extract')

const {
  state,
  data,
  meta,
  error,
  run: execute,
  reset: resetRun,
  bindInput,
  useAsInput,
} = useToolRun<HtmlFormatResult>({
  slug: 'html-format',
})

/** 结果区的「作为新输入」：把结果回填到主输入框（仅内存，不写存储）。 */
bindInput((text) => {
  input.value = text
})

/** 结果文本：提取动作给出纯文本，其余动作给出格式化结果。 */
const resultText = computed(() => {
  if (isExtract.value) {
    return data.value?.text ?? ''
  }
  return data.value?.output ?? ''
})

/** 结果标题。 */
const resultTitle = computed(() =>
  isExtract.value ? t('tools.html-format.results.text') : t('tools.html-format.results.output'),
)

/** 结果正文的标签。 */
const resultLabel = computed(() =>
  isExtract.value ? t('tools.html-format.views.text') : t('tools.html-format.views.output'),
)

/** 摘要卡片：合法性 / 错误位置 / 错误原因，提取时再加上跳过计数。 */
const stats = computed(() => {
  const source = data.value as unknown as Record<string, unknown> | null
  const fields: SummaryField[] = [
    { key: 'valid', label: t('tools.html-format.results.validity'), format: (v) => (v ? t('tools.html-format.results.valid') : t('tools.html-format.results.invalid')), booleanLevel: { true: 'success', false: 'danger' } },
    { key: 'error', label: t('tools.html-format.results.position'), format: (v) => { const p = v as { line?: number; column?: number } | null; return p && p.line !== undefined ? String(p.line) + ':' + String(p.column) : '' } },
    { key: 'error.message', label: t('tools.html-format.results.reason'), wide: true },
  ]

  if (isExtract.value) {
    fields.push(
      { key: 'skippedScriptBlocks', label: t('tools.html-format.results.skippedScriptBlocks'), format: (v) => String(v ?? 0), level: 'muted' },
      { key: 'skippedStyleBlocks', label: t('tools.html-format.results.skippedStyleBlocks'), format: (v) => String(v ?? 0), level: 'muted' },
      { key: 'skippedComments', label: t('tools.html-format.results.skippedComments'), format: (v) => String(v ?? 0), level: 'muted' },
    )
  }

  return buildSummary(source, fields, { yes: t('common.states.yes'), no: t('common.states.no') })
})

/** 跳过计数的一句话小结。 */
const skippedSummary = computed(() =>
  t('tools.html-format.results.skippedSummary', {
    script: String(data.value?.skippedScriptBlocks ?? 0),
    style: String(data.value?.skippedStyleBlocks ?? 0),
    comment: String(data.value?.skippedComments ?? 0),
  }),
)

/** 结果页签：摘要 / 产物。 */
const views = computed<ResultView[]>(() => [
  { id: 'summary' },
  { id: 'output' },
])

/** 当前页签；默认停在「摘要」。 */
const activeView = ref('summary')
const running = computed(() => state.value === 'loading')

/** 常用缩进宽度。 */
const INDENT_OPTIONS = [2, 4, 8] as const

const faq = computed<FaqItem[]>(() => tm('tools.html-format.faq') as FaqItem[])

/** 运行当前输入。 */
function run(): void {
  // 空白输入不发请求：按钮、快捷键与自动运行都走这里，统一在前端拦下。
  if (input.value.trim() === '') {
    return
  }
  void execute({
    input: { data: input.value },
    action: action.value,
    indent: indent.value,
    removeComments: removeComments.value,
    includeLinks: includeLinks.value,
    blockSeparator: blockSeparator.value,
    preservePre: preservePre.value,
  })
}

/** 输入变化后自动运行（catalog 的 autoRun 为 true 时生效）。 */
useAutoRun({
  slug: 'html-format',
  run,
  watch: [input, action, indent, removeComments, includeLinks, blockSeparator, preservePre],
  enabled: () => input.value.trim() !== '',
})

/** 重置表单与结果。 */
function reset(): void {
  input.value = ''
  action.value = 'format'
  indent.value = 2
  removeComments.value = false
  includeLinks.value = false
  blockSeparator.value = 'blankLine'
  preservePre.value = false
  resetRun()
}

/** 填入指定示例。 */
function fillExample(index: number): void {
  const example = EXAMPLES[index]
  if (!example) {
    return
  }
  input.value = example.input
  action.value = example.action
  indent.value = example.indent
  removeComments.value = example.removeComments
  includeLinks.value = example.includeLinks ?? false
  blockSeparator.value = example.blockSeparator ?? 'blankLine'
  preservePre.value = example.preservePre ?? false
  resetRun()
}
</script>

<template>
  <ToolPageLayout
    slug="html-format"
    wide
  >
    <template #panel>
      <ToolPanel>
        <template #input>
          <label class="field">
            <span class="field__label">{{ t('tools.html-format.fields.input') }}</span>
            <CodeEditor
              v-model="input"
              :label="t('tools.html-format.fields.input')"
              :max-rows="24"
              @run="run"
            />
          </label>

          <p class="field__hint">
            {{ t('tools.html-format.hints.input') }}
          </p>
        </template>

        <template #options>
          <div class="field-row">
            <label class="field">
              <span class="field__label">{{ t('tools.html-format.fields.action') }}</span>
              <ElSelect
                v-model="action"
                class="field__select"
                :aria-label="t('tools.html-format.fields.action')"
              >
                <ElOption
                  :label="t('tools.html-format.options.action.format')"
                  value="format"
                />
                <ElOption
                  :label="t('tools.html-format.options.action.minify')"
                  value="minify"
                />
                <ElOption
                  :label="t('tools.html-format.options.action.validate')"
                  value="validate"
                />
                <ElOption
                  :label="t('tools.html-format.options.action.extract')"
                  value="extract"
                />
              </ElSelect>
            </label>

            <label class="field">
              <span class="field__label">{{ t('tools.html-format.fields.indent') }}</span>
              <ElSelect
                v-model="indent"
                class="field__select"
                :aria-label="t('tools.html-format.fields.indent')"
              >
                <ElOption
                  v-for="size in INDENT_OPTIONS"
                  :key="size"
                  :label="String(size)"
                  :value="size"
                />
              </ElSelect>
            </label>
          </div>

          <ElCheckbox
            v-model="removeComments"
            class="field__checkbox"
          >
            {{ t('tools.html-format.fields.removeComments') }}
          </ElCheckbox>
          <p class="field__hint">
            {{ t('tools.html-format.hints.removeComments') }}
          </p>

          <template v-if="isExtract">
            <p class="field__hint">
              {{ t('tools.html-format.hints.extract') }}
            </p>

            <label class="field">
              <span class="field__label">{{ t('tools.html-format.fields.blockSeparator') }}</span>
              <ElSelect
                v-model="blockSeparator"
                class="field__select"
                :aria-label="t('tools.html-format.fields.blockSeparator')"
              >
                <ElOption
                  :label="t('tools.html-format.options.blockSeparator.blankLine')"
                  value="blankLine"
                />
                <ElOption
                  :label="t('tools.html-format.options.blockSeparator.newline')"
                  value="newline"
                />
                <ElOption
                  :label="t('tools.html-format.options.blockSeparator.space')"
                  value="space"
                />
              </ElSelect>
            </label>
            <p class="field__hint">
              {{ t('tools.html-format.hints.blockSeparator') }}
            </p>

            <ElCheckbox
              v-model="includeLinks"
              class="field__checkbox"
            >
              {{ t('tools.html-format.fields.includeLinks') }}
            </ElCheckbox>
            <p class="field__hint">
              {{ t('tools.html-format.hints.includeLinks') }}
            </p>

            <ElCheckbox
              v-model="preservePre"
              class="field__checkbox"
            >
              {{ t('tools.html-format.fields.preservePre') }}
            </ElCheckbox>
            <p class="field__hint">
              {{ t('tools.html-format.hints.preservePre') }}
            </p>
          </template>
        </template>

        <template #footer>
          <RunBar
            :running="running"
            :disabled="input.trim() === ''"
            :examples="EXAMPLES"
            :slug="'html-format'"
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
        :title="resultTitle"
        :use-as-input="useAsInput"
        :copyable="false"
        @retry="run"
      >
        <template #view="{ viewId }">
          <template v-if="viewId === 'summary' && data">
            <StatGrid :items="stats" />
            <p
              v-if="isExtract"
              class="field__hint"
            >
              {{ skippedSummary }}
            </p>
          </template>

          <ProductText
            v-else-if="viewId === 'output' && data"
            :label="resultLabel"
            :content="resultText"
          />
        </template>
      </ResultPanel>
    </template>

    <template #usage>
      <p class="prose">
        {{ t('tools.html-format.hints.output') }}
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
