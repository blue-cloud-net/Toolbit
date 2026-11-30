<script setup lang="ts">
/**
 * JSON 格式化 工具页。
 *
 * 输入只存在于组件局部状态；离开页面即丢弃，**不写**任何浏览器存储。
 */
import { ElCheckbox } from 'element-plus/es/components/checkbox/index'
import 'element-plus/es/components/checkbox/style/css'
import { ElInput } from 'element-plus/es/components/input/index'
import 'element-plus/es/components/input/style/css'
import { ElOption, ElSelect } from 'element-plus/es/components/select/index'
import 'element-plus/es/components/select/style/css'
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'

import CodeEditor from '@/components/tool/CodeEditor.vue'
import DataTable, {
  type DataTableColumn,
  type DataTableRow,
} from '@/components/tool/DataTable.vue'
import JsonViewer, { type JsonNode } from '@/components/tool/JsonViewer.vue'
import ResultPanel, { type ResultView } from '@/components/tool/ResultPanel.vue'
import RunBar from '@/components/tool/RunBar.vue'
import StatGrid from '@/components/tool/StatGrid.vue'
import ToolPageLayout from '@/components/tool/ToolPageLayout.vue'
import ToolPanel from '@/components/tool/ToolPanel.vue'
import { buildSummary, type SummaryField } from '@/components/tool/summary'
import { useAutoRun } from '@/composables/useAutoRun'
import { useCopy } from '@/composables/useCopy'
import { useToolRun } from '@/composables/useToolRun'
import { useValidation } from '@/composables/useValidation'
import { EXAMPLES } from '@/tools/formatting/json-format/example'
import { validateJsonPath, type JsonPathReason } from '@/tools/formatting/json-format/jsonPath'

/** 命中的一个节点。 */
interface JsonPathMatch {
  path: string
  value: string
}

/** 后端 json-format 工具的响应。 */
interface JsonFormatResult {
  output: string
  valid: boolean
  found?: boolean
  nodeType?: string
  value?: string
  matches?: JsonPathMatch[]
  error?: SyntaxErrorInfo
}

/** 语法错误的位置与原因。 */
interface SyntaxErrorInfo {
  line: number
  column: number
  offset?: number
  message: string
}

/** 常见问题条目。 */
interface FaqItem {
  q: string
  a: string
}

type Action = 'format' | 'minify' | 'validate' | 'query'

const { t, tm } = useI18n()

const input = ref('')
const action = ref<Action>('format')
const path = ref('$')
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

/** 输入框组件：用于把焦点送回出错位置。 */
const editorRef = ref<InstanceType<typeof CodeEditor> | null>(null)

/** 是否处于查询模式。 */
const isQueryMode = computed(() => action.value === 'query')

/** 路径预检（仅查询模式且已填写时）。 */
const pathCheck = computed(() => {
  if (!isQueryMode.value) {
    return { ok: true }
  }
  return validateJsonPath(path.value)
})

/** 一条路径错误原因的文案。 */
const PATH_ERROR_KEYS: Record<JsonPathReason, string> = {
  empty: 'tools.json-format.hints.pathErrors.empty',
  prefix: 'tools.json-format.hints.pathErrors.prefix',
  recursive: 'tools.json-format.hints.pathErrors.recursive',
  wildcardMember: 'tools.json-format.hints.pathErrors.wildcardMember',
  filterOrScript: 'tools.json-format.hints.pathErrors.filterOrScript',
  bracket: 'tools.json-format.hints.pathErrors.bracket',
  segment: 'tools.json-format.hints.pathErrors.segment',
}

/** 路径输入框下方的提示：预检不通过时给原因，否则给用法说明。 */
const pathHint = computed(() => {
  if (!isQueryMode.value) {
    return ''
  }
  const check = pathCheck.value
  if (!check.ok) {
    return t(PATH_ERROR_KEYS[check.reason ?? 'segment'])
  }
  return t('tools.json-format.hints.path')
})

/** 结果文本：查询模式下按命中结果逐行展示「路径 = 值」。 */
const resultText = computed(() => {
  if (!isQueryMode.value) {
    return data.value?.output ?? ''
  }
  if (!data.value?.found) {
    return ''
  }
  const matches = data.value.matches ?? []
  if (matches.length > 0) {
    return matches.map((match) => `${match.path} = ${match.value}`).join('\n')
  }
  return data.value.value ?? ''
})

/** 查询模式下的附加摘要字段。 */
const queryFields = computed<SummaryField[]>(() => {
  if (!isQueryMode.value) {
    return []
  }
  return [
    {
      key: 'found',
      label: t('tools.json-format.results.found'),
      format: (value) =>
        value ? t('tools.json-format.results.hit') : t('tools.json-format.results.notFound'),
      booleanLevel: { true: 'success', false: 'warning' },
    },
    { key: 'nodeType', label: t('tools.json-format.results.nodeType') },
    {
      key: 'matches',
      label: t('tools.json-format.results.matches'),
      format: (value) => (Array.isArray(value) ? String(value.length) : ''),
    },
  ]
})

