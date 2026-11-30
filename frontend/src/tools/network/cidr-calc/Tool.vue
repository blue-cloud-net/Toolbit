<script setup lang="ts">
/**
 * CIDR 计算工具页。
 *
 * 结果用页签呈现：**概览**（统计卡片 + 地址区间条 + 前缀位图）、
 * **子网**（拆分 / 反推得到的 CIDR 列表）与
 * **地址**（展开得到的逐个地址列表，仅在勾选「展开地址」时出现）。
 *
 * 概览页分两段：统计卡片只放短值（数量、地址族、前缀），
 * 网段、掩码与地址区间等长值放进明细表，逐行可复制。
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

import CopyButton from '@/components/tool/CopyButton.vue'
import KeyValueTable, { type KeyValueRow } from '@/components/tool/KeyValueTable.vue'
import ResultPanel, { type ResultView } from '@/components/tool/ResultPanel.vue'
import RunBar from '@/components/tool/RunBar.vue'
import StatGrid, { type StatGridItem } from '@/components/tool/StatGrid.vue'
import ToolPageLayout from '@/components/tool/ToolPageLayout.vue'
import ToolPanel from '@/components/tool/ToolPanel.vue'
import { useAutoRun } from '@/composables/useAutoRun'
import { useToolRun } from '@/composables/useToolRun'

import AddressRangeBar from './AddressRangeBar.vue'
import { DEFAULT_EXAMPLE } from './example'
import PrefixBitmap from './PrefixBitmap.vue'

/** 后端 cidr-calc 工具的响应。 */
interface CIDRCalcResult {
  version: number
  network: string
  prefix: number
  mask: string
  firstAddress: string
  lastAddress: string
  broadcast: string
  firstUsable: string
  lastUsable: string
  hostCount: string
  totalAddresses: string
  cidrs: string[]
  range: string[]
  /** 展开的地址列表；仅 expand 为 true 时非空。 */
  addresses: string[]
  /** 待展开范围内的地址总数（十进制字符串）。 */
  addressCount: string
  /** 地址列表是否因超出上限而被截断。 */
  truncated: boolean
}

interface FaqItem {
  q: string
  a: string
}

/** 子网标签网格一次展示的上限；超出折叠。 */
const SUBNET_PREVIEW = 64

/** 展开地址列表一次展示的上限；超出折叠。 */
const ADDRESS_PREVIEW = 256

const { t, tm } = useI18n()

const mode = ref<'cidr' | 'range'>(DEFAULT_EXAMPLE.mode)
const cidr = ref(DEFAULT_EXAMPLE.cidr)
const start = ref(DEFAULT_EXAMPLE.start)
const end = ref(DEFAULT_EXAMPLE.end)
const split = ref(0)

/** 是否把地址范围展开成逐个地址列表。 */
const expand = ref(false)

/** 展开条数上限。 */
const limit = ref(1024)

/** 子网列表是否展开全部。 */
const showAllSubnets = ref(false)

/** 地址列表是否展开全部。 */
const showAllAddresses = ref(false)

const { state, data, meta, error, run: execute, reset: resetRun } =
  useToolRun<CIDRCalcResult>({ slug: 'cidr-calc' })

const running = computed(() => state.value === 'loading')

/** 结果页签：概览 + 子网（仅在有子网时出现）+ 地址（仅在展开时出现）。 */
const views = computed<ResultView[]>(() => {
  const list: ResultView[] = [{ id: 'overview', label: t('tools.cidr-calc.views.overview') }]
  const subnets = subnetList.value
  if (subnets.length > 0) {
    list.push({ id: 'subnets', label: t('tools.cidr-calc.views.subnets') })
  }
  if (addressList.value.length > 0) {
    list.push({ id: 'addresses', label: t('tools.cidr-calc.views.addresses') })
  }
  return list
})

/** 当前页签。 */
const activeView = ref('overview')

/** 子网列表：拆分结果优先，否则用范围反推结果。 */
const subnetList = computed<string[]>(() => {
  if (!data.value) {
    return []
  }
  if (data.value.cidrs.length > 0) {
    return data.value.cidrs
  }
  return data.value.range
})

/** 是否折叠了子网。 */
const subnetsTruncated = computed(
  () => subnetList.value.length > SUBNET_PREVIEW && !showAllSubnets.value,
)

/** 展示的子网。 */
const visibleSubnets = computed(() =>
  subnetsTruncated.value ? subnetList.value.slice(0, SUBNET_PREVIEW) : subnetList.value,
)

/** 地址列表：展开得到的逐个地址。 */
const addressList = computed<string[]>(() => data.value?.addresses ?? [])

/** 是否折叠了地址列表。 */
const addressesTruncated = computed(
  () => addressList.value.length > ADDRESS_PREVIEW && !showAllAddresses.value,
)

/** 展示的地址。 */
const visibleAddresses = computed(() =>
  addressesTruncated.value ? addressList.value.slice(0, ADDRESS_PREVIEW) : addressList.value,
)

/**
 * 概览统计卡片：只放**短值**（数量、地址族、前缀）。
 *
 * 网段、掩码、广播地址与可用区间这类长值放在明细表里，
 * 免得在小卡片里被截断。
 */
