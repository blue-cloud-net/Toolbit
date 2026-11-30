<script setup lang="ts">
/**
 * 进制转换工具页。
 */
import { ElCheckbox } from 'element-plus/es/components/checkbox/index'
import 'element-plus/es/components/checkbox/style/css'
import { ElInput } from 'element-plus/es/components/input/index'
import 'element-plus/es/components/input/style/css'
import { ElOption, ElSelect } from 'element-plus/es/components/select/index'
import 'element-plus/es/components/select/style/css'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'

import ProductText from '@/components/tool/ProductText.vue'
import QuickReference from '@/components/tool/QuickReference.vue'
import ResultPanel, { type ResultView } from '@/components/tool/ResultPanel.vue'
import RunBar from '@/components/tool/RunBar.vue'
import StatGrid from '@/components/tool/StatGrid.vue'
import ToolPageLayout from '@/components/tool/ToolPageLayout.vue'
import ToolPanel from '@/components/tool/ToolPanel.vue'
import { buildSummary } from '@/components/tool/summary'
import { useAutoRun } from '@/composables/useAutoRun'
import { useToolRun } from '@/composables/useToolRun'
import { DEFAULT_EXAMPLE } from '@/tools/encoding/number-base/example'

/** 后端 number-base 工具的响应。 */
interface NumberBaseResult {
  result: string
  from: number
  to: number
}

/** 常见问题条目。 */
interface FaqItem {
  q: string
  a: string
}

const { t, tm } = useI18n()

const value = ref('')
const from = ref(10)
const to = ref(16)
const prefix = ref(false)

const {
  state,
  data,
  meta,
  error,
  run: execute,
  reset: resetRun,
  bindInput,
  useAsInput,
} = useToolRun<NumberBaseResult>({
  slug: 'number-base',
})

/**
 * 结果区的「作为新输入」：把结果回填到主输入框（仅内存，不写存储）。
 *
 * 回填时必须同步更新 `from`：回填的是**目标进制**的产物，
 * 不改 from 的话，下一次转换会把上一次的输出当成源进制再转一遍。
 */
bindInput((text) => {
  value.value = text
  from.value = data.value?.to ?? to.value
})

const resultText = computed(() => data.value?.result ?? '')

/** 摘要卡片：2 项关键字段。 */
const stats = computed(() =>
  buildSummary(
    data.value as unknown as Record<string, unknown> | null,
    [
      { key: 'from', label: t('tools.number-base.results.from') },
      { key: 'to', label: t('tools.number-base.results.to') },
    ],
    { yes: t('common.states.yes'), no: t('common.states.no') },
  ),
)

/** 结果页签：摘要 / 产物。 */
const views = computed<ResultView[]>(() => [
  { id: 'summary' },
  { id: 'result' },
])

/** 当前页签；默认停在「摘要」。 */
const activeView = ref('summary')
const running = computed(() => state.value === 'loading')

/** 常用进制（2–36 中挑出高频项）。 */
const BASE_OPTIONS = [2, 8, 10, 16, 36] as const

const faq = computed<FaqItem[]>(() => tm('tools.number-base.faq') as FaqItem[])

/** 运行转换。 */
function run(): void {
  // 空白输入不发请求；合法的 `0` 不是空白，照常放行。
  if (value.value.trim() === '') {
    return
  }
  void execute({
    value: value.value,
    from: from.value,
    to: to.value,
    prefix: prefix.value,
  })
}

/** 输入变化后自动运行（catalog 的 autoRun 为 true 时生效）。 */
/**
 * 快速参考条目：点击后填入输入框。
 *
 * 标签取自 i18n 词条（不硬编码中文），切换语言立即生效。
 */
const quickRefItems = computed(() => [
    { label: t('tools.number-base.quick.hexPrefix'), value: '0x' },
    { label: t('tools.number-base.quick.binaryPrefix'), value: '0b' },
    { label: t('tools.number-base.quick.octalPrefix'), value: '0o' },
    { label: t('tools.number-base.quick.hexDigits'), value: '0123456789ABCDEF' },
    { label: t('tools.number-base.quick.binaryDigits'), value: '01' },
  ])

