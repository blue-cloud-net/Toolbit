<script setup lang="ts">
/**
 * DNS 服务器目录工具页。
 *
 * 列出常用公共 DNS 的 **UDP / TCP / DoT / DoH** 端点；
 * 键入即筛选（全部在**前端本地**完成，零延迟），每行地址可单独复制，
 * 也可一键跳到「DNS 查询」实测该端点。
 *
 * 本页**没有运行按钮**：目录是一次性取回的静态快照，键入即筛选。
 *
 * 工具输入（搜索词、筛选项）只存在于组件局部状态；离开页面即丢弃，**不写**任何浏览器存储。
 * 写进 `localStorage` 的只有**显示模式**这一条界面偏好（`toolbit.view.dns-servers`）。
 */
import { ElRadioButton, ElRadioGroup } from 'element-plus/es/components/radio/index'
import 'element-plus/es/components/radio/style/css'
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'

import DataTable, { type DataTableColumn, type DataTableRow } from '@/components/tool/DataTable.vue'
import FilterChips, { type FilterChipOption } from '@/components/tool/FilterChips.vue'
import NextStepCard, { type NextStepField } from '@/components/tool/NextStepCard.vue'
import ResultPanel from '@/components/tool/ResultPanel.vue'
import SearchField from '@/components/tool/SearchField.vue'
import StatGrid, { type StatGridItem } from '@/components/tool/StatGrid.vue'
import ToolPageLayout from '@/components/tool/ToolPageLayout.vue'
import ToolPanel from '@/components/tool/ToolPanel.vue'
import { useLiveFilter } from '@/composables/useLiveFilter'
import { toolName } from '@/tools/meta'
import {
  handoffCandidates,
  handoffFieldLabelKey,
  handoffReasonKey,
  type HandoffCandidate,
} from '@/tools/network/handoffMatrix'

import { EXAMPLES } from './example'
import ServerCards from './ServerCards.vue'
import type { DNSCardEndpoint, DNSServerEntry, DNSServersResult } from './types'

/** 显示模式：卡片（按服务商分组）或列表（逐行成表）。 */
type ViewMode = 'card' | 'list'

/** 显示模式的持久化键（界面偏好，非工具输入）。 */
const VIEW_MODE_STORAGE_KEY = 'toolbit.view.dns-servers'

/** 常见问题条目。 */
interface FaqItem {
  q: string
  a: string
}

/** 地区枚举（与后端 `DNSServerRegions` 对应）。 */
const REGIONS = ['china', 'asia', 'global']

/** 协议枚举（与后端 `DNSProtos` 对应）。 */
const PROTOS = ['udp', 'tcp', 'dot', 'doh']

/** 地址族枚举（与后端 `DNSServerFamilies` 对应）。 */
const FAMILIES = ['ipv4', 'ipv6', 'domain']

const { t, tm, locale } = useI18n()

const query = ref('')
/** 地区：单选，空串表示全部。 */
const region = ref('')
/** 协议：多选，空数组表示全部。 */
const selectedProtos = ref<string[]>([])
/** 地址族：多选，空数组表示全部。 */
const selectedFamilies = ref<string[]>([])

/** 显示模式；默认卡片模式。 */
const viewMode = ref<ViewMode>(loadViewMode())

/** 读取已保存的显示模式；无值或非法值回落到卡片模式。 */
function loadViewMode(): ViewMode {
  if (typeof localStorage === 'undefined') {
    return 'card'
  }
  try {
    return localStorage.getItem(VIEW_MODE_STORAGE_KEY) === 'list' ? 'list' : 'card'
  } catch {
    return 'card'
  }
}

/** 写入显示模式到 localStorage。 */
function saveViewMode(next: ViewMode): void {
  if (typeof localStorage === 'undefined') {
    return
  }
  try {
    localStorage.setItem(VIEW_MODE_STORAGE_KEY, next)
  } catch {
    // 存储不可用时忽略，不影响切换。
  }
}

/** 切换显示模式。 */
function onViewModeChange(next: string | number | boolean | undefined): void {
  viewMode.value = next === 'list' ? 'list' : 'card'
}

watch(viewMode, (next) => {
  saveViewMode(next)
})

/** 目录一次性取回；文本筛选在本地完成。 */
const { state, data, meta, error, filtered, reload } = useLiveFilter<
  DNSServerEntry,
  DNSServersResult