const stats = computed<StatGridItem[]>(() => {
  const value = data.value
  if (!value) {
    return []
  }
  const items: StatGridItem[] = [
    { label: t('tools.cidr-calc.results.prefix'), value: `/${value.prefix}` },
    {
      label: t('tools.cidr-calc.results.version'),
      value: `IPv${value.version}`,
    },
    { label: t('tools.cidr-calc.results.totalAddresses'), value: value.totalAddresses },
    { label: t('tools.cidr-calc.results.hostCount'), value: value.hostCount },
  ]
  if (value.addresses.length > 0) {
    items.push({
      label: t('tools.cidr-calc.results.addressCount'),
      value: value.addressCount,
    })
    if (value.truncated) {
      items.push({
        label: t('tools.cidr-calc.results.truncated'),
        value: t('common.states.yes'),
        level: 'warning',
        mono: false,
      })
    }
  }
  return items
})

/** 明细行：网段、掩码与地址区间等长值，逐行可复制。 */
const detailRows = computed<KeyValueRow[]>(() => {
  const value = data.value
  if (!value) {
    return []
  }
  const rows: KeyValueRow[] = [
    { label: t('tools.cidr-calc.results.network'), value: value.network },
    { label: t('tools.cidr-calc.results.mask'), value: value.mask },
    { label: t('tools.cidr-calc.results.firstAddress'), value: value.firstAddress },
    { label: t('tools.cidr-calc.results.lastAddress'), value: value.lastAddress },
  ]
  if (value.version === 4) {
    rows.push({ label: t('tools.cidr-calc.results.broadcast'), value: value.broadcast })
  }
  rows.push({
    label: t('tools.cidr-calc.results.usableRange'),
    value: `${value.firstUsable} – ${value.lastUsable}`,
  })
  return rows
})

const faq = computed<FaqItem[]>(() => tm('tools.cidr-calc.faq') as FaqItem[])

const canRun = computed(() =>
  mode.value === 'cidr'
    ? cidr.value.trim() !== ''
    : start.value.trim() !== '' && end.value.trim() !== '',
)

function run(): void {
  // 空白输入不发请求：按钮、快捷键与自动运行都走这里，统一在前端拦下。
  if (!canRun.value) {
    return
  }
  const payload =
    mode.value === 'cidr'
      ? { cidr: cidr.value, ...(split.value > 0 ? { split: split.value } : {}) }
      : { start: start.value, end: end.value }
  void execute({
    ...payload,
    ...(expand.value ? { expand: true, limit: limit.value } : {}),
  })
}

/** 输入变化后自动运行（catalog 的 autoRun 为 true 时生效）。 */
useAutoRun({
  slug: 'cidr-calc',
  run,
  watch: [mode, cidr, start, end, split, expand, limit],
  enabled: () => canRun.value,
})

function reset(): void {
  mode.value = DEFAULT_EXAMPLE.mode
  cidr.value = DEFAULT_EXAMPLE.cidr
  start.value = DEFAULT_EXAMPLE.start
  end.value = DEFAULT_EXAMPLE.end
  split.value = 0
  expand.value = false
  limit.value = 1024
  showAllSubnets.value = false
  showAllAddresses.value = false
  activeView.value = 'overview'
  resetRun()
}
</script>

