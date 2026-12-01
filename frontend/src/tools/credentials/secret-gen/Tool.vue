<script setup lang="ts">
/**
 * 随机秘密生成工具页。
 *
 * 三种生成模式：字符池（随机字符）、可发音口令、随机字节。
 *
 * **策略模板是「可编辑预设」而不是「开关」**：选中即把字符集与
 * 「每类字符至少一个」填进表单，参数仍可逐项改；
 * 一旦改了参数，模板选择自动回落为「不使用模板」——
 * 因为此时的参数已经不再等于模板的预设值，模板必须让位。
 *
 * 结果只存在于组件局部状态；离开页面即丢弃，
 * **不写**任何浏览器存储（AGENTS.md §4.11）。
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
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'

import ProductText from '@/components/tool/ProductText.vue'
import ResultPanel, { type ResultView } from '@/components/tool/ResultPanel.vue'
import RunBar from '@/components/tool/RunBar.vue'
import StatGrid from '@/components/tool/StatGrid.vue'
import ToolPageLayout from '@/components/tool/ToolPageLayout.vue'
import ToolPanel from '@/components/tool/ToolPanel.vue'
import { buildSummary } from '@/components/tool/summary'
import { useToolRun } from '@/composables/useToolRun'
import { EXAMPLES } from '@/tools/credentials/secret-gen/example'
import type { SecretGenResult } from '@/types/credentials'

/** 常见问题条目。 */
interface FaqItem {
  q: string
  a: string
}

/** 生成模式。 */
type Mode = 'charset' | 'passphrase' | 'bytes'

/** 策略模板；空串表示不套模板。 */
type Template = '' | 'simple' | 'strong' | 'pin'

/** 模板预设：与后端 `templatePreset` 的默认值一一对应。 */
interface TemplatePreset {
  /** 预设的字符集。 */
  charsets: readonly string[]
  /** 预设的「每类字符至少一个」。 */
  requireEachClass: boolean
}

const { t, tm } = useI18n()

const CHARSETS = ['lower', 'upper', 'digit', 'symbol'] as const
const TEMPLATES: Exclude<Template, ''>[] = ['simple', 'strong', 'pin']
const SEPARATORS = ['-', '.', '_'] as const
const ENCODINGS = ['base64', 'hex', 'base64url'] as const
const PURPOSES = ['custom', 'api_key', 'nonce', 'session_secret'] as const

/** 策略模板的预设值。 */
const TEMPLATE_PRESETS: Record<Exclude<Template, ''>, TemplatePreset> = {
  simple: { charsets: ['lower', 'upper', 'digit'], requireEachClass: false },
  strong: { charsets: ['lower', 'upper', 'digit', 'symbol'], requireEachClass: true },
  pin: { charsets: ['digit'], requireEachClass: false },
}

const mode = ref<Mode>('charset')
const template = ref<Template>('')
const length = ref(16)
const count = ref(1)
const charsets = ref<string[]>(['lower', 'upper', 'digit', 'symbol'])
const excludeAmbiguous = ref(false)
const requireEachClass = ref(true)
const customCharset = ref('')
const excludeChars = ref('')
const wordCount = ref(3)
const wordSeparator = ref<string>('-')
const separator = ref<string>('')
const encoding = ref<string>('base64')
const purpose = ref<string>('custom')

const isCharset = computed(() => mode.value === 'charset')
const isPassphrase = computed(() => mode.value === 'passphrase')
const isBytes = computed(() => mode.value === 'bytes')

/** 长度单位随模式而变：字符池与口令按字符，字节模式按字节。 */
const lengthUnit = computed(() => (isBytes.value ? 'bytes' : 'chars'))

/** 长度的取值范围随模式而变。 */
const lengthRange = computed(() => {
  if (isBytes.value) {
    return { min: 1, max: 512 }
  }
  if (isPassphrase.value) {
    return { min: 8, max: 64 }
  }
  return { min: 4, max: 128 }
})