>({
  slug: 'dns-servers',
  query,
  select: (result) => result.servers,
  match: matchesQuery,
})

/**
 * 地区标签。
 *
 * 用**字面量键**而不是模板字面量：`usage.test.ts` 遇到模板字面量键会**整页跳过**，
 * 这会让本页的其它词条引用全部失去静态校验。
 */
const REGION_LABELS = computed<Record<string, string>>(() => ({
  china: t('tools.dns-servers.options.region.china'),
  asia: t('tools.dns-servers.options.region.asia'),
  global: t('tools.dns-servers.options.region.global'),
}))

/** 协议标签。 */
const PROTO_LABELS = computed<Record<string, string>>(() => ({
  udp: t('tools.dns-servers.options.proto.udp'),
  tcp: t('tools.dns-servers.options.proto.tcp'),
  dot: t('tools.dns-servers.options.proto.dot'),
  doh: t('tools.dns-servers.options.proto.doh'),
}))

/** 地址族标签。 */
const FAMILY_LABELS = computed<Record<string, string>>(() => ({
  ipv4: t('tools.dns-servers.options.family.ipv4'),
  ipv6: t('tools.dns-servers.options.family.ipv6'),
  domain: t('tools.dns-servers.options.family.domain'),
}))

/** 条目是否命中查询词。 */
function matchesQuery(entry: DNSServerEntry, term: string): boolean {
  if (term === '') {
    return true
  }
  const haystack = [entry.provider, entry.providerEn, entry.addr, entry.note, entry.proto]
  return haystack.some((value) => value.toLowerCase().includes(term))
}

/** 三组筛选叠加后的可见条目。 */
const visible = computed(() =>
  filtered.value.filter((entry) => {
    if (region.value !== '' && entry.region !== region.value) {
      return false
    }
    if (selectedProtos.value.length > 0 && !selectedProtos.value.includes(entry.proto)) {
      return false
    }
    if (selectedFamilies.value.length > 0 && !selectedFamilies.value.includes(entry.family)) {
      return false
    }
    return true
  }),
)

/** 按键分组计数（基于**文本筛选后**的条目）。 */
function countBy(entries: readonly DNSServerEntry[], pick: (entry: DNSServerEntry) => string) {
  const counts: Record<string, number> = {}
  for (const entry of entries) {
    const key = pick(entry)
    counts[key] = (counts[key] ?? 0) + 1
  }
  return counts
}

/** 地区计数。 */
const regionCounts = computed(() => countBy(filtered.value, (entry) => entry.region))

/** 协议计数。 */
const protoCounts = computed(() => countBy(filtered.value, (entry) => entry.proto))

/** 地址族计数。 */
const familyCounts = computed(() => countBy(filtered.value, (entry) => entry.family))

/** 地区筛选项；单选，空串表示「全部」。 */
const regionOptions = computed<FilterChipOption[]>(() => [
  {
    value: '',
    label: t('tools.dns-servers.options.region.all'),
    hint: String(filtered.value.length),
  },
  ...REGIONS.map((key) => ({
    value: key,
    label: REGION_LABELS.value[key] ?? key,
    hint: String(regionCounts.value[key] ?? 0),
  })),
])

/** 协议筛选项；多选。 */
const protoOptions = computed<FilterChipOption[]>(() =>
  PROTOS.map((key) => ({
    value: key,
    label: PROTO_LABELS.value[key] ?? key,
    hint: String(protoCounts.value[key] ?? 0),
  })),
)

/** 地址族筛选项；多选。 */
const familyOptions = computed<FilterChipOption[]>(() =>
  FAMILIES.map((key) => ({
    value: key,
    label: FAMILY_LABELS.value[key] ?? key,
    hint: String(familyCounts.value[key] ?? 0),
  })),
)

/** 可见条目里的服务商数（去重）。 */
const providerCount = computed(() => {
  const seen = new Set<string>()
  for (const entry of visible.value) {
    seen.add(entry.provider)
  }
  return seen.size
})

/** 统计卡片。 */
const stats = computed<StatGridItem[]>(() => {
  const dotCount = visible.value.filter((entry) => entry.proto === 'dot').length
  const dohCount = visible.value.filter((entry) => entry.proto === 'doh').length
  return [
    {
      label: t('tools.dns-servers.results.providers'),
      value: String(providerCount.value),
    },
    {
      label: t('tools.dns-servers.results.endpoints'),
      value: String(visible.value.length),
    },
    {
      label: t('tools.dns-servers.results.encrypted'),
      value: String(dotCount + dohCount),
      hint: t('tools.dns-servers.results.encryptedHint'),
    },
    {
      label: t('tools.dns-servers.results.dataVersion'),
      value: data.value?.dataVersion ?? '-',
    },
  ]
})

