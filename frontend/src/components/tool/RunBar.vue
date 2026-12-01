<script setup lang="ts">
/**
 * 运行栏：运行 / 重置 / 填入示例。
 *
 * 移动端吸底（`position: sticky`），桌面端跟随面板。
 *
 * 本组件**统一提供** `Ctrl / ⌘ + Enter` 运行快捷键（左侧提示文案即此键）：
 * 在 `window` 上以捕获阶段监听并 `stopPropagation()`，因此工具页与 `CodeEditor`
 * 里遗留的同名实现不会再执行，一次按键只触发一次运行。
 */
import { ElButton } from 'element-plus/es/components/button/index'
import 'element-plus/es/components/button/style/css'
import {
  ElDropdown,
  ElDropdownItem,
  ElDropdownMenu,
} from 'element-plus/es/components/dropdown/index'
import 'element-plus/es/components/dropdown/style/css'
import { computed, onBeforeUnmount, onMounted, useId } from 'vue'
import { useI18n } from 'vue-i18n'

const props = withDefaults(
  defineProps<{
    /** 是否正在运行。 */
    running?: boolean
    /** 是否可运行。 */
    disabled?: boolean
    /** 当前缺失的必填字段名称。 */
    missingFields?: string
    /** 是否显示示例按钮。 */
    showExample?: boolean
    /**
     * 示例列表；元素只需要 `label`。
     *
     * 长度 ≥ 2 时「填入示例」变成下拉菜单，否则是单按钮。
     */
    examples?: readonly { label: string }[]
    /**
     * 工具 slug；给出时菜单的**显示文本**取自语言包
     * （`tools.<slug>.examples[i].label`）。
     *
     * 示例**数据**（填入什么）仍来自 `examples`；显示文本属于 i18n，
     * 否则英文模式下菜单仍显示 example.ts 里的中文。
     */
    slug?: string
  }>(),
  { running: false, disabled: false, missingFields: undefined, showExample: true, examples: () => [], slug: undefined },
)

const emit = defineEmits<{
  /** 运行。 */
  run: []
  /** 重置。 */
  reset: []
  /** 填入示例（不区分下标，用于单一示例）。 */
  example: []
  /** 填入指定下标的示例。 */
  fill: [index: number]
}>()

const { t, tm } = useI18n()
const disabledHintId = useId()
const disabledHint = computed(() => props.missingFields
  ? t('tools.common.run.requiredFields', { fields: props.missingFields })
  : t('tools.common.run.required'))

/** 是否用下拉菜单形式展示示例。 */
const hasMenu = computed(() => props.examples.length > 1)

/**
 * 示例的显示文本。
 *
 * 优先取语言包里的 `tools.<slug>.examples[i].label`：
 * 示例数据在 example.ts（语言无关），显示文本在语言包（与语言相关）。
 * 词条缺失时回退到数据里的 label。
 */
const exampleLabels = computed<string[]>(() => {
  const fallback = props.examples.map((item) => item.label)
  if (!props.slug) {
    return fallback
  }
  const entries: unknown = tm(`tools.${props.slug}.examples`)
  if (!Array.isArray(entries)) {
    return fallback
  }
  const out: string[] = []
  for (let index = 0; index < props.examples.length; index += 1) {
    const entry = entries[index] as { label?: unknown } | null
    const label = entry?.label
    out.push(typeof label === 'string' && label !== '' ? label : (fallback[index] ?? ''))
  }
  return out
})

/** 点击下拉项：按 command 取回下标后 emit。 */
function onMenuCommand(key: string | number | object): void {
  const index = Number(key)
  if (!Number.isFinite(index)) {
    return
  }
  emit('fill', index)
}

/**
 * 单示例按钮：同时发出 `fill(0)` 与 `example`。
 *
 * 只有一个示例时按钮不是下拉菜单，此前只发 `example`：
 * 只监听 `fill` 的工具（传入单条 EXAMPLES）收不到任何事件，
 * 点「填入示例」毫无反应。
 *
 * 两个事件各发给一类工具（没有工具同时监听两者），
 * 因此不会重复填入。
 */
function fillSingleExample(): void {
  emit('fill', 0)
  emit('example')
}

/** 处理按键：`Ctrl / ⌘ + Enter` 触发运行（焦点在工具页任意控件内均有效）。 */
function onKeydown(event: KeyboardEvent): void {
  if (event.key !== 'Enter' || !(event.ctrlKey || event.metaKey)) {
    return
  }
  // 输入法组合中、正在运行或不可运行时都不触发。
  if (event.isComposing || props.running || props.disabled) {
    return
  }
  // 弹窗（如证书详情）内的按键不触发运行。
  const target = event.target
  if (target instanceof HTMLElement && target.closest('[role="dialog"]') !== null) {
    return
  }
  // 抢占该组合键，避免页面内遗留的实现重复运行。
  event.preventDefault()
  event.stopPropagation()
  emit('run')
}

onMounted(() => window.addEventListener('keydown', onKeydown, true))
onBeforeUnmount(() => window.removeEventListener('keydown', onKeydown, true))
</script>

<template>
  <div class="run-bar">
    <div
      v-if="disabled && !running"
      :id="disabledHintId"
      class="run-bar__disabled-hint"
      role="status"
    >
      {{ disabledHint }}
    </div>
    <div
      v-else
      class="run-bar__hint"
    >
      {{ t('tools.common.run.hint') }}
    </div>

    <div class="run-bar__actions">
      <ElButton
        size="default"
        @click="emit('reset')"
      >
        {{ t('common.actions.reset') }}
      </ElButton>
      <ElDropdown
        v-if="showExample && hasMenu"
        trigger="click"
        @command="onMenuCommand"
      >
        <ElButton size="default">
          {{ t('common.actions.example') }}
        </ElButton>
        <template #dropdown>
          <ElDropdownMenu>
            <ElDropdownItem
              v-for="(item, index) in examples"
              :key="index"
              :command="index"
            >
              {{ exampleLabels[index] ?? item.label }}
            </ElDropdownItem>
          </ElDropdownMenu>
        </template>
      </ElDropdown>
      <ElButton
        v-else-if="showExample"
        size="default"
        @click="fillSingleExample"
      >
        {{ t('common.actions.example') }}
      </ElButton>
      <ElButton
        type="primary"
        size="default"
        :loading="running"
        :disabled="disabled"
        :aria-describedby="disabled && !running ? disabledHintId : undefined"
        @click="emit('run')"
      >
        {{ running ? t('tools.common.run.running') : t('common.actions.run') }}
      </ElButton>
    </div>
  </div>
</template>

<style scoped>
.run-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--tb-space-3);
  padding: var(--tb-space-2) var(--tb-space-4);
  background: var(--tb-bg-elevated);
  border-top: 1px solid var(--tb-border);
}

.run-bar__hint,
.run-bar__disabled-hint {
  font-size: var(--tb-font-xs);
  color: var(--tb-text-tertiary);
}

.run-bar__actions {
  display: flex;
  gap: var(--tb-space-2);
}

@media (max-width: 720px) {
  .run-bar {
    position: sticky;
    bottom: 0;
    z-index: 10;
    flex-direction: column;
    align-items: stretch;
    gap: var(--tb-space-2);
    /* 手势条：吸底按钮要让出手势条高度，否则「运行」按钮贴在系统条上。 */
    padding-bottom: calc(var(--tb-space-2) + env(safe-area-inset-bottom, 0px));
  }

  .run-bar__hint {
    display: none;
  }

  .run-bar__actions {
    display: grid;
    grid-template-columns: 1fr 1fr 1fr;
  }
}
</style>
