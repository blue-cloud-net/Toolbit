<script setup lang="ts">
/**
 * 字符编码转换工具页。
 *
 * 输入只存在于组件局部状态；离开页面即丢弃，**不写**任何浏览器存储。
 */
import { ElCheckbox } from 'element-plus/es/components/checkbox/index'
import 'element-plus/es/components/checkbox/style/css'
import { ElInput } from 'element-plus/es/components/input/index'
import 'element-plus/es/components/input/style/css'
import { ElOption, ElSelect } from 'element-plus/es/components/select/index'
import 'element-plus/es/components/select/style/css'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'

import EncodingSelect from '@/components/tool/EncodingSelect.vue'
import ProductText from '@/components/tool/ProductText.vue'
import ResultPanel, { type ResultView } from '@/components/tool/ResultPanel.vue'
import RunBar from '@/components/tool/RunBar.vue'
import StatGrid from '@/components/tool/StatGrid.vue'
import ToolPageLayout from '@/components/tool/ToolPageLayout.vue'
import ToolPanel from '@/components/tool/ToolPanel.vue'
import ValidationHint from '@/components/tool/ValidationHint.vue'
import WarningList from '@/components/tool/WarningList.vue'
import { buildSummary } from '@/components/tool/summary'
import { useAutoRun } from '@/composables/useAutoRun'
import { useToolRun } from '@/composables/useToolRun'
import { useValidation, type ValidationFormat } from '@/composables/useValidation'
import type { OutputEncoding } from '@/tools/encoding/artifact'
import {
  ENCODING_CONVERT_OUTPUT_ENCODINGS,
  encodingConvertDownloadPayload,
  encodingConvertSupportNotes,
  type EncodingConvertResult,
} from '@/tools/encoding/encoding-convert/download'
import { EXAMPLES } from '@/tools/encoding/encoding-convert/example'
import type { Translate } from '@/tools/encoding/support'

/** 常见问题条目。 */
interface FaqItem {
  q: string
  a: string
}

type TransferEncoding = 'utf8' | 'hex' | 'base64' | 'base64url'

const { t, tm } = useI18n()

/**
 * 供支持说明模块使用的翻译函数。
 *
 * vue-i18n 的第二个位置参数就是**具名插值表**，
 * 不能再包一层 `{ named }`（那样模板里的 `{label}` 等占位符取不到值）。
 */
const translate: Translate = (key, named) => (named === undefined ? t(key) : t(key, named))

const input = ref('')
const inputEncoding = ref<TransferEncoding>('utf8')
const from = ref('auto')
const to = ref('utf-8')
const bom = ref(false)
const outputEncoding = ref<OutputEncoding>('base64')

const {
  state,
  data,
  meta,
  error,
  run: execute,
  reset: resetRun,
  bindInput,
  useAsInput,
} = useToolRun<EncodingConvertResult>({ slug: 'encoding-convert' })

/** 结果区的「作为新输入」：把结果回填到主输入框（仅内存，不写存储）。 */
bindInput((text) => {
  input.value = text
})

const resultText = computed(() => data.value?.output ?? '')

/** 下载载荷：文件名与 MIME 由输出编码决定；二进制结果走 base64 通道。 */
const downloadPayload = computed(() => encodingConvertDownloadPayload(data.value))

/** 逐项支持说明：当前源字符集下哪些目标可用、哪些有损、为什么。 */
const supportNotes = computed(() => encodingConvertSupportNotes(data.value?.support, translate))