<template>
  <ToolPageLayout
    slug="cidr-calc"
    name="CIDR 计算"
    wide
  >
    <template #panel>
      <ToolPanel>
        <template #input>
          <label class="field">
            <span class="field__label">{{ t('tools.cidr-calc.fields.mode') }}</span>
            <ElSelect
              v-model="mode"
              class="field__select"
              :aria-label="t('tools.cidr-calc.fields.mode')"
            >
              <ElOption
                :label="t('tools.cidr-calc.options.modeCidr')"
                value="cidr"
              />
              <ElOption
                :label="t('tools.cidr-calc.options.modeRange')"
                value="range"
              />
            </ElSelect>
          </label>

          <label
            v-if="mode === 'cidr'"
            class="field"
          >
            <span class="field__label">{{ t('tools.cidr-calc.fields.cidr') }}</span>
            <ElInput
              v-model="cidr"
              class="field__input"
              spellcheck="false"
              autocomplete="off"
            />
          </label>

          <template v-else>
            <label class="field">
              <span class="field__label">{{ t('tools.cidr-calc.fields.start') }}</span>
              <ElInput
                v-model="start"
                class="field__input"
                spellcheck="false"
                autocomplete="off"
              />
            </label>
            <label class="field">
              <span class="field__label">{{ t('tools.cidr-calc.fields.end') }}</span>
              <ElInput
                v-model="end"
                class="field__input"
                spellcheck="false"
                autocomplete="off"
              />
            </label>
          </template>
        </template>

        <template #options>
          <label
            v-if="mode === 'cidr'"
            class="field"
          >
            <span class="field__label">{{ t('tools.cidr-calc.fields.split') }}</span>
            <ElInputNumber
              v-model="split"
              class="field__number"
              :min="0"
              :max="128"
            />
          </label>

          <label class="field field--check">
            <ElCheckbox
              v-model="expand"
              :aria-label="t('tools.cidr-calc.fields.expand')"
            >
              {{ t('tools.cidr-calc.fields.expand') }}
            </ElCheckbox>
          </label>

          <label
            v-if="expand"
            class="field"
          >
            <span class="field__label">{{ t('tools.cidr-calc.fields.limit') }}</span>
            <ElInputNumber
              v-model="limit"
              class="field__number"
              :min="1"
              :max="4096"
              :aria-label="t('tools.cidr-calc.fields.limit')"
            />
          </label>

          <p
            v-if="expand"
            class="field__hint"
          >
            {{ t('tools.cidr-calc.hints.expand') }}
          </p>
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
        :meta="meta"
        :error="error"
        :title="t('tools.cidr-calc.results.output')"
        :views="views"
        :copyable="false"
        @retry="run"
      >
        <template #view="{ viewId }">
          <template v-if="viewId === 'overview'">
            <StatGrid :items="stats" />

            <KeyValueTable
              class="cidr-calc__detail"
              :rows="detailRows"
            />

            <section
              v-if="data"
              class="section"
            >
              <h3 class="section__title">
                {{ t('tools.cidr-calc.results.range') }}
              </h3>
              <AddressRangeBar
                :version="data.version"
                :network="data.network"
                :first-address="data.firstAddress"
                :last-address="data.lastAddress"
                :broadcast="data.broadcast"
                :first-usable="data.firstUsable"
                :last-usable="data.lastUsable"
              />
            </section>

            <section
              v-if="data"
              class="section"
            >
              <h3 class="section__title">
                {{ t('tools.cidr-calc.results.prefixBits') }}
              </h3>
              <PrefixBitmap
                :version="data.version"
                :prefix="data.prefix"
              />
              <p class="section__hint">
                {{ t('tools.cidr-calc.hints.bits', { prefix: data.prefix, bits: data.version === 4 ? 32 : 128 }) }}
              </p>
            </section>
          </template>

          <template v-else-if="viewId === 'addresses'">
            <div class="subnets">
              <div
                v-for="item in visibleAddresses"
                :key="item"
                class="subnet"
              >
                <span class="subnet__value tb-mono">{{ item }}</span>
                <CopyButton
                  :text="item"
                  size="small"
                />
              </div>
            </div>

            <p
              v-if="addressesTruncated"
              class="section__hint"
            >
              {{ t('tools.cidr-calc.hints.addressTruncated', {
                shown: ADDRESS_PREVIEW,
                total: addressList.length,
              }) }}
            </p>

            <ElButton
              v-if="addressesTruncated || (addressList.length > ADDRESS_PREVIEW && showAllAddresses)"
              size="small"
              @click="showAllAddresses = !showAllAddresses"
            >
              {{ showAllAddresses
                ? t('tools.cidr-calc.actions.collapse')
                : t('tools.cidr-calc.actions.showAll', { count: addressList.length }) }}
            </ElButton>
          </template>

          <template v-else>
            <div class="subnets">
              <div
                v-for="item in visibleSubnets"
                :key="item"
                class="subnet"
              >
                <span class="subnet__value tb-mono">{{ item }}</span>
                <CopyButton
                  :text="item"
                  size="small"
                />
              </div>
            </div>

            <p
              v-if="subnetsTruncated"
              class="section__hint"
            >
              {{ t('tools.cidr-calc.hints.subnetTruncated', {
                shown: SUBNET_PREVIEW,
                total: subnetList.length,
              }) }}
            </p>

            <ElButton
              v-if="subnetsTruncated || (subnetList.length > SUBNET_PREVIEW && showAllSubnets)"
              size="small"
              @click="showAllSubnets = !showAllSubnets"
            >
              {{ showAllSubnets
                ? t('tools.cidr-calc.actions.collapse')
                : t('tools.cidr-calc.actions.showAll', { count: subnetList.length }) }}
            </ElButton>
          </template>
        </template>
      </ResultPanel>
    </template>

    <template #usage>
      <p class="prose">
        {{ t('tools.cidr-calc.description') }}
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
.cidr-calc__detail {
  margin-top: var(--tb-space-3);
}

.section {
  margin-top: var(--tb-space-4);
}

.section__title {
  margin: 0 0 var(--tb-space-2);
  font-size: var(--tb-font-sm);
  font-weight: 600;
  color: var(--tb-text-secondary);
}

.section__hint {
  margin: var(--tb-space-2) 0 0;
  font-size: var(--tb-font-xs);
  color: var(--tb-text-tertiary);
}

.subnets {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(180px, 1fr));
  gap: var(--tb-space-1) var(--tb-space-2);
}

.subnet {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--tb-space-2);
  padding: var(--tb-space-1) var(--tb-space-2);
  font-size: var(--tb-font-xs);
  background: var(--tb-bg-sunken);
  border: 1px solid var(--tb-border);
  border-radius: var(--tb-radius-control);
}

.subnet__value {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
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
  font-weight: 600;
}

.faq__a {
  margin: 0 0 var(--tb-space-2);
  color: var(--tb-text-secondary);
}
</style>
