<script setup lang="ts">
/**
 * 域名验证工具页。
 *
 * 三种方式：DNS TXT、DNS CNAME、站点文件。
 */
import { ElInput } from 'element-plus/es/components/input/index'
import 'element-plus/es/components/input/style/css'
import { ElOption, ElSelect } from 'element-plus/es/components/select/index'
import 'element-plus/es/components/select/style/css'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'

import DataTable, { type DataTableColumn, type DataTableRow } from '@/components/tool/DataTable.vue'
import NextStepCard, { type NextStepField } from '@/components/tool/NextStepCard.vue'
import ProductText from '@/components/tool/ProductText.vue'
import ResultPanel, { type ResultView } from '@/components/tool/ResultPanel.vue'
import RunBar from '@/components/tool/RunBar.vue'
import StatGrid, { type StatGridItem } from '@/components/tool/StatGrid.vue'
import ToolPageLayout from '@/components/tool/ToolPageLayout.vue'
import ToolPanel from '@/components/tool/ToolPanel.vue'
import { useHandoff } from '@/composables/useHandoff'
import { useToolRun } from '@/composables/useToolRun'
import { toolName } from '@/tools/meta'
import {
  handoffCandidates,
  handoffFieldLabelKey,
  handoffReasonKey,
  type HandoffCandidate,
  type HandoffContext,
} from '@/tools/network/handoffMatrix'

import { DEFAULT_EXAMPLE } from './example'

/** 单解析器结论。 */
interface ResolverOutcome {
  resolver: string
  values: string[]
  matched: boolean
  error: { code: string; message: string } | null
}

/** 后端 domain-verify 工具的响应。 */
interface DomainVerifyResult {
  type: string
  domain: string
  expected: string
  matched: boolean
  perResolver: ResolverOutcome[]
  httpStatus: number
  bodyPreview: string
}

interface FaqItem {
  q: string
  a: string
}

const { t, tm, locale } = useI18n()

const type = ref<'dns-txt' | 'dns-cname' | 'http-file'>(DEFAULT_EXAMPLE.type)
const domain = ref(DEFAULT_EXAMPLE.domain)
const expected = ref(DEFAULT_EXAMPLE.expected)
const filePath = ref(DEFAULT_EXAMPLE.filePath)

const { state, data, meta, error, run: execute, reset: resetRun } =
  useToolRun<DomainVerifyResult>({ slug: 'domain-verify' })

const running = computed(() => state.value === 'loading')

const resultText = computed(() => {
  if (!data.value) {
    return ''
  }
  const value = data.value
  const lines = [`matched: ${String(value.matched)}`]
  if (value.type === 'http-file') {
    lines.push(`httpStatus: ${value.httpStatus}`, '', value.bodyPreview)
  }
  for (const outcome of value.perResolver) {
    const state = outcome.error
      ? `! ${outcome.error.code}`
      : outcome.matched
        ? 'match'
        : 'no match'
    lines.push(`# ${outcome.resolver} — ${state}`)
    for (const item of outcome.values) {
      lines.push(`  ${item}`)
    }
  }
  return lines.join('\n')
})

const faq = computed<FaqItem[]>(() => tm('tools.domain-verify.faq') as FaqItem[])

/** 结果页签：摘要 / 解析器明细 / 响应正文。 */
const views = computed<ResultView[]>(() => {
  const list: ResultView[] = [
    { id: 'summary', label: t('tools.domain-verify.views.summary') },
    { id: 'resolvers', label: t('tools.domain-verify.views.resolvers') },
  ]
  if (data.value?.type === 'http-file') {
    list.push({ id: 'body', label: t('tools.domain-verify.views.body') })
  }
  return list
})

/** 当前页签；默认停在「摘要」。 */
const activeView = ref('summary')

