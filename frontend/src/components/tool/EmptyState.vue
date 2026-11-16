<script setup lang="ts">
/**
 * 空状态。
 *
 * 结果区 / 列表区在没有数据时的占位：图标 + 标题 + 提示。
 */
import { ElEmpty } from 'element-plus/es/components/empty/index'
import 'element-plus/es/components/empty/style/css'
import { useI18n } from 'vue-i18n'

import AppIcon from '@/components/common/AppIcon.vue'

withDefaults(
  defineProps<{
    /** 标题。 */
    title: string
    /** 补充提示。 */
    hint?: string
    /** 图标名。 */
    icon?: 'lucide:file-text' | 'lucide:search' | 'lucide:star' | 'lucide:clock'
  }>(),
  { hint: '', icon: 'lucide:file-text' },
)

const { t } = useI18n()
</script>

<template>
  <ElEmpty
    class="empty-state"
    :image-size="44"
  >
    <template #image>
      <span
        class="empty-state__icon"
        aria-hidden="true"
      >
        <AppIcon
          :name="icon"
          :size="24"
        />
      </span>
    </template>

    <template #description>
      <p class="empty-state__title">
        {{ title }}
      </p>
      <p
        v-if="hint"
        class="empty-state__hint"
      >
        {{ hint }}
      </p>
    </template>

    <slot />
    <span class="tb-sr-only">{{ t('common.states.empty') }}</span>
  </ElEmpty>
</template>

<style scoped>
.empty-state__icon {
  display: grid;
  place-items: center;
  width: 44px;
  height: 44px;
  color: var(--tb-text-tertiary);
  background: var(--tb-bg-sunken);
  border-radius: var(--tb-radius-control);
}

.empty-state__title {
  margin: 0;
  font-size: var(--tb-font-sm);
  font-weight: 600;
  color: var(--tb-text-secondary);
}

.empty-state__hint {
  margin: 0;
  font-size: var(--tb-font-xs);
  color: var(--tb-text-tertiary);
}
</style>
