<script setup lang="ts">
/**
 * 内联错误提示。
 *
 * 展示错误码 chip + 本地化文案 + 请求标识 + 重试按钮；
 * **禁止**只用弹窗。
 */
import { ElAlert } from 'element-plus/es/components/alert/index'
import 'element-plus/es/components/alert/style/css'
import { ElButton } from 'element-plus/es/components/button/index'
import 'element-plus/es/components/button/style/css'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

import type { LocalizedError } from '@/i18n/errors'

const props = withDefaults(
  defineProps<{
    /** 本地化后的错误。 */
    error: LocalizedError | null
    /** 是否显示重试按钮。 */
    retryable?: boolean
  }>(),
  { retryable: true },
)

const emit = defineEmits<{
  /** 用户点击重试。 */
  retry: []
}>()

const { t, te } = useI18n()

/**
 * 错误正文：按**当前语言**重新翻译。
 *
 * 错误对象保存的是错误码与参数，不是最终文案：
 * 切换语言时这里会重新插值，正文随之更新。
 */
const errorText = computed(() => {
  const error = props.error
  if (!error) {
    return ''
  }
  if (te(`errors.${error.code}`)) {
    return t(`errors.${error.code}`, error.params)
  }
  return error.text
})
</script>

<template>
  <ElAlert
    v-if="error"
    class="error-alert"
    type="error"
    :closable="false"
    show-icon
  >
    <template #title>
      <span class="error-alert__title">{{ t('tools.common.error.title') }}</span>
      <code class="error-alert__code">{{ error.code }}</code>
    </template>

    <p class="error-alert__text">
      {{ errorText }}
    </p>

    <div class="error-alert__foot">
      <span
        v-if="error.requestId"
        class="error-alert__request-id"
      >
        {{ t('tools.common.error.requestId') }}: <code>{{ error.requestId }}</code>
      </span>
      <ElButton
        v-if="retryable"
        size="small"
        @click="emit('retry')"
      >
        {{ t('tools.common.error.retry') }}
      </ElButton>
    </div>
  </ElAlert>
</template>

<style scoped>
.error-alert__title {
  font-size: var(--tb-font-sm);
  font-weight: 600;
}

.error-alert__code {
  margin-left: var(--tb-space-2);
  padding: 0 var(--tb-space-1);
  font-family: var(--tb-font-mono);
  font-size: 11px;
  color: var(--tb-danger);
  background: color-mix(in srgb, var(--tb-danger) 12%, transparent);
  border-radius: var(--tb-radius-pill);
}

.error-alert__text {
  margin: 0;
  font-size: var(--tb-font-sm);
  color: var(--tb-text);
}

.error-alert__foot {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--tb-space-2);
  margin-top: var(--tb-space-2);
}

.error-alert__request-id {
  font-size: 11px;
  color: var(--tb-text-tertiary);
}
</style>