/** 摘要卡片：关键字段。 */
const stats = computed(() =>
  buildSummary(
    data.value as unknown as Record<string, unknown> | null,
    [
      { key: 'encoding', label: t('tools.encoding-convert.results.encoding') },
      { key: 'detected', label: t('tools.encoding-convert.results.detected') },
      { key: 'binary', label: t('tools.encoding-convert.results.binary') },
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

/** 源字符集；`auto` 表示自动探测。 */
const SOURCE_CHARSETS = [
  'auto',
  'utf-8',
  'utf-16',
  'utf-16le',
  'utf-16be',
  'gbk',
  'big5',
  'shift_jis',
  'latin-1',
] as const

/** 目标字符集。 */
const TARGET_CHARSETS = [
  'utf-8',
  'utf-16',
  'utf-16le',
  'utf-16be',
  'gbk',
  'big5',
  'shift_jis',
  'latin-1',
] as const

const faq = computed<FaqItem[]>(() => tm('tools.encoding-convert.faq') as FaqItem[])

/** 运行当前输入。 */
function run(): void {
  // 空白输入不发请求：按钮、快捷键与自动运行都走这里，统一在前端拦下。
  if (input.value.trim() === '') {
    return
  }
  void execute({
    input: { data: input.value, encoding: inputEncoding.value },
    from: from.value,
    to: to.value,
    bom: bom.value,
    outputEncoding: outputEncoding.value,
  })
}

/**
 * 输入即时校验：纯前端语法检查，不发请求、不写存储。
 *
 * ⚠️ 只对**真实的传输格式**做校验：十六进制与 Base64。
 * 输入是普通 UTF-8 文本时**不**做任何校验 ——
 * 否则「你好，世界!」会被提示成「Base64 非法」，
 * 而「Hello」又会被提示成「Base64 有效」，都与实际处理无关。
 */
const { validation } = useValidation(input, {
  format: computed<ValidationFormat>(() => {
    if (inputEncoding.value === 'hex') {
      return 'hex'
    }
    if (inputEncoding.value === 'base64' || inputEncoding.value === 'base64url') {
      return 'base64'
    }
    return 'none'
  }),
})

/** 输入变化后自动运行（catalog 的 autoRun 为 true 时生效）。 */
useAutoRun({
  slug: 'encoding-convert',
  run,
  watch: [input, inputEncoding, from, to, bom, outputEncoding],
  enabled: () => input.value.trim() !== '',
})

/** 重置表单与结果。 */
function reset(): void {
  input.value = ''
  inputEncoding.value = 'utf8'
  from.value = 'auto'
  to.value = 'utf-8'
  bom.value = false
  outputEncoding.value = 'base64'
  resetRun()
}

/** 填入指定示例。 */
function fillExample(index: number): void {
  const example = EXAMPLES[index]
  if (!example) {
    return
  }
  input.value = example.input
  inputEncoding.value = example.inputEncoding
  from.value = example.from
  to.value = example.to
  bom.value = example.bom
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
    slug="encoding-convert"
  >
    <template #panel>
      <ToolPanel>
        <template #input>
          <label class="field">
            <span class="field__label">{{ t('tools.encoding-convert.fields.input') }}</span>
            <ElInput
              v-model="input"
              type="textarea"
              class="field__textarea tb-mono"
              :rows="6"
              spellcheck="false"
              :aria-label="t('tools.encoding-convert.fields.input')"
              @keydown="(event) => onKeydown(event as KeyboardEvent)"
            />
            <ValidationHint :validation="validation" />
          </label>

          <div class="field-row">
            <label class="field">
              <span class="field__label">{{ t('tools.encoding-convert.fields.inputEncoding') }}</span>
              <EncodingSelect
                v-model="inputEncoding"
                :options="TRANSFER_ENCODINGS"
              />
            </label>
          </div>

          <p class="field__hint">
            {{ t('tools.encoding-convert.hints.input') }}
          </p>
        </template>

        <template #options>
          <div class="field-row">
            <label class="field">
              <span class="field__label">{{ t('tools.encoding-convert.fields.from') }}</span>
              <ElSelect
                v-model="from"
                class="field__select"
                :aria-label="t('tools.encoding-convert.fields.from')"
              >
                <ElOption
                  v-for="charset in SOURCE_CHARSETS"
                  :key="charset"
                  :label="t(`tools.encoding-convert.options.charset.${charset}`)"
                  :value="charset"
                />
              </ElSelect>
            </label>

            <label class="field">
              <span class="field__label">{{ t('tools.encoding-convert.fields.to') }}</span>
              <ElSelect
                v-model="to"
                class="field__select"
                :aria-label="t('tools.encoding-convert.fields.to')"
              >
                <ElOption
                  v-for="charset in TARGET_CHARSETS"
                  :key="charset"
                  :label="t(`tools.encoding-convert.options.charset.${charset}`)"
                  :value="charset"
                />
              </ElSelect>
            </label>

            <label class="field">
              <span class="field__label">{{ t('tools.encoding-convert.fields.outputEncoding') }}</span>
              <EncodingSelect
                v-model="outputEncoding"
                :options="ENCODING_CONVERT_OUTPUT_ENCODINGS"
              />
            </label>
          </div>

          <ElCheckbox
            v-model="bom"
            class="field__checkbox"
          >
            {{ t('tools.encoding-convert.fields.bom') }}
          </ElCheckbox>
          <p class="field__hint">
            {{ t('tools.encoding-convert.hints.bom') }}
          </p>
        </template>

        <template #footer>
          <RunBar
            :running="running"
            :disabled="input.trim() === ''"
            :examples="EXAMPLES"
            :slug="'encoding-convert'"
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
        :title="t('tools.encoding-convert.results.output')"
        :use-as-input="useAsInput"
        :download-filename="downloadPayload.filename"
        :download-mime="downloadPayload.mime || undefined"
        :download-base64="downloadPayload.base64"
        :copyable="false"
        @retry="run"
      >
        <template #view="{ viewId }">
          <template v-if="viewId === 'summary' && data">
            <StatGrid :items="stats" />
          </template>

          <ProductText
            v-else-if="viewId === 'output' && data"
            :label="t('tools.encoding-convert.views.output')"
            :content="downloadPayload.content"
          />

          <p
            v-if="viewId === 'output' && data && downloadPayload.binary"
            class="field__hint"
          >
            {{ t('tools.encoding-convert.results.binaryHint') }}
          </p>

          <WarningList
            v-if="viewId === 'output' && data"
            :items="supportNotes"
            :label="t('tools.encoding-convert.support.title')"
          />
        </template>
      </ResultPanel>
    </template>

    <template #usage>
      <p class="prose">
        {{ t('tools.encoding-convert.hints.output') }}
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
