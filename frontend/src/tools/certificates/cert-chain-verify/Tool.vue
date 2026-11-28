<script setup lang="ts">
/**
 * 证书链验证工具页。
 *
 * 证书内容只存在于组件局部状态；离开页面即丢弃，
 * **不写**任何浏览器存储（AGENTS.md §4.11）。
 */
import { ElInput } from 'element-plus/es/components/input/index'
import 'element-plus/es/components/input/style/css'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'

import MaterialInput from '@/components/tool/MaterialInput.vue'
import DataTable, { type DataTableColumn, type DataTableRow } from '@/components/tool/DataTable.vue'
import PlatformMaterialsCard from '@/components/tool/PlatformMaterialsCard.vue'
import ProductText from '@/components/tool/ProductText.vue'
import ResultPanel from '@/components/tool/ResultPanel.vue'
import RunBar from '@/components/tool/RunBar.vue'
import StatGrid, { type StatGridItem } from '@/components/tool/StatGrid.vue'
import ToolPageLayout from '@/components/tool/ToolPageLayout.vue'
import ToolPanel from '@/components/tool/ToolPanel.vue'
import { useToolRun } from '@/composables/useToolRun'
import {
  hostnameErrorKey,
  hostnameStatusKey,
  hostnameStatusLevel,
} from '@/tools/certificates/chainLinks'
import { DEFAULT_EXAMPLE } from '@/tools/certificates/cert-chain-verify/example'

/** 后端 cert-chain-verify 工具的响应。 */
interface ChainVerifyResult {
  valid: boolean
  errors: { code: string; message: string; depth: number }[]
  details: { subject: string; issuer: string; valid: boolean; reason: string }[]
  hostnameMatch: boolean
  hostnameError: string
  hostnameStatus: string
  chainPem: string
  implicitTrust: boolean
}

/** 常见问题条目。 */
interface FaqItem {
  q: string
  a: string
}

const { t, tm } = useI18n()

const bundle = ref('')
const bundleFormat = ref('auto')
const trustedRoots = ref('')
const trustedRootsFormat = ref('auto')
const atTime = ref('')
const host = ref('')
/** 「按目标平台需要哪些文件」卡片选中的平台。 */
const platform = ref('nginx')

const {
  state,
  data,
  meta,
  error,
  run: execute,
  reset: resetRun,
  bindInput,
  useAsInput,
} = useToolRun<ChainVerifyResult>({ slug: 'cert-chain-verify' })

/** 结果区的「作为新输入」：把结果回填到主输入框（仅内存，不写存储）。 */
bindInput((text) => {
  bundle.value = text
})

const running = computed(() => state.value === 'loading')

/** 结果文本。 */
const resultText = computed(() => {
  const result = data.value
  if (!result) {
    return ''
  }
  const head = [
    `${t('tools.cert-chain-verify.results.valid')}: ${result.valid}`,
    `${t('tools.cert-chain-verify.results.implicitTrust')}: ${result.implicitTrust}`,
    `${t('tools.cert-chain-verify.results.hostnameStatus')}: ${result.hostnameStatus}`,
  ]
  if (result.hostnameError) {
    head.push(`${t('tools.cert-chain-verify.results.hostnameError')}: ${result.hostnameError}`)
  }
  if (result.errors.length > 0) {
    head.push('')
    head.push(t('tools.cert-chain-verify.results.errors'))
    for (const item of result.errors) {
      head.push(`  [${item.depth}] ${item.code}: ${item.message}`)
    }
  }
  if (result.details.length > 0) {
    head.push('')
    head.push(t('tools.cert-chain-verify.results.details'))
    for (const item of result.details) {
      head.push(`  ${item.valid ? '✓' : '✗'} ${item.subject}`)
      if (!item.valid && item.reason) {
        head.push(`      ${item.reason}`)
      }
    }
  }
  return head.join('\n')
})

const faq = computed<FaqItem[]>(() => tm('tools.cert-chain-verify.faq') as FaqItem[])

