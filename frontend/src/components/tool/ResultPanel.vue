<script setup lang="ts">
/**
 * 结果面板。
 *
 * 四态齐备；成功时滚动到视野内并通过 `aria-live` 播报。
 *
 * 结果以结构化组件（`DataTable` / `StatGrid` 等）呈现且覆盖同样内容时，
 * 工具页可置 `hide-text` 不再渲染原始文本块；此时 `text` **仅**作为
 * 复制 / 下载 / 回填的数据源，能力不随之消失。
 *
 * **分区渲染规则**：`views` 声明结果的分区（`id` + 可选的页签标题）。
 * - ≤ 2 个分区（常见的「摘要 + 产物」）**直接平铺**在同一页：摘要在上、产物在下，
 *   不渲染页签 —— 结果一眼可见，不必来回切页签。
 * - ≥ 3 个分区才渲染页签（页签标题来自 `views[].label`）。
 */
import { ElAlert } from 'element-plus/es/components/alert/index'
import 'element-plus/es/components/alert/style/css'
import { ElButton } from 'element-plus/es/components/button/index'
import 'element-plus/es/components/button/style/css'
import { ElTabPane, ElTabs } from 'element-plus/es/components/tabs/index'
import 'element-plus/es/components/tabs/style/css'
import { computed, inject, nextTick, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'

import { automaticRunKey } from '@/composables/runOrigin'

import CopyButton from '@/components/tool/CopyButton.vue'
import DownloadButton from '@/components/tool/DownloadButton.vue'
import EmptyState from '@/components/tool/EmptyState.vue'
import ErrorAlert from '@/components/tool/ErrorAlert.vue'
import LoadingSkeleton from '@/components/tool/LoadingSkeleton.vue'
import AppIcon from '@/components/common/AppIcon.vue'
import { localizeWarning, type LocalizedError } from '@/i18n/errors'
import type { Meta, Warning } from '@/types/api'
import type { RunState } from '@/composables/useToolRun'

/** 结论徽章。 */
export interface Verdict {
  /** 语义级别。 */
  level: 'success' | 'danger' | 'warning' | 'info'
  /** 结论文案。 */
  label: string
}

/** 结构化结果的一个视图。 */
export interface ResultView {
  /** 视图标识。 */
  id: string
  /** 页签标题；**可选**——平铺模式（≤ 2 个分区）不渲染页签，标题无人使用。 */
  label?: string
}

/** 当前选中的视图标识。 */
const activeView = defineModel<string>('activeView', { default: '' })

/** 实际展示的视图：优先取选中项，否则取第一个。 */
const currentView = computed(() => {
  const list = props.views
  if (list.length === 0) {
    return ''
  }
  const found = list.find((item) => item.id === activeView.value)
  return (found ?? list[0]!).id
})

/** 平铺视图：≤ 2 个分区时按顺序直接展示，不分页签。 */
const flatViews = computed(() => (props.views.length <= 2 ? props.views : []))

/** 选中视图。 */
function selectView(id: string): void {
  activeView.value = id
}

/** `ElTabs` 页签切换。 */
function onTabChange(name: string | number): void {
  selectView(String(name))
}

/** 结论级别 → 图标名。 */
const VERDICT_ICONS = {
  success: 'lucide:check',
  danger: 'lucide:circle-x',
  warning: 'lucide:triangle-alert',
  info: 'lucide:file-text',
} as const

const props = withDefaults(
  defineProps<{
    /** 四态之一。 */
    state: RunState
    /** 可复制的文本结果。 */
    text?: string
    /**
     * 是否在结果总框渲染「复制全部」。
     *
     * 总框复制**只对「整个结果就是一段可复制的文本」有意义**：
     * 产物在结果区里已有专门的复制按钮（`ProductText`、表格行内复制）时，
     * 总框再挂一个复制的是同一份内容，纯属重复；
     * 结果是一堆指标与表格时，拼接出来的文本也没有整体复制的价值。
     *
     * 因此默认开启（保持既有工具的观感），**没有整体复制价值**的工具
     * 显式传 `:copyable="false"` 关掉，改由具体项自己提供复制。
     */
    copyable?: boolean
    /** 结果标题；缺省使用「结果」。 */
    title?: string
    /** 执行元信息。 */
    meta?: Meta | null
    /** 流式端点单独返回的警告。 */
    streamWarnings?: Warning[]
    /** 错误。 */
    error?: LocalizedError | null
    /** 是否隐藏原始文本块；只影响展示，复制 / 下载仍使用 `text`。 */
    hideText?: boolean
    /** 结论徽章；由可验证类工具传入。 */
    verdict?: Verdict | null
    /** 「作为新输入」回调；工具页用 useToolRun 的 useAsInput 传入。 */
    useAsInput?: ((text: string) => boolean) | null
    /** 下载文件名；给出时在标题栏渲染下载按钮。 */
    downloadFilename?: string
    /**
     * 下载内容；缺省用 `text`。
     *
     * 工具的**正文**与**产物**不是同一份内容时（如「摘要 + 原始 JSON」），
     * 用它给出真正的产物，避免下载到的是摘要却挂了产物的文件名与 MIME。
     */
    downloadContent?: string
    /** 下载内容的 MIME 类型。 */
    downloadMime?: string
    /**
     * 下载内容的 Base64（原始字节）。
     *
     * 给出时下载按钮按**二进制**落盘（解码后还原字节），
     * 适用于结果不是合法 UTF-8 文本的工具（如编码转换、二进制解码）。
     */
    downloadBase64?: string
    /** 结构化视图；给出时在结果区渲染可切换的页签。 */
    views?: ResultView[]
  }>(),
  {
    text: '',
    copyable: true,
    title: undefined,
    meta: null,
    streamWarnings: () => [],
    error: null,
    hideText: false,
    verdict: null,
    useAsInput: null,
    downloadFilename: undefined,
    downloadContent: undefined,
    downloadMime: 'text/plain;charset=utf-8',
    downloadBase64: '',
    views: () => [],
  },
)

const emit = defineEmits<{
  /** 用户点击重试。 */
  retry: []
}>()

const { t } = useI18n()
const root = ref<HTMLElement | null>(null)
const automaticRun = inject(automaticRunKey, ref(false))

const heading = computed(() => props.title ?? t('tools.common.sections.result'))

/** 状态摘要，供 `aria-live` 播报。 */
const announcement = computed(() => {
  switch (props.state) {
    case 'loading':
      return t('tools.common.result.loading')
    case 'success':
      return t('tools.common.result.success')
    case 'error':
      return t('tools.common.result.error')
    default:
      return ''
  }
})

const warnings = computed(() =>
  (props.meta?.warnings ?? props.streamWarnings).map((w) => localizeWarning(w.code, w.params ?? {})),
)

const durationText = computed(() => {
  const ms = props.meta?.durationMs
  return typeof ms === 'number' ? t('tools.common.result.duration', { ms }) : ''
})

/**
 * 下载内容：优先用工具给出的产物，缺省用正文。
 *
 * 工具的正文（摘要、指标拼成的文本）与产物（原始 JSON、PEM……）
 * 不是同一份时，由 `downloadContent` 给出产物，避免下载到的是正文。
 */
const downloadPayload = computed(() => props.downloadContent ?? props.text)

/** 把结果回填到输入区。 */
function onUseAsInput(): void {
  props.useAsInput?.(props.text)
}

/**
 * 是否应当把结果区滚动到视野内。
 *
 * ⚠️ 自动运行的工具会连续触发：每次都强制滚动会把页面拽来拽去。
 * 因此只在结果区**确实不在视野内**时才滚动。
 */
function shouldScrollIntoView(): boolean {
  const el = root.value
  if (!el) {
    return false
  }
  const rect = el.getBoundingClientRect()
  const viewport = window.innerHeight
  return rect.bottom <= 0 || rect.top >= viewport
}

/**
 * 是否偏好减少动态效果。
 *
 * CSS 的 `prefers-reduced-motion` 规则**不能**保证覆盖
 * JS 显式请求的平滑滚动，因此这里单独判断。
 */
function prefersReducedMotion(): boolean {
  return (
    typeof window !== 'undefined' &&
    typeof window.matchMedia === 'function' &&
    window.matchMedia('(prefers-reduced-motion: reduce)').matches
  )
}

watch(
  () => props.state,
  async (next) => {
    if (automaticRun.value || (next !== 'success' && next !== 'error')) {
      return
    }
    await nextTick()
    if (!shouldScrollIntoView()) {
      return
    }
    root.value?.scrollIntoView({
      behavior: prefersReducedMotion() ? 'auto' : 'smooth',
      block: 'nearest',
    })
  },
)
</script>

<template>
  <section
    ref="root"
    class="result"
    :aria-label="heading"
  >
    <header class="result__head">
      <h2 class="result__title">
        {{ heading }}
      </h2>
      <div class="result__meta">
        <span
          v-if="durationText"
          class="result__duration"
        >{{ durationText }}</span>
        <DownloadButton
          v-if="downloadFilename && state === 'success' && (downloadPayload !== '' || downloadBase64 !== '')"
          :filename="downloadFilename"
          :content="downloadPayload"
          :base64="downloadBase64"
          :mime="downloadMime"
        />
        <ElButton
          v-if="useAsInput && state === 'success' && text !== ''"
          size="small"
          :title="t('tools.common.result.useAsInput')"
          @click="onUseAsInput"
        >
          {{ t('tools.common.result.useAsInput') }}
        </ElButton>
        <CopyButton
          v-if="copyable && state === 'success' && text !== ''"
          :text="text"
        />
      </div>
    </header>

    <p
      class="tb-sr-only"
      aria-live="polite"
    >
      {{ announcement }}
    </p>

    <ElAlert
      v-if="state === 'success' && warnings.length > 0"
      type="warning"
      :closable="false"
      show-icon
    >
      <ul class="result__warnings">
        <li
          v-for="(w, i) in warnings"
          :key="i"
        >
          {{ w }}
        </li>
      </ul>
    </ElAlert>

    <div
      v-if="verdict && state === 'success'"
      class="result__verdict"
      :class="`result__verdict--${verdict.level}`"
      role="status"
    >
      <AppIcon
        :name="VERDICT_ICONS[verdict.level]"
        :size="20"
      />
      <span class="result__verdict-label">{{ verdict.label }}</span>
    </div>

    <div
      v-if="$slots.summary && state === 'success'"
      class="result__summary"
    >
      <slot name="summary" />
    </div>

    <EmptyState
      v-if="state === 'idle'"
      :title="t('tools.common.result.idle')"
      :hint="t('tools.common.result.idleHint')"
      icon="lucide:file-text"
    />

    <template v-else-if="state === 'loading'">
      <slot name="loading" />
      <LoadingSkeleton
        :rows="4"
        variant="block"
      />
    </template>

    <ErrorAlert
      v-else-if="state === 'error'"
      :error="error ?? null"
      @retry="emit('retry')"
    />

    <template v-else>
      <!--
        没有分区：直接给文本结果。
      -->
      <template v-if="views.length === 0">
        <pre
          v-if="!hideText && text !== ''"
          class="result__output"
        ><code>{{ text }}</code></pre>
        <p
          v-else-if="!hideText"
          class="result__placeholder"
        >
          {{ t('tools.common.result.emptyOutput') }}
        </p>
      </template>

      <!--
        ≤ 2 个分区（摘要 / 产物）直接平铺：不分页签，摘要在上、产物在下。
        工具页按分区 id 分发内容，因此每个分区各渲染一个出口。
      -->
      <div
        v-else-if="flatViews.length > 0"
        class="result__sections"
      >
        <slot
          v-for="view in flatViews"
          :key="view.id"
          name="view"
          :view-id="view.id"
        />
      </div>

      <!--
        ≥ 3 个分区才分页签：页签标题取 `views[].label`。
      -->
      <ElTabs
        v-else
        class="result__tabs"
        :model-value="currentView"
        @tab-change="onTabChange"
      >
        <ElTabPane
          v-for="view in views"
          :key="view.id"
          :label="view.label ?? view.id"
          :name="view.id"
        >
          <slot
            v-if="view.id === currentView"
            name="view"
            :view-id="view.id"
          />
        </ElTabPane>
      </ElTabs>

      <slot name="extra" />
    </template>
  </section>
</template>

<style scoped>
.result {
  display: flex;
  flex-direction: column;
  gap: var(--tb-space-2);
  padding: var(--tb-space-4);
  background: var(--tb-bg-elevated);
  border: 1px solid var(--tb-border);
  border-radius: var(--tb-radius-panel);
  /* 顶部主色带：明确「以下是输出」，与输入区区分。 */
  border-top: 3px solid var(--tb-primary);
}

.result__head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--tb-space-2);
}