/** 摘要统计卡片。 */
const stats = computed<StatGridItem[]>(() => {
  const result = data.value
  if (!result) {
    return []
  }
  const items: StatGridItem[] = [
    { label: t('tools.domain-verify.results.domain'), value: result.domain },
    { label: t('tools.domain-verify.results.expected'), value: result.expected },
    {
      label: t('tools.domain-verify.results.matched'),
      value: result.matched ? t('tools.common.verdict.pass') : t('tools.common.verdict.fail'),
      level: result.matched ? ('success' as const) : ('danger' as const),
    },
    {
      label: t('tools.domain-verify.results.resolvers'),
      value: String(result.perResolver.length),
    },
  ]
  if (result.type === 'http-file') {
    items.push({
      label: t('tools.domain-verify.results.httpStatus'),
      value: String(result.httpStatus),
    })
  }
  return items
})

/** 解析器表格列定义。 */
const resolverColumns = computed<DataTableColumn[]>(() => [
  { key: 'resolver', label: t('tools.domain-verify.results.resolver'), mono: true },
  {
    key: 'state',
    label: t('tools.domain-verify.results.state'),
  },
  { key: 'values', label: t('tools.domain-verify.results.values'), mono: true },
])

/** 解析器表格行。 */
const resolverRows = computed<DataTableRow[]>(() =>
  (data.value?.perResolver ?? []).map((outcome) => ({
    key: outcome.resolver,
    level: outcome.error ? ('danger' as const) : outcome.matched ? ('success' as const) : undefined,
    cells: {
      resolver: outcome.resolver,
      state: outcome.error
        ? outcome.error.code
        : outcome.matched
          ? t('tools.domain-verify.results.match')
          : t('tools.domain-verify.results.noMatch'),
      values: outcome.values.join(' | ') || '-',
    },
  })),
)

/** 汇总：各解析器的成功 / 失败数。 */
const summary = computed(() => {
  const result = data.value
  if (!result || result.perResolver.length === 0) {
    return null
  }
  const succeeded = result.perResolver.filter((item) => item.error === null).length
  return {
    succeeded,
    failed: result.perResolver.length - succeeded,
    total: result.perResolver.length,
  }
})

/** 结论徽章：期望值是否匹配。 */
const verdict = computed(() => {
  const result = data.value
  if (!result) {
    return null
  }
  return result.matched
    ? { level: 'success' as const, label: t('tools.common.verdict.pass') }
    : { level: 'danger' as const, label: t('tools.common.verdict.fail') }
})

const canRun = computed(
  () => domain.value.trim() !== '' && expected.value.trim() !== '',
)

function run(): void {
  const payload: Record<string, unknown> = {
    type: type.value,
    domain: domain.value.trim(),
    expected: expected.value,
  }
  if (type.value === 'http-file') {
    payload.filePath = filePath.value.trim()
  }
  void execute(payload)
}

function reset(): void {
  type.value = DEFAULT_EXAMPLE.type
  domain.value = DEFAULT_EXAMPLE.domain
  expected.value = DEFAULT_EXAMPLE.expected
  filePath.value = DEFAULT_EXAMPLE.filePath
  resetRun()
}

/**
 * 交接素材：被验证的域名与验证方式。
 *
 * 站点文件方式没有对应的 DNS 记录类型，因此不交接记录类型。
 */
const handoffContext = computed<HandoffContext>(() => {
  const result = data.value
  const recordType = result?.type === 'dns-cname' ? 'CNAME' : result?.type === 'dns-txt' ? 'TXT' : ''
  return {
    host: result?.domain ?? domain.value,
    type: recordType,
    value: result?.expected ?? expected.value,
  }
})

/** 可交接的目标工具（白名单内且有可交接字段的）。 */
const handoffList = computed(() => handoffCandidates('domain-verify', handoffContext.value))

/** 交接字段预览（供确认对话框展示）。 */
function handoffFields(candidate: HandoffCandidate): NextStepField[] {
  return Object.entries(candidate.fields).map(([key, value]) => ({
    key,
    label: t(handoffFieldLabelKey('domain-verify', key)),
    value,
  }))
}

/**
 * 应用交接来的字段。
 *
 * 只做**预填**：是否运行由用户决定（`useHandoff` 不自动运行）。
 * 未带 `type` 时保留用户当前选择的验证方式。
 */