/** 摘要统计卡片。 */
const stats = computed<StatGridItem[]>(() => {
  const result = data.value
  if (!result) {
    return []
  }
  const items: StatGridItem[] = [
    {
      label: t('tools.cert-chain-verify.results.valid'),
      value: result.valid ? t('tools.common.verdict.pass') : t('tools.common.verdict.fail'),
      level: result.valid ? ('success' as const) : ('danger' as const),
    },
    {
      label: t('tools.cert-chain-verify.results.hostnameStatus'),
      value: t(`tools.common.cert.hostname.${hostnameStatusKey(result.hostnameStatus)}`),
      level: hostnameStatusLevel(result.hostnameStatus),
    },
    {
      label: t('tools.cert-chain-verify.results.implicitTrust'),
      value: result.implicitTrust ? t('common.states.yes') : t('common.states.no'),
      level: result.implicitTrust ? ('warning' as const) : undefined,
    },
    {
      label: t('tools.cert-chain-verify.results.errorCount'),
      value: String(result.errors.length),
      level: result.errors.length > 0 ? ('danger' as const) : ('success' as const),
    },
  ]
  if (result.hostnameError) {
    items.push({
      label: t('tools.cert-chain-verify.results.hostnameError'),
      value: t(`tools.common.cert.hostname.error.${hostnameErrorKey(result.hostnameError)}`),
      level: 'danger',
    })
  }
  return items
})

/** 错误表格列定义。 */
const errorColumns = computed<DataTableColumn[]>(() => [
  { key: 'depth', label: t('tools.cert-chain-verify.results.depth'), mono: true, align: 'right' },
  { key: 'code', label: t('tools.cert-chain-verify.results.code'), mono: true },
  { key: 'message', label: t('tools.cert-chain-verify.results.message') },
])

/** 错误表格行。 */
const errorRows = computed<DataTableRow[]>(() =>
  (data.value?.errors ?? []).map((item, index) => ({
    key: `${item.depth}-${index}`,
    level: 'danger' as const,
    cells: {
      depth: String(item.depth),
      code: item.code,
      message: item.message,
    },
  })),
)

/** 逐级明细表格列定义。 */
const detailColumns = computed<DataTableColumn[]>(() => [
  { key: 'subject', label: t('tools.cert-chain-verify.results.subject'), mono: true },
  { key: 'issuer', label: t('tools.cert-chain-verify.results.issuer'), mono: true },
  { key: 'valid', label: t('tools.cert-chain-verify.results.valid') },
  { key: 'reason', label: t('tools.cert-chain-verify.results.reason') },
])

/** 逐级明细表格行。 */
const detailRows = computed<DataTableRow[]>(() =>
  (data.value?.details ?? []).map((item, index) => ({
    key: `${item.subject}-${index}`,
    cells: {
      subject: item.subject,
      issuer: item.issuer,
      valid: item.valid ? t('tools.common.verdict.pass') : t('tools.common.verdict.fail'),
      reason: item.reason || '-',
    },
  })),
)

/** 结论徽章：一眼看到「过不过」。 */
const verdict = computed(() => {
  const result = data.value
  if (!result) {
    return null
  }
  if (!result.valid) {
    return { level: 'danger' as const, label: t('tools.common.verdict.fail') }
  }
  if (result.hostnameStatus === 'mismatch') {
    return { level: 'warning' as const, label: t('tools.common.verdict.warn') }
  }
  return { level: 'success' as const, label: t('tools.common.verdict.pass') }
})

/** 运行当前输入。 */
function run(): void {
  const roots: { data: string; format: string }[] = []
  if (trustedRoots.value.trim() !== '') {
    roots.push({ data: trustedRoots.value, format: trustedRootsFormat.value })
  }
  void execute({
    bundle: { data: bundle.value, format: bundleFormat.value },
    trustedRoots: roots,
    atTime: atTime.value,
    host: host.value,
  })
}

/** 重置表单与结果。 */
function reset(): void {
  bundle.value = ''
  bundleFormat.value = 'auto'
  trustedRoots.value = ''
  trustedRootsFormat.value = 'auto'
  atTime.value = ''
  host.value = ''
  resetRun()
}

/** 填入示例。 */
function fillExample(): void {
  bundle.value = DEFAULT_EXAMPLE.bundle
  bundleFormat.value = 'auto'
  trustedRoots.value = DEFAULT_EXAMPLE.roots
  trustedRootsFormat.value = 'auto'
  atTime.value = ''
  host.value = DEFAULT_EXAMPLE.host
  resetRun()
}
</script>

