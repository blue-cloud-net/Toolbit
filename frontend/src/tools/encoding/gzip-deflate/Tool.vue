<script setup lang="ts">
/**
 * GZip / Deflate 压缩工具页。
 *
 * 输入只存在于组件局部状态；离开页面即丢弃，**不写**任何浏览器存储。
 */
import { ElInput } from 'element-plus/es/components/input/index'
import 'element-plus/es/components/input/style/css'
import { ElOption, ElSelect } from 'element-plus/es/components/select/index'
import 'element-plus/es/components/select/style/css'
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'

import EncodingSelect from '@/components/tool/EncodingSelect.vue'
import ProductText from '@/components/tool/ProductText.vue'
import ResultPanel, { type ResultView } from '@/components/tool/ResultPanel.vue'
import RunBar from '@/components/tool/RunBar.vue'
import StatGrid from '@/components/tool/StatGrid.vue'
import ToolPageLayout from '@/components/tool/ToolPageLayout.vue'
import ToolPanel from '@/components/tool/ToolPanel.vue'
import { buildSummary } from '@/components/tool/summary'
import { useToolRun } from '@/composables/useToolRun'
import { EXAMPLES } from '@/tools/encoding/gzip-deflate/example'

/** 后端 gzip-deflate 工具的响应。 */
interface GzipDeflateResult {
  output: string
  encoding: string
  ratio: number
}

/** 常见问题条目。 */
interface FaqItem {
  q: string
  a: string
}

type Operation = 'compress' | 'decompress'
type ContainerFormat = 'gzip' | 'deflate' | 'raw' | 'zstd' | 'brotli'
type TransferEncoding = 'utf8' | 'hex' | 'base64' | 'base64url'

const { t, tm } = useI18n()

const operation = ref<Operation>('compress')
const format = ref<ContainerFormat>('gzip')
const input = ref('')
const inputEncoding = ref<TransferEncoding>('utf8')
const level = ref(6)
const outputEncoding = ref<TransferEncoding>('base64')

const {
  state,
  data,
  meta,
  error,
  run: execute,
  reset: resetRun,
  bindInput,
  useAsInput,
} = useToolRun<GzipDeflateResult>({
  slug: 'gzip-deflate',
})

/** 结果区的「作为新输入」：把结果回填到主输入框（仅内存，不写存储）。 */
bindInput((text) => {
  input.value = text
})

const resultText = computed(() => data.value?.output ?? '')

/** 摘要卡片：2 项关键字段。 */
const stats = computed(() =>
  buildSummary(
    data.value as unknown as Record<string, unknown> | null,
    [
      { key: 'encoding', label: t('tools.gzip-deflate.results.encoding') },
      { key: 'ratio', label: t('tools.gzip-deflate.results.ratio'), format: () => ratioText.value },
    ],
    { yes: t('common.states.yes'), no: t('common.states.no') },
  ),
)

/** 结果页签：摘要 / 产物。 */
const views = computed<ResultView[]>(() => [
  { id: 'summary' },
  { id: 'output' },
])

/** 当前页签；默认停在「摘要」。 */
const activeView = ref('summary')
const running = computed(() => state.value === 'loading')

/** 可选的传输编码。 */
const TRANSFER_ENCODINGS: readonly TransferEncoding[] = ['utf8', 'hex', 'base64', 'base64url']

/** 压缩级别。 */
const LEVEL_OPTIONS = [0, 1, 2, 3, 4, 5, 6, 7, 8, 9] as const

/** zstd 的压缩级别区间（与 gzip 的 0–9 不是同一个刻度）。 */
const ZSTD_LEVEL_OPTIONS = [1, 3, 6, 9, 12, 15, 19, 22] as const

/** brotli 的压缩级别区间。 */
const BROTLI_LEVEL_OPTIONS = [0, 1, 4, 6, 8, 10, 11] as const

/** 当前格式可选的压缩级别。 */
const levelOptions = computed<readonly number[]>(() => {
  switch (format.value) {
    case 'zstd':
      return ZSTD_LEVEL_OPTIONS
    case 'brotli':
      return BROTLI_LEVEL_OPTIONS
    default:
      return LEVEL_OPTIONS
  }
})

/** 切换格式时把级别拉回该格式的合法区间。 */
watch(format, () => {
  const allowed = levelOptions.value
  if (!allowed.includes(level.value)) {
    level.value = allowed[0] ?? 0
  }
})

const faq = computed<FaqItem[]>(() => tm('tools.gzip-deflate.faq') as FaqItem[])

/** 压缩比；百分数。 */
const ratioText = computed(() => {
  const ratio = data.value?.ratio
  if (ratio === undefined) {
    return ''
  }
  return `${(ratio * 100).toFixed(1)}%`
})

/** 运行当前输入。 */
function run(): void {
  // 空白输入不发请求：按钮、快捷键与自动运行都走这里，统一在前端拦下。
  if (input.value.trim() === '') {
    return
  }
  void execute({
    operation: operation.value,
    format: format.value,
    input: { data: input.value, encoding: inputEncoding.value },
    level: level.value,
    outputEncoding: outputEncoding.value,
  })
}

