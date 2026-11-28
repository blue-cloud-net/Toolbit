<script setup lang="ts">
/**
 * TOTP 工具页。
 *
 * 输入只存在于组件局部状态；离开页面即丢弃，**不写**任何浏览器存储。
 */
import { ElInput } from 'element-plus/es/components/input/index'
import 'element-plus/es/components/input/style/css'
import { ElInputNumber } from 'element-plus/es/components/input-number/index'
import 'element-plus/es/components/input-number/style/css'
import { ElOption, ElSelect } from 'element-plus/es/components/select/index'
import 'element-plus/es/components/select/style/css'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'

import ProductText from '@/components/tool/ProductText.vue'
import ResultPanel, { type ResultView } from '@/components/tool/ResultPanel.vue'
import RunBar from '@/components/tool/RunBar.vue'
import StatGrid from '@/components/tool/StatGrid.vue'
import ToolPageLayout from '@/components/tool/ToolPageLayout.vue'
import ToolPanel from '@/components/tool/ToolPanel.vue'
import { buildSummary } from '@/components/tool/summary'
import { useAutoRun } from '@/composables/useAutoRun'
import { useToolRun } from '@/composables/useToolRun'
import { EXAMPLES } from '@/tools/credentials/totp/example'

/** 后端 totp 工具的响应。 */
interface TOTPResult {
  /** 操作。 */
  operation: string
  /** 生成的验证码。 */
  code: string
  /** 验证结果；generate 模式下为 null。 */
  valid: boolean | null
  /** 使用的摘要算法。 */
  algorithm: string
  /** 验证码位数。 */
  digits: number
  /** 时间步长（秒）。 */
  period: number
  /** 当前时间步计数器。 */
  counter: number
  /** 当前时间步的起始时间。 */
  validFrom: string
  /** 当前时间步的结束时间。 */
  validUntil: string
  /** 当前时间步剩余秒数。 */
  remainingSeconds: number
}

/** 常见问题条目。 */
interface FaqItem {
  q: string
  a: string
}

const { t, tm } = useI18n()

const operation = ref('generate')
const secret = ref('JBSWY3DPEHPK3PXP')
const algorithm = ref('SHA1')
const digits = ref(6)
const period = ref(30)
const timestamp = ref(0)
const code = ref('')
const window = ref(1)

const { state, data, meta, error, run: execute, reset: resetRun } = useToolRun<TOTPResult>({
  slug: 'totp',
})

const running = computed(() => state.value === 'loading')

/** 摘要卡片：3 项关键字段。 */
const stats = computed(() =>
  buildSummary(
    data.value as unknown as Record<string, unknown> | null,
    [
      { key: 'remainingSeconds', label: t('tools.totp.results.remainingSeconds') },
      { key: 'counter', label: t('tools.totp.results.counter') },
      { key: 'validUntil', label: t('tools.totp.results.validUntil'), wide: true },
    ],
    { yes: t('common.states.yes'), no: t('common.states.no') },
  ),
)

/** 结果页签：摘要 / 产物。 */
const views = computed<ResultView[]>(() => [
  { id: 'summary' },
  { id: 'code' },
])

/** 当前页签；默认停在「摘要」。 */
const activeView = ref('summary')

/** 结论徽章：验证结果。 */
const verdict = computed(() => {
  if (!data.value || data.value.operation !== 'verify') {
    return null
  }
  return data.value.valid
    ? { level: 'success' as const, label: t('tools.totp.results.valid') }
    : { level: 'danger' as const, label: t('tools.totp.results.invalid') }
})

const faq = computed<FaqItem[]>(() => tm('tools.totp.faq') as FaqItem[])

/**
 * 必填项是否缺失。
 *
 * 空白输入不该打到后端：生成要密钥，校验还要验证码。
 */
const missingInput = computed(() => {
  if (secret.value.trim() === '') {
    return true
  }
  return operation.value === 'verify' && code.value.trim() === ''
})

/** 运行当前输入。 */
function run(): void {
  // 输入框的回车快捷键绕过 RunBar 的 disabled，因此这里再守一道。
  if (secret.value.trim() === '') {
    return
  }
  if (operation.value === 'verify' && code.value.trim() === '') {
    return
  }
  void execute({
    operation: operation.value,
    secret: secret.value,
    algorithm: algorithm.value,
    digits: digits.value,
    period: period.value,
    timestamp: timestamp.value,
    code: code.value,
    window: window.value,
  })
}

