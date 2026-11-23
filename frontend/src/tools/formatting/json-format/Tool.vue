<script setup lang="ts">
/**
 * JSON 格式化 工具页。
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
import JsonViewer, { type JsonNode } from '@/components/tool/JsonViewer.vue'
import ResultPanel, { type ResultView } from '@/components/tool/ResultPanel.vue'
import RunBar from '@/components/tool/RunBar.vue'
import StatGrid from '@/components/tool/StatGrid.vue'
import ToolPageLayout from '@/components/tool/ToolPageLayout.vue'
import ToolPanel from '@/components/tool/ToolPanel.vue'
import { buildSummary } from '@/components/tool/summary'
import { useAutoRun } from '@/composables/useAutoRun'
import { useToolRun } from '@/composables/useToolRun'
import { useValidation } from '@/composables/useValidation'
import { EXAMPLES } from '@/tools/formatting/json-format/example'

/** 后端 json-format 工具的响应。 */
interface JsonFormatResult {
  output: string
  valid: boolean
  error?: SyntaxErrorInfo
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
const sortKeys = ref(false)
const escapeUnicode = ref(false)
const dialect = ref<'json' | 'jsonc'>('json')

const {
  state,
  data,
  meta,
  error,
  run: execute,
  reset: resetRun,
  bindInput,
  useAsInput,
} = useToolRun<JsonFormatResult>({
  slug: 'json-format',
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
        label: t('tools.json-format.results.validity'),
        format: (v) => (v ? t('tools.json-format.results.valid') : t('tools.json-format.results.invalid')),
        booleanLevel: { true: 'success', false: 'danger' },
      },
      {
        key: 'error',
        label: t('tools.json-format.results.position'),
        format: (v) => {
          const p = v as { line?: number; column?: number } | null
          return p && p.line !== undefined ? `${p.line}:${p.column}` : ''
        },
      },
      { key: 'error.message', label: t('tools.json-format.results.reason') },
    ],
    { yes: t('common.states.yes'), no: t('common.states.no') },
  ),
)
const running = computed(() => state.value === 'loading')

/** 结果视图页签。 */
const resultViews = computed<ResultView[]>(() => {
  const views: ResultView[] = [{ id: 'text', label: t('tools.common.result.viewText') }]
  if (jsonNodes.value.length > 0) {
    views.push({ id: 'tree', label: t('tools.common.result.viewTree') })
  }
  return views
})

/** 当前选中的视图。 */
const activeView = ref('text')

/** 结构化 JSON 节点；解析失败时为空。 */
const jsonNodes = computed<JsonNode[]>(() => {
  const output = data.value?.output
  if (!output) {
    return []
  }
  try {
    const parsed: unknown = JSON.parse(output)
    if (parsed !== null && typeof parsed === 'object') {
      return [{ key: 'root', value: parsed }]
    }
    return [{ key: 'root', value: parsed }]
  } catch {
    return []
  }
})

/** 常用缩进宽度。 */
const INDENT_OPTIONS = [2, 4, 8] as const

const faq = computed<FaqItem[]>(() => tm('tools.json-format.faq') as FaqItem[])

/** 运行当前输入。 */
function run(): void {
  void execute({
    input: { data: input.value },
    action: action.value,
    indent: indent.value,
    sortKeys: sortKeys.value,
    escapeUnicode: escapeUnicode.value,
    dialect: dialect.value,
  })
}

/** 输入变化后自动运行（catalog 的 autoRun 为 true 时生效）。 */
/** 输入即时校验：纯前端语法检查，不发请求、不写存储。 */
const { validation } = useValidation(input, { format: 'json' })

useAutoRun({
  slug: 'json-format',
  run,
  watch: [input, action, indent, sortKeys, escapeUnicode, dialect],
  enabled: () => input.value !== '',
})

/** 重置表单与结果。 */
function reset(): void {
  input.value = ''
  action.value = 'format'
  indent.value = 2
  sortKeys.value = false
  escapeUnicode.value = false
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
  sortKeys.value = example.sortKeys
  escapeUnicode.value = example.escapeUnicode
  resetRun()
}
</script>

