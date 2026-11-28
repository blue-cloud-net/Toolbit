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
import { localizeWarning } from '@/i18n/errors'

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

const { t, tm, te } = useI18n()

const domain = ref(DEFAULT_EXAMPLE.domain)
const selectors = ref(DEFAULT_EXAMPLE.selectors)
const servers = ref(DEFAULT_EXAMPLE.servers)

const { state, data, meta, error, run: execute, reset: resetRun } = useToolRun<MailDomainCheckResult>({
  slug: 'mail-domain-check',
})

const running = computed(() => state.value === 'loading')

/** 原始 JSON（作为「原文」视图）。 */
const rawJson = computed(() => (data.value ? JSON.stringify(data.value, null, 2) : ''))

/** 查询协议文案；词条缺失时回落到原始协议名。 */
function protoLabel(proto: string): string {
  const key = `tools.mail-domain-check.options.proto.${proto}`
  return te(key) ? t(key) : proto
}

/** 结论状态文案；词条缺失时回落到原始状态值。 */
function statusLabel(status: string | undefined): string {
  if (!status) {
    return '—'
  }
  const key = `tools.mail-domain-check.results.status_${status}`
  return te(key) ? t(key) : status
}

/** 跨服务器差异项文案：`mx` / `spf` / `dmarc` / `dkim:<selector>`。 */
function fieldLabel(field: string): string {
  if (field.startsWith('dkim:')) {
    return `${t('tools.mail-domain-check.results.dkim')} (${field.slice('dkim:'.length)})`
  }
  const key = `tools.mail-domain-check.results.${field}`
  return te(key) ? t(key) : field
}

/** 补充说明文案；词条缺失时回落到原始代码。 */
function noteLabel(note: string): string {
  const key = `tools.mail-domain-check.notes.${note}`
  return te(key) ? t(key) : note
}

/**
 * 结果总框**不**提供「复制全部」。
 *
 * 结果是「每台服务器的 MX/SPF/DMARC/DKIM 结论」拼成的多值报告：
 * 结论卡片与明细表已逐项提供复制手段，原始 JSON 由「原文」页签下载。
 */

/** 常见问题。 */
const faq = computed<FaqItem[]>(() => tm('tools.mail-domain-check.faq') as FaqItem[])

/** 结果页签：摘要 / 各服务器 / 明细 / 原文。 */
const views = computed<ResultView[]>(() => [
  { id: 'summary', label: t('tools.mail-domain-check.views.summary') },
  { id: 'servers', label: t('tools.mail-domain-check.views.servers') },
  { id: 'findings', label: t('tools.mail-domain-check.views.findings') },
  { id: 'raw', label: t('tools.mail-domain-check.views.raw') },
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
    {
      label: t('tools.mail-domain-check.results.domain'),
      value: result.domain,
      copyable: true,
    },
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

/** 一致性补充说明。 */
const consistencyNotes = computed(() => data.value?.consistency?.notes ?? [])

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
  const items: StatGridItem[] = [
    {
      label: t('tools.mail-domain-check.results.server'),
      value: report.server,
      copyable: true,
    },
    {
      label: t('tools.mail-domain-check.results.proto'),
      value: protoLabel(report.proto),
      mono: false,
    },
    { label: t('tools.mail-domain-check.results.latency'), value: `${report.latencyMs} ms` },
    { label: t('tools.mail-domain-check.results.queries'), value: String(report.queries) },
    {
      label: t('tools.mail-domain-check.results.mx'),
      value: report.mx ? statusLabel(report.mx.status) : '—',
      level: report.mx?.status === 'ok' ? 'success' : 'muted',
    },
    {
      label: t('tools.mail-domain-check.results.spf'),
      value: report.spf ? statusLabel(report.spf.status) : '—',
      level: report.spf?.status === 'ok' ? 'success' : 'muted',
    },
    {
      label: t('tools.mail-domain-check.results.dmarc'),
      value: report.dmarc ? statusLabel(report.dmarc.status) : '—',
      level: report.dmarc?.status === 'ok' ? 'success' : 'muted',
    },
    {
      label: t('tools.mail-domain-check.results.dkim'),
      value:
        report.dkim
          .map((item) => `${item.selector}: ${statusLabel(item.status)}`)
          .join('  ') || '—',
      wide: true,
    },
  ]
  if (report.error) {
    items.push({
      label: t('tools.mail-domain-check.results.serverError'),
      value: localizeWarning(report.error.code),
      level: 'danger',
      wide: true,
    })
  }
  return items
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
        :meta="meta"
        :error="error"
        :title="t('tools.mail-domain-check.results.title')"
        :views="views"
        :copyable="false"
        @retry="run"
      >
        <template #view="{ viewId }">
          <template v-if="viewId === 'summary' && data">
            <StatGrid :items="stats" />

            <div
              v-if="consistencyFields.length > 0 || consistencyNotes.length > 0"
              class="consistency"
            >
              <template v-if="consistencyFields.length > 0">
                <p class="consistency__title">
                  {{ t('tools.mail-domain-check.results.differences') }}
                </p>
                <ul class="consistency__list">
                  <li
                    v-for="field in consistencyFields"
                    :key="field"
                  >
                    {{ fieldLabel(field) }}
                  </li>
                </ul>
              </template>

              <template v-if="consistencyNotes.length > 0">
                <p class="consistency__title">
                  {{ t('tools.mail-domain-check.results.notes') }}
                </p>
                <ul class="consistency__list">
                  <li
                    v-for="note in consistencyNotes"
                    :key="note"
                  >
                    {{ noteLabel(note) }}
                  </li>
                </ul>
              </template>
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