/** 摘要卡片：合法性、命中信息、错误位置与原因。 */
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
      ...queryFields.value,
      {
        key: 'error',
        label: t('tools.json-format.results.position'),
        format: (v) => {
          const p = v as { line?: number; column?: number } | null
          return p && p.line !== undefined ? `${p.line}:${p.column}` : ''
        },
      },
      { key: 'error.message', label: t('tools.json-format.results.reason'), wide: true },
    ],
    { yes: t('common.states.yes'), no: t('common.states.no') },
  ),
)
const running = computed(() => state.value === 'loading')

/** 通配命中的表格列。 */
const matchColumns = computed<DataTableColumn[]>(() => [
  { key: 'path', label: t('tools.json-format.results.path'), mono: true },
  { key: 'value', label: t('tools.json-format.results.value'), mono: true },
])

/** 通配命中的表格行。 */
const matchRows = computed<DataTableRow[]>(() =>
  (data.value?.matches ?? []).map((match, index) => ({
    key: String(index),
    cells: { path: match.path, value: match.value },
  })),
)

/** 结果视图页签。 */
const resultViews = computed<ResultView[]>(() => {
  const views: ResultView[] = [{ id: 'text', label: t('tools.common.result.viewText') }]
  if (jsonNodes.value.length > 0) {
    views.push({ id: 'tree', label: t('tools.common.result.viewTree') })
  }
  if (matchRows.value.length > 0) {
    views.push({ id: 'matches', label: t('tools.json-format.results.matches') })
  }
  return views
})

/** 当前选中的视图。 */
const activeView = ref('text')

/** 结构化 JSON 节点；解析失败时为空。 */
const jsonNodes = computed<JsonNode[]>(() => {
  let text: string | undefined
  if (isQueryMode.value) {
    if (!data.value?.found || (data.value.matches?.length ?? 0) > 0) {
      return []
    }
    text = data.value.value
  } else {
    text = data.value?.output
  }
  if (text === undefined || text === '') {
    return []
  }
  try {
    return [{ key: 'root', value: JSON.parse(text) as unknown }]
  } catch {
    return []
  }
})

/** 下载文件名与 MIME：查询结果是文本，其余是 JSON。 */
const downloadFileName = computed(() => (isQueryMode.value ? 'result.txt' : 'result.json'))
const downloadMime = computed(() =>
  isQueryMode.value ? 'text/plain;charset=utf-8' : 'application/json;charset=utf-8',
)

/** 通配命中出现时切到表格视图（只从文本视图切走，不覆盖用户选择）。 */
watch(
  () => matchRows.value.length,
  (count) => {
    if (count > 0 && activeView.value === 'text') {
      activeView.value = 'matches'
    }
  },
)

/** 常用缩进宽度。 */
const INDENT_OPTIONS = [2, 4, 8] as const

const faq = computed<FaqItem[]>(() => tm('tools.json-format.faq') as FaqItem[])

/**
 * 必填项是否齐备。
 *
 * JSON 文本必填；查询模式还要一条非空路径。
 * 路径输入框上挂着 `@keydown.enter` 直接调 `run()`，
 * 绕得过运行按钮的禁用态，所以这里必须独立判断。
 */
const canRun = computed(
  () => input.value.trim() !== '' && (!isQueryMode.value || path.value.trim() !== ''),
)

/** 运行当前输入。 */
function run(): void {
  // 空白输入不发请求：按钮、快捷键与自动运行都走这里，统一在前端拦下。
  if (!canRun.value) {
    return
  }
  void execute({
    input: { data: input.value },
    action: action.value,
    path: isQueryMode.value ? path.value : '',
    indent: indent.value,
    sortKeys: sortKeys.value,
    escapeUnicode: escapeUnicode.value,
    dialect: dialect.value,
  })
}

/** 输入即时校验：纯前端语法检查，不发请求、不写存储。 */
const { validation } = useValidation(input, { format: 'json' })

/** 输入变化后自动运行（catalog 的 autoRun 为 true 时生效）。 */
useAutoRun({
  slug: 'json-format',
  run,
  watch: [input, action, path, indent, sortKeys, escapeUnicode, dialect],
  enabled: () => canRun.value,
})

/** 复制能力：树节点的「复制路径 / 复制值」。 */
const { copy } = useCopy()

/**
 * 复制节点路径。
 *
 * 复制后顺手填入路径并切到查询模式：树上看到的路径可以立刻粘回查询框，
 * 这正是「先浏览、再精确定位」的衔接点。
 */
function onCopyPath(value: string): void {
  void copy(value)
  path.value = value
  action.value = 'query'
}

