<script setup lang="ts">
/**
 * CSS 格式化 工具页。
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
import { buildSummary } from '@/components/tool/summary'
import { useAutoRun } from '@/composables/useAutoRun'
import { useToolRun } from '@/composables/useToolRun'
import { EXAMPLES } from '@/tools/formatting/css-format/example'

/** 后端 css-format 工具的响应。 */
interface CSSFormatResult {
  output: string
  valid: boolean
  error?: SyntaxErrorInfo
  commentsLost?: boolean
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

type Action = 'format' | 'minify' | 'validate'

const { t, tm } = useI18n()

const input = ref('')
const action = ref<Action>('format')
const indent = ref(2)
const keepComments = ref(true)

const {
  state,
  data,
  meta,
  error,
  run: execute,
  reset: resetRun,
  bindInput,
  useAsInput,
} = useToolRun<CSSFormatResult>({
  slug: 'css-format',
})

/** 结果区的「作为新输入」：把结果回填到主输入框（仅内存，不写存储）。 */
bindInput((text) => {
  input.value = text
})

const resultText = computed(() => data.value?.output ?? '')

/** 摘要卡片：合法性、错误位置与原因。 */
const stats = computed(() =>
  buildSummary(
    data.value as unknown as Record<string, unknown> | null,
    [
      {
        key: 'valid',
        label: t('tools.css-format.results.validity'),
        format: (v) => (v ? t('tools.css-format.results.valid') : t('tools.css-format.results.invalid')),
        booleanLevel: { true: 'success', false: 'danger' },
      },
      {
        key: 'error',
        label: t('tools.css-format.results.position'),
        format: (v) => {
          const p = v as { line?: number; column?: number } | null
          return p && p.line !== undefined ? `${p.line}:${p.column}` : ''
        },
      },
      { key: 'error.message', label: t('tools.css-format.results.reason') },
      {
        key: 'commentsLost',
        label: t('tools.css-format.results.commentsLost'),
        format: (v) => (v ? t('common.states.yes') : t('common.states.no')),
        booleanLevel: { true: 'warning', false: 'muted' },
      },
    ],
    { yes: t('common.states.yes'), no: t('common.states.no') },
  ),
)
const running = computed(() => state.value === 'loading')

/** 结果视图页签。 */
const resultViews = computed<ResultView[]>(() => [{ id: 'text', label: t('tools.common.result.viewText') }])

/** 当前选中的视图。 */
const activeView = ref('text')

/** 常用缩进宽度。 */
const INDENT_OPTIONS = [2, 4, 8] as const

const faq = computed<FaqItem[]>(() => tm('tools.css-format.faq') as FaqItem[])

/** 运行当前输入。 */
function run(): void {
  void execute({
    input: { data: input.value },
    action: action.value,
    indent: indent.value,
    keepComments: keepComments.value,
  })
}

/** 输入变化后自动运行（catalog 的 autoRun 为 true 时生效）。 */
useAutoRun({
  slug: 'css-format',
  run,
  watch: [input, action, indent, keepComments],
  enabled: () => input.value !== '',
})

/** 重置表单与结果。 */
function reset(): void {
  input.value = ''
  action.value = 'format'
  indent.value = 2
  keepComments.value = true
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
  resetRun()
}
</script>

<template>
  <ToolPageLayout
    slug="css-format"
    wide
  >
    <template #panel>
      <ToolPanel>
        <template #input>
          <label class="field">
            <span class="field__label">{{ t('tools.css-format.fields.input') }}</span>
            <CodeEditor
              v-model="input"
              :label="t('tools.css-format.fields.input')"
              :max-rows="24"
              @run="run"
            />
          </label>

          <p class="field__hint">
            {{ t('tools.css-format.hints.input') }}
          </p>
        </template>

        <template #options>
          <div class="field-row">
            <label class="field">
              <span class="field__label">{{ t('tools.css-format.fields.action') }}</span>
              <ElSelect
                v-model="action"
                class="field__select"
                :aria-label="t('tools.css-format.fields.action')"
              >
                <ElOption
                  :label="t('tools.css-format.options.action.format')"
                  value="format"
                />
                <ElOption
                  :label="t('tools.css-format.options.action.minify')"
                  value="minify"
                />
                <ElOption
                  :label="t('tools.css-format.options.action.validate')"
                  value="validate"
                />
              </ElSelect>
            </label>

            <label class="field">
              <span class="field__label">{{ t('tools.css-format.fields.indent') }}</span>
              <ElSelect
                v-model="indent"
                class="field__select"
                :aria-label="t('tools.css-format.fields.indent')"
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
            {{ t('tools.css-format.fields.keepComments') }}
          </ElCheckbox>
          <p class="field__hint">
            {{ t('tools.css-format.hints.keepComments') }}
          </p>
        </template>
      </ToolPanel>
    </template>

    <template #runbar>
      <RunBar
        :running="running"
        :dirty="Boolean(input)"
        :error="error"
        :can-use-as-input="Boolean(resultText)"
        @run="run"
        @reset="reset"
        @use-as-input="useAsInput"
      >
        <template #examples>
          <button
            v-for="(example, index) in EXAMPLES"
            :key="example.label"
            type="button"
            class="example-chip"
            @click="fillExample(index)"
          >
            {{ example.label }}
          </button>
        </template>
      </RunBar>
    </template>

    <template #result>
      <ResultPanel
        v-model:active-view="activeView"
        :state="state"
        :text="resultText"
        :meta="meta"
        :error="error"
        :views="resultViews"
        :title="t('tools.css-format.results.output')"
        :use-as-input="useAsInput"
        @retry="run"
      >
        <template #view="{ viewId }">
          <template v-if="viewId === 'summary' && data">
            <StatGrid :items="stats" />
          </template>

          <ProductText
            v-else-if="viewId === 'text' && data"
            :label="t('tools.css-format.results.output')"
            :content="String(data.output ?? '')"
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

<style scoped>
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
