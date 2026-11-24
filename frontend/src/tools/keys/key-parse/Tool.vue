<script setup lang="ts">
/**
 * 密钥解析工具页。
 *
 * 密钥内容只存在于组件局部状态；离开页面即丢弃，
 * **不写**任何浏览器存储（AGENTS.md §4.11）。
 *
 * 结果区分四个页签：摘要 / 参数 / 文本视图 / 规范化密钥；
 * 默认停在「摘要」，产物（文本视图、规范化密钥）各自独立成页签。
 */
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'

import DataTable, { type DataTableColumn, type DataTableRow } from '@/components/tool/DataTable.vue'
import KeyInput from '@/components/tool/KeyInput.vue'
import KeyValueTable, { type KeyValueRow } from '@/components/tool/KeyValueTable.vue'
import ProductText from '@/components/tool/ProductText.vue'
import ResultPanel, { type ResultView } from '@/components/tool/ResultPanel.vue'
import RunBar from '@/components/tool/RunBar.vue'
import ToolHints from '@/components/tool/ToolHints.vue'
import ToolPageLayout from '@/components/tool/ToolPageLayout.vue'
import ToolPanel from '@/components/tool/ToolPanel.vue'
import { useToolRun } from '@/composables/useToolRun'
import { DEFAULT_EXAMPLE } from '@/tools/keys/key-parse/example'

/** 密钥参数族。 */
type KeyParamsType = 'rsa' | 'ec' | 'raw'

/** 后端 key-parse 工具的响应。 */
interface KeyParseResult {
  algorithm: string
  keyType: 'private' | 'public'
  format: string
  encrypted: boolean
  bits: number
  curve: string
  fingerprintSha256: string
  params?: {
    type: KeyParamsType
    rsa?: {
      n?: string
      e?: string
      d?: string
      p?: string
      q?: string
      dp?: string
      dq?: string
      qi?: string
    }
    ec?: {
      curve?: string
      x?: string
      y?: string
      d?: string
    }
    raw?: {
      private?: string
      public?: string
    }
  }
  normalizedPem: string
  textView: string
}

/** 常见问题条目。 */
interface FaqItem {
  q: string
  a: string
}

const { t, tm } = useI18n()

const key = ref('')
const keyFormat = ref('auto')
const passphrase = ref('')

const {
  state,
  data,
  meta,
  error,
  run: execute,
  reset: resetRun,
} = useToolRun<KeyParseResult>({ slug: 'key-parse' })

const running = computed(() => state.value === 'loading')

/** 结果页签：摘要 / 参数 / 文本视图 / 规范化密钥。 */
const views = computed<ResultView[]>(() => [
  { id: 'summary', label: t('tools.key-parse.views.summary') },
  { id: 'params', label: t('tools.key-parse.views.params') },
  { id: 'text', label: t('tools.key-parse.views.text') },
  { id: 'pem', label: t('tools.key-parse.views.pem') },
])

/** 当前页签；默认停在「摘要」。 */
const activeView = ref('summary')

/** 结果文本：摘要信息 + 规范化 PEM + 文本视图。 */
const resultText = computed(() => {
  const result = data.value
  if (!result) {
    return ''
  }
  const head = [
    `${t('tools.key-parse.results.algorithm')}: ${result.algorithm}`,
    `${t('tools.key-parse.results.keyType')}: ${result.keyType}`,
    `${t('tools.key-parse.results.format')}: ${result.format}`,
  ]
  if (result.bits) {
    head.push(`${t('tools.key-parse.results.bits')}: ${result.bits}`)
  }
  if (result.curve) {
    head.push(`${t('tools.key-parse.results.curve')}: ${result.curve}`)
  }
  head.push(`${t('tools.key-parse.results.fingerprint')}: ${result.fingerprintSha256}`)

  const parts = [...head, '', result.normalizedPem]
  if (result.textView) {
    parts.push('', t('tools.key-parse.views.text'), result.textView)
  }
  return parts.join('\n')
})

const faq = computed<FaqItem[]>(() => tm('tools.key-parse.faq') as FaqItem[])

