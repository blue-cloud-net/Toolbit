<script setup lang="ts">
/**
 * 邮件域名策略诊断工具页。
 *
 * 输入只存在于组件局部状态：离开页面即丢弃，**不写**任何浏览器存储。
 */
import { ElInput } from 'element-plus/es/components/input/index'
import 'element-plus/es/components/input/style/css'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'

import DataTable, { type DataTableColumn, type DataTableRow } from '@/components/tool/DataTable.vue'
import ProductText from '@/components/tool/ProductText.vue'
import ResultPanel, { type ResultView } from '@/components/tool/ResultPanel.vue'
import RunBar from '@/components/tool/RunBar.vue'
import StatGrid, { type StatGridItem } from '@/components/tool/StatGrid.vue'
import SubTabs, { type SubTab } from '@/components/tool/SubTabs.vue'
import ToolPageLayout from '@/components/tool/ToolPageLayout.vue'
import ToolPanel from '@/components/tool/ToolPanel.vue'
import { useToolRun } from '@/composables/useToolRun'

import { DEFAULT_EXAMPLE, EXAMPLES } from './example'

/** 严重级别。 */
type Severity = 'ok' | 'info' | 'warn' | 'error'

/** 一个结论明细。 */
interface MailFinding {
  code: string
  severity: Severity
  target: string
}

/** MX 记录。 */
interface MailMXRecord {
  priority: number
  host: string
}

/** MX 检查结果。 */
interface MailMXResult {
  status: string
  records: MailMXRecord[]
  nullMx: boolean
  findings: MailFinding[]
}

/** SPF 检查结果。 */
interface MailSPFResult {
  status: string
  record: string
  mechanisms: string[]
  includes: string[]
  redirect: string
  all: string
  lookupCount: number
  lookupLimit: number
  findings: MailFinding[]
}

/** DMARC 检查结果。 */
interface MailDMARCResult {
  status: string
  record: string
  policy: string
  subdomainPolicy: string
  alignment: string
  pct: number
  reportUris: string[]
  findings: MailFinding[]
}

/** DKIM 检查结果。 */
interface MailDKIMResult {
  selector: string
  status: string
  record: string
  keyType: string
  keyBits: number
  hashes: string[]
  revoked: boolean
  findings: MailFinding[]
}

/** 单台 DNS 服务器上的结论。 */
interface MailServerReport {
  server: string
  proto: string
  latencyMs: number
  queries: number
  error: { code: string; message: string } | null
  mx: MailMXResult | null
  spf: MailSPFResult | null
  dmarc: MailDMARCResult | null
  dkim: MailDKIMResult[]
  /** 服务端级结论（如域名本身不存在）。 */
  findings: MailFinding[]
}

/** 后端 mail-domain-check 工具的响应。 */
interface MailDomainCheckResult {
  domain: string
  selectors: string[]
  perServer: MailServerReport[]
  consistency: {
    status: string
    fields: string[]
    notes: string[]
  } | null
  budget: {
    queriesUsed: number
    queryLimit: number
    serverCount: number
    exhausted: boolean
  } | null
}

/** 常见问题条目。 */
interface FaqItem {
  q: string
  a: string
}

const { t, tm } = useI18n()

const domain = ref(DEFAULT_EXAMPLE.domain)
const selectors = ref(DEFAULT_EXAMPLE.selectors)
const servers = ref(DEFAULT_EXAMPLE.servers)

const { state, data, meta, error, run: execute, reset: resetRun } = useToolRun<MailDomainCheckResult>({
  slug: 'mail-domain-check',
})

const running = computed(() => state.value === 'loading')

/** 原始 JSON（作为「原文」视图）。 */
const rawJson = computed(() => (data.value ? JSON.stringify(data.value, null, 2) : ''))

/** 结果文本：逐台服务器的结论摘要。 */
const resultText = computed(() => {
  const result = data.value
  if (!result) {
    return ''
  }
  const lines: string[] = [result.domain]
  for (const report of result.perServer) {
    lines.push(`--- ${report.server} (${report.proto}) ---`)
    if (report.error) {
      lines.push(`error: ${report.error.code}`)
      continue
    }
    lines.push(`MX: ${report.mx?.status ?? '-'}`)
    lines.push(`SPF: ${report.spf?.status ?? '-'}`)
    lines.push(`DMARC: ${report.dmarc?.status ?? '-'}`)
    for (const item of report.dkim) {
      lines.push(`DKIM ${item.selector}: ${item.status}`)
    }
  }
  return lines.join('\n')
})

/** 常见问题。 */
const faq = computed<FaqItem[]>(() => tm('tools.mail-domain-check.faq') as FaqItem[])

