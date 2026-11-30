<script setup lang="ts">
/**
 * 证书透明度查询工具页。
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

import DataTable, { type DataTableColumn, type DataTableRow } from '@/components/tool/DataTable.vue'
import ResultPanel, { type ResultView } from '@/components/tool/ResultPanel.vue'
import RunBar from '@/components/tool/RunBar.vue'
import StatGrid from '@/components/tool/StatGrid.vue'
import ToolPageLayout from '@/components/tool/ToolPageLayout.vue'
import ToolPanel from '@/components/tool/ToolPanel.vue'
import { useToolRun } from '@/composables/useToolRun'
import { DEFAULT_EXAMPLE } from '@/tools/certificates/ct-search/example'

/** 一条 CT 日志记录。 */
interface CTEntry {
  /** 记录编号。 */
  id: number
  /** 签发 CA 名称。 */
  issuerName: string
  /** 证书 CN。 */
  commonName: string
  /** 证书全部名称。 */
  nameValue: string
  /** 生效时间。 */
  notBefore: string
  /** 失效时间。 */
  notAfter: string
  /** 日志写入时间。 */
  entryTimestamp: string
}

/** 后端 ct-search 工具的响应。 */
interface CTSearchResult {
  /** 被查询的域名。 */
  domain: string
  /** 实际使用的匹配方式。 */
  matchType: string
  /** 返回的条目数。 */
  count: number
  /** 匹配到的条目总数。 */
  totalCount: number
  /** 结果是否被截断。 */
  truncated: boolean
  /** 证书条目。 */
  entries: CTEntry[]
  /** 出现过的签发 CA。 */
  issuerNames: string[]
  /** 最早的生效时间。 */
  earliestNotBefore: string
  /** 最晚的失效时间。 */
  latestNotAfter: string
}

/** 常见问题条目。 */
interface FaqItem {
  q: string
  a: string
}

const { t, tm } = useI18n()

const domain = ref(DEFAULT_EXAMPLE.domain)
const matchType = ref<'exact' | 'contains' | 'wildcard'>(DEFAULT_EXAMPLE.matchType)
const limit = ref(DEFAULT_EXAMPLE.limit)

const { state, data, meta, error, run: execute, reset: resetRun } = useToolRun<CTSearchResult>({
  slug: 'ct-search',
})

const running = computed(() => state.value === 'loading')

/** 结果摘要：条目数与签发 CA 数。 */
const stats = computed(() => {
  const result = data.value
  if (!result) {
    return []
  }
  return [
    { label: t('tools.ct-search.results.count'), value: String(result.count) },
    { label: t('tools.ct-search.results.totalCount'), value: String(result.totalCount) },
    { label: t('tools.ct-search.results.issuerCount'), value: String(result.issuerNames.length) },
  ]
})

/** 表格列定义。 */
const columns = computed<DataTableColumn[]>(() => [
  { key: 'commonName', label: t('tools.ct-search.results.commonName'), mono: true },
  { key: 'issuerName', label: t('tools.ct-search.results.issuerName') },
  { key: 'notBefore', label: t('tools.ct-search.results.notBefore'), mono: true },
  { key: 'notAfter', label: t('tools.ct-search.results.notAfter'), mono: true },
])

/** 表格行。 */
const rows = computed<DataTableRow[]>(() =>
  (data.value?.entries ?? []).map((entry) => ({
    key: String(entry.id),
    cells: {
      commonName: entry.commonName || entry.nameValue,
      issuerName: entry.issuerName,
      notBefore: entry.notBefore,
      notAfter: entry.notAfter,
    },
  })),
)

/** 结果页签：摘要 / 证书列表。 */
const views = computed<ResultView[]>(() => {
  if (!data.value) {
    return []
  }
  return [
    { id: 'summary', label: t('tools.ct-search.views.summary') },
    { id: 'entries', label: t('tools.ct-search.views.entries') },
  ]
})

/** 当前页签；默认停在「摘要」。 */
const activeView = ref('summary')

const faq = computed<FaqItem[]>(() => tm('tools.ct-search.faq') as FaqItem[])

/** 运行当前输入。 */
function run(): void {
  void execute({ domain: domain.value, matchType: matchType.value, limit: limit.value })
}

/** 重置表单与结果。 */
function reset(): void {
  domain.value = DEFAULT_EXAMPLE.domain
  matchType.value = DEFAULT_EXAMPLE.matchType
  limit.value = DEFAULT_EXAMPLE.limit
  resetRun()
}
</script>

<template>
  <ToolPageLayout
    slug="ct-search"
    wide
  >
    <template #panel>
      <ToolPanel>
        <template #input>
          <label class="field">
            <span class="field__label">{{ t('tools.ct-search.fields.domain') }}</span>
            <ElInput
              v-model="domain"
              class="field__input"
              spellcheck="false"
              autocomplete="off"
              :aria-label="t('tools.ct-search.fields.domain')"
            />
          </label>

          <label class="field">
            <span class="field__label">{{ t('tools.ct-search.fields.matchType') }}</span>
            <ElSelect
              v-model="matchType"
              class="field__select"
              :aria-label="t('tools.ct-search.fields.matchType')"
            >
              <ElOption
                :label="t('tools.ct-search.options.exact')"
                value="exact"
              />
              <ElOption
                :label="t('tools.ct-search.options.contains')"
                value="contains"
              />
              <ElOption
                :label="t('tools.ct-search.options.wildcard')"
                value="wildcard"
              />
            </ElSelect>
          </label>
        </template>

        <template #options>
          <label class="field">
            <span class="field__label">{{ t('tools.ct-search.fields.limit') }}</span>
            <ElInputNumber
              v-model="limit"
              class="field__number"
              :min="1"
              :max="100"
            />
          </label>

          <p class="field__hint">
            {{ t('tools.ct-search.hints.matchType') }}
          </p>
        </template>

        <template #footer>
          <RunBar
            :running="running"
            :disabled="domain.trim() === ''"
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
        :text="''"
        :meta="meta"
        :error="error"
        :title="t('tools.ct-search.results.output')"
        :views="views"
        hide-text
        @retry="run"
      >
        <template #view="{ viewId }">
          <StatGrid
            v-if="viewId === 'summary' && data"
            :items="stats"
          />

          <DataTable
            v-else-if="viewId === 'entries' && data"
            class="table"
            :columns="columns"
            :rows="rows"
          />
        </template>
      </ResultPanel>
    </template>

    <template #usage>
      <p class="prose">
        {{ t('tools.ct-search.description') }}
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
