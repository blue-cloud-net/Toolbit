<script setup lang="ts">
/**
 * 首页：搜索 + 按分类分组的全部工具。
 *
 * 工具**按分类分组**展示，每个分组的标题可点击，进入该分类的工具列表页。
 */
import { ElCheckbox } from 'element-plus/es/components/checkbox/index'
import 'element-plus/es/components/checkbox/style/css'
import { ElInput, type InputInstance } from 'element-plus/es/components/input/index'
import 'element-plus/es/components/input/style/css'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'

import AppIcon from '@/components/common/AppIcon.vue'
import CategoryHeader from '@/components/discovery/CategoryHeader.vue'
import ToolCard from '@/components/discovery/ToolCard.vue'
import { useGlobalHotkeys } from '@/composables/useGlobalHotkeys'
import { useCatalogStore } from '@/stores/catalog'
import { isImplemented } from '@/tools'
import { buildSearchIndex, searchIndex } from '@/tools/searchIndex'
import type { ToolMeta } from '@/types/tools'

const { t } = useI18n()
const catalog = useCatalogStore()

const keyword = ref('')
const searchInput = ref<InputInstance | null>(null)

/** `/` 聚焦首页搜索框。 */
useGlobalHotkeys({
  focusSearch: () => searchInput.value?.input ?? null,
})

/** 是否只显示已上线的工具。 */
const onlyImplemented = ref(false)

const sortedCategories = computed(() => [...catalog.categories].sort((a, b) => a.order - b.order))

/** 已实现的工具数。 */
const implementedCount = computed(
  () => catalog.visibleTools.filter((tool) => isImplemented(tool.slug)).length,
)

/**
 * 尚未上线的工具数。
 *
 * 全部已上线时，「已上线 N / N」与「只看已上线」都成了空功夫：
 * 前者重复了标题旁的计数，后者筛选不出任何差异 —— 一并隐藏，
 * 让标题行只留下真正有信息量的内容。
 */
const pendingCount = computed(() => catalog.visibleTools.length - implementedCount.value)

/**
 * 搜索索引：命中名称、slug、描述与任务关键词，支持多词分词。
 *
 * 与命令面板共用 `searchIndex`：两处的搜索口径必须一致。
 */
const searchHits = computed(() => {
  const query = keyword.value.trim()
  if (query === '') {
    return null
  }
  const index = buildSearchIndex(catalog.visibleTools.map((tool) => tool.slug))
  return new Set(searchIndex(index, query).map((hit) => hit.slug))
})

/** 过滤工具：命中搜索索引（或没有关键词时全部命中）。 */
function matches(tool: ToolMeta): boolean {
  const hits = searchHits.value
  if (hits === null) {
    return true
  }
  return hits.has(tool.slug)
}

/** 命中过滤条件的工具总数（用于标题上的计数）。 */
const filteredCount = computed(
  () =>
    catalog.visibleTools.filter(
      (tool) => (!onlyImplemented.value || isImplemented(tool.slug)) && matches(tool),
    ).length,
)

/** 重新拉取目录（目录加载失败时的重试入口）。 */
async function retryCatalog(): Promise<void> {
  await catalog.load(true)
}

/**
 * 按分类分组的工具。
 *
 * 分类顺序跟随 catalog 的 `order`；组内按工具自身的 `order` 排列。
 * 未登记在 catalog 中的工具归入末尾的「其他」分组，避免漏掉。
 */
const groupedTools = computed(() => {
  const groups = sortedCategories.value
    .map((cat) => ({
      category: cat,
      tools: catalog
        .getToolsByCategory(cat.slug)
        .filter((tool) => (!onlyImplemented.value || isImplemented(tool.slug)) && matches(tool))
        .sort((a, b) => a.order - b.order),
    }))
    .filter((group) => group.tools.length > 0)

  const known = new Set(sortedCategories.value.map((cat) => cat.slug))
  const others = catalog.visibleTools
    .filter((tool) => !known.has(tool.category))
    .filter((tool) => (!onlyImplemented.value || isImplemented(tool.slug)) && matches(tool))
    .sort((a, b) => a.order - b.order)
  if (others.length > 0) {
    groups.push({
      category: {
        slug: '__other__',
        order: Number.MAX_SAFE_INTEGER,
        icon: 'lucide:file-text',
      },
      tools: others,
    })
  }

  return groups
})

const isSearching = computed(() => keyword.value.trim() !== '')
</script>

