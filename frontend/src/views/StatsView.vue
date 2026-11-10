<script setup lang="ts">
/**
 * 统计页。
 *
 * 展示公开的匿名统计：实时在线、今日与累计的浏览与访客、趋势与热门工具。
 *
 * 口径说明写在页面底部——统计指标都是**近似值**，
 * 不写清楚会让人误解（见 [docs/privacy.md](../../docs/privacy.md)）。
 */
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'

import CaveatList from '@/components/stats/CaveatList.vue'
import PopularTable from '@/components/stats/PopularTable.vue'
import StatCard from '@/components/stats/StatCard.vue'
import TrendChart from '@/components/stats/TrendChart.vue'
import { fetchStatsPopular, fetchStatsSummary, fetchStatsTrend } from '@/api/stats'
import { prefersReducedMotion, useStatsPolling } from '@/composables/useStatsPolling'
import type { StatsPopular, StatsRange, StatsSummary, StatsTrend } from '@/types/stats'

const { t } = useI18n()

const summary = ref<StatsSummary | null>(null)
const trend = ref<StatsTrend | null>(null)
const popular = ref<StatsPopular | null>(null)
const range = ref<StatsRange>('24h')
const loading = ref(true)
const error = ref('')

const reducedMotion = prefersReducedMotion()

/** 数字格式化：千分位。 */
function formatNumber(value: number): string {
  return value.toLocaleString()
}

/** 指标卡片。 */
const cards = computed(() => {
  const s = summary.value
  if (!s) {
    return []
  }
  return [
    {
      label: t('stats.cards.live'),
      value: formatNumber(s.liveVisitors),
      hint: t('stats.cards.liveHint'),
      level: 'success' as const,
    },
    {
      label: t('stats.cards.todayCalls'),
      value: formatNumber(s.todayCalls),
      level: 'info' as const,
    },
    {
      label: t('stats.cards.todayVisitors'),
      value: formatNumber(s.todayVisitors),
      level: 'info' as const,
    },
    {
      label: t('stats.cards.totalCalls'),
      value: formatNumber(s.totalCalls),
      level: 'muted' as const,
    },
    {
      label: t('stats.cards.totalVisitors'),
      value: formatNumber(s.totalVisitors),
      level: 'muted' as const,
    },
    {
      label: t('stats.cards.tools'),
      value: `${formatNumber(s.tools)} / ${formatNumber(s.categories)}`,
      hint: t('stats.cards.toolsHint'),
      level: 'muted' as const,
    },
  ]
})

/** 口径说明。 */
const caveats = computed(() => [
  t('stats.caveats.live'),
  t('stats.caveats.calls'),
  t('stats.caveats.visitors'),
  t('stats.caveats.crawler'),
  t('stats.caveats.retention'),
  t('stats.caveats.visitorKey'),
])

/** 拉取全部统计数据。 */
async function refresh(): Promise<void> {
  try {
    const [s, tr, p] = await Promise.all([
      fetchStatsSummary(),
      fetchStatsTrend(range.value),
      fetchStatsPopular(7, 20),
    ])
    summary.value = s.data
    trend.value = tr.data
    popular.value = p.data
    error.value = ''
  } catch (err) {
    error.value = err instanceof Error ? err.message : t('stats.loadFailed')
  } finally {
    loading.value = false
  }
}

/** 切换趋势区间。 */
async function onRangeChange(next: StatsRange): Promise<void> {
  range.value = next
  try {
    const tr = await fetchStatsTrend(next)
    trend.value = tr.data
  } catch (err) {
    error.value = err instanceof Error ? err.message : t('stats.loadFailed')
  }
}

onMounted(refresh)
useStatsPolling(refresh)
</script>

