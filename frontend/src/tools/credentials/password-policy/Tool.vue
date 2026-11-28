<script setup lang="ts">
/**
 * 口令强度检查工具页。
 *
 * 输入只存在于组件局部状态；离开页面即丢弃，**不写**任何浏览器存储。
 */
import { ElButton } from 'element-plus/es/components/button/index'
import 'element-plus/es/components/button/style/css'
import { ElCheckbox } from 'element-plus/es/components/checkbox/index'
import 'element-plus/es/components/checkbox/style/css'
import { ElInput } from 'element-plus/es/components/input/index'
import 'element-plus/es/components/input/style/css'
import { ElInputNumber } from 'element-plus/es/components/input-number/index'
import 'element-plus/es/components/input-number/style/css'
import { ElOption, ElSelect } from 'element-plus/es/components/select/index'
import 'element-plus/es/components/select/style/css'
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'

import DataTable, { type DataTableColumn, type DataTableRow } from '@/components/tool/DataTable.vue'
import ResultPanel from '@/components/tool/ResultPanel.vue'
import RunBar from '@/components/tool/RunBar.vue'
import StatGrid, { type StatGridItem } from '@/components/tool/StatGrid.vue'
import ToolPageLayout from '@/components/tool/ToolPageLayout.vue'
import ToolPanel from '@/components/tool/ToolPanel.vue'
import { useAutoRun } from '@/composables/useAutoRun'
import { useToolRun } from '@/composables/useToolRun'
import { EXAMPLES } from '@/tools/credentials/password-policy/example'
import type { PasswordPolicyResult } from '@/types/credentials'

/** 常见问题条目。 */
interface FaqItem {
  q: string
  a: string
}

const { t, tm } = useI18n()

const password = ref('Example123')
const preset = ref('medium')
const minLength = ref(12)
const maxLength = ref(128)
const requireUpper = ref(true)
const requireLower = ref(true)
const requireDigit = ref(true)
const requireSymbol = ref(true)
const maxRepeatRun = ref(3)

/**
 * 预设的字段值。
 *
 * 与服务端的 `policyPresets` 一致：预设**填值**到表单，
 * 用户再逐项微调。这样「预设」与「自定义」不会同时存在、
 * 却各说各话（此前选 strict 不会把最小长度改成 16）。
 */
const PRESET_VALUES: Record<string, {
  minLength: number
  upper: boolean
  lower: boolean
  digit: boolean
  symbol: boolean
}> = {
  basic: { minLength: 8, upper: false, lower: false, digit: false, symbol: false },
  medium: { minLength: 12, upper: true, lower: true, digit: true, symbol: false },
  strict: { minLength: 16, upper: true, lower: true, digit: true, symbol: true },
}

/** 切换预设：把预设的值填进表单。 */
function applyPreset(value: string): void {
  const values = PRESET_VALUES[value]
  if (!values) {
    return
  }
  minLength.value = values.minLength
  requireUpper.value = values.upper
  requireLower.value = values.lower
  requireDigit.value = values.digit
  requireSymbol.value = values.symbol
}

watch(preset, (value) => {
  applyPreset(value)
})

const { state, data, meta, error, run: execute, reset: resetRun } = useToolRun<PasswordPolicyResult>({
  slug: 'password-policy',
})

const running = computed(() => state.value === 'loading')

/** 结论徽章。 */
const verdict = computed(() => {
  if (!data.value) {
    return null
  }
  if (data.value.compliant) {
    return { level: 'success' as const, label: t('tools.password-policy.results.passed') }
  }
  return { level: 'danger' as const, label: t('tools.password-policy.results.failed') }
})

const faq = computed<FaqItem[]>(() => tm('tools.password-policy.faq') as FaqItem[])

const router = useRouter()

/**
 * 跳到口令强度评估。
 *
 * **只跳转，不携带口令**：口令不写进 URL、不进路由状态，
 * 也不写任何浏览器存储（AGENTS.md §4.11）。
 */
