<script setup lang="ts">
/**
 * 统计趋势图。
 *
 * 用 `chart.js` 画折线图（调用数）与柱状图（访客数）。
 * `chart.js` 是**唯一允许**的图表库，且只在本组件内引入
 * （见 [docs/standards/01-frontend.md §11](../../../docs/standards/01-frontend.md)）。
 *
 * 只注册折线与柱状两种图表，不引入插件。
 */
import {
  BarController,
  BarElement,
  CategoryScale,
  Chart,
  LineController,
  LineElement,
  LinearScale,
  PointElement,
  Tooltip,
} from 'chart.js'
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'

import type { StatsTrendPoint } from '@/types/stats'

Chart.register(
  BarController,
  BarElement,
  CategoryScale,
  LineController,
  LineElement,
  LinearScale,
  PointElement,
  Tooltip,
)

const props = defineProps<{
  /** 趋势点；序列连续，缺失的时间段计数为 0。 */
  points: StatsTrendPoint[]
  /** 是否展示访客柱状（仅天粒度有访客数）。 */
  showVisitors?: boolean
  /** 是否禁用动画（`prefers-reduced-motion`）。 */
  reducedMotion?: boolean
}>()

const canvas = ref<HTMLCanvasElement | null>(null)
let chart: Chart | null = null

/** 图表的主色；跟随主题。 */
function readColors(): { text: string; border: string; grid: string } {
  if (typeof window === 'undefined') {
    return { text: '#4b5563', border: '#2563eb', grid: '#e5e7eb' }
  }
  const styles = getComputedStyle(document.documentElement)
  const pick = (name: string, fallback: string): string => {
    const value = styles.getPropertyValue(name).trim()
    return value === '' ? fallback : value
  }
  return {
    text: pick('--tb-text-secondary', '#4b5563'),
    border: pick('--tb-primary', '#2563eb'),
    grid: pick('--tb-border', '#e5e7eb'),
  }
}

/** 渲染图表。 */
function render(): void {
  const el = canvas.value
  if (!el) {
    return
  }
  chart?.destroy()

  const colors = readColors()
  const labels = props.points.map((p) => p.label)

  const datasets: ChartDatasetSpec[] = [
    {
      type: 'line',
      label: 'calls',
      data: props.points.map((p) => p.calls),
      borderColor: colors.border,
      backgroundColor: colors.border,
      borderWidth: 2,
      pointRadius: 0,
      tension: 0.25,
      fill: false,
    },
  ]

  if (props.showVisitors) {
    datasets.push({
      type: 'bar',
      label: 'visitors',
      data: props.points.map((p) => p.visitors),
      backgroundColor: colors.grid,
      borderColor: colors.border,
      borderWidth: 1,
      borderRadius: 2,
    })
  }

  chart = new Chart(el, {
    type: 'line',
    data: { labels, datasets },
    options: {
      responsive: true,
      maintainAspectRatio: false,
      animation: props.reducedMotion ? false : { duration: 200 },
      interaction: { mode: 'index', intersect: false },
      plugins: {
        tooltip: {
          enabled: true,
        },
      },
      scales: {
        x: {
          grid: { display: false },
          ticks: {
            color: colors.text,
            maxRotation: 0,
            autoSkip: true,
            maxTicksLimit: 6,
            callback(index) {
              const label = typeof index === 'number' ? labels[index] : undefined
              return label?.replace(/^(\d{4})-(\d{2}-\d{2})T(\d{2}:\d{2}):\d{2}Z$/, '$2 $3') ?? label
            },
          },
        },
        y: {
          beginAtZero: true,
          grid: { color: colors.grid },
          ticks: { color: colors.text, precision: 0 },
        },
      },
    },
  })
}

/** chart.js 的数据集类型（避免直接引用其内部类型路径）。 */
type ChartDatasetSpec = {
  type: 'line' | 'bar'
  label: string
  data: number[]
  borderColor: string
  backgroundColor: string
  borderWidth: number
  pointRadius?: number
  tension?: number
  fill?: boolean
  borderRadius?: number
}

onMounted(render)
watch(() => props.points, render, { deep: true })
watch(() => props.showVisitors, render)

onBeforeUnmount(() => {
  chart?.destroy()
  chart = null
})
</script>

<template>
  <div class="trend-chart">
    <canvas
      ref="canvas"
      role="img"
      aria-label="trend"
    />
  </div>
</template>

<style scoped>
.trend-chart {
  position: relative;
  width: 100%;
  height: 240px;
}

@media (max-width: 640px) {
  .trend-chart {
    height: 200px;
  }
}
</style>