<template>
  <div class="home">
    <section class="home__hero">
      <h1 class="home__title">
        {{ t('home.title') }}
      </h1>
      <p class="home__subtitle">
        {{ t('home.subtitle') }}
      </p>

      <label class="home__search">
        <span class="tb-sr-only">{{ t('common.actions.search') }}</span>
        <ElInput
          ref="searchInput"
          v-model="keyword"
          class="home__search-input"
          :placeholder="t('home.searchPlaceholder')"
          :aria-label="t('common.actions.search')"
          clearable
        >
          <template #prefix>
            <AppIcon
              name="lucide:search"
              :size="16"
            />
          </template>
        </ElInput>
      </label>
    </section>

    <div
      v-if="catalog.error"
      class="home__error"
    >
      <p>
        {{ t('home.catalogFailed') }}
      </p>
      <ElButton
        size="small"
        @click="retryCatalog"
      >
        {{ t('common.actions.retry') }}
      </ElButton>
    </div>
    <p
      v-else-if="catalog.loading"
      class="home__loading"
    >
      {{ t('common.states.loading') }}…
    </p>

    <!-- 分类分组：标题可点进分类页，组内是工具卡片 -->
    <section
      v-else
      class="home__section"
    >
      <div class="home__section-head">
        <h2 class="home__section-title">
          {{ isSearching ? t('home.searchResultTitle') : t('home.toolsTitle') }}
        </h2>
        <span class="home__count">{{ t('home.toolCount', { count: filteredCount }) }}</span>
        <span
          v-if="pendingCount > 0"
          class="home__progress"
        >
          {{ t('home.enabledProgress', { done: implementedCount, total: catalog.visibleTools.length }) }}
        </span>
        <ElCheckbox
          v-if="pendingCount > 0"
          v-model="onlyImplemented"
          class="home__filter"
        >
          {{ t('home.enabledOnly') }}
        </ElCheckbox>
      </div>

      <p
        v-if="groupedTools.length === 0"
        class="home__empty"
      >
        {{ t('home.searchEmpty') }}
      </p>

      <div
        v-else
        class="home__groups"
      >
        <section
          v-for="group in groupedTools"
          :key="group.category.slug"
          class="home__group"
        >
          <CategoryHeader
            :category="group.category"
            :count="group.tools.length"
          />
          <div class="home__grid">
            <ToolCard
              v-for="tool in group.tools"
              :key="tool.slug"
              :tool="tool"
            />
          </div>
        </section>
      </div>
    </section>
  </div>
</template>

<style scoped>
.home {
  display: flex;
  flex-direction: column;
  gap: var(--tb-space-8);
}

.home__hero {
  display: flex;
  flex-direction: column;
  gap: var(--tb-space-2);
}

.home__title {
  margin: 0;
  font-size: var(--tb-font-3xl);
  font-weight: 700;
  letter-spacing: -0.01em;
}

.home__subtitle {
  margin: 0;
  color: var(--tb-text-secondary);
}

.home__search {
  margin-top: var(--tb-space-2);
  max-width: 480px;
}

.home__search-input {
  width: 100%;
}

/* 前置图标弱化到三级色：它是方位提示，不应与输入文本争抢注意力 */
.home__search-input :deep(.el-input__prefix) {
  color: var(--tb-text-tertiary);
}

.home__section {
  display: flex;
  flex-direction: column;
  gap: var(--tb-space-3);
}

/* 分组标题行：粘在顶栏下方，滚动时始终可见 */
.home__section-head {
  position: sticky;
  top: var(--tb-header-h);
  z-index: 5;
  display: flex;
  align-items: baseline;
  gap: var(--tb-space-2);
  margin: 0;
  padding: var(--tb-space-2) 0;
  background: var(--tb-bg);
}

.home__section-title {
  margin: 0;
  font-size: var(--tb-font-lg);
  font-weight: 600;
}

.home__count {
  font-size: var(--tb-font-xs);
  font-weight: 400;
  color: var(--tb-text-tertiary);
}

.home__progress {
  font-size: var(--tb-font-xs);
  font-weight: 400;
  color: var(--tb-text-tertiary);
}

.home__filter {
  margin-left: auto;
  font-size: var(--tb-font-sm);
  font-weight: 400;
  color: var(--tb-text-secondary);
}

/* 分类分组：每个分类一节，节内是工具网格 */
.home__groups {
  display: flex;
  flex-direction: column;
  gap: var(--tb-space-6);
}

.home__group {
  display: flex;
  flex-direction: column;
  gap: var(--tb-space-3);
}

.home__grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(min(var(--tb-card-grid-min), 100%), 1fr));
  gap: var(--tb-space-3);
}

.home__loading,
.home__empty,
.home__error {
  margin: 0;
  font-size: var(--tb-font-sm);
  color: var(--tb-text-tertiary);
}

.home__error {
  color: var(--tb-danger);
}
</style>
