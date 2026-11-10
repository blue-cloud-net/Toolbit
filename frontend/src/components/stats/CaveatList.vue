<script setup lang="ts">
/**
 * 口径说明列表。
 *
 * 统计指标都是**近似值**，页面必须把口径写清楚：
 * 「实时在线」是 2 分钟窗口、「累计浏览」是调用次数而非页面 PV 等。
 *
 * 复用工具页的 [WarningList](../../tool/WarningList.vue) 视觉语言。
 */
withDefaults(
  defineProps<{
    /** 说明条目（已本地化）。 */
    items: string[]
    /** 列表标题。 */
    title?: string
  }>(),
  { title: '' },
)
</script>

<template>
  <section
    v-if="items.length > 0"
    class="caveat-list"
  >
    <h3
      v-if="title"
      class="caveat-list__title"
    >
      {{ title }}
    </h3>
    <ul class="caveat-list__items">
      <li
        v-for="(item, index) in items"
        :key="index"
        class="caveat-list__item"
      >
        {{ item }}
      </li>
    </ul>
  </section>
</template>

<style scoped>
.caveat-list {
  padding: var(--tb-space-3) var(--tb-space-4);
  background: var(--tb-bg-sunken);
  border: 1px solid var(--tb-border);
  border-radius: var(--tb-radius-card);
}

.caveat-list__title {
  margin: 0 0 var(--tb-space-2);
  font-size: var(--tb-font-sm);
  font-weight: 600;
  color: var(--tb-text);
}

.caveat-list__items {
  margin: 0;
  padding-left: var(--tb-space-4);
  display: flex;
  flex-direction: column;
  gap: var(--tb-space-1);
}

.caveat-list__item {
  font-size: var(--tb-font-xs);
  line-height: 1.6;
  color: var(--tb-text-secondary);
}
</style>
