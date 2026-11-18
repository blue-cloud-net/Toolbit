<script setup lang="ts">
/**
 * 配置凭据检查工具页。
 *
 * 输入只存在于组件局部状态；离开页面即丢弃，
 * **不写**任何浏览器存储（AGENTS.md §4.11）。
 */
import { ElSwitch } from 'element-plus/es/components/switch/index'
import 'element-plus/es/components/switch/style/css'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'

import CodeEditor from '@/components/tool/CodeEditor.vue'
import DataTable, {
  type DataTableCellLevel,
  type DataTableColumn,
  type DataTableRow,
} from '@/components/tool/DataTable.vue'
import FilterChips, { type FilterChipOption } from '@/components/tool/FilterChips.vue'
import ResultPanel, { type ResultView } from '@/components/tool/ResultPanel.vue'
import RunBar from '@/components/tool/RunBar.vue'
import StatGrid, { type StatGridItem } from '@/components/tool/StatGrid.vue'
import ToolPageLayout from '@/components/tool/ToolPageLayout.vue'
import ToolPanel from '@/components/tool/ToolPanel.vue'
import { useToolRun } from '@/composables/useToolRun'
import { EXAMPLES } from '@/tools/credentials/secret-scan/example'
import type { SecretFinding, SecretScanResult } from '@/types/credentials'

/** 常见问题条目。 */
interface FaqItem {
  q: string
  a: string
}

const { t, tm } = useI18n()

const content = ref('')
const highEntropy = ref(false)
const category = ref('')

const { state, data, meta, error, run: execute, reset: resetRun } = useToolRun<SecretScanResult>({
  slug: 'secret-scan',
})

const running = computed(() => state.value === 'loading')
const faq = computed<FaqItem[]>(() => tm('tools.secret-scan.faq') as FaqItem[])

/** 严重程度 → 语义色。 */
const SEVERITY_LEVELS: Record<string, DataTableCellLevel> = {
  high: 'danger',
  medium: 'warning',
  low: 'muted',
  info: 'info',
}

/** 类别 → 计数键。 */
const CATEGORY_COUNT_KEYS: Record<string, string> = {
  private_key: 'privateKey',
  token: 'token',
  password: 'password',
  url_credential: 'urlCredential',
  high_entropy: 'highEntropy',
}

/** 当前筛选下的发现条目。 */
const visibleFindings = computed<SecretFinding[]>(() => {
  const findings = data.value?.findings ?? []
  if (category.value === '') {
    return findings
  }
  return findings.filter((finding) => finding.category === category.value)
})

/** 摘要卡片：总数与各类计数。 */
const stats = computed<StatGridItem[]>(() => {
  if (!data.value) {
    return []
  }
  const items: StatGridItem[] = [
    {
      label: t('tools.secret-scan.results.total'),
      value: String(data.value.totalFindings),
      level: data.value.totalFindings > 0 ? 'danger' : 'success',
    },
  ]
  for (const [categorySlug, countKey] of Object.entries(CATEGORY_COUNT_KEYS)) {
    const count = (data.value.counts as unknown as Record<string, number>)[countKey] ?? 0
    items.push({
      label: t(`tools.secret-scan.options.categories.${categorySlug}`),
      value: String(count),
      level: count > 0 ? 'warning' : 'muted',
    })
  }
  return items
})

/** 类别筛选项；带各自条数。 */
const categoryOptions = computed<FilterChipOption[]>(() => {
  const options: FilterChipOption[] = [
    {
      value: '',
      label: t('tools.secret-scan.options.categories.all'),
      hint: String(data.value?.totalFindings ?? 0),
    },
  ]
  for (const categorySlug of Object.keys(CATEGORY_COUNT_KEYS)) {
    const countKey = CATEGORY_COUNT_KEYS[categorySlug] ?? ''
    const count = countKey
      ? ((data.value?.counts as unknown as Record<string, number> | undefined)?.[countKey] ?? 0)
      : 0
    options.push({
      value: categorySlug,
      label: t(`tools.secret-scan.options.categories.${categorySlug}`),
      hint: String(count),
    })
  }
  return options
})

/** 结果页签：摘要 / 发现清单。 */
const views = computed<ResultView[]>(() => [
  { id: 'summary' },
  { id: 'findings', label: t('tools.secret-scan.views.findings') },
])

/** 当前页签；默认停在「摘要」。 */
const activeView = ref('summary')

/** 发现表：位置、类别、严重程度、遮罩与建议。 */
const columns = computed<DataTableColumn[]>(() => [
  { key: 'position', label: t('tools.secret-scan.results.position'), mono: true },
  { key: 'category', label: t('tools.secret-scan.results.category') },
  { key: 'severity', label: t('tools.secret-scan.results.severity') },
  { key: 'mask', label: t('tools.secret-scan.results.mask'), mono: true },
  { key: 'hint', label: t('tools.secret-scan.results.hint') },
])