/** 结构化字段：逐项可复制。 */
const detailRows = computed<KeyValueRow[]>(() => {
  const result = data.value
  if (!result) {
    return []
  }
  const rows: KeyValueRow[] = [
    { label: t('tools.key-parse.results.algorithm'), value: result.algorithm },
    { label: t('tools.key-parse.results.keyType'), value: result.keyType },
    { label: t('tools.key-parse.results.format'), value: result.format },
  ]
  if (result.bits) {
    rows.push({ label: t('tools.key-parse.results.bits'), value: String(result.bits) })
  }
  if (result.curve) {
    rows.push({ label: t('tools.key-parse.results.curve'), value: result.curve })
  }
  rows.push({
    label: t('tools.key-parse.results.fingerprint'),
    value: result.fingerprintSha256,
  })
  return rows
})

/** 参数表格列定义。 */
const paramColumns = computed<DataTableColumn[]>(() => [
  { key: 'name', label: t('tools.key-parse.results.paramName'), mono: true },
  { key: 'value', label: t('tools.key-parse.results.paramValue'), mono: true },
])

/** 参数表格行；按参数族展开，空值不展示。 */
const paramRows = computed<DataTableRow[]>(() => {
  const params = data.value?.params
  if (!params) {
    return []
  }

  const entries: [string, string][] = []
  if (params.type === 'rsa' && params.rsa) {
    const rsa = params.rsa
    entries.push(
      ['n', rsa.n ?? ''],
      ['e', rsa.e ?? ''],
      ['d', rsa.d ?? ''],
      ['p', rsa.p ?? ''],
      ['q', rsa.q ?? ''],
      ['dp', rsa.dp ?? ''],
      ['dq', rsa.dq ?? ''],
      ['qi', rsa.qi ?? ''],
    )
  } else if (params.type === 'ec' && params.ec) {
    const ec = params.ec
    entries.push(
      ['curve', ec.curve ?? ''],
      ['x', ec.x ?? ''],
      ['y', ec.y ?? ''],
      ['d', ec.d ?? ''],
    )
  } else if (params.type === 'raw' && params.raw) {
    entries.push(
      ['private', params.raw.private ?? ''],
      ['public', params.raw.public ?? ''],
    )
  }

  return entries
    .filter(([, value]) => value !== '')
    .map(([name, value]) => ({
      key: name,
      cells: { name, value },
    }))
})

/** 运行当前输入。 */
function run(): void {
  void execute({
    key: { data: key.value, format: keyFormat.value },
    passphrase: passphrase.value,
  })
}

/** 重置表单与结果。 */
function reset(): void {
  key.value = ''
  keyFormat.value = 'auto'
  passphrase.value = ''
  resetRun()
}

/** 填入示例。 */
function fillExample(): void {
  key.value = DEFAULT_EXAMPLE.key
  keyFormat.value = 'auto'
  passphrase.value = ''
  resetRun()
}
</script>

<template>
  <ToolPageLayout
    slug="key-parse"
  >
    <template #panel>
      <ToolPanel>
        <template #input>
          <KeyInput
            v-model="key"
            v-model:format="keyFormat"
            :label="t('tools.key-parse.fields.key')"
            :show-passphrase="true"
          />
        </template>

        <template #footer>
          <RunBar
            :running="running"
            :disabled="key === ''"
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
        :title="t('tools.key-parse.results.info')"
        :views="views"
        download-filename="key.txt"
        @retry="run"
      >
        <template #view="{ viewId }">
          <KeyValueTable
            v-if="viewId === 'summary'"
            :rows="detailRows"
          />

          <DataTable
            v-else-if="viewId === 'params'"
            :columns="paramColumns"
            :rows="paramRows"
            :copy-column="'value'"
            :empty="t('tools.key-parse.results.noParams')"
          />

          <ProductText
            v-else-if="viewId === 'text' && data"
            :label="t('tools.key-parse.views.text')"
            :content="data.textView"
            filename="key.txt"
          />

          <ProductText
            v-else-if="viewId === 'pem' && data"
            :label="t('tools.key-parse.views.pem')"
            :content="data.normalizedPem"
            filename="key.txt"
          />
        </template>
      </ResultPanel>
    </template>

    <template #usage>
      <p class="prose">
        {{ t('tools.key-parse.description') }}
      </p>
      <p
        v-if="data?.params"
        class="prose"
      >
        {{ data.keyType === 'private'
          ? t('tools.key-parse.results.privateParams')
          : t('tools.key-parse.results.publicParams') }}
      </p>
      <ToolHints
        :keys="[
          'tools.key-parse.hints.fingerprint',
          'tools.key-parse.hints.params',
          'tools.key-parse.hints.textView',
        ]"
      />
    </template>

    <template #faq>
      <dl class="faq">
        <template
          v-for="item in faq"
          :key="item.q"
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