/** 表格列定义。 */
const columns = computed<DataTableColumn[]>(() => [
  { key: 'provider', label: t('tools.dns-servers.results.provider') },
  { key: 'providerEn', label: t('tools.dns-servers.results.providerEn'), mono: true },
  { key: 'proto', label: t('tools.dns-servers.results.proto') },
  // 地址列禁止换行：否则浏览器会把它压成竖排单字，长地址根本显示不全。
  { key: 'addr', label: t('tools.dns-servers.results.addr'), mono: true, nowrap: true },
  { key: 'family', label: t('tools.dns-servers.results.family') },
  { key: 'note', label: t('tools.dns-servers.results.note') },
])

/** 协议的语义级别：明文中性，TLS 警告色，HTTPS 成功色。 */
function protoLevel(proto: string): 'success' | 'warning' | 'info' | 'muted' {
  switch (proto) {
    case 'doh':
      return 'success'
    case 'dot':
      return 'warning'
    case 'tcp':
      return 'info'
    default:
      return 'muted'
  }
}

/** 选中的端点（协议 + 地址）。 */
const selected = ref<{ proto: string; addr: string } | null>(null)

/**
 * 表格行。
 *
 * 行尾不再挂「实测」链接：跳转改由**交接模块**完成
 * （选中一行 → 「下一步」卡片 → 确认对话框），URL 传参路径已移除。
 */
const rows = computed<DataTableRow[]>(() =>
  visible.value.map((entry) => {
    const key = `${entry.provider}-${entry.proto}-${entry.addr}`
    const isSelected = selected.value?.addr === entry.addr && selected.value?.proto === entry.proto
    return {
      key,
      badges: { proto: protoLevel(entry.proto) },
      cellLevels: isSelected ? { addr: 'success' } : undefined,
      cells: {
        provider: entry.provider,
        providerEn: entry.providerEn,
        proto: PROTO_LABELS.value[entry.proto] ?? entry.proto,
        addr: entry.addr,
        family: FAMILY_LABELS.value[entry.family] ?? entry.family,
        note: entry.note,
      },
    }
  }),
)

/** 行键 → 条目（点行时取回协议与地址）。 */
const entryByKey = computed(() => {
  const map = new Map<string, DNSServerEntry>()
  for (const entry of visible.value) {
    map.set(`${entry.provider}-${entry.proto}-${entry.addr}`, entry)
  }
  return map
})

/** 选中一个端点。 */
function selectEndpoint(proto: string, addr: string): void {
  selected.value = { proto, addr }
}

/** 列表模式：点行即选中。 */
function onRowClick(row: DataTableRow): void {
  const entry = entryByKey.value.get(row.key ?? '')
  if (entry) {
    selectEndpoint(entry.proto, entry.addr)
  }
}

/** 卡片模式：点「选用」即选中。 */
function onSelectEndpoint(endpoint: DNSCardEndpoint): void {
  selectEndpoint(endpoint.primaryProto, endpoint.addr)
}

/** 可交接的目标（把选中的 DNS 服务器带给 DNS 查询）。 */
const handoffList = computed(() =>
  handoffCandidates('dns-servers', {
    proto: selected.value?.proto ?? '',
    addr: selected.value?.addr ?? '',
  }),
)

/** 交接字段预览（供确认对话框展示）。 */
function handoffFields(candidate: HandoffCandidate): NextStepField[] {
  return Object.entries(candidate.fields).map(([key, value]) => ({
    key,
    label: t(handoffFieldLabelKey('dns-servers', key)),
    value,
  }))
}

/** 结果文本：可见端点逐行给出（制表符分隔）。 */
const resultText = computed(() =>
  visible.value
    .map(
      (entry) =>
        `${entry.provider}\t${entry.proto}\t${entry.addr}\t${entry.family}\t${entry.note}`,
    )
    .join('\n'),
)

/** 占位提示：直接用示例搜索词。 */
const placeholder = EXAMPLES.map((example) => example.query).join(' / ')

const faq = computed<FaqItem[]>(() => tm('tools.dns-servers.faq') as FaqItem[])
</script>