// 输入变化后自动运行（catalog 的 autoRun 为 true 时生效）。
useAutoRun({
  slug: 'totp',
  run,
  watch: [operation, secret, algorithm, digits, period, timestamp, code, window],
  enabled: () => secret.value.trim() !== '' && !(operation.value === 'verify' && code.value.trim() === ''),
})

/** 重置表单与结果。 */
function reset(): void {
  operation.value = 'generate'
  secret.value = 'JBSWY3DPEHPK3PXP'
  algorithm.value = 'SHA1'
  digits.value = 6
  period.value = 30
  timestamp.value = 0
  code.value = ''
  window.value = 1
  resetRun()
}

/** 填入指定示例。 */
function fillExample(index: number): void {
  const example = EXAMPLES[index]
  if (!example) {
    return
  }
  secret.value = example.secret
  resetRun()
}
</script>

<template>
  <ToolPageLayout
    slug="totp"
  >
    <template #panel>
      <ToolPanel>
        <template #input>
          <label class="field">
            <span class="field__label">{{ t('tools.totp.fields.operation') }}</span>
            <ElSelect
              v-model="operation"
              class="field__select"
              :aria-label="t('tools.totp.fields.operation')"
            >
              <ElOption
                :label="t('tools.totp.options.operation.generate')"
                value="generate"
              />
              <ElOption
                :label="t('tools.totp.options.operation.verify')"
                value="verify"
              />
            </ElSelect>
          </label>

          <label class="field field--grow">
            <span class="field__label">{{ t('tools.totp.fields.secret') }}</span>
            <ElInput
              v-model="secret"
              class="field__input tb-mono"
              autocomplete="off"
              :aria-label="t('tools.totp.fields.secret')"
              @keydown.enter.prevent="run"
            />
          </label>

          <label
            v-if="operation === 'verify'"
            class="field field--grow"
          >
            <span class="field__label">{{ t('tools.totp.fields.code') }}</span>
            <ElInput
              v-model="code"
              class="field__input tb-mono"
              autocomplete="off"
              :aria-label="t('tools.totp.fields.code')"
              @keydown.enter.prevent="run"
            />
          </label>
        </template>

        <template #options>
          <label class="field">
            <span class="field__label">{{ t('tools.totp.fields.algorithm') }}</span>
            <ElSelect
              v-model="algorithm"
              class="field__select"
              :aria-label="t('tools.totp.fields.algorithm')"
            >
              <ElOption
                v-for="name in ['SHA1', 'SHA256', 'SHA512']"
                :key="name"
                :label="name"
                :value="name"
              />
            </ElSelect>
          </label>

          <label class="field">
            <span class="field__label">{{ t('tools.totp.fields.digits') }}</span>
            <ElInputNumber
              v-model="digits"
              class="field__select"
              :min="6"
              :max="8"
              :aria-label="t('tools.totp.fields.digits')"
            />
          </label>

          <label class="field">
            <span class="field__label">{{ t('tools.totp.fields.period') }}</span>
            <ElInputNumber
              v-model="period"
              class="field__select"
              :min="10"
              :max="120"
              :aria-label="t('tools.totp.fields.period')"
            />
          </label>

          <label class="field">
            <span class="field__label">{{ t('tools.totp.fields.timestamp') }}</span>
            <ElInputNumber
              v-model="timestamp"
              class="field__select"
              :min="0"
              :aria-label="t('tools.totp.fields.timestamp')"
            />
          </label>

          <label
            v-if="operation === 'verify'"
            class="field"
          >
            <span class="field__label">{{ t('tools.totp.fields.window') }}</span>
            <ElInputNumber
              v-model="window"
              class="field__select"
              :min="0"
              :max="10"
              :aria-label="t('tools.totp.fields.window')"
            />
          </label>

          <p class="field__hint">
            {{ t('tools.totp.hints.secret') }}
          </p>
        </template>

        <template #footer>
          <RunBar
            :running="running"
            :disabled="missingInput"
            :examples="EXAMPLES"
            :slug="'totp'"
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
        :meta="meta"
        :error="error"
        :verdict="verdict"
        :views="views"
        :title="t('tools.totp.results.code')"
        :copyable="false"
        @retry="run"
      >
        <template #view="{ viewId }">
          <template v-if="viewId === 'summary' && data">
            <StatGrid :items="stats" />
          </template>

          <ProductText
            v-else-if="viewId === 'code' && data"
            :label="t('tools.totp.views.code')"
            :content="String(data.code ?? '')"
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
