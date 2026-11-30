<script setup lang="ts">
/**
 * UA 解析工具页。
 *
 * 把 User-Agent 串拆成浏览器、版本、操作系统、设备类型与渲染引擎。
 *
 * 输入只存在于组件局部状态；离开页面即丢弃，**不写**任何浏览器存储。
 */
import { ElInput } from 'element-plus/es/components/input/index'
import 'element-plus/es/components/input/style/css'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'

import KeyValueTable, { type KeyValueRow } from '@/components/tool/KeyValueTable.vue'
import ResultPanel from '@/components/tool/ResultPanel.vue'
import RunBar from '@/components/tool/RunBar.vue'
import StatGrid, { type StatGridItem } from '@/components/tool/StatGrid.vue'
import ToolPageLayout from '@/components/tool/ToolPageLayout.vue'
import ToolPanel from '@/components/tool/ToolPanel.vue'
import { useAutoRun } from '@/composables/useAutoRun'
import { useToolRun } from '@/composables/useToolRun'
import { EXAMPLES } from '@/tools/network/ua-header-parse/example'

/** 后端 ua-header-parse 工具的响应。 */
interface UAParserResult {
  /** 规范化后的 UA 串。 */
  userAgent: string
  /** 浏览器名称。 */
  browser: string
  /** 浏览器版本。 */
  browserVersion: string
  /** 操作系统名称。 */
  os: string
  /** 操作系统版本。 */
  osVersion: string
  /** 设备类型。 */
  deviceType: string
  /** 是否是爬虫。 */
  isBot: boolean
  /** 渲染引擎。 */
  engine: string
}

/** 常见问题条目。 */
interface FaqItem {
  q: string
  a: string
}

const { t, tm } = useI18n()

const userAgent = ref(
  'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36',
)

const { state, data, meta, error, run: execute, reset: resetRun } = useToolRun<UAParserResult>({
  slug: 'ua-header-parse',
})

const running = computed(() => state.value === 'loading')

/**
 * 是否可以运行：UA 串是唯一的必填输入。
 *
 * 只含空白的串没有解析价值，不必打到后端。
 */
const canRun = computed(() => userAgent.value.trim() !== '')

/** 摘要卡片：解析出的结构化字段（都是短值）。 */
const statItems = computed<StatGridItem[]>(() => {
  const result = data.value
  if (!result) {
    return []
  }
  const items: StatGridItem[] = [
    { label: t('tools.ua-header-parse.results.browser'), value: result.browser || '—' },
    {
      label: t('tools.ua-header-parse.results.browserVersion'),
      value: result.browserVersion || '—',
    },
    { label: t('tools.ua-header-parse.results.os'), value: result.os || '—' },
    { label: t('tools.ua-header-parse.results.osVersion'), value: result.osVersion || '—' },
    { label: t('tools.ua-header-parse.results.deviceType'), value: result.deviceType || '—' },
    { label: t('tools.ua-header-parse.results.engine'), value: result.engine || '—' },
  ]
  items.push({
    label: t('tools.ua-header-parse.results.isBot'),
    value: result.isBot ? t('common.states.yes') : t('common.states.no'),
    level: result.isBot ? 'warning' : 'success',
    mono: false,
  })
  return items
})

/**
 * 明细行：规范化后的完整 UA 串。
 *
 * UA 串很长，放进小卡片会被折成好几行；明细表按整行宽度展示，并自带逐行复制。
 */
const detailRows = computed<KeyValueRow[]>(() => {
  const result = data.value
  if (!result) {
    return []
  }
  return [
    {
      label: t('tools.ua-header-parse.results.userAgent'),
      value: result.userAgent || '—',
    },
  ]
})

const faq = computed<FaqItem[]>(() => tm('tools.ua-header-parse.faq') as FaqItem[])

/** 运行当前输入。 */
function run(): void {
  void execute({ userAgent: userAgent.value })
}

// 输入变化后自动运行（catalog 的 autoRun 为 true 时生效）。
useAutoRun({
  slug: 'ua-header-parse',
  run,
  watch: [userAgent],
  enabled: () => canRun.value,
})

/** 重置表单与结果。 */
function reset(): void {
  userAgent.value =
    'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36'
  resetRun()
}

/** 填入指定示例。 */
function fillExample(index: number): void {
  const example = EXAMPLES[index]
  if (!example) {
    return
  }
  userAgent.value = example.userAgent
  resetRun()
}
</script>

<template>
  <ToolPageLayout
    slug="ua-header-parse"
  >
    <template #panel>
      <ToolPanel>
        <template #input>
          <label class="field field--grow">
            <span class="field__label">{{ t('tools.ua-header-parse.fields.userAgent') }}</span>
            <ElInput
              v-model="userAgent"
              class="field__input tb-mono"
              type="textarea"
              :rows="4"
              autocomplete="off"
              :aria-label="t('tools.ua-header-parse.fields.userAgent')"
            />
          </label>
        </template>

        <template #options>
          <p class="field__hint">
            {{ t('tools.ua-header-parse.hints.output') }}
          </p>
        </template>

        <template #footer>
          <RunBar
            :running="running"
            :disabled="!canRun"
            :examples="EXAMPLES"
            :slug="'ua-header-parse'"
            @run="run"
            @reset="reset"
            @fill="fillExample"
          />
        </template>
      </ToolPanel>
    </template>

    <template #result>
      <ResultPanel
        :state="state"
        :meta="meta"
        :error="error"
        :title="t('tools.ua-header-parse.results.title')"
        :copyable="false"
        hide-text
        @retry="run"
      >
        <template #extra>
          <StatGrid :items="statItems" />

          <KeyValueTable
            class="ua-header-parse__detail"
            :rows="detailRows"
          />
        </template>
      </ResultPanel>
    </template>

    <template #faq>
      <dl class="faq">
        <template
          v-for="(item, index) in faq"
          :key="index"
        >
          <dt class="faq__q">
            {{ item.q }}
          </dt>
          <dd class="faq__a">
            {{ item.a }}
          </dd>
        </template>
      </dl>
    </template>
  </ToolPageLayout>
</template>

<style scoped>
.ua-header-parse__detail {
  margin-top: var(--tb-space-3);
}
</style>
