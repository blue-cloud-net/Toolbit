<script setup lang="ts">
/**
 * Compose 配置生成工具页。
 *
 * 输入只存在于组件局部状态；离开页面即丢弃，**不写**任何浏览器存储。
 */
import { ElInput } from 'element-plus/es/components/input/index'
import 'element-plus/es/components/input/style/css'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'

import ProductText from '@/components/tool/ProductText.vue'
import ResultPanel, { type ResultView } from '@/components/tool/ResultPanel.vue'
import RunBar from '@/components/tool/RunBar.vue'
import StatGrid from '@/components/tool/StatGrid.vue'
import ToolPageLayout from '@/components/tool/ToolPageLayout.vue'
import ToolPanel from '@/components/tool/ToolPanel.vue'
import WarningList from '@/components/tool/WarningList.vue'
import { buildSummary } from '@/components/tool/summary'
import { useAutoRun } from '@/composables/useAutoRun'
import { useToolRun } from '@/composables/useToolRun'
import { EXAMPLES } from '@/tools/system/docker-compose-gen/example'

/** 一个服务定义。 */
interface ComposeService {
  /** 服务名。 */
  name: string
  /** 镜像名。 */
  image: string
  /** 端口映射。 */
  ports: string[]
  /** 环境变量。 */
  environment: Record<string, string>
  /** 卷挂载。 */
  volumes: string[]
  /** 依赖的服务。 */
  dependsOn: string[]
  /** 重启策略。 */
  restart: string
  /** 启动命令。 */
  command: string
}

/** 后端 docker-compose-gen 工具的响应。 */
interface DockerComposeResult {
  /** 配置内容。 */
  compose: string
  /** 服务数量。 */
  serviceCount: number
  /** 配置提示。 */
  warnings: string[]
}

/** 常见问题条目。 */
interface FaqItem {
  q: string
  a: string
}

const { t, tm } = useI18n()

const projectName = ref('demo')
const servicesJson = ref(
  '[\n  {\n    "name": "web",\n    "image": "nginx:alpine",\n    "ports": ["8080:80"]\n  }\n]',
)

const { state, data, meta, error, run: execute, reset: resetRun } = useToolRun<DockerComposeResult>({
  slug: 'docker-compose-gen',
})

const running = computed(() => state.value === 'loading')

/** 结果文本：配置内容。 */
const resultText = computed(() => data.value?.compose ?? '')

/** 摘要卡片：2 项关键字段。 */
const stats = computed(() =>
  buildSummary(
    data.value as unknown as Record<string, unknown> | null,
    [
      { key: 'serviceCount', label: t('tools.docker-compose-gen.results.serviceCount') },
      { key: 'warnings', label: t('tools.docker-compose-gen.results.warningCount'), format: (v) => (Array.isArray(v) ? String(v.length) : '0') },
    ],
    { yes: t('common.states.yes'), no: t('common.states.no') },
  ),
)

/** 结果页签：摘要 / 产物。 */
const views = computed<ResultView[]>(() => [
  { id: 'summary' },
  { id: 'compose' },
])

/** 当前页签；默认停在「摘要」。 */
const activeView = ref('summary')

const faq = computed<FaqItem[]>(() => tm('tools.docker-compose-gen.faq') as FaqItem[])

/** 服务定义的 JSON 校验结论。 */
const servicesError = ref('')

/**
 * 解析服务定义 JSON。
 *
 * ⚠️ 此前 catch 后直接把 services 置空并继续请求：
 * 后端只能报告「缺少服务」，真实的语法错误位置与原因全部丢失；
 * 自动运行还会在编辑过程中反复发这种请求。
 */
function parseServices(): ComposeService[] | null {
  const text = servicesJson.value.trim()
  if (text === '') {
    servicesError.value = t('tools.docker-compose-gen.errors.emptyServices')
    return null
  }
  let parsed: unknown
  try {
    parsed = JSON.parse(text)
  } catch (err) {
    servicesError.value = err instanceof Error ? err.message : t('tools.docker-compose-gen.errors.invalidJson')
    return null
  }
  if (!Array.isArray(parsed)) {
    servicesError.value = t('tools.docker-compose-gen.errors.notArray')
    return null
  }
  servicesError.value = ''
  return parsed as ComposeService[]
}

/** 运行当前输入。 */
function run(): void {
  if (projectName.value.trim() === '') {
    return
  }
  const services = parseServices()
  if (services === null) {
    // 输入非法：**不**发请求，保留用户编辑的内容。
    return
  }
  void execute({
    projectName: projectName.value,
    services,
    includeNetwork: true,
  })
}

// 输入变化后自动运行（catalog 的 autoRun 为 true 时生效）。
useAutoRun({
  slug: 'docker-compose-gen',
  run,
  watch: [projectName, servicesJson],
  enabled: () => projectName.value.trim() !== '' && servicesJson.value.trim() !== '',
})

/** 重置表单与结果。 */
function reset(): void {
  projectName.value = 'demo'
  servicesJson.value =
    '[\n  {\n    "name": "web",\n    "image": "nginx:alpine",\n    "ports": ["8080:80"]\n  }\n]'
  resetRun()
}

/** 填入指定示例。 */
function fillExample(index: number): void {
  const example = EXAMPLES[index]
  if (!example) {
    return
  }
  projectName.value = example.projectName
  resetRun()
}
</script>

<template>
  <ToolPageLayout
    slug="docker-compose-gen"
  >
    <template #panel>
      <ToolPanel>
        <template #input>
          <label class="field field--grow">
            <span class="field__label">{{ t('tools.docker-compose-gen.fields.projectName') }}</span>
            <ElInput
              v-model="projectName"
              class="field__input tb-mono"
              autocomplete="off"
              :aria-label="t('tools.docker-compose-gen.fields.projectName')"
              @keydown.enter.prevent="run"
            />
          </label>

          <label class="field field--grow">
            <span class="field__label">{{ t('tools.docker-compose-gen.fields.services') }}</span>
            <ElInput
              v-model="servicesJson"
              class="field__input tb-mono"
              type="textarea"
              :rows="10"
              autocomplete="off"
              :aria-label="t('tools.docker-compose-gen.fields.services')"
            />
          </label>

          <p
            v-if="servicesError"
            class="field__error"
            role="alert"
          >
            {{ servicesError }}
          </p>
          <p class="field__hint">
            {{ t('tools.docker-compose-gen.hints.services') }}
          </p>
        </template>

        <template #footer>
          <RunBar
            :running="running"
            :disabled="projectName.trim() === ''"
            :missing-fields="t('tools.docker-compose-gen.fields.projectName')"
            :examples="EXAMPLES"
            :slug="'docker-compose-gen'"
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
        :copyable="false"
        :text="resultText"
        :meta="meta"
        :error="error"
        :views="views"
        :title="t('tools.docker-compose-gen.results.compose')"
        @retry="run"
      >
        <template #view="{ viewId }">
          <template v-if="viewId === 'summary' && data">
            <StatGrid :items="stats" />

            <WarningList
              :items="data?.warnings"
              :label="t('tools.docker-compose-gen.results.warning')"
            />
          </template>

          <ProductText
            v-else-if="viewId === 'compose' && data"
            :label="t('tools.docker-compose-gen.views.compose')"
            :content="String(data.compose ?? '')"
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
