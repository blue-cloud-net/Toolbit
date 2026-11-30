<script setup lang="ts">
/**
 * 工具页路由容器。
 *
 * 负责：解析目录元信息 → 懒加载工具组件 → 登记工具词条。
 */
import { ElButton } from 'element-plus/es/components/button/index'
import 'element-plus/es/components/button/style/css'
import { computed, ref, shallowRef, watch, type Component } from 'vue'
import { useI18n } from 'vue-i18n'

import ToolPageLayout from '@/components/tool/ToolPageLayout.vue'
import { registerToolMessages, type Locale } from '@/i18n'
import { setDocumentTitle } from '@/router'
import { useCatalogStore } from '@/stores/catalog'
import { usePrefsStore } from '@/stores/prefs'
import { getToolLoader, isImplemented } from '@/tools'
import { toolName } from '@/tools/meta'

const props = defineProps<{
  /** 工具 slug。 */
  slug: string
}>()

const { t, locale } = useI18n()
const catalog = useCatalogStore()
const prefs = usePrefsStore()

const toolComponent = shallowRef<Component | null>(null)
const loading = ref(false)

const meta = computed(() => catalog.getTool(props.slug))
const implemented = computed(() => isImplemented(props.slug))
const known = computed(() => meta.value !== undefined)

/** 工具是否已被禁用（目录的 `enabled` 为 false）。 */
const disabled = computed(() => catalog.isDisabled(props.slug))

const displayName = computed(() => toolName(props.slug, locale.value))

/** 目录数据就绪后同步页面标题。 */
watch(
  [() => props.slug, () => catalog.loaded, known, displayName, locale],
  () => {
    const title = known.value ? displayName.value : catalog.loaded ? t('common.states.notFound') : ''
    if (title) {
      setDocumentTitle(title)
    }
  },
  { immediate: true },
)

/** 工具词条的加载器（模块内静态 import 了双语 JSON）。 */
interface ToolModule {
  default: Component
  messages?: Record<Locale, Record<string, unknown>>
}

/** 加载序号：只有**最新一次**加载可以写入状态。 */
let loadSeq = 0

/** 加载失败的原因；null 表示没有失败。 */
const loadError = ref<string | null>(null)

/** 加载工具组件与词条。 */
async function load(): Promise<void> {
  // 已禁用的工具不加载组件：后端同样会返回 TOOL_DISABLED。
  if (!implemented.value || disabled.value) {
    toolComponent.value = null
    return
  }
  const loader = getToolLoader(props.slug)
  if (!loader) {
    toolComponent.value = null
    return
  }

  // 捕获发起时的 slug 与加载序号：
  // 懒加载是异步的，「A 慢 B 快」时 A 的 import 可能晚于 B 完成，
  // 不校验就会把 A 的组件写进 B 的页面，并用 B 的 slug 登记 A 的词条。
  const slug = props.slug
  const seq = ++loadSeq

  loading.value = true
  loadError.value = null
  try {
    const mod = (await loader()) as unknown as ToolModule
    // 已有更新的加载发起、slug 已变、或工具已被禁用：丢弃本次结果。
    if (seq !== loadSeq || slug !== props.slug || disabled.value) {
      return
    }
    if (mod.messages) {
      for (const lang of Object.keys(mod.messages) as Locale[]) {
        registerToolMessages(lang, slug, mod.messages[lang])
      }
    }
    toolComponent.value = mod.default
  } catch (err) {
    // 分包加载失败（网络中断、旧页面引用已清理的 chunk）：
    // 此前只有 finally 没有 catch，void load 产生**未处理的拒绝**，
    // 页面最后落到仅有骨架的空工具页，用户没有重试入口。
    if (seq !== loadSeq || slug !== props.slug) {
      return
    }
    toolComponent.value = null
    loadError.value = err instanceof Error ? err.message : String(err)
  } finally {
    // 只有最新一次加载才负责结束 loading 状态。
    if (seq === loadSeq) {
      loading.value = false
    }
  }
}

watch(
  () => props.slug,
  () => {
    toolComponent.value = null
    loadError.value = null
    if (implemented.value && !disabled.value) {
      prefs.recordRecent(props.slug)
    }
    void load()
  },
  { immediate: true },
)

/** 重新加载工具组件（分包加载失败后的重试入口）。 */
function reload(): void {
  toolComponent.value = null
  loadError.value = null
  void load()
}

// 目录数据就绪后才知道工具是否被禁用：此时补一次拦截。
watch(
  disabled,
  (isDisabled) => {
    if (isDisabled) {
      // 让在途加载失效：禁止它回写组件与词条。
      loadSeq += 1
      toolComponent.value = null
      loading.value = false
      return
    }
    void load()
  },
)
</script>

<template>
  <div class="tool-view">
    <p
      v-if="!catalog.loaded && catalog.loading"
      class="tool-view__loading"
    >
      {{ t('common.states.loading') }}…
    </p>

    <div
      v-else-if="catalog.loaded && !known"
      class="tool-view__missing"
    >
      <h1 class="tool-view__missing-title">
        {{ t('common.states.notFound') }}
      </h1>
      <p class="tool-view__missing-hint">
        {{ t('common.states.notFoundHint') }}
      </p>
      <RouterLink :to="{ name: 'home' }">
        {{ t('common.actions.backHome') }}
      </RouterLink>
    </div>

    <div
      v-else-if="catalog.loaded && disabled"
      class="tool-view__missing"
    >
      <h1 class="tool-view__missing-title">
        {{ t('home.disabled') }}
      </h1>
      <p class="tool-view__missing-hint">
        {{ t('home.disabledHint') }}
      </p>
      <RouterLink :to="{ name: 'home' }">
        {{ t('common.actions.backHome') }}
      </RouterLink>
    </div>

    <p
      v-else-if="implemented && loading"
      class="tool-view__loading"
    >
      {{ t('common.states.loading') }}…
    </p>

    <div
      v-else-if="implemented && loadError"
      class="tool-view__missing"
    >
      <h1 class="tool-view__missing-title">
        {{ t('toolView.loadFailed') }}
      </h1>
      <p class="tool-view__missing-hint">
        {{ loadError }}
      </p>
      <div class="tool-view__actions">
        <ElButton
          type="primary"
          @click="reload"
        >
          {{ t('common.actions.retry') }}
        </ElButton>
        <RouterLink :to="{ name: 'home' }">
          {{ t('common.actions.backHome') }}
        </RouterLink>
      </div>
    </div>

    <component
      :is="toolComponent"
      v-else-if="implemented && toolComponent"
      :key="slug"
    />

    <ToolPageLayout
      v-else
      :slug="slug"
      :wide="meta?.wide ?? false"
    />
  </div>
</template>

<style scoped>
/* 工具页正文比站点容器窄一档：表单与结果不再被拉到全宽。
   首页与分类页仍按 `--tb-container-w` 排布。 */
.tool-view {
  max-width: var(--tb-tool-w);
  margin: 0 auto;
}

.tool-view__loading {
  padding: var(--tb-space-8) 0;
  font-size: var(--tb-font-sm);
  color: var(--tb-text-tertiary);
  text-align: center;
}

.tool-view__actions {
  display: flex;
  align-items: center;
  gap: var(--tb-space-3);
  margin-top: var(--tb-space-3);
}

.tool-view__missing {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: var(--tb-space-2);
  padding: var(--tb-space-12) var(--tb-space-4);
  text-align: center;
}

.tool-view__missing-title {
  margin: 0;
  font-size: var(--tb-font-xl);
}

.tool-view__missing-hint {
  margin: 0;
  color: var(--tb-text-secondary);
}
</style>
