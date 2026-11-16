<script lang="ts">
/**
 * 可用图标名。
 *
 * 图标名是 **Iconify 名**，形如 `图标集:图标名`（如 `lucide:key`）。
 * 放在普通 `<script>` 块里以便导出类型：调用方（如侧栏）需要把
 * catalog 的 `icon` 字段映射到这个类型。
 *
 * 允许的图标集与图标数据见 `@/icons/sets.ts`；
 * 引用的图标名必须真实存在，否则 `scripts/gen-icon-data.mjs` 会失败。
 */
export type IconName = `${'lucide' | 'tabler'}:${string}`
</script>

<script setup lang="ts">
/**
 * 统一图标出口。
 *
 * 使用 **Iconify** 的离线渲染（`@iconify/vue/offline`）：图标数据随包打进产物，
 * 渲染时只读本地集合，**不联网、不引入图标字体**（规范禁止图标字体与 Web 字体）。
 *
 * 图标颜色继承 `currentColor`，因此色调体系（`--tb-tone-*`）照常生效。
 */
import { Icon } from '@iconify/vue/offline'

withDefaults(
  defineProps<{
    /** 图标名（Iconify 名）。 */
    name: IconName
    /** 边长（像素）。 */
    size?: number
  }>(),
  { size: 18 },
)
</script>

<template>
  <Icon
    class="icon"
    :icon="name"
    :width="size"
    :height="size"
  />
</template>

<style scoped>
.icon {
  display: block;
  flex: none;
}
</style>