/** 自定义字符集与「每类至少一个」互斥：后端会拒绝两者共存。 */
const requireEachClassDisabled = computed(() => customCharset.value !== '')

const {
  state,
  data,
  meta,
  error,
  run: execute,
  reset: resetRun,
} = useToolRun<SecretGenResult>({ slug: 'secret-gen' })

const running = computed(() => state.value === 'loading')

/** 摘要卡片：4 项关键字段。 */
const stats = computed(() =>
  buildSummary(
    data.value as unknown as Record<string, unknown> | null,
    [
      {
        key: 'entropyBits',
        label: t('tools.secret-gen.results.entropyBits'),
        format: (value) => typeof value === 'number' ? value.toFixed(1) : '—',
      },
      {
        key: 'mode',
        label: t('tools.secret-gen.results.mode'),
        format: (value) => t(`tools.secret-gen.options.modes.${String(value)}`),
      },
      { key: 'template', label: t('tools.secret-gen.results.template') },
      { key: 'poolSize', label: t('tools.secret-gen.results.poolSize') },
    ],
    { yes: t('common.states.yes'), no: t('common.states.no') },
  ),
)

/** 结果页签：摘要 / 产物。 */
const views = computed<ResultView[]>(() => [{ id: 'summary' }, { id: 'secrets' }])

/** 当前页签；默认停在「摘要」。 */
const activeView = ref('summary')

/** 结果区的一句话说明。 */
const entropyText = computed(() => {
  const parts: string[] = []
  if (typeof data.value?.entropyBits === 'number' && data.value.entropyBits > 0) {
    parts.push(`${t('tools.secret-gen.results.entropy')}: ${data.value.entropyBits.toFixed(1)} bit`)
  }
  if (data.value?.mode) {
    parts.push(
      `${t('tools.secret-gen.results.mode')}: ${t(`tools.secret-gen.options.modes.${data.value.mode}`)}`,
    )
  }
  if (data.value?.entropyMethod) {
    parts.push(
      `${t('tools.secret-gen.results.entropyMethod')}: ${t(`tools.secret-gen.options.entropyMethods.${data.value.entropyMethod}`)}`,
    )
  }
  return parts.join(' · ')
})

const faq = computed<FaqItem[]>(() => tm('tools.secret-gen.faq') as FaqItem[])

const router = useRouter()

/**
 * 跳到口令强度评估。
 *
 * **只跳转，不携带生成结果**：秘密不写进 URL、不进路由状态，
 * 也不写任何浏览器存储（AGENTS.md §4.11）。
 */
function goToStrength(): void {
  void router.push('/tools/password-strength')
}

/**
 * 参数被改动：模板回落为「不使用模板」。
 *
 * 模板是**预设**而不是开关：用户一旦改了参数，当前参数就不再等于
 * 模板的预设值，此时继续显示模板会**误导**。
 */
function markCustom(): void {
  template.value = ''
}

/** 选择策略模板：把预设值填进表单。 */
function onTemplateChange(value: string): void {
  template.value = value as Template
  if (value === '') {
    return
  }
  const preset = TEMPLATE_PRESETS[value as Exclude<Template, ''>]
  if (!preset) {
    return
  }
  // 自定义字符集会覆盖字符集选择：两者同时存在会自相矛盾。
  customCharset.value = ''
  charsets.value = [...preset.charsets]
  requireEachClass.value = preset.requireEachClass
}

/** 切换生成模式。 */
function onModeChange(value: string): void {
  mode.value = value as Mode
  // 模式变了，字符集策略就不再适用。
  template.value = ''
  if (isPassphrase.value) {
    wordCount.value = 3
    wordSeparator.value = '-'
    if (length.value < lengthRange.value.min || length.value > lengthRange.value.max) {
      length.value = 16
    }
  } else if (isBytes.value) {
    encoding.value = 'base64'
    purpose.value = 'custom'
    length.value = 32
  } else if (length.value < lengthRange.value.min || length.value > lengthRange.value.max) {
    length.value = 16
  }
}