/** 把速查条目填入输入框。 */
function applyQuickRef(text: string): void {
  value.value = text
}

useAutoRun({
  slug: 'number-base',
  run,
  watch: [value, from, to, prefix],
  enabled: () => value.value.trim() !== '',
})

/** 重置。 */
function reset(): void {
  value.value = ''
  from.value = 10
  to.value = 16
  prefix.value = false
  resetRun()
}

/** 填入示例。 */
function fillExample(): void {
  value.value = DEFAULT_EXAMPLE.value
  from.value = DEFAULT_EXAMPLE.from
  to.value = DEFAULT_EXAMPLE.to
  prefix.value = DEFAULT_EXAMPLE.prefix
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
    slug="number-base"
  >
    <template #panel>
      <ToolPanel>
        <template #input>
          <label class="field">
            <span class="field__label">{{ t('tools.number-base.fields.value') }}</span>
            <ElInput
              v-model="value"
              class="field__input"
              spellcheck="false"
              :aria-label="t('tools.number-base.fields.value')"
              @keydown="(event) => onKeydown(event as KeyboardEvent)"
            />
          </label>
          <p class="field__hint">
            {{ t('tools.number-base.hints.value') }}
          </p>
        </template>

        <template #options>
          <div class="field-row">
            <label class="field">
              <span class="field__label">{{ t('tools.number-base.fields.from') }}</span>
              <ElSelect
                v-model="from"
                class="field__select"
                :aria-label="t('tools.number-base.fields.from')"
              >
                <ElOption
                  v-for="base in BASE_OPTIONS"
                  :key="`f-${base}`"
                  :label="t(`tools.number-base.options.base.${base}`)"
                  :value="base"
                />
              </ElSelect>
            </label>

            <label class="field">
              <span class="field__label">{{ t('tools.number-base.fields.to') }}</span>
              <ElSelect
                v-model="to"
                class="field__select"
                :aria-label="t('tools.number-base.fields.to')"
              >
                <ElOption
                  v-for="base in BASE_OPTIONS"
                  :key="`t-${base}`"
                  :label="t(`tools.number-base.options.base.${base}`)"
                  :value="base"
                />
              </ElSelect>
            </label>
          </div>

          <ElCheckbox
            v-model="prefix"
            class="field__checkbox"
          >
            {{ t('tools.number-base.fields.prefix') }}
          </ElCheckbox>
          <p class="field__hint">
            {{ t('tools.number-base.hints.prefix') }}
          </p>
        </template>

        <template #footer>
          <RunBar
            :running="running"
            :disabled="value.trim() === ''"
            @run="run"
            @reset="reset"
            @example="fillExample"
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
        :title="t('tools.number-base.results.output')"
        :use-as-input="useAsInput"
        :views="views"
        :copyable="false"
        @retry="run"
      >
        <template #view="{ viewId }">
          <StatGrid
            v-if="viewId === 'summary' && data"
            :items="stats"
          />

          <ProductText
            v-else-if="viewId === 'result' && data"
            :label="t('tools.number-base.views.result')"
            :content="String(data.result ?? '')"
          />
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
        {{ t('tools.number-base.results.outputHint') }}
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
.field {
  display: flex;
  flex-direction: column;
  gap: var(--tb-space-1);
}

.field--inline {
  flex-direction: row;
  align-items: center;
  gap: var(--tb-space-2);
}

.field__label {
  font-size: var(--tb-font-xs);
  color: var(--tb-text-secondary);
}

.field__input {
  width: 100%;
}

.field__select {
  width: 100%;
}

.field__hint {
  margin: 0;
  font-size: var(--tb-font-xs);
  color: var(--tb-text-tertiary);
}

.field-row {
  display: flex;
  flex-wrap: wrap;
  gap: var(--tb-space-3);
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
