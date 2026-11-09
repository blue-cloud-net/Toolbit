<script setup lang="ts">
/**
 * 工具页路由容器。
 *
 * 负责：解析目录元信息 → 懒加载工具组件 → 登记工具词条。
 */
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
  displayName,
  (name) => {
    if (meta.value) {
      setDocumentTitle(name)
    }
  },
  { immediate: true },
)

/** 工具词条的加载器（模块内静态 import 了双语 JSON）。 */
interface ToolModule {
  default: Component
  messages?: Record<Locale, Record<string, unknown>>
}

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

  loading.value = true
  try {
    const mod = (await loader()) as unknown as ToolModule
    if (mod.messages) {
      for (const lang of Object.keys(mod.messages) as Locale[]) {
        registerToolMessages(lang, props.slug, mod.messages[lang])
      }
    }
    toolComponent.value = mod.default
  } finally {
    loading.value = false
  }
}

watch(
  () => props.slug,
  () => {
    toolComponent.value = null
    if (implemented.value && !disabled.value) {
      prefs.recordRecent(props.slug)
    }
    void load()
  },
  { immediate: true },
)

// 目录数据就绪后才知道工具是否被禁用：此时补一次拦截。
watch(
  disabled,
  (isDisabled) => {
    if (isDisabled) {
      toolComponent.value = null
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