/** 发现行；遮罩列用等宽字体，完整值**永不出现**。 */
const rows = computed<DataTableRow[]>(() =>
  visibleFindings.value.map((finding, index) => ({
    key: `${index}-${finding.line}-${finding.column}-${finding.ruleId}`,
    cells: {
      position: `${finding.line}:${finding.column}`,
      category: t(`tools.secret-scan.options.categories.${finding.category}`),
      severity: t(`tools.secret-scan.options.severities.${finding.severity}`),
      mask: finding.mask,
      hint: t(`tools.secret-scan.options.hints.${finding.hint}`),
    },
    badges: { severity: SEVERITY_LEVELS[finding.severity] ?? 'muted' },
  })),
)

/** 结果文本：逐条给出位置与遮罩，便于复制核对。 */
const resultText = computed(() =>
  visibleFindings.value
    .map(
      (finding) =>
        `${finding.line}:${finding.column}\t${finding.category}\t${finding.severity}\t${finding.mask}`,
    )
    .join('\n'),
)

/** 截断提示。 */
const truncatedNote = computed(() => {
  if (!data.value?.truncated) {
    return ''
  }
  return t('tools.secret-scan.hints.truncated')
})

/** 高熵启发式的状态提示。 */
const entropyNote = computed(() => {
  if (!data.value) {
    return ''
  }
  return data.value.highEntropyEnabled
    ? t('tools.secret-scan.hints.highEntropyOn')
    : t('tools.secret-scan.hints.highEntropyOff')
})

/** 运行当前输入。 */
function run(): void {
  void execute({ content: content.value, highEntropy: highEntropy.value })
}

/** 重置表单与结果。 */
function reset(): void {
  content.value = ''
  highEntropy.value = false
  category.value = ''
  resetRun()
}

/** 填入示例。 */
function fillExample(index: number): void {
  const example = EXAMPLES[index]
  if (!example) {
    return
  }
  content.value = example.content
  highEntropy.value = example.highEntropy
  category.value = ''
  resetRun()
}
</script>

<template>
  <ToolPageLayout
    slug="secret-scan"
  >
    <template #panel>
      <ToolPanel>
        <template #input>
          <label class="field">
            <span class="field__label">{{ t('tools.secret-scan.fields.content') }}</span>
            <CodeEditor
              v-model="content"
              :label="t('tools.secret-scan.fields.content')"
              :max-rows="14"
              @run="run"
            />
          </label>
          <p class="field__hint">
            {{ t('tools.secret-scan.hints.content') }}
          </p>
        </template>

        <template #options>
          <div class="field">
            <span class="field__label">{{ t('tools.secret-scan.fields.highEntropy') }}</span>
            <ElSwitch
              v-model="highEntropy"
              :aria-label="t('tools.secret-scan.fields.highEntropy')"
            />
          </div>
          <p class="field__hint">
            {{ t('tools.secret-scan.hints.highEntropy') }}
          </p>
        </template>

        <template #footer>
          <RunBar
            :running="running"
            :examples="EXAMPLES"
            slug="secret-scan"
            @run="run"
            @reset="reset"
            @fill="fillExample"
          />
        </template>
      </ToolPanel>
    </template>

    <template #result>
      <ResultPanel
        v-model:active-view="activeView"
        :state="state"
        :text="resultText"
        :meta="meta"
        :error="error"
        :title="t('tools.secret-scan.results.title')"
        :views="views"
        @retry="run"
      >
        <template #view="{ viewId }">
          <template v-if="viewId === 'summary' && data">
            <StatGrid :items="stats" />

            <div class="section">
              <FilterChips
                v-model="category"
                :options="categoryOptions"
                :aria-label="t('tools.secret-scan.results.category')"
              />
            </div>

            <p class="prose">
              {{ t('tools.secret-scan.hints.limits') }}
            </p>
          </template>

          <DataTable
            v-else-if="viewId === 'findings' && data"
            class="table"
            :columns="columns"
            :rows="rows"
            :empty="t('tools.secret-scan.results.noFindings')"
          />
        </template>
      </ResultPanel>
      <p
        v-if="truncatedNote"
        class="prose"
      >
        {{ truncatedNote }}
      </p>
      <p
        v-if="entropyNote"
        class="prose"
      >
        {{ entropyNote }}
      </p>
    </template>

    <template #usage>
      <p class="prose">
        {{ t('tools.secret-scan.hints.privacy') }}
      </p>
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
.section {
  margin-top: var(--tb-space-4);
}
</style>