function applyHandoff(fields: Record<string, string>): void {
  const nextDomain = (fields.domain ?? '').trim()
  if (nextDomain !== '') {
    domain.value = nextDomain
  }
  const nextExpected = (fields.expected ?? '').trim()
  if (nextExpected !== '') {
    expected.value = nextExpected
  }
  const nextType = (fields.type ?? '').trim().toUpperCase()
  if (nextType === 'TXT') {
    type.value = 'dns-txt'
  } else if (nextType === 'CNAME') {
    type.value = 'dns-cname'
  }
}

// 交接只在内存里生效：消费一次即清空，且**不自动运行**。
useHandoff({ slug: 'domain-verify', applyTo: applyHandoff })
</script>

<template>
  <ToolPageLayout
    slug="domain-verify"
    name="域名验证"
  >
    <template #panel>
      <ToolPanel>
        <template #input>
          <label class="field">
            <span class="field__label">{{ t('tools.domain-verify.fields.type') }}</span>
            <ElSelect
              v-model="type"
              class="field__select"
              :aria-label="t('tools.domain-verify.fields.type')"
            >
              <ElOption
                :label="t('tools.domain-verify.options.dnsTxt')"
                value="dns-txt"
              />
              <ElOption
                :label="t('tools.domain-verify.options.dnsCname')"
                value="dns-cname"
              />
              <ElOption
                :label="t('tools.domain-verify.options.httpFile')"
                value="http-file"
              />
            </ElSelect>
          </label>

          <label class="field">
            <span class="field__label">{{ t('tools.domain-verify.fields.domain') }}</span>
            <ElInput
              v-model="domain"
              class="field__input"
              spellcheck="false"
              autocomplete="off"
            />
          </label>

          <label class="field">
            <span class="field__label">{{ t('tools.domain-verify.fields.expected') }}</span>
            <ElInput
              v-model="expected"
              class="field__input"
              spellcheck="false"
              autocomplete="off"
            />
          </label>
        </template>

        <template #options>
          <label
            v-if="type === 'http-file'"
            class="field"
          >
            <span class="field__label">{{ t('tools.domain-verify.fields.filePath') }}</span>
            <ElInput
              v-model="filePath"
              class="field__input"
              spellcheck="false"
              autocomplete="off"
            />
          </label>
        </template>

        <template #footer>
          <RunBar
            :running="running"
            :disabled="!canRun"
            @run="run"
            @reset="reset"
            @example="reset"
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
        :verdict="verdict"
        :title="t('tools.domain-verify.results.output')"
        :views="views"
        @retry="run"
      >
        <template
          v-if="summary"
          #summary
        >
          <span>{{ t('tools.common.result.summary.succeeded') }} {{ summary.succeeded }} / {{ summary.total }}</span>
          <span v-if="summary.failed > 0">{{ t('tools.common.result.summary.failed') }} {{ summary.failed }}</span>
        </template>

        <template #view="{ viewId }">
          <template v-if="viewId === 'summary' && data">
            <StatGrid :items="stats" />
          </template>

          <DataTable
            v-else-if="viewId === 'resolvers' && data"
            class="table"
            :columns="resolverColumns"
            :rows="resolverRows"
            :copy-column="'values'"
            :empty="t('tools.domain-verify.results.empty')"
          />

          <ProductText
            v-else-if="viewId === 'body' && data"
            :label="t('tools.domain-verify.views.body')"
            :content="data.bodyPreview"
          />
        </template>

        <template #extra>
          <div
            v-if="handoffList.length > 0"
            class="next-steps"
          >
            <NextStepCard
              v-for="candidate in handoffList"
              :key="candidate.target"
              class="next-steps__card"
              :target="candidate.target"
              :title="toolName(candidate.target, locale)"
              :reason="t(handoffReasonKey('domain-verify', candidate.target))"
              :fields="handoffFields(candidate)"
            />
          </div>
        </template>
      </ResultPanel>
    </template>

    <template #usage>
      <p class="prose">
        {{ t('tools.domain-verify.description') }}
      </p>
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

<style scoped>
.table {
  margin-top: var(--tb-space-3);
}

.product {
  margin: var(--tb-space-3) 0 0;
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

.next-steps {
  display: flex;
  flex-direction: column;
  gap: var(--tb-space-2);
  margin-top: var(--tb-space-3);
}

.next-steps__card {
  display: block;
}
</style>