.result__title {
  margin: 0;
  font-size: var(--tb-font-base);
  font-weight: 600;
}

.result__meta {
  display: flex;
  align-items: center;
  gap: var(--tb-space-2);
}

.result__duration {
  font-size: var(--tb-font-xs);
  color: var(--tb-text-tertiary);
}

.result__placeholder {
  display: flex;
  flex-direction: column;
  gap: var(--tb-space-1);
  margin: 0;
  padding: var(--tb-space-6) 0;
  font-size: var(--tb-font-sm);
  color: var(--tb-text-tertiary);
  text-align: center;
}

.result__hint {
  font-size: var(--tb-font-xs);
}

.result__warnings {
  margin: 0;
  padding-left: var(--tb-space-4);
  font-size: var(--tb-font-xs);
  color: var(--tb-text-secondary);
}

.result__output {
  margin: 0;
  padding: var(--tb-space-3);
  overflow-x: auto;
  font-family: var(--tb-font-mono);
  font-size: var(--tb-font-sm);
  line-height: 1.6;
  color: var(--tb-text);
  white-space: pre-wrap;
  word-break: break-all;
  background: var(--tb-bg-sunken);
  border-radius: var(--tb-radius-control);
}

/* 结论徽章：大字结论，一眼可见。 */
.result__verdict {
  display: flex;
  align-items: center;
  gap: var(--tb-space-2);
  padding: var(--tb-space-3);
  font-size: var(--tb-font-lg);
  font-weight: 600;
  border: 1px solid;
  border-radius: var(--tb-radius-control);
}