<template>
  <ToolPageLayout
    slug="dns-servers"
  >
    <template #panel>
      <ToolPanel>
        <template #input>
          <SearchField
            v-model="query"
            autofocus
            :label="t('tools.dns-servers.fields.query')"
            :placeholder="placeholder"
          />

          <div class="field">
            <span class="field__label">{{ t('tools.dns-servers.fields.region') }}</span>
            <FilterChips
              v-model="region"
              :options="regionOptions"
              :aria-label="t('tools.dns-servers.fields.region')"
            />
          </div>

          <div class="field">
            <span class="field__label">{{ t('tools.dns-servers.fields.proto') }}</span>
            <FilterChips
              :selected="selectedProtos"
              :options="protoOptions"
              :aria-label="t('tools.dns-servers.fields.proto')"
              @update:selected="selectedProtos = $event"
            />
          </div>

          <div class="field">
            <span class="field__label">{{ t('tools.dns-servers.fields.family') }}</span>
            <FilterChips
              :selected="selectedFamilies"
              :options="familyOptions"
              :aria-label="t('tools.dns-servers.fields.family')"
              @update:selected="selectedFamilies = $event"
            />
          </div>

          <p class="field__hint">
            {{ t('tools.dns-servers.hints.query') }}
          </p>
        </template>
      </ToolPanel>
    </template>

    <template #result>
      <ResultPanel
        :state="state"
        :text="resultText"
        :meta="meta"
        :error="error"
        :title="t('tools.dns-servers.results.list')"
        hide-text
        @retry="reload"
      >
        <template
          v-if="data"
          #extra
        >
          <div class="toolbar">
            <span class="toolbar__label">{{ t('tools.dns-servers.fields.view') }}</span>
            <ElRadioGroup
              :model-value="viewMode"
              size="small"
              :aria-label="t('tools.dns-servers.fields.view')"
              @update:model-value="onViewModeChange"
            >
              <ElRadioButton value="card">
                {{ t('tools.dns-servers.options.view.card') }}
              </ElRadioButton>
              <ElRadioButton value="list">
                {{ t('tools.dns-servers.options.view.list') }}
              </ElRadioButton>
            </ElRadioGroup>
          </div>

          <StatGrid :items="stats" />

          <ServerCards
            v-if="viewMode === 'card'"
            class="cards"
            :entries="visible"
            :proto-labels="PROTO_LABELS"
            :family-labels="FAMILY_LABELS"
            :region-labels="REGION_LABELS"
            :selected-addr="selected?.addr"
            @select="onSelectEndpoint"
          />

          <DataTable
            v-else
            class="table"
            :columns="columns"
            :rows="rows"
            :copy-column="'addr'"
            :empty="t('tools.dns-servers.results.empty')"
            clickable
            @row-click="onRowClick"
          />

          <p
            v-if="visible.length === 0"
            class="cards__empty"
          >
            {{ t('tools.dns-servers.results.empty') }}
          </p>

          <p class="handoff__hint">
            {{ t('tools.dns-servers.hints.handoff') }}
          </p>

          <NextStepCard
            v-for="candidate in handoffList"
            :key="candidate.target"
            class="handoff__card"
            :target="candidate.target"
            :title="toolName(candidate.target, locale)"
            :reason="t(handoffReasonKey('dns-servers', candidate.target))"
            :fields="handoffFields(candidate)"
          />
        </template>
      </ResultPanel>
    </template>

    <template #usage>
      <p class="prose">
        {{ t('tools.dns-servers.hints.output') }}
      </p>
      <p class="prose">
        {{ t('tools.dns-servers.hints.view') }}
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
/* 显示模式切换行：与统计卡片同排，右对齐。 */
.toolbar {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: var(--tb-space-2);
  margin-bottom: var(--tb-space-2);
}

.toolbar__label {
  font-size: var(--tb-font-xs);
  color: var(--tb-text-tertiary);
}

.table {
  margin-top: var(--tb-space-3);
}

.cards {
  margin-top: var(--tb-space-3);
}

.cards__empty {
  margin: var(--tb-space-3) 0 0;
  font-size: var(--tb-font-sm);
  color: var(--tb-text-tertiary);
  text-align: center;
}

.handoff__hint {
  margin: var(--tb-space-3) 0 0;
  font-size: var(--tb-font-xs);
  color: var(--tb-text-tertiary);
}

.handoff__card {
  display: block;
  margin-top: var(--tb-space-2);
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