function goToStrength(): void {
  void router.push('/tools/password-strength')
}

/** 统计卡片。 */
const stats = computed<StatGridItem[]>(() => [
  { label: t('tools.password-policy.results.score'), value: String(data.value?.score ?? 0) },
  {
    label: t('tools.password-policy.results.complianceLevel'),
    value: data.value?.complianceLevel
      ? t(`tools.password-policy.options.complianceLevels.${data.value.complianceLevel}`)
      : '-',
  },
])

/** 表格列定义。 */
const columns = computed<DataTableColumn[]>(() => [
  { key: 'result', label: t('tools.password-policy.results.checkResult') },
  { key: 'item', label: t('tools.password-policy.results.checks') },
])

/** 表格行；通过与否用彩色标签表达。 */
const rows = computed<DataTableRow[]>(() =>
  (data.value?.checks ?? []).map((check) => ({
    key: check.check,
    cells: {
      result: check.passed
        ? t('tools.password-policy.results.passed')
        : t('tools.password-policy.results.failed'),
      item: check.message,
    },
    badges: { result: check.passed ? 'success' : 'danger' },
  })),
)

/**
 * 必填项是否缺失。
 *
 * 空白输入不该打到后端。
 */
const missingInput = computed(() => password.value.trim() === '')

/** 运行当前输入。 */
function run(): void {
  // 输入框的回车快捷键绕过 RunBar 的 disabled，因此这里再守一道。
  if (password.value.trim() === '') {
    return
  }
  void execute({
    password: password.value,
    preset: preset.value,
    minLength: minLength.value,
    maxLength: maxLength.value,
    requireUpper: requireUpper.value,
    requireLower: requireLower.value,
    requireDigit: requireDigit.value,
    requireSymbol: requireSymbol.value,
    maxRepeatRun: maxRepeatRun.value,
  })
}

// 输入变化后自动运行（catalog 的 autoRun 为 true 时生效）。
useAutoRun({
  slug: 'password-policy',
  run,
  watch: [
    password, preset, minLength, maxLength,
    requireUpper, requireLower, requireDigit, requireSymbol, maxRepeatRun,
  ],
  enabled: () => password.value !== '',
})

/** 重置表单与结果。 */
function reset(): void {
  password.value = 'Example123'
  preset.value = 'medium'
  minLength.value = 12
  maxLength.value = 128
  requireUpper.value = true
  requireLower.value = true
  requireDigit.value = true
  requireSymbol.value = true
  maxRepeatRun.value = 3
  resetRun()
}

/** 填入指定示例。 */
function fillExample(index: number): void {
  const example = EXAMPLES[index]
  if (!example) {
    return
  }
  password.value = example.password
  resetRun()
}
</script>