/** 结果页签：摘要 / 各服务器 / 明细 / 原文。 */
const views = computed<ResultView[]>(() => [
  { id: 'summary' },
  { id: 'servers' },
  { id: 'findings' },
  { id: 'raw' },
])

/** 当前页签。 */
const activeView = ref('summary')

/** 总体摘要卡片。 */
const stats = computed<StatGridItem[]>(() => {
  const result = data.value
  if (!result) {
    return []
  }
  const consistency = result.consistency
  return [
    { label: t('tools.mail-domain-check.results.domain'), value: result.domain },
    {
      label: t('tools.mail-domain-check.results.serverCount'),
      value: String(result.budget?.serverCount ?? result.perServer.length),
    },
    {
      label: t('tools.mail-domain-check.results.queries'),
      value: String(result.budget?.queriesUsed ?? 0),
    },
    {
      label: t('tools.mail-domain-check.results.consistency'),
      value: consistency
        ? t(`tools.mail-domain-check.results.consistency_${consistency.status}`)
        : '—',
      level: consistency?.status === 'different' ? 'warning' : 'muted',
    },
  ]
})

/** 一致性差异列表。 */
const consistencyFields = computed(() => data.value?.consistency?.fields ?? [])

/** 服务器子页签。 */
const serverTabs = computed<SubTab[]>(() =>
  (data.value?.perServer ?? []).map((report, index) => ({
    key: `server-${index}`,
    label: report.server,
  })),
)

/** 明细表格列定义。 */
const findingColumns = computed<DataTableColumn[]>(() => [
  { key: 'server', label: t('tools.mail-domain-check.results.server') },
  { key: 'severity', label: t('tools.mail-domain-check.results.severity'), mono: false },
  { key: 'code', label: t('tools.mail-domain-check.results.code') },
  { key: 'target', label: t('tools.mail-domain-check.results.target'), mono: false },
  { key: 'detail', label: t('tools.mail-domain-check.results.detail') },
])

/** 汇总全部服务器的结论明细。 */
const findingRows = computed<DataTableRow[]>(() => {
  const rows: DataTableRow[] = []
  for (const report of data.value?.perServer ?? []) {
    const groups: MailFinding[][] = []
    // 服务端级结论（如域名不存在）会影响全部检查项，先列出来。
    groups.push(report.findings ?? [])
    if (report.mx) {
      groups.push(report.mx.findings)
    }
    if (report.spf) {
      groups.push(report.spf.findings)
    }
    if (report.dmarc) {
      groups.push(report.dmarc.findings)
    }
    for (const item of report.dkim) {
      groups.push(item.findings)
    }
    for (const group of groups) {
      for (const finding of group) {
        rows.push({
          key: `${report.server}-${finding.code}-${rows.length}`,
          cells: {
            server: report.server,
            severity: t(`tools.mail-domain-check.severity.${finding.severity}`),
            code: finding.code,
            target: finding.target || '—',
            detail: t(`tools.mail-domain-check.finding.${finding.code}`),
          },
        })
      }
    }
  }
  return rows
})

/** 单台服务器的摘要卡片。 */
function serverStats(report: MailServerReport): StatGridItem[] {
  return [
    { label: t('tools.mail-domain-check.results.server'), value: report.server },
    { label: t('tools.mail-domain-check.results.proto'), value: report.proto, mono: false },
    { label: t('tools.mail-domain-check.results.latency'), value: `${report.latencyMs} ms` },
    { label: t('tools.mail-domain-check.results.queries'), value: String(report.queries) },
    {
      label: t('tools.mail-domain-check.results.mx'),
      value: report.mx ? t(`tools.mail-domain-check.results.status_${report.mx.status}`) : '—',
      level: report.mx?.status === 'ok' ? 'success' : 'muted',
    },
    {
      label: t('tools.mail-domain-check.results.spf'),
      value: report.spf ? t(`tools.mail-domain-check.results.status_${report.spf.status}`) : '—',
      level: report.spf?.status === 'ok' ? 'success' : 'muted',
    },
    {
      label: t('tools.mail-domain-check.results.dmarc'),
      value: report.dmarc ? t(`tools.mail-domain-check.results.status_${report.dmarc.status}`) : '—',
      level: report.dmarc?.status === 'ok' ? 'success' : 'muted',
    },
    {
      label: t('tools.mail-domain-check.results.dkim'),
      value: report.dkim
        .map((item) => `${item.selector}: ${t(`tools.mail-domain-check.results.status_${item.status}`)}`)
        .join('  ') || '—',
      wide: true,
    },
  ]
}

