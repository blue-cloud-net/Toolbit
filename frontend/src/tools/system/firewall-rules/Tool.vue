<script setup lang="ts">
/**
 * 防火墙规则生成工具页。
 *
 * 输入只存在于组件局部状态；离开页面即丢弃，**不写**任何浏览器存储。
 */
import { ElCheckbox } from 'element-plus/es/components/checkbox/index'
import 'element-plus/es/components/checkbox/style/css'
import { ElInput } from 'element-plus/es/components/input/index'
import 'element-plus/es/components/input/style/css'
import { ElOption, ElSelect } from 'element-plus/es/components/select/index'
import 'element-plus/es/components/select/style/css'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'

import DataTable, { type DataTableColumn, type DataTableRow } from '@/components/tool/DataTable.vue'
import ProductText from '@/components/tool/ProductText.vue'
import ResultPanel, { type ResultView } from '@/components/tool/ResultPanel.vue'
import RunBar from '@/components/tool/RunBar.vue'
import StatGrid, { type StatGridItem } from '@/components/tool/StatGrid.vue'
import ToolPageLayout from '@/components/tool/ToolPageLayout.vue'
import ToolPanel from '@/components/tool/ToolPanel.vue'
import WarningList from '@/components/tool/WarningList.vue'
import { useAutoRun } from '@/composables/useAutoRun'
import { useToolRun } from '@/composables/useToolRun'
import { EXAMPLES } from '@/tools/system/firewall-rules/example'

/** 一条规则。 */
interface FirewallRule {
  /** 动作。 */
  action: string
  /** 端口。 */
  port: string
  /** 协议。 */
  protocol: string
  /** 来源地址。 */
  source: string
  /** 说明。 */
  description: string
}

/** 后端 firewall-rules 工具的响应。 */
interface FirewallRulesResult {
  /** 防火墙工具。 */
  tool: string
  /** 场景。 */
  scenario: string
  /** 规则列表。 */
  rules: FirewallRule[]
  /** 可执行命令。 */
  commands: string[]
  /** 使用提示。 */
  notes: string[]
}

/** 常见问题条目。 */
interface FaqItem {
  q: string
  a: string
}

const { t, tm } = useI18n()

const tool = ref('ufw')
const scenario = ref('https')
const ports = ref('')
const protocol = ref('tcp')
const source = ref('')
// 初始化会清空宿主机上已有的规则：默认关闭，必须显式勾选。
const initialize = ref(false)

const { state, data, meta, error, run: execute, reset: resetRun } = useToolRun<FirewallRulesResult>({
  slug: 'firewall-rules',
})

const running = computed(() => state.value === 'loading')

/** 结果文本：可执行命令。 */
const resultText = computed(() => data.value?.commands.join('\n') ?? '')

/** 结果摘要：防火墙工具与场景。 */
const stats = computed<StatGridItem[]>(() => {
  const result = data.value
  if (!result) {
    return []
  }
  return [
    { label: t('tools.firewall-rules.results.tool'), value: result.tool, mono: true },
    { label: t('tools.firewall-rules.results.scenario'), value: result.scenario },
    { label: t('tools.firewall-rules.results.ruleCount'), value: String(result.rules.length) },
  ]
})

/** 规则表列定义。 */
const ruleColumns: DataTableColumn[] = [
  { key: 'action', label: t('tools.firewall-rules.results.action'), mono: true },
  { key: 'protocol', label: t('tools.firewall-rules.results.protocol'), mono: true },
  { key: 'port', label: t('tools.firewall-rules.results.port'), mono: true },
  { key: 'source', label: t('tools.firewall-rules.results.source'), mono: true },
  { key: 'description', label: t('tools.firewall-rules.results.description') },
]

/** 规则表行。 */
const ruleRows = computed<DataTableRow[]>(() =>
  (data.value?.rules ?? []).map((rule, index) => ({
    key: `${rule.action}-${rule.port}-${index}`,
    cells: {
      action: rule.action,
      protocol: rule.protocol,
      port: rule.port,
      source: rule.source || '—',
      description: rule.description,
    },
  })),
)

/** 结果页签：摘要 / 规则 / 命令 / 提示。 */
const views = computed<ResultView[]>(() => {
  const result = data.value
  if (!result) {
    return []
  }
  const list: ResultView[] = [
    { id: 'summary', label: t('tools.firewall-rules.views.summary') },
    { id: 'rules', label: t('tools.firewall-rules.views.rules') },
    { id: 'commands', label: t('tools.firewall-rules.views.commands') },
  ]
  if (result.notes.length > 0) {
    list.push({ id: 'notes', label: t('tools.firewall-rules.views.notes') })
  }
  return list
})

/** 当前页签；默认停在「摘要」。 */
const activeView = ref('summary')

const faq = computed<FaqItem[]>(() => tm('tools.firewall-rules.faq') as FaqItem[])

/** 运行当前输入。 */
function run(): void {
  void execute({
    tool: tool.value,
    scenario: scenario.value,
    ports: ports.value
      .split(',')
      .map((item) => item.trim())
      .filter((item) => item !== ''),
    protocol: protocol.value,
    source: source.value,
    initialize: initialize.value,
  })
}

