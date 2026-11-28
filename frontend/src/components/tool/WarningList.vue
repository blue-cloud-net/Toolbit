<script setup lang="ts">
/**
 * 提示列表。
 *
 * 工具结果里的**提示条目**——生成配置的警告、规则集的备注、格式转换的告警——
 * 本质是「一串短文本」，用单列表格逐条列出。
 *
 * 这类记录在多个工具里重复出现（`base64` / `encoding-convert` /
 * `docker-compose-gen` / `nginx-config` / `firewall-rules` /
 * `regex-build` / `regex-tester`），因此共用本组件，
 * 避免各工具各写一份列定义与表格样板。
 *
 * **默认不给每条提示配复制按钮**：提示是给人读的说明，不是产物 ——
 * 逐条复制既没有意义，也会让提示区显得像一堆按钮。需要整体复制的
 * 产物请走 `ResultPanel` 顶部或 `ProductText` 的复制按钮。
 *
 * 语义色与表格样式全部来自 `DataTable`，本组件不新增任何颜色。
 */
import DataTable, { type DataTableColumn, type DataTableRow } from '@/components/tool/DataTable.vue'
import { computed } from 'vue'

const props = withDefaults(
  defineProps<{
    /** 提示条目。 */
    items: readonly string[] | null | undefined
    /** 列标题（已本地化）。 */
    label: string
    /** 无数据时的提示文案；传空串则不渲染空状态。 */
    empty?: string
    /** 是否允许逐条复制；默认 `false`（说明类提示不需要复制）。 */
    copyable?: boolean
  }>(),
  { empty: '', copyable: false },
)

/** 列表列定义：单列，等宽字体。 */
const columns = computed<DataTableColumn[]>(() => [{ key: 'note', label: props.label, mono: true }])

/** 列表行：每条提示一行，行键用下标 + 内容避免重复。 */
const rows = computed<DataTableRow[]>(() =>
  (props.items ?? []).map((note, index) => ({
    key: `${index}-${note}`,
    cells: { note },
  })),
)
</script>

<template>
  <DataTable
    v-if="rows.length > 0"
    class="table"
    :columns="columns"
    :rows="rows"
    :copyable="copyable"
    :copy-column="copyable ? 'note' : undefined"
    :empty="empty"
  />
</template>