/** 解析自定义 DNS 服务器输入。 */
function parseServers(text: string): { proto: string; addr: string }[] {
  const out: { proto: string; addr: string }[] = []
  for (const line of text.split('\n')) {
    const trimmed = line.trim()
    if (trimmed === '') {
      continue
    }
    const parts = trimmed.split(/\s+/, 2)
    if (parts.length === 1) {
      out.push({ proto: 'udp', addr: parts[0] ?? '' })
      continue
    }
    out.push({ proto: parts[0] ?? '', addr: parts[1] ?? '' })
  }
  return out
}

/** 是否可以运行。 */
const canRun = computed(() => domain.value.trim() !== '' && selectors.value.trim() !== '')

/** 执行检查。 */
function run(): void {
  void execute({
    domain: domain.value.trim(),
    selectors: selectors.value
      .split(',')
      .map((item) => item.trim())
      .filter((item) => item !== ''),
    servers: parseServers(servers.value),
  })
}

/** 填入示例。 */
function fillExample(index: number): void {
  const example = EXAMPLES[index] ?? DEFAULT_EXAMPLE
  domain.value = example.domain
  selectors.value = example.selectors
  servers.value = example.servers
  resetRun()
}

/** 重置表单与结果。 */
function reset(): void {
  domain.value = DEFAULT_EXAMPLE.domain
  selectors.value = DEFAULT_EXAMPLE.selectors
  servers.value = DEFAULT_EXAMPLE.servers
  resetRun()
}
</script>

<template>
  <ToolPageLayout
    slug="mail-domain-check"
  >
    <template #panel>
      <ToolPanel>
        <template #input>
          <label class="field">
            <span class="field__label">{{ t('tools.mail-domain-check.fields.domain') }}</span>
            <ElInput
              v-model="domain"
              class="field__input"
              spellcheck="false"
              autocomplete="off"
              placeholder="example.com"
            />
          </label>

          <label class="field">
            <span class="field__label">{{ t('tools.mail-domain-check.fields.selectors') }}</span>
            <ElInput
              v-model="selectors"
              class="field__input"
              spellcheck="false"
              autocomplete="off"
              placeholder="default"
            />
          </label>

          <label class="field">
            <span class="field__label">{{ t('tools.mail-domain-check.fields.servers') }}</span>
            <ElInput
              v-model="servers"
              class="field__input"
              type="textarea"
              :rows="3"
              spellcheck="false"
              autocomplete="off"
              placeholder="udp 8.8.8.8:53"
            />
          </label>

          <p class="field__hint">
            {{ t('tools.mail-domain-check.hints.servers') }}
          </p>
          <p class="field__hint">
            {{ t('tools.mail-domain-check.hints.scope') }}
          </p>
        </template>

        <template #footer>
          <RunBar
            :running="running"
            :disabled="!canRun"
            :examples="EXAMPLES"
            slug="mail-domain-check"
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
        :title="t('tools.mail-domain-check.results.title')"
        :views="views"
        download-filename="mail-domain-check.json"
        download-mime="application/json;charset=utf-8"
        @retry="run"
      >
        <template #view="{ viewId }">
          <template v-if="viewId === 'summary' && data">
            <StatGrid :items="stats" />

            <div
              v-if="consistencyFields.length > 0"
              class="consistency"
            >
              <p class="consistency__title">
                {{ t('tools.mail-domain-check.results.differences') }}
              </p>
              <ul class="consistency__list">
                <li
                  v-for="field in consistencyFields"
                  :key="field"
                >
                  {{ field }}
                </li>
              </ul>
            </div>
          </template>

          <SubTabs
            v-else-if="viewId === 'servers' && data"
            class="servers"
            :tabs="serverTabs"
          >
            <template #panel="{ index }">
              <StatGrid
                v-if="data.perServer[index]"
                :items="serverStats(data.perServer[index])"
              />
            </template>
          </SubTabs>

          <DataTable
            v-else-if="viewId === 'findings'"
            class="table"
            :columns="findingColumns"
            :rows="findingRows"
          />

          <ProductText
            v-else-if="viewId === 'raw'"
            :label="t('tools.mail-domain-check.results.raw')"
            :content="rawJson"
            filename="mail-domain-check.json"
            mime="application/json;charset=utf-8"
          />
        </template>
      </ResultPanel>
    </template>

    <template #usage>
      <p class="prose">
        {{ t('tools.mail-domain-check.hints.existence') }}
      </p>
      <p class="prose">
        {{ t('tools.mail-domain-check.hints.alignment') }}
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

.servers {
  margin-top: var(--tb-space-3);
}

.consistency {
  margin-top: var(--tb-space-3);
}

.consistency__title {
  margin: 0 0 var(--tb-space-2);
  font-weight: 600;
}

.consistency__list {
  margin: 0;
  padding-left: var(--tb-space-4);
}
</style>