/** 切换某个字符集是否启用。 */
function toggleCharset(name: string): void {
  const index = charsets.value.indexOf(name)
  if (index >= 0) {
    // 至少保留一类：全关会让后端静默回落成「四类全开」，与界面显示矛盾。
    if (charsets.value.length === 1) {
      return
    }
    charsets.value.splice(index, 1)
  } else {
    charsets.value.push(name)
  }
  markCustom()
}

/** 自定义字符集被编辑。 */
function onCustomCharsetInput(value: string): void {
  customCharset.value = value
  markCustom()
  if (value !== '') {
    // 自定义字符集与「每类至少一个」互斥（后端会拒绝两者共存）。
    requireEachClass.value = false
  }
}

/** 额外排除字符被编辑。 */
function onExcludeCharsInput(value: string): void {
  excludeChars.value = value
  markCustom()
}

/** 「每类字符至少一个」被切换。 */
function onRequireEachClassChange(value: boolean | string | number): void {
  requireEachClass.value = Boolean(value)
  markCustom()
}

/** 「排除易混字符」被切换。 */
function onExcludeAmbiguousChange(value: boolean | string | number): void {
  excludeAmbiguous.value = Boolean(value)
  markCustom()
}

/** 运行当前输入。 */
function run(): void {
  void execute({
    mode: mode.value,
    length: length.value,
    count: count.value,
    charsets: isCharset.value ? [...charsets.value] : [],
    excludeAmbiguous: excludeAmbiguous.value,
    requireEachClass: isCharset.value && !requireEachClassDisabled.value
      ? requireEachClass.value
      : false,
    customCharset: isCharset.value ? customCharset.value : '',
    template: isCharset.value ? template.value : '',
    separator: separator.value,
    wordSeparator: isPassphrase.value ? wordSeparator.value : '',
    excludeChars: excludeChars.value,
    wordCount: isPassphrase.value ? wordCount.value : 0,
    encoding: isBytes.value ? encoding.value : '',
    purpose: isBytes.value ? purpose.value : '',
  })
}

/** 重置表单与结果。 */
function reset(): void {
  mode.value = 'charset'
  template.value = ''
  length.value = 16
  count.value = 1
  charsets.value = ['lower', 'upper', 'digit', 'symbol']
  excludeAmbiguous.value = false
  requireEachClass.value = true
  customCharset.value = ''
  excludeChars.value = ''
  wordCount.value = 3
  wordSeparator.value = '-'
  separator.value = ''
  encoding.value = 'base64'
  purpose.value = 'custom'
  resetRun()
}

/** 填入指定示例。 */
function fillExample(index: number): void {
  const example = EXAMPLES[index]
  if (!example) {
    return
  }
  mode.value = example.mode
  template.value = ''
  length.value = example.length
  count.value = example.count
  charsets.value = [...example.charsets]
  excludeAmbiguous.value = example.excludeAmbiguous
  requireEachClass.value = example.requireEachClass
  customCharset.value = ''
  excludeChars.value = ''
  wordCount.value = example.wordCount
  wordSeparator.value = example.wordSeparator
  separator.value = ''
  encoding.value = example.encoding
  purpose.value = example.purpose
  resetRun()
}
</script>