// 输入变化后自动运行（catalog 的 autoRun 为 true 时生效）。
useAutoRun({
  slug: 'firewall-rules',
  run,
  watch: [tool, scenario, ports, protocol, source, initialize],
  enabled: () => true,
})

/** 重置表单与结果。 */
function reset(): void {
  tool.value = 'ufw'
  scenario.value = 'https'
  ports.value = ''
  protocol.value = 'tcp'
  source.value = ''
  initialize.value = false
  resetRun()
}

/** 填入指定示例。 */
function fillExample(index: number): void {
  const example = EXAMPLES[index]
  if (!example) {
    return
  }
  scenario.value = example.scenario
  resetRun()
}
</script>

<template>
  <ToolPageLayout
    slug="firewall-rules"
  >
    <template #panel>
      <ToolPanel>
        <template #input>
          <label class="field">
            <span class="field__label">{{ t('tools.firewall-rules.fields.tool') }}</span>
            <ElSelect
              v-model="tool"
              class="field__select"
              :aria-label="t('tools.firewall-rules.fields.tool')"
            >
              <ElOption
                :label="t('tools.firewall-rules.options.tool.ufw')"
                value="ufw"
              />
              <ElOption
                :label="t('tools.firewall-rules.options.tool.firewalld')"
                value="firewalld"
              />
              <ElOption
                :label="t('tools.firewall-rules.options.tool.iptables')"
                value="iptables"
              />
              <ElOption
                :label="t('tools.firewall-rules.options.tool.nftables')"
                value="nftables"
              />
            </ElSelect>
          </label>

          <label class="field">
            <span class="field__label">{{ t('tools.firewall-rules.fields.scenario') }}</span>
            <ElSelect
              v-model="scenario"
              class="field__select"
              :aria-label="t('tools.firewall-rules.fields.scenario')"
            >
              <ElOption
                :label="t('tools.firewall-rules.options.scenario.http')"
                value="http"
              />
              <ElOption
                :label="t('tools.firewall-rules.options.scenario.https')"
                value="https"
              />
              <ElOption
                :label="t('tools.firewall-rules.options.scenario.ssh')"
                value="ssh"
              />
              <ElOption
                :label="t('tools.firewall-rules.options.scenario.database')"
                value="database"
              />
              <ElOption
                :label="t('tools.firewall-rules.options.scenario.denyAll')"
                value="denyAll"
              />
              <ElOption
                :label="t('tools.firewall-rules.options.scenario.allowAll')"
                value="allowAll"
              />
            </ElSelect>
          </label>
        </template>

        <template #options>
          <label class="field field--grow">
            <span class="field__label">{{ t('tools.firewall-rules.fields.ports') }}</span>
            <ElInput
              v-model="ports"
              class="field__input tb-mono"
              placeholder="8080,8000-8100"
              autocomplete="off"
              :aria-label="t('tools.firewall-rules.fields.ports')"
            />
          </label>

          <label class="field">
            <span class="field__label">{{ t('tools.firewall-rules.fields.protocol') }}</span>
            <ElSelect
              v-model="protocol"
              class="field__select"
              :aria-label="t('tools.firewall-rules.fields.protocol')"
            >
              <ElOption
                :label="t('tools.firewall-rules.options.protocol.tcp')"
                value="tcp"
              />
              <ElOption
                :label="t('tools.firewall-rules.options.protocol.udp')"
                value="udp"
              />
              <ElOption
                :label="t('tools.firewall-rules.options.protocol.any')"
                value="any"
              />
            </ElSelect>
          </label>

          <label class="field field--grow">
            <span class="field__label">{{ t('tools.firewall-rules.fields.source') }}</span>
            <ElInput
              v-model="source"
              class="field__input tb-mono"
              placeholder="203.0.113.0/24"
              autocomplete="off"
              :aria-label="t('tools.firewall-rules.fields.source')"
            />
          </label>

          <label class="field field--check">
            <ElCheckbox
              v-model="initialize"
              :aria-label="t('tools.firewall-rules.fields.initialize')"
            >
              {{ t('tools.firewall-rules.fields.initialize') }}
            </ElCheckbox>
          </label>

          <p class="field__hint">
            {{ t('tools.firewall-rules.hints.commands') }}
          </p>

          <p class="field__hint">
            {{ t('tools.firewall-rules.hints.initialize') }}
          </p>
        </template>

        <template #footer>
          <RunBar
            :running="running"
            :examples="EXAMPLES"
            :slug="'firewall-rules'"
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
        :title="t('tools.firewall-rules.results.commands')"
        :views="views"
        hide-text
        @retry="run"
      >
        <template #view="{ viewId }">
          <StatGrid
            v-if="viewId === 'summary' && data"
            :items="stats"
          />

          <DataTable
            v-else-if="viewId === 'rules'"
            :columns="ruleColumns"
            :rows="ruleRows"
            copy-column="port"
          />

          <ProductText
            v-else-if="viewId === 'commands' && data"
            :label="t('tools.firewall-rules.views.commands')"
            :content="resultText"
            filename="firewall-rules.sh"
            mime="text/x-shellscript"
          />

          <WarningList
            v-else-if="viewId === 'notes'"
            :items="data?.notes"
            :label="t('tools.firewall-rules.results.note')"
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