<template>
  <ToolPageLayout
    slug="cert-chain-verify"
  >
    <template #panel>
      <ToolPanel>
        <template #input>
          <MaterialInput
            v-model="bundle"
            v-model:format="bundleFormat"
            :label="t('tools.cert-chain-verify.fields.bundle')"
            :rows="10"
          />

          <MaterialInput
            v-model="trustedRoots"
            v-model:format="trustedRootsFormat"
            :label="t('tools.cert-chain-verify.fields.trustedRoots')"
            :rows="6"
          />
        </template>

        <template #options>
          <label class="field">
            <span class="field__label">{{ t('tools.cert-chain-verify.fields.host') }}</span>
            <ElInput
              v-model="host"
              class="field__input"
              placeholder="leaf.example.com"
              spellcheck="false"
              autocomplete="off"
            />
          </label>

          <label class="field">
            <span class="field__label">{{ t('tools.cert-chain-verify.fields.atTime') }}</span>
            <ElInput
              v-model="atTime"
              class="field__input"
              placeholder="2026-01-01T00:00:00Z"
              spellcheck="false"
              autocomplete="off"
            />
          </label>
        </template>

        <template #footer>
          <RunBar
            :running="running"
            :disabled="bundle.trim() === ''"
            @run="run"
            @reset="reset"
            @example="fillExample"
          />
        </template>
      </ToolPanel>
    </template>

    <template #result>
      <ResultPanel
        :state="state"
        :text="resultText"
        :meta="meta"
        :error="error"
        :verdict="verdict"
        :title="t('tools.cert-chain-verify.results.info')"
        :use-as-input="useAsInput"
        :copyable="false"
        hide-text
        @retry="run"
      >
        <template
          v-if="data"
          #extra
        >
          <StatGrid :items="stats" />

          <DataTable
            v-if="errorRows.length > 0"
            class="table"
            :columns="errorColumns"
            :rows="errorRows"
            :copy-column="'message'"
          />

          <DataTable
            v-if="detailRows.length > 0"
            class="table"
            :columns="detailColumns"
            :rows="detailRows"
            :copy-column="'subject'"
          />

          <section
            v-if="data.chainPem"
            class="output"
          >
            <ProductText
              :label="t('tools.cert-chain-verify.results.chainPem')"
              :content="data.chainPem"
              filename="fullchain.pem"
              mime="application/x-pem-file"
            />

            <div class="output__steps">
              <p class="output__steps-title">
                {{ t('tools.cert-chain-verify.results.opensslSteps') }}
              </p>
              <ol class="output__steps-list">
                <li>{{ t('tools.cert-chain-verify.results.opensslStepSave') }}</li>
                <li>{{ t('tools.cert-chain-verify.results.opensslStepRun') }}</li>
                <li>{{ t('tools.cert-chain-verify.results.opensslStepRead') }}</li>
              </ol>
              <pre class="output__steps-cmd"><code>openssl verify -CAfile root.pem -untrusted chain.pem leaf.pem</code></pre>
            </div>
          </section>
        </template>
      </ResultPanel>
    </template>

    <template #usage>
      <p class="prose">
        {{ t('tools.cert-chain-verify.description') }}
      </p>
      <p
        v-if="data?.implicitTrust"
        class="prose"
      >
        {{ t('tools.cert-chain-verify.hints.implicitTrust') }}
      </p>
      <PlatformMaterialsCard v-model="platform" />
    </template>

    <template #faq>
      <dl class="faq">
        <template
          v-for="item in faq"
          :key="item.q"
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
.table {
  margin-top: var(--tb-space-3);
}

.output {
  display: flex;
  flex-direction: column;
  gap: var(--tb-space-3);
  margin-top: var(--tb-space-3);
}

.output__steps {
  padding: var(--tb-space-3);
  border: 1px solid var(--tb-border);
  border-radius: var(--tb-radius-control);
}

.output__steps-title {
  margin: 0 0 var(--tb-space-2);
  font-size: var(--tb-font-sm);
  font-weight: 600;
  color: var(--tb-text);
}

.output__steps-list {
  margin: 0 0 var(--tb-space-2);
  padding-left: var(--tb-space-4);
  font-size: var(--tb-font-sm);
  color: var(--tb-text-secondary);
}

.output__steps-cmd {
  margin: 0;
  padding: var(--tb-space-2) var(--tb-space-3);
  overflow: auto;
  font-family: var(--tb-font-mono);
  font-size: var(--tb-font-sm);
  background: var(--tb-bg-sunken);
  border-radius: var(--tb-radius-control);
}
</style>
