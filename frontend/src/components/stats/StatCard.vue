<script setup lang="ts">
/**
 * 统计数字卡。
 *
 * 统计页顶部的关键指标：实时在线、今日浏览、今日访客、累计浏览等。
 * 复用工具页的 [StatGrid](../../tool/StatGrid.vue) 视觉语言，
 * 但尺寸更大——统计页是**看板**，不是工具结果。
 */
withDefaults(
  defineProps<{
    /** 指标名（已本地化）。 */
    label: string
    /** 指标值；已格式化的字符串。 */
    value: string
    /** 补充说明。 */
    hint?: string
    /** 语义级别。 */
    level?: 'success' | 'danger' | 'warning' | 'info' | 'muted'
  }>(),
  { hint: '', level: 'info' },
)
</script>

<template>
  <div
    class="stat-card"
    :class="`stat-card--${level}`"
  >
    <p class="stat-card__label">
      {{ label }}
    </p>
    <p class="stat-card__value">
      {{ value }}
    </p>
    <p
      v-if="hint"
      class="stat-card__hint"
    >
      {{ hint }}
    </p>
  </div>
</template>

<style scoped>
.stat-card {
  display: flex;
  flex-direction: column;
  gap: var(--tb-space-1);
  padding: var(--tb-space-3) var(--tb-space-4);
  background: var(--tb-bg-elevated);
  border: 1px solid var(--tb-border);
  border-radius: var(--tb-radius-card);
}

.stat-card__label {
  margin: 0;
  font-size: var(--tb-font-xs);
  color: var(--tb-text-tertiary);
}

.stat-card__value {
  margin: 0;
  font-family: var(--tb-font-mono);
  font-size: var(--tb-font-2xl);
  font-weight: 600;
  line-height: 1.2;
  color: var(--tb-text);
}

.stat-card__hint {
  margin: 0;
  font-size: var(--tb-font-2xs);
  color: var(--tb-text-tertiary);
}

.stat-card--success .stat-card__value {
  color: var(--tb-success);
}

.stat-card--danger .stat-card__value {
  color: var(--tb-danger);
}

.stat-card--warning .stat-card__value {
  color: var(--tb-warning);
}

.stat-card--info .stat-card__value {
  color: var(--tb-info);
}
</style>