<template>
  <ToolPageLayout
    slug="secret-gen"
  >
    <template #panel>
      <ToolPanel>
        <template #input>
          <label class="field">
            <span class="field__label">{{ t('tools.secret-gen.fields.mode') }}</span>
            <ElSelect
              :model-value="mode"
              class="field__select"
              :aria-label="t('tools.secret-gen.fields.mode')"
              @change="onModeChange"
            >
              <ElOption
                v-for="name in (['charset', 'passphrase', 'bytes'] as const)"
                :key="name"
                :label="t(`tools.secret-gen.options.modes.${name}`)"
                :value="name"
              />
            </ElSelect>
          </label>
          <p class="field__hint">
            {{ t('tools.secret-gen.hints.mode') }}
          </p>

          <div class="field-row">
            <label class="field">
              <span class="field__label">
                {{ t('tools.secret-gen.fields.length') }}（{{ t(`tools.secret-gen.options.lengthUnits.${lengthUnit}`) }}）
              </span>
              <ElInputNumber
                v-model="length"
                class="field__number"
                :min="lengthRange.min"
                :max="lengthRange.max"
                :aria-label="t('tools.secret-gen.fields.length')"
                @change="markCustom"
              />
            </label>

            <label class="field">
              <span class="field__label">{{ t('tools.secret-gen.fields.count') }}</span>
              <ElInputNumber
                v-model="count"
                class="field__number"
                :min="1"
                :max="100"
                :aria-label="t('tools.secret-gen.fields.count')"
                @change="markCustom"
              />
            </label>
          </div>

          <template v-if="isCharset">
            <label class="field">
              <span class="field__label">{{ t('tools.secret-gen.fields.template') }}</span>
              <ElSelect
                :model-value="template"
                class="field__select"
                :placeholder="t('tools.secret-gen.options.templates.none')"
                :aria-label="t('tools.secret-gen.fields.template')"
                @change="onTemplateChange"
              >
                <ElOption
                  :label="t('tools.secret-gen.options.templates.none')"
                  value=""
                />
                <ElOption
                  v-for="name in TEMPLATES"
                  :key="name"
                  :label="t(`tools.secret-gen.options.templates.${name}`)"
                  :value="name"
                />
              </ElSelect>
            </label>
            <p class="field__hint">
              {{ t('tools.secret-gen.hints.template') }}
            </p>

            <label class="field">
              <span class="field__label">{{ t('tools.secret-gen.fields.customCharset') }}</span>
              <ElInput
                :model-value="customCharset"
                class="field__input tb-mono"
                autocomplete="off"
                :aria-label="t('tools.secret-gen.fields.customCharset')"
                @input="onCustomCharsetInput"
              />
            </label>
            <p class="field__hint">
              {{ t('tools.secret-gen.hints.customCharset') }}
            </p>
          </template>

          <template v-else-if="isPassphrase">
            <div class="field-row">
              <label class="field">
                <span class="field__label">{{ t('tools.secret-gen.fields.wordCount') }}</span>
                <ElInputNumber
                  v-model="wordCount"
                  class="field__number"
                  :min="1"
                  :max="12"
                  :aria-label="t('tools.secret-gen.fields.wordCount')"
                  @change="markCustom"
                />
              </label>

              <label class="field">
                <span class="field__label">{{ t('tools.secret-gen.fields.wordSeparator') }}</span>
                <ElSelect
                  v-model="wordSeparator"
                  class="field__select"
                  :aria-label="t('tools.secret-gen.fields.wordSeparator')"
                  @change="markCustom"
                >
                  <ElOption
                    v-for="name in SEPARATORS"
                    :key="name"
                    :label="name"
                    :value="name"
                  />
                </ElSelect>
              </label>
            </div>
          </template>

          <template v-else>
            <div class="field-row">
              <label class="field">
                <span class="field__label">{{ t('tools.secret-gen.fields.encoding') }}</span>
                <ElSelect
                  v-model="encoding"
                  class="field__select"
                  :aria-label="t('tools.secret-gen.fields.encoding')"
                  @change="markCustom"
                >
                  <ElOption
                    v-for="name in ENCODINGS"
                    :key="name"
                    :label="t(`tools.secret-gen.options.encodings.${name}`)"
                    :value="name"
                  />
                </ElSelect>
              </label>

              <label class="field">
                <span class="field__label">{{ t('tools.secret-gen.fields.purpose') }}</span>
                <ElSelect
                  v-model="purpose"
                  class="field__select"
                  :aria-label="t('tools.secret-gen.fields.purpose')"
                  @change="markCustom"
                >
                  <ElOption
                    v-for="name in PURPOSES"
                    :key="name"
                    :label="t(`tools.secret-gen.options.purposes.${name}`)"
                    :value="name"
                  />
                </ElSelect>
              </label>
            </div>
          </template>

          <label class="field">
            <span class="field__label">{{ t('tools.secret-gen.fields.excludeChars') }}</span>
            <ElInput
              :model-value="excludeChars"
              class="field__input tb-mono"
              autocomplete="off"
              :maxlength="64"
              :aria-label="t('tools.secret-gen.fields.excludeChars')"
              @input="onExcludeCharsInput"
            />
          </label>
          <p class="field__hint">
            {{ t('tools.secret-gen.hints.excludeChars') }}
          </p>

          <label class="field">
            <span class="field__label">{{ t('tools.secret-gen.fields.separator') }}</span>
            <ElInput
              v-model="separator"
              class="field__input tb-mono"
              autocomplete="off"
              :maxlength="8"
              :aria-label="t('tools.secret-gen.fields.separator')"
              @change="markCustom"
            />
          </label>
          <p class="field__hint">
            {{ t('tools.secret-gen.hints.separator') }}
          </p>
        </template>

        <template #options>
          <fieldset
            v-if="isCharset"
            class="field"
          >
            <legend class="field__label">
              {{ t('tools.secret-gen.fields.charsets') }}
            </legend>
            <div class="charset-list">
              <ElCheckbox
                v-for="name in CHARSETS"
                :key="name"
                class="field__checkbox"
                :model-value="charsets.includes(name)"
                @change="toggleCharset(name)"
              >
                {{ t(`tools.secret-gen.options.charsets.${name}`) }}
              </ElCheckbox>
            </div>
          </fieldset>
          <p
            v-if="isCharset"
            class="field__hint"
          >
            {{ t('tools.secret-gen.hints.charsets') }}
          </p>

          <ElCheckbox
            v-if="isCharset"
            :model-value="requireEachClass"
            class="field__checkbox"
            :disabled="requireEachClassDisabled"
            @change="onRequireEachClassChange"
          >
            {{ t('tools.secret-gen.fields.requireEachClass') }}
          </ElCheckbox>
          <p
            v-if="isCharset"
            class="field__hint"
          >
            {{ t('tools.secret-gen.hints.requireEachClass') }}
          </p>

          <ElCheckbox
            :model-value="excludeAmbiguous"
            class="field__checkbox"
            @change="onExcludeAmbiguousChange"
          >
            {{ t('tools.secret-gen.fields.excludeAmbiguous') }}
          </ElCheckbox>
        </template>

        <template #footer>
          <RunBar
            :running="running"
            :examples="EXAMPLES"
            slug="secret-gen"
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
        :title="t('tools.secret-gen.results.secrets')"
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
            v-else-if="viewId === 'secrets' && data"
            :label="t('tools.secret-gen.views.secrets')"
            :content="(data.secrets ?? []).join('\n')"
            filename="secrets.txt"
          />
        </template>
      </ResultPanel>
      <p
        v-if="entropyText"
        class="prose"
      >
        {{ entropyText }}
      </p>

      <p class="prose">
        {{ t('tools.secret-gen.hints.entropyNote') }}
      </p>

      <ElButton
        class="strength-link"
        @click="goToStrength"
      >
        {{ t('tools.secret-gen.actions.evaluateStrength') }}
      </ElButton>
    </template>

    <template #usage>
      <p class="prose">
        {{ t('tools.secret-gen.description') }}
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
.strength-link {
  margin-top: var(--tb-space-2);
}

.charset-list {
  display: flex;
  flex-wrap: wrap;
  gap: var(--tb-space-2) var(--tb-space-4);
}
</style>