/** 重置表单与结果。 */
function reset(): void {
  operation.value = 'compress'
  format.value = 'gzip'
  input.value = ''
  inputEncoding.value = 'utf8'
  level.value = 6
  outputEncoding.value = 'base64'
  resetRun()
}

/** 填入指定示例。 */
function fillExample(index: number): void {
  const example = EXAMPLES[index]
  if (!example) {
    return
  }
  operation.value = example.operation
  format.value = example.format
  input.value = example.input
  inputEncoding.value = example.inputEncoding
  level.value = example.level
  outputEncoding.value = example.outputEncoding
  resetRun()
}

/** Ctrl / ⌘ + Enter 触发运行。 */
function onKeydown(event: KeyboardEvent): void {
  if ((event.ctrlKey || event.metaKey) && event.key === 'Enter') {
    event.preventDefault()
    run()
  }
}
</script>

<template>
  <ToolPageLayout
    slug="gzip-deflate"
  >
    <template #panel>
      <ToolPanel>
        <template #input>
          <label class="field">
            <span class="field__label">{{ t('tools.gzip-deflate.fields.input') }}</span>
            <ElInput
              v-model="input"
              type="textarea"
              class="field__textarea tb-mono"
              :rows="6"
              spellcheck="false"
              :aria-label="t('tools.gzip-deflate.fields.input')"
              @keydown="(event) => onKeydown(event as KeyboardEvent)"
            />
          </label>

          <div class="field-row">
            <label class="field">
              <span class="field__label">{{ t('tools.gzip-deflate.fields.inputEncoding') }}</span>
              <EncodingSelect
                v-model="inputEncoding"
                :options="TRANSFER_ENCODINGS"
              />
            </label>
          </div>

          <p class="field__hint">
            {{ t('tools.gzip-deflate.hints.input') }}
          </p>
        </template>

        <template #options>
          <div class="field-row">
            <label class="field">
              <span class="field__label">{{ t('tools.gzip-deflate.fields.operation') }}</span>
              <ElSelect
                v-model="operation"
                class="field__select"
                :aria-label="t('tools.gzip-deflate.fields.operation')"
              >
                <ElOption
                  :label="t('tools.gzip-deflate.options.operation.compress')"
                  value="compress"
                />
                <ElOption
                  :label="t('tools.gzip-deflate.options.operation.decompress')"
                  value="decompress"
                />
              </ElSelect>
            </label>

            <label class="field">
              <span class="field__label">{{ t('tools.gzip-deflate.fields.format') }}</span>
              <ElSelect
                v-model="format"
                class="field__select"
                :aria-label="t('tools.gzip-deflate.fields.format')"
              >
                <ElOption
                  :label="t('tools.gzip-deflate.options.format.gzip')"
                  value="gzip"
                />
                <ElOption
                  :label="t('tools.gzip-deflate.options.format.deflate')"
                  value="deflate"
                />
                <ElOption
                  :label="t('tools.gzip-deflate.options.format.raw')"
                  value="raw"
                />
                <ElOption
                  :label="t('tools.gzip-deflate.options.format.zstd')"
                  value="zstd"
                />
                <ElOption
                  :label="t('tools.gzip-deflate.options.format.brotli')"
                  value="brotli"
                />
              </ElSelect>
            </label>

            <label
              v-if="operation === 'compress'"
              class="field"
            >
              <span class="field__label">{{ t('tools.gzip-deflate.fields.level') }}</span>
              <ElSelect
                v-model="level"
                class="field__select"
                :aria-label="t('tools.gzip-deflate.fields.level')"
              >
                <ElOption
                  v-for="item in levelOptions"
                  :key="item"
                  :label="String(item)"
                  :value="item"
                />
              </ElSelect>
            </label>

            <label class="field">
              <span class="field__label">{{ t('tools.gzip-deflate.fields.outputEncoding') }}</span>
              <EncodingSelect
                v-model="outputEncoding"
                :options="TRANSFER_ENCODINGS"
              />
            </label>
          </div>

          <p class="field__hint">
            {{ t('tools.gzip-deflate.hints.format') }}
          </p>
        </template>

        <template #footer>
          <RunBar
            :running="running"
            :disabled="input.trim() === ''"
            :examples="EXAMPLES"
            :slug="'gzip-deflate'"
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
        :title="t('tools.gzip-deflate.results.output')"
        :use-as-input="useAsInput"
        :copyable="false"
        @retry="run"
      >
        <template #view="{ viewId }">
          <template v-if="viewId === 'summary' && data">
            <StatGrid :items="stats" />
          </template>

          <ProductText
            v-else-if="viewId === 'output' && data"
            :label="t('tools.gzip-deflate.views.output')"
            :content="String(data.output ?? '')"
          />
        </template>
      </ResultPanel>
    </template>

    <template #usage>
      <p class="prose">
        {{ t('tools.gzip-deflate.hints.output') }}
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