/** 复制节点值。 */
function onCopyValue(_path: string, value: string): void {
  void copy(value)
}

/** 把焦点移回输入框的出错位置，并选中一个字符。 */
function focusError(): void {
  const err = data.value?.error
  if (!err || err.line < 1 || err.column < 1) {
    return
  }
  editorRef.value?.focusPosition(err.line, err.column, 1)
}

/**
 * 上一次已定位过的错误，用于「同一个错误只抢一次焦点」。
 *
 * 自动运行会在停笔后触发：若每次运行都把光标拽回错误处，
 * 用户就没法继续编辑。因此只在**错误内容变化**时定位一次。
 */
const locatedError = ref('')

/**
 * 出错位置出现时自动定位。
 *
 * 位置取自后端返回的 `line` / `column`（均从 1 起算、按字符计），
 * 与编辑器的光标口径一致；选中一个字符，让错误点一眼可见。
 */
watch(
  () => data.value?.error,
  (err) => {
    if (!err || err.line < 1 || err.column < 1) {
      locatedError.value = ''
      return
    }
    const key = `${err.line}:${err.column}:${err.message}`
    if (key === locatedError.value) {
      return
    }
    locatedError.value = key
    editorRef.value?.focusPosition(err.line, err.column, 1)
  },
)

/** 重置表单与结果。 */
function reset(): void {
  input.value = ''
  action.value = 'format'
  path.value = '$'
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
  path.value = example.path ?? '$'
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
              ref="editorRef"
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
                <ElOption
                  :label="t('tools.json-format.options.action.query')"
                  value="query"
                />
              </ElSelect>
            </label>

            <label
              v-if="!isQueryMode"
              class="field"
            >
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

          <template v-if="isQueryMode">
            <label class="field">
              <span class="field__label">{{ t('tools.json-format.fields.path') }}</span>
              <ElInput
                v-model="path"
                class="field__input tb-mono"
                spellcheck="false"
                autocomplete="off"
                placeholder="$.store.book[0].title"
                :aria-label="t('tools.json-format.fields.path')"
                @keydown.enter.prevent="run"
              />
            </label>
            <p
              class="field__hint"
              :class="{ 'field__error': !pathCheck.ok }"
            >
              {{ pathHint }}
            </p>
          </template>

          <template v-if="!isQueryMode">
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
        </template>

        <template #footer>
          <RunBar
            :running="running"
            :disabled="!canRun"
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
        :download-filename="downloadFileName"
        :download-mime="downloadMime"
        @retry="run"
      >
        <template #view="{ viewId }">
          <DataTable
            v-if="viewId === 'matches' && matchRows.length > 0"
            :columns="matchColumns"
            :rows="matchRows"
            :copy-columns="['path', 'value']"
          />
          <JsonViewer
            v-else-if="viewId === 'tree' && jsonNodes.length > 0"
            :nodes="jsonNodes"
            @copy-path="onCopyPath"
            @copy-value="onCopyValue"
          />
          <pre
            v-else-if="resultText !== ''"
            class="output"
          ><code>{{ resultText }}</code></pre>
          <p
            v-else
            class="output-empty"
          >
            {{ isQueryMode ? t('tools.json-format.results.notFound') : t('tools.common.result.emptyOutput') }}
          </p>
        </template>
        <template
          v-if="data"
          #extra
        >
          <StatGrid :items="stats" />
          <p
            v-if="data.error"
            class="locate"
          >
            <button
              type="button"
              class="locate__btn"
              @click="focusError"
            >
              {{ t('tools.json-format.results.locate') }}
            </button>
          </p>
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
.output {
  margin: 0;
  padding: var(--tb-space-3);
  overflow-x: auto;
  font-family: var(--tb-font-mono);
  font-size: var(--tb-font-sm);
  line-height: 1.6;
  color: var(--tb-text);
  white-space: pre-wrap;
  word-break: break-all;
  background: var(--tb-bg-sunken);
  border-radius: var(--tb-radius-control);
}

.output-empty {
  margin: 0;
  padding: var(--tb-space-6) 0;
  font-size: var(--tb-font-sm);
  color: var(--tb-text-tertiary);
  text-align: center;
}

.locate {
  margin: var(--tb-space-2) 0 0;
}

.locate__btn {
  padding: var(--tb-space-1) var(--tb-space-2);
  font: inherit;
  font-size: var(--tb-font-sm);
  color: var(--tb-text-secondary);
  cursor: pointer;
  background: var(--tb-bg-elevated);
  border: 1px solid var(--tb-border);
  border-radius: var(--tb-radius-control);
}

.locate__btn:hover {
  color: var(--tb-text);
  border-color: var(--tb-primary);
}

.locate__btn:focus-visible {
  outline: 2px solid var(--tb-primary);
  outline-offset: 2px;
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