<template>
  <ToolPageLayout
    slug="json-format"
    wide
  >
    <template #panel>
      <ToolPanel>
        <template #input>
          <label class="field">
            <span class="field__label">{{ t('tools.json-format.fields.input') }}</span>
            <CodeEditor
              v-model="input"
              :label="t('tools.json-format.fields.input')"
              :max-rows="24"
              :validation="validation"
              @run="run"
            />
          </label>

          <p class="field__hint">
            {{ t('tools.json-format.hints.input') }}
          </p>
        </template>

        <template #options>
          <div class="field-row">
            <label class="field">
              <span class="field__label">{{ t('tools.json-format.fields.action') }}</span>
              <ElSelect
                v-model="action"
                class="field__select"
                :aria-label="t('tools.json-format.fields.action')"
              >
                <ElOption
                  :label="t('tools.json-format.options.action.format')"
                  value="format"
                />
                <ElOption
                  :label="t('tools.json-format.options.action.minify')"
                  value="minify"
                />
                <ElOption
                  :label="t('tools.json-format.options.action.validate')"
                  value="validate"
                />
              </ElSelect>
            </label>

            <label class="field">
              <span class="field__label">{{ t('tools.json-format.fields.indent') }}</span>
              <ElSelect
                v-model="indent"
                class="field__select"
                :aria-label="t('tools.json-format.fields.indent')"
              >
                <ElOption
                  v-for="size in INDENT_OPTIONS"
                  :key="size"
                  :label="String(size)"
                  :value="size"
                />
              </ElSelect>
            </label>

            <label class="field">
              <span class="field__label">{{ t('tools.json-format.fields.dialect') }}</span>
              <ElSelect
                v-model="dialect"
                class="field__select"
                :aria-label="t('tools.json-format.fields.dialect')"
              >
                <ElOption
                  :label="t('tools.json-format.options.dialect.json')"
                  value="json"
                />
                <ElOption
                  :label="t('tools.json-format.options.dialect.jsonc')"
                  value="jsonc"
                />
              </ElSelect>
            </label>
          </div>

          <ElCheckbox
            v-model="sortKeys"
            class="field__checkbox"
          >
            {{ t('tools.json-format.fields.sortKeys') }}
          </ElCheckbox>
          <p class="field__hint">
            {{ t('tools.json-format.hints.sortKeys') }}
          </p>

          <ElCheckbox
            v-model="escapeUnicode"
            class="field__checkbox"
          >
            {{ t('tools.json-format.fields.escapeUnicode') }}
          </ElCheckbox>
          <p class="field__hint">
            {{ t('tools.json-format.hints.escapeUnicode') }}
          </p>
        </template>

        <template #footer>
          <RunBar
            :running="running"
            :examples="EXAMPLES"
            :slug="'json-format'"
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
        :title="t('tools.json-format.results.output')"
        :use-as-input="useAsInput"
        :views="resultViews"
        download-filename="result.json"
        download-mime="application/json;charset=utf-8"
        @retry="run"
      >
        <template #view="{ viewId }">
          <JsonViewer
            v-if="viewId === 'tree' && jsonNodes.length > 0"
            :nodes="jsonNodes"
          />
          <pre
            v-else-if="resultText !== ''"
            class="result__output"
          ><code>{{ resultText }}</code></pre>
          <p
            v-else
            class="result__placeholder"
          >
            {{ t('tools.common.result.emptyOutput') }}
          </p>
        </template>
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
        {{ t('tools.json-format.hints.output') }}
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
.detail {
  display: flex;
  flex-direction: column;
  gap: var(--tb-space-1);
  margin: var(--tb-space-3) 0 0;
}

.detail__row {
  display: flex;
  gap: var(--tb-space-2);
  font-size: var(--tb-font-sm);
}

.detail__row dt {
  min-width: 96px;
  color: var(--tb-text-tertiary);
}

.detail__row dd {
  margin: 0;
  word-break: break-all;
}

.detail__ok {
  color: var(--tb-success);
}

.detail__bad {
  color: var(--tb-danger);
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