<template>
  <div class="stats-view">
    <header class="stats-view__header">
      <h1 class="stats-view__title">
        {{ t('stats.title') }}
      </h1>
      <p class="stats-view__subtitle">
        {{ t('stats.subtitle') }}
      </p>
    </header>

    <p
      v-if="error"
      class="stats-view__error"
      role="alert"
    >
      {{ error }}
    </p>

    <div class="stats-view__cards">
      <StatCard
        v-for="card in cards"
        :key="card.label"
        :label="card.label"
        :value="card.value"
        :hint="card.hint"
        :level="card.level"
      />
    </div>

    <section class="stats-view__panel">
      <div class="stats-view__panel-head">
        <h2 class="stats-view__panel-title">
          {{ t('stats.trend.title') }}
        </h2>
        <div
          class="stats-view__range"
          role="group"
          :aria-label="t('stats.trend.title')"
        >
          <button
            type="button"
            class="stats-view__range-btn"
            :class="{ 'is-active': range === '24h' }"
            :aria-pressed="range === '24h'"
            @click="onRangeChange('24h')"
          >
            {{ t('stats.trend.range24h') }}
          </button>
          <button
            type="button"
            class="stats-view__range-btn"
            :class="{ 'is-active': range === '30d' }"
            :aria-pressed="range === '30d'"
            @click="onRangeChange('30d')"
          >
            {{ t('stats.trend.range30d') }}
          </button>
        </div>
      </div>
      <TrendChart
        v-if="trend && trend.points.length > 0"
        :points="trend.points"
        :show-visitors="range === '30d'"
        :reduced-motion="reducedMotion"
      />
      <p
        v-else
        class="stats-view__empty"
      >
        {{ loading ? t('stats.loading') : t('stats.emptyTrend') }}
      </p>
    </section>

    <section class="stats-view__panel">
      <h2 class="stats-view__panel-title">
        {{ t('stats.popular.title') }}
      </h2>
      <PopularTable
        v-if="popular"
        :items="popular.items"
      />
      <p
        v-else
        class="stats-view__empty"
      >
        {{ loading ? t('stats.loading') : t('stats.emptyPopular') }}
      </p>
    </section>

    <CaveatList
      :title="t('stats.caveats.title')"
      :items="caveats"
    />
  </div>
</template>

<style scoped>
.stats-view {
  display: flex;
  flex-direction: column;
  gap: var(--tb-space-4);
}

.stats-view__header {
  display: flex;
  flex-direction: column;
  gap: var(--tb-space-1);
}

.stats-view__title {
  margin: 0;
  font-size: var(--tb-font-xl);
  color: var(--tb-text);
}

.stats-view__subtitle {
  margin: 0;
  font-size: var(--tb-font-sm);
  color: var(--tb-text-tertiary);
}

.stats-view__error {
  margin: 0;
  padding: var(--tb-space-2) var(--tb-space-3);
  border: 1px solid var(--tb-danger);
  border-radius: var(--tb-radius-control);
  color: var(--tb-danger);
  font-size: var(--tb-font-sm);
}

.stats-view__cards {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(11rem, 1fr));
  gap: var(--tb-space-3);
}

.stats-view__panel {
  display: flex;
  flex-direction: column;
  gap: var(--tb-space-3);
  padding: var(--tb-space-4);
  background: var(--tb-bg-elevated);
  border: 1px solid var(--tb-border);
  border-radius: var(--tb-radius-card);
}

.stats-view__panel-head {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: var(--tb-space-2);
}

.stats-view__panel-title {
  margin: 0;
  font-size: var(--tb-font-md);
  color: var(--tb-text);
}

.stats-view__range {
  display: flex;
  gap: var(--tb-space-1);
}

.stats-view__range-btn {
  padding: var(--tb-space-1) var(--tb-space-3);
  font-size: var(--tb-font-xs);
  color: var(--tb-text-secondary);
  background: var(--tb-bg-sunken);
  border: 1px solid var(--tb-border);
  border-radius: var(--tb-radius-control);
  cursor: pointer;
}

.stats-view__range-btn.is-active {
  color: var(--tb-primary-contrast);
  background: var(--tb-primary);
  border-color: var(--tb-primary);
}

.stats-view__empty {
  margin: 0;
  padding: var(--tb-space-4);
  font-size: var(--tb-font-sm);
  color: var(--tb-text-tertiary);
  text-align: center;
}
</style>