.result__verdict--success {
  color: var(--tb-success);
  background: color-mix(in srgb, var(--tb-success) 12%, var(--tb-bg-elevated));
  border-color: color-mix(in srgb, var(--tb-success) 40%, var(--tb-border));
}

.result__verdict--danger {
  color: var(--tb-danger);
  background: color-mix(in srgb, var(--tb-danger) 12%, var(--tb-bg-elevated));
  border-color: color-mix(in srgb, var(--tb-danger) 40%, var(--tb-border));
}

.result__verdict--warning {
  color: var(--tb-warning);
  background: color-mix(in srgb, var(--tb-warning) 12%, var(--tb-bg-elevated));
  border-color: color-mix(in srgb, var(--tb-warning) 40%, var(--tb-border));
}

.result__verdict--info {
  color: var(--tb-info);
  background: color-mix(in srgb, var(--tb-info) 12%, var(--tb-bg-elevated));
  border-color: color-mix(in srgb, var(--tb-info) 40%, var(--tb-border));
}

.result__verdict-label {
  min-width: 0;
}

/* 汇总统计条：网络类工具的成败计数。 */
.result__summary {
  display: flex;
  flex-wrap: wrap;
  gap: var(--tb-space-2) var(--tb-space-4);
  padding: var(--tb-space-2) var(--tb-space-3);
  font-size: var(--tb-font-xs);
  background: var(--tb-bg-sunken);
  border: 1px solid var(--tb-border);
  border-radius: var(--tb-radius-control);
}

/* 多视图页签：间距交给 ElTabs，这里只保留外层间距。 */
.result__tabs {
  margin-top: var(--tb-space-1);
}

/* 平铺分区（摘要 + 产物）：上下排列，区块之间留白。 */
.result__sections {
  display: flex;
  flex-direction: column;
  gap: var(--tb-space-3);
  min-width: 0;
}
</style>
