<script setup lang="ts">
/**
 * XML 格式化 工具页。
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
import { EXAMPLES } from '@/tools/formatting/xml-format/example'

/** 后端 xml-format 工具的响应。 */
interface XmlFormatResult {
  output: string
  valid: boolean
  error?: SyntaxErrorInfo
  /** 提取出的纯文本；extract 动作才有。 */
  text?: string
  /** 跳过的处理指令数量。 */
  skippedProcessingInstructions?: number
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

const { t, tm } = useI18n()

const input = ref('')
const action = ref<Action>('format')
const indent = ref(2)
const keepComments = ref(false)
const includeAttributes = ref(false)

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
} = useToolRun<XmlFormatResult>({
  slug: 'xml-format',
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
  isExtract.value ? t('tools.xml-format.results.text') : t('tools.xml-format.results.output'),
)

/** 结果正文的标签。 */
const resultLabel = computed(() =>
  isExtract.value ? t('tools.xml-format.views.text') : t('tools.xml-format.views.output'),
)

/** 把后端给出的稳定原因映射为本地化文案。 */
function localizeReason(value: unknown): string {
  const message = typeof value === 'string' ? value : ''
  if (message === 'DOCTYPE is not supported') {
    return t('tools.xml-format.results.doctypeNotSupported')
  }
  return message
}

/** 摘要卡片：合法性 / 错误位置 / 错误原因，提取时再加上跳过计数。 */
const stats = computed(() => {
  const source = data.value as unknown as Record<string, unknown> | null
  const fields: SummaryField[] = [
    { key: 'valid', label: t('tools.xml-format.results.validity'), format: (v) => (v ? t('tools.xml-format.results.valid') : t('tools.xml-format.results.invalid')), booleanLevel: { true: 'success', false: 'danger' } },
    { key: 'error', label: t('tools.xml-format.results.position'), format: (v) => { const p = v as { line?: number; column?: number } | null; return p && p.line !== undefined ? String(p.line) + ':' + String(p.column) : '' } },
    { key: 'error.message', label: t('tools.xml-format.results.reason'), format: (v) => localizeReason(v), wide: true },
  ]

  if (isExtract.value) {
    fields.push(
      { key: 'skippedProcessingInstructions', label: t('tools.xml-format.results.skippedProcessingInstructions'), format: (v) => String(v ?? 0), level: 'muted' },
      { key: 'skippedComments', label: t('tools.xml-format.results.skippedComments'), format: (v) => String(v ?? 0), level: 'muted' },
    )
  }

  return buildSummary(source, fields, { yes: t('common.states.yes'), no: t('common.states.no') })
})

/** 跳过计数的一句话小结。 */
const skippedSummary = computed(() =>
  t('tools.xml-format.results.skippedSummary', {
    pi: String(data.value?.skippedProcessingInstructions ?? 0),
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

const faq = computed<FaqItem[]>(() => tm('tools.xml-format.faq') as FaqItem[])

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
    keepComments: keepComments.value,
    includeAttributes: includeAttributes.value,
  })
}

/** 输入变化后自动运行（catalog 的 autoRun 为 true 时生效）。 */
useAutoRun({
  slug: 'xml-format',
  run,
  watch: [input, action, indent, keepComments, includeAttributes],
  enabled: () => input.value.trim() !== '',
})

/** 重置表单与结果。 */
function reset(): void {
  input.value = ''
  action.value = 'format'
  indent.value = 2
  keepComments.value = false
  includeAttributes.value = false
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
  keepComments.value = example.keepComments
  includeAttributes.value = example.includeAttributes ?? false
  resetRun()
}
</script>

<template>
  <ToolPageLayout
    slug="xml-format"
    wide
  >
    <template #panel>
      <ToolPanel>
        <template #input>
          <label class="field">
            <span class="field__label">{{ t('tools.xml-format.fields.input') }}</span>
            <CodeEditor
              v-model="input"
              :label="t('tools.xml-format.fields.input')"
              :max-rows="24"
              @run="run"
            />
          </label>

          <p class="field__hint">
            {{ t('tools.xml-format.hints.input') }}
          </p>
        </template>

        <template #options>
          <div class="field-row">
            <label class="field">
              <span class="field__label">{{ t('tools.xml-format.fields.action') }}</span>
              <ElSelect
                v-model="action"
                class="field__select"
                :aria-label="t('tools.xml-format.fields.action')"
              >
                <ElOption
                  :label="t('tools.xml-format.options.action.format')"
                  value="format"
                />
                <ElOption
                  :label="t('tools.xml-format.options.action.minify')"
                  value="minify"
                />
                <ElOption
                  :label="t('tools.xml-format.options.action.validate')"
                  value="validate"
                />
                <ElOption
                  :label="t('tools.xml-format.options.action.extract')"
                  value="extract"
                />
              </ElSelect>
            </label>

            <label class="field">
              <span class="field__label">{{ t('tools.xml-format.fields.indent') }}</span>
              <ElSelect
                v-model="indent"
                class="field__select"
                :aria-label="t('tools.xml-format.fields.indent')"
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
            v-model="keepComments"
            class="field__checkbox"
          >
            {{ t('tools.xml-format.fields.keepComments') }}
          </ElCheckbox>
          <p class="field__hint">
            {{ t('tools.xml-format.hints.keepComments') }}
          </p>

          <template v-if="isExtract">
            <p class="field__hint">
              {{ t('tools.xml-format.hints.extract') }}
            </p>

            <ElCheckbox
              v-model="includeAttributes"
              class="field__checkbox"
            >
              {{ t('tools.xml-format.fields.includeAttributes') }}
            </ElCheckbox>
            <p class="field__hint">
              {{ t('tools.xml-format.hints.includeAttributes') }}
            </p>
          </template>
        </template>

        <template #footer>
          <RunBar
            :running="running"
            :disabled="input.trim() === ''"
            :examples="EXAMPLES"
            :slug="'xml-format'"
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
        {{ t('tools.xml-format.hints.output') }}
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
