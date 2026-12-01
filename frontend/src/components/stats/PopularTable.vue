<script setup lang="ts">
/**
 * 热门工具表格。
 *
 * 复用工具页的 [DataTable](../../tool/DataTable.vue)：
 * 多记录结果**禁止**自造表格样式（见
 * [docs/standards/01-frontend.md §10](../../../docs/standards/01-frontend.md)）。
 */
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

import DataTable, { type DataTableColumn, type DataTableRow } from '@/components/tool/DataTable.vue'
import { categoryName, toolName } from '@/tools/meta'
import type { StatsPopularItem } from '@/types/stats'

const props = defineProps<{
  /** 热门工具条目。 */
  items: StatsPopularItem[]
}>()

const { t, locale } = useI18n()

/** 表格列定义。 */
const columns = computed<DataTableColumn[]>(() => [
  { key: 'slug', label: t('stats.columns.tool') },
  { key: 'category', label: t('stats.columns.category') },
  { key: 'calls', label: t('stats.columns.calls'), align: 'right' },
  { key: 'viewers', label: t('stats.columns.viewers'), align: 'right' },
  { key: 'successRate', label: t('stats.columns.successRate'), align: 'right' },
])

/** 表格行。 */
const rows = computed<DataTableRow[]>(() =>
  props.items.map((item) => ({
    key: item.slug,
    cells: {
      slug: toolName(item.slug, locale.value),
      category: categoryName(item.category, locale.value),
      calls: item.calls.toLocaleString(),
      viewers: item.viewers.toLocaleString(),
      successRate: `${(item.successRate * 100).toFixed(2)}%`,
    },
  })),
)
</script>

<template>
  <DataTable
    :columns="columns"
    :rows="rows"
    :empty="t('stats.emptyPopular')"
  />
</template>
