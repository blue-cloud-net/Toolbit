<script setup lang="ts">
/**
 * 随机密钥生成工具页。
 *
 * 生成结果只存在于组件局部状态；离开页面即丢弃，
 * **不写**任何浏览器存储（AGENTS.md §4.11）。
 */
import { ElInput } from 'element-plus/es/components/input/index'
import 'element-plus/es/components/input/style/css'
import { ElInputNumber } from 'element-plus/es/components/input-number/index'
import 'element-plus/es/components/input-number/style/css'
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
import { buildSummary } from '@/components/tool/summary'
import { useToolRun } from '@/composables/useToolRun'
import { EXAMPLES } from '@/tools/credentials/random-secret/example'
import type { RandomSecretResult } from '@/types/credentials'

/** 常见问题条目。 */
interface FaqItem {
  q: string
  a: string
}

/** 支持的输出编码。 */
const ENCODINGS = ['hex', 'base64', 'base64url'] as const

/** 支持的用途标签。 */
const PURPOSES = ['api_key', 'nonce', 'session_secret', 'custom'] as const

/** 用途 → 词条 key 的映射。 */
const PURPOSE_KEYS: Record<string, string> = {
  api_key: 'apiKey',
  nonce: 'nonce',
  session_secret: 'sessionSecret',
  custom: 'custom',
}

const { t, tm } = useI18n()

const bytes = ref(32)
const count = ref(1)
const encoding = ref<string>('base64')
const separator = ref('')
const purpose = ref<string>('api_key')

const { state, data, meta, error, run: execute, reset: resetRun } = useToolRun<RandomSecretResult>({
  slug: 'random-secret',
})

const running = computed(() => state.value === 'loading')
const faq = computed<FaqItem[]>(() => tm('tools.random-secret.faq') as FaqItem[])

/** 结果文本：按分隔符拼接后的单份文本。 */
const resultText = computed(() => data.value?.text ?? '')

/** 摘要卡片：4 项关键字段。 */
const stats = computed(() =>
  buildSummary(
    data.value as unknown as Record<string, unknown> | null,
    [
      { key: 'entropyBits', label: t('tools.random-secret.results.entropyBits') },
      { key: 'bytes', label: t('tools.random-secret.results.bytes') },
      { key: 'encodedLength', label: t('tools.random-secret.results.encodedLength') },
      { key: 'count', label: t('tools.random-secret.results.count') },
    ],
    { yes: t('common.states.yes'), no: t('common.states.no') },
  ),
)

/** 结果页签：摘要 / 产物。 */
const views = computed<ResultView[]>(() => [{ id: 'summary' }, { id: 'secrets' }])

/** 当前页签；默认停在「摘要」。 */
const activeView = ref('summary')

/** 编码后的长度与字节数不同，给出换算说明。 */
const lengthNote = computed(() => {
  if (!data.value) {
    return ''
  }
  return t('tools.random-secret.results.lengthNote', {
    bytes: data.value.bytes,
    encoded: data.value.encodedLength,
  })
})

/** 运行当前输入。 */
function run(): void {
  void execute({
    bytes: bytes.value,
    count: count.value,
    encoding: encoding.value,
    separator: separator.value,
    purpose: purpose.value,
  })
}

/** 重置表单与结果。 */
function reset(): void {
  bytes.value = 32
  count.value = 1
  encoding.value = 'base64'
  separator.value = ''
  purpose.value = 'api_key'
  resetRun()
}

/** 填入示例。 */
function fillExample(index: number): void {
  const example = EXAMPLES[index]
  if (!example) {
    return
  }
  bytes.value = example.bytes
  count.value = example.count
  encoding.value = example.encoding
  separator.value = ''
  purpose.value = example.purpose
  resetRun()
}
</script>

<template>
  <ToolPageLayout
    slug="random-secret"
  >
    <template #panel>
      <ToolPanel>
        <template #input>
          <div class="field-row">
            <label class="field">
              <span class="field__label">{{ t('tools.random-secret.fields.bytes') }}</span>
              <ElInputNumber
                v-model="bytes"
                class="field__number"
                :min="1"
                :max="512"
                :aria-label="t('tools.random-secret.fields.bytes')"
              />
            </label>

            <label class="field">
              <span class="field__label">{{ t('tools.random-secret.fields.count') }}</span>
              <ElInputNumber
                v-model="count"
                class="field__number"
                :min="1"
                :max="64"
                :aria-label="t('tools.random-secret.fields.count')"
              />
            </label>
          </div>

          <label class="field">
            <span class="field__label">{{ t('tools.random-secret.fields.encoding') }}</span>
            <EncodingSelect
              v-model="encoding"
              :options="ENCODINGS"
              :label="t('tools.random-secret.fields.encoding')"
            />
          </label>
          <p class="field__hint">
            {{ t('tools.random-secret.hints.encoding') }}
          </p>

          <label class="field">
            <span class="field__label">{{ t('tools.random-secret.fields.separator') }}</span>
            <ElInput
              v-model="separator"
              class="field__input tb-mono"
              autocomplete="off"
              :maxlength="8"
              :aria-label="t('tools.random-secret.fields.separator')"
            />
          </label>
          <p class="field__hint">
            {{ t('tools.random-secret.hints.separator') }}
          </p>
        </template>

        <template #options>
          <label class="field">
            <span class="field__label">{{ t('tools.random-secret.fields.purpose') }}</span>
            <ElSelect
              v-model="purpose"
              class="field__select"
              :aria-label="t('tools.random-secret.fields.purpose')"
            >
              <ElOption
                v-for="name in PURPOSES"
                :key="name"
                :label="t(`tools.random-secret.options.purposes.${PURPOSE_KEYS[name]}`)"
                :value="name"
              />
            </ElSelect>
          </label>
          <p class="field__hint">
            {{ t('tools.random-secret.hints.purpose') }}
          </p>
        </template>

        <template #footer>
          <RunBar
            :running="running"
            :examples="EXAMPLES"
            slug="random-secret"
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
        :title="t('tools.random-secret.results.secrets')"
        :views="views"
        @retry="run"
      >
        <template #view="{ viewId }">
          <StatGrid
            v-if="viewId === 'summary' && data"
            :items="stats"
          />

          <ProductText
            v-else-if="viewId === 'secrets' && data"
            :label="t('tools.random-secret.views.secrets')"
            :content="data.text"
            filename="secrets.txt"
          />
        </template>
      </ResultPanel>
      <p
        v-if="lengthNote"
        class="prose"
      >
        {{ lengthNote }}
      </p>
    </template>

    <template #usage>
      <p class="prose">
        {{ t('tools.random-secret.hints.privacy') }}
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
