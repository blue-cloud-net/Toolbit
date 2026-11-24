<script setup lang="ts">
/**
 * 「下一步」卡片。
 *
 * 显示目标工具名、推荐原因与待交接字段预览；
 * 点击后必须先弹确认对话框，用户确认才跳转并暂存交接字段。
 *
 * 交接数据只走内存（`tools/handoff.ts`），不写存储、不进 URL。
 */
import { ElDialog } from 'element-plus/es/components/dialog/index'
import 'element-plus/es/components/dialog/style/css'
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'

import { handoffTargetPath, useHandoffStore } from '@/tools/handoff'

/** 待交接字段的预览项。 */
export interface NextStepField {
  /** 字段名（须落在交接白名单内）。 */
  key: string
  /** 展示用标签。 */
  label: string
  /** 字段值。 */
  value: string
}

defineOptions({ name: 'NextStepCard' })

const props = defineProps<{
  /** 目标工具 slug。 */
  target: string
  /** 目标工具名。 */
  title: string
  /** 推荐原因。 */
  reason: string
  /** 待交接字段。 */
  fields: NextStepField[]
  /** 确认对话框的说明文案。 */
  confirmText?: string
}>()

const { t } = useI18n()
const router = useRouter()
const handoff = useHandoffStore()

/** 是否展开确认对话框。 */
const confirming = ref(false)

/** 打开确认对话框。 */
function requestConfirm(): void {
  confirming.value = true
}

/** 关闭确认对话框。 */
function cancelConfirm(): void {
  confirming.value = false
}

/** 确认交接：暂存字段并跳转到目标工具。 */
function confirmHandoff(): void {
  const payload = Object.fromEntries(props.fields.map((field) => [field.key, field.value]))
  if (!handoff.stage(props.target, payload)) {
    confirming.value = false
    return
  }
  confirming.value = false
  void router.push(handoffTargetPath(props.target))
}
</script>

<template>
  <div class="next-step">
    <div class="next-step__head">
      <span class="next-step__badge">{{ t('tools.common.nextStep.title') }}</span>
      <span class="next-step__target">{{ title }}</span>
    </div>
    <p class="next-step__reason">
      <span class="next-step__reason-label">{{ t('tools.common.nextStep.reasonLabel') }}</span>
      {{ reason }}
    </p>
    <dl
      v-if="fields.length > 0"
      class="next-step__fields"
    >
      <div
        v-for="field in fields"
        :key="field.key"
        class="next-step__field"
      >
        <dt>{{ field.label }}</dt>
        <dd>{{ field.value }}</dd>
      </div>
    </dl>
    <button
      type="button"
      class="next-step__action"
      @click="requestConfirm"
    >
      {{ t('tools.common.nextStep.goto') }}
    </button>

    <ElDialog
      :model-value="confirming"
      :title="t('tools.common.nextStep.confirmTitle')"
      width="min(520px, calc(100vw - 32px))"
      align-center
      append-to-body
      destroy-on-close
      @close="cancelConfirm"
    >
      <p class="next-step__confirm-text">
        {{ confirmText ?? t('tools.common.nextStep.confirmHint') }}
      </p>
      <ul
        v-if="fields.length > 0"
        class="next-step__confirm-fields"
      >
        <li
          v-for="field in fields"
          :key="field.key"
        >
          <span class="next-step__confirm-label">{{ field.label }}</span>
          <span class="next-step__confirm-value">{{ field.value }}</span>
        </li>
      </ul>
      <template #footer>
        <button
          type="button"
          class="next-step__action next-step__action--ghost"
          @click="cancelConfirm"
        >
          {{ t('tools.common.nextStep.cancel') }}
        </button>
        <button
          type="button"
          class="next-step__action"
          @click="confirmHandoff"
        >
          {{ t('tools.common.nextStep.confirm') }}
        </button>
      </template>
    </ElDialog>
  </div>
</template>

<style scoped>
.next-step {
  display: flex;
  flex-direction: column;
  gap: var(--tb-space-2);
  padding: var(--tb-space-3);
  background: var(--tb-bg-elevated);
  border: 1px solid var(--tb-border);
  border-radius: var(--tb-radius-panel);
}

.next-step__head {
  display: flex;
  align-items: center;
  gap: var(--tb-space-2);
}

.next-step__badge {
  padding: 0 var(--tb-space-2);
  font-size: var(--tb-font-2xs);
  color: var(--tb-primary-contrast);
  background: var(--tb-primary);
  border-radius: var(--tb-radius-pill);
}

.next-step__target {
  font-size: var(--tb-font-sm);
  font-weight: 600;
  color: var(--tb-text-primary);
}

.next-step__reason {
  margin: 0;
  font-size: var(--tb-font-xs);
  color: var(--tb-text-secondary);
}

.next-step__reason-label {
  margin-right: var(--tb-space-1);
  color: var(--tb-text-tertiary);
}

.next-step__fields {
  display: flex;
  flex-wrap: wrap;
  gap: var(--tb-space-1) var(--tb-space-3);
  margin: 0;
}

.next-step__field {
  display: flex;
  align-items: baseline;
  gap: var(--tb-space-1);
  font-size: var(--tb-font-xs);
}

.next-step__field dt {
  color: var(--tb-text-tertiary);
}

.next-step__field dd {
  margin: 0;
  font-family: var(--tb-font-mono);
  color: var(--tb-text-primary);
  overflow-wrap: anywhere;
}

.next-step__action {
  align-self: flex-start;
  padding: var(--tb-space-1) var(--tb-space-3);
  font-size: var(--tb-font-xs);
  color: var(--tb-primary-contrast);
  background: var(--tb-primary);
  border: none;
  border-radius: var(--tb-radius-control);
  cursor: pointer;
}

.next-step__action--ghost {
  color: var(--tb-text-secondary);
  background: transparent;
  border: 1px solid var(--tb-border);
}

.next-step__confirm-text {
  margin: 0;
  font-size: var(--tb-font-xs);
  color: var(--tb-text-secondary);
}

.next-step__confirm-fields {
  margin: var(--tb-space-2) 0 0;
  padding: 0;
  list-style: none;
  font-size: var(--tb-font-xs);
}

.next-step__confirm-fields li {
  display: flex;
  gap: var(--tb-space-2);
  padding: var(--tb-space-1) 0;
  border-bottom: 1px solid var(--tb-border);
}

.next-step__confirm-label {
  min-width: 6rem;
  color: var(--tb-text-tertiary);
}

.next-step__confirm-value {
  font-family: var(--tb-font-mono);
  color: var(--tb-text-primary);
  overflow-wrap: anywhere;
}
</style>