<template>
  <ToolPageLayout
    slug="password-policy"
  >
    <template #panel>
      <ToolPanel>
        <template #input>
          <label class="field field--grow">
            <span class="field__label">{{ t('tools.password-policy.fields.password') }}</span>
            <ElInput
              v-model="password"
              class="field__input tb-mono"
              type="password"
              show-password
              autocomplete="new-password"
              :aria-label="t('tools.password-policy.fields.password')"
              @keydown.enter.prevent="run"
            />
          </label>
        </template>

        <template #options>
          <label class="field">
            <span class="field__label">{{ t('tools.password-policy.fields.preset') }}</span>
            <ElSelect
              v-model="preset"
              class="field__select"
              :aria-label="t('tools.password-policy.fields.preset')"
            >
              <ElOption
                :label="t('tools.password-policy.options.preset.basic')"
                value="basic"
              />
              <ElOption
                :label="t('tools.password-policy.options.preset.medium')"
                value="medium"
              />
              <ElOption
                :label="t('tools.password-policy.options.preset.strict')"
                value="strict"
              />
            </ElSelect>
          </label>

          <label class="field">
            <span class="field__label">{{ t('tools.password-policy.fields.minLength') }}</span>
            <ElInputNumber
              v-model="minLength"
              class="field__number"
              :min="1"
              :max="128"
              :aria-label="t('tools.password-policy.fields.minLength')"
            />
          </label>

          <label class="field">
            <span class="field__label">{{ t('tools.password-policy.fields.maxLength') }}</span>
            <ElInputNumber
              v-model="maxLength"
              class="field__number"
              :min="1"
              :max="1024"
              :aria-label="t('tools.password-policy.fields.maxLength')"
            />
          </label>

          <label class="field field--check">
            <ElCheckbox
              v-model="requireUpper"
              :aria-label="t('tools.password-policy.fields.requireUpper')"
            >
              {{ t('tools.password-policy.fields.requireUpper') }}
            </ElCheckbox>
          </label>

          <label class="field field--check">
            <ElCheckbox
              v-model="requireLower"
              :aria-label="t('tools.password-policy.fields.requireLower')"
            >
              {{ t('tools.password-policy.fields.requireLower') }}
            </ElCheckbox>
          </label>

          <label class="field field--check">
            <ElCheckbox
              v-model="requireDigit"
              :aria-label="t('tools.password-policy.fields.requireDigit')"
            >
              {{ t('tools.password-policy.fields.requireDigit') }}
            </ElCheckbox>
          </label>

          <label class="field field--check">
            <ElCheckbox
              v-model="requireSymbol"
              :aria-label="t('tools.password-policy.fields.requireSymbol')"
            >
              {{ t('tools.password-policy.fields.requireSymbol') }}
            </ElCheckbox>
          </label>

          <label class="field">
            <span class="field__label">{{ t('tools.password-policy.fields.maxRepeatRun') }}</span>
            <ElInputNumber
              v-model="maxRepeatRun"
              class="field__number"
              :min="1"
              :max="16"
              :aria-label="t('tools.password-policy.fields.maxRepeatRun')"
            />
          </label>

          <p class="field__hint">
            {{ t('tools.password-policy.hints.preset') }}
          </p>
        </template>

        <template #footer>
          <RunBar
            :running="running"
            :disabled="missingInput"
            :examples="EXAMPLES"
            :slug="'password-policy'"
            @run="run"
            @reset="reset"
            @fill="fillExample"
          />
        </template>
      </ToolPanel>
    </template>

    <template #result>
      <ResultPanel
        :state="state"
        :meta="meta"
        :error="error"
        :verdict="verdict"
        :title="t('tools.password-policy.results.checks')"
        :copyable="false"
        hide-text
        @retry="run"
      >
        <template #extra>
          <StatGrid :items="stats" />

          <DataTable
            class="table"
            :columns="columns"
            :rows="rows"
            :copy-column="'item'"
            :empty="t('tools.password-policy.results.empty')"
          />

          <ul
            v-if="(data?.suggestions ?? []).length > 0"
            class="suggestions"
          >
            <li
              v-for="suggestion in data?.suggestions ?? []"
              :key="suggestion"
            >
              {{ suggestion }}
            </li>
          </ul>

          <p class="notice">
            {{ t('tools.password-policy.hints.notStrength') }}
          </p>

          <ElButton
            class="strength-link"
            @click="goToStrength"
          >
            {{ t('tools.password-policy.actions.evaluateStrength') }}
          </ElButton>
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
.table {
  margin-top: var(--tb-space-3);
}

.suggestions {
  margin: var(--tb-space-3) 0 0;
  padding-left: var(--tb-space-4);
  font-size: var(--tb-font-sm);
  color: var(--tb-text-secondary);
}

.notice {
  margin: var(--tb-space-3) 0 0;
  font-size: var(--tb-font-sm);
  color: var(--tb-text-secondary);
}

.strength-link {
  margin-top: var(--tb-space-2);
}
</style>
