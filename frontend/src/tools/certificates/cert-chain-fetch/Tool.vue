<script setup lang="ts">
/**
 * 证书链获取工具页。
 *
 * 只读取 TLS 握手中服务端发来的证书，不做补链。
 *
 * 一个站点可能同时挂多张不同算法的单证书（nginx 的 RSA + ECDSA + SM2），
 * 或提供 NTLS 的签名 + 加密双证书；因此按**凭据画像**分别握手，
 * 结果区按链逐条展示（多链时页签内再分页签）。
 */
import { ElCheckbox } from 'element-plus/es/components/checkbox/index'
import 'element-plus/es/components/checkbox/style/css'
import { ElInput } from 'element-plus/es/components/input/index'
import 'element-plus/es/components/input/style/css'
import { ElInputNumber } from 'element-plus/es/components/input-number/index'
import 'element-plus/es/components/input-number/style/css'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'

import CertChainTable from '@/components/tool/CertChainTable.vue'
import KeyValueTable, { type KeyValueRow } from '@/components/tool/KeyValueTable.vue'
import ProductText from '@/components/tool/ProductText.vue'
import ResultPanel, { type ResultView } from '@/components/tool/ResultPanel.vue'
import RunBar from '@/components/tool/RunBar.vue'
import StatGrid, { type StatGridItem } from '@/components/tool/StatGrid.vue'
import SubTabs, { type SubTab } from '@/components/tool/SubTabs.vue'
import ToolPageLayout from '@/components/tool/ToolPageLayout.vue'
import ToolPanel from '@/components/tool/ToolPanel.vue'
import { useToolRun } from '@/composables/useToolRun'
import type { CertChainParseResult } from '@/types/certificate'

import { DEFAULT_EXAMPLE } from './example'

/** 链摘要。 */
interface ChainSummary {
  count: number
  subject: string
  issuer: string
  notBefore: string
  notAfter: string
  selfSigned: boolean
  chainValid: boolean
  chainErrors: string[]
  verified: boolean
}

/** 叶证书摘要。 */
interface ChainCertificate {
  subject: string
  issuer: string
  serial: string
  notBefore: string
  notAfter: string
  daysRemaining: number
  keyAlgorithm: string
  keyBits: number
  curve: string
  signatureAlgorithm: string
  sanCount: number
  sanMatchesHost: boolean
  isCa: boolean
  selfSigned: boolean
  chainValid: boolean
  verified: boolean
  chainErrors: string[]
}

/** 抓到的一条证书链。 */
interface FetchedChain {
  id: string
  protocol: string
  version: string
  cipher: string
  role: string
  chainPem: string
  chain: CertChainParseResult | null
  certificate: ChainCertificate
}

/** 单个画像的探测结论。 */
interface ProbeOutcome {
  id: string
  supported: boolean
  reason?: string
  protocol?: string
  cipher?: string
  version?: string
}

/** 后端 cert-chain-fetch 工具的响应。 */
interface ChainFetchResult {
  host: string
  port: number
  chainPem: string
  chainSummary: ChainSummary
  probes: ProbeOutcome[]
  chains: FetchedChain[]
}

interface FaqItem {
  q: string
  a: string
}

/** 可选的凭据画像（与后端 `ProbeIDs` 保持一致）。 */
const PROBE_IDS = ['tls-default', 'tls-rsa', 'tls-ecdsa', 'rfc8998', 'ntls'] as const

const { t, tm } = useI18n()

const host = ref(DEFAULT_EXAMPLE.host)
const port = ref(DEFAULT_EXAMPLE.port)
const serverName = ref(DEFAULT_EXAMPLE.serverName)
const selectedProbes = ref<string[]>([])

const { state, data, meta, error, run: execute, reset: resetRun } =
  useToolRun<ChainFetchResult>({ slug: 'cert-chain-fetch' })

const running = computed(() => state.value === 'loading')

/** 全部链的 PEM 拼接结果。 */
const allPem = computed(() =>
  (data.value?.chains ?? []).map((chain) => chain.chainPem).join(''),
)

const resultText = computed(() => {
  if (!data.value) {
    return ''
  }
  const summary = data.value.chainSummary
  const header = [
    `# ${data.value.host}:${data.value.port} — ${summary.count} cert(s)`,
    `# subject: ${summary.subject}`,
    `# issuer: ${summary.issuer}`,
    `# valid: ${summary.notBefore} ~ ${summary.notAfter}`,
    `# chainValid: ${String(summary.chainValid)}  verified: ${String(summary.verified)}`,
  ]
  if (summary.chainErrors.length > 0) {
    header.push(`# errors: ${summary.chainErrors.join(', ')}`)
  }
  return `${header.join('\n')}\n\n${allPem.value}`
})

const faq = computed<FaqItem[]>(() => tm('tools.cert-chain-fetch.faq') as FaqItem[])

/** 结果页签：摘要 / 证书 / 证书链 / PEM。 */
const views = computed<ResultView[]>(() => [
  { id: 'summary', label: t('tools.cert-chain-fetch.views.summary') },
  { id: 'cert', label: t('tools.cert-chain-fetch.views.cert') },
  { id: 'chain', label: t('tools.cert-chain-fetch.views.chain') },
  { id: 'pem', label: t('tools.cert-chain-fetch.views.pem') },
])

/** 当前页签。 */
const activeView = ref('summary')

/** 链的页签项：多链时在页签内再分一层页签。 */
const chainTabs = computed<SubTab[]>(() =>
  (data.value?.chains ?? []).map((chain, index) => ({
    key: `${chain.id}-${chain.role}-${index}`,
    label: chainLabel(chain),
  })),
)

/** 链的页签标题：画像 + 角色。 */
function chainLabel(chain: FetchedChain): string {
  const profile = t(`tools.cert-chain-fetch.probes.${chain.id}`)
  const role = t(`tools.cert-chain-fetch.roles.${chain.role}`)
  return `${profile} · ${role}`
}

/** 按链索引取链。 */
function chainAt(index: number): FetchedChain | undefined {
  return data.value?.chains[index]
}

/**
 * 链 PEM 的下载文件名。
 *
 * 第一条链是主链，叫 `chain.pem`；其余链按链标识区分，避免互相覆盖。
 */
function chainFilename(index: number): string {
  const chain = data.value?.chains[index]
  if (!chain || index === 0) {
    return 'chain.pem'
  }
  return `chain-${chain.id}.pem`
}

/**
 * 摘要统计卡片：**只放短值**。
 *
 * 与「证书解析」页同版式：摘要分两段 —— 上半段是几张关键指标卡，
 * 下半段是明细表。主体、签发者、有效期、链错误这类长值放明细表，
 * 挤在小卡片里会被折成好几行。
 */
const stats = computed<StatGridItem[]>(() => {
  const result = data.value
  if (!result) {
    return []
  }
  const summary = result.chainSummary
  return [
    { label: t('tools.cert-chain-fetch.results.target'), value: `${result.host}:${result.port}` },
    { label: t('tools.cert-chain-fetch.results.count'), value: String(summary.count) },
    {
      label: t('tools.cert-chain-fetch.results.chainCount'),
      value: String(result.chains.length),
    },
    {
      label: t('tools.cert-chain-fetch.results.chainValid'),
      value: summary.chainValid ? t('tools.common.verdict.pass') : t('tools.common.verdict.fail'),
      level: summary.chainValid ? ('success' as const) : ('danger' as const),
    },
    {
      label: t('tools.cert-chain-fetch.results.verified'),
      value: summary.verified ? t('common.states.yes') : t('common.states.no'),
      level: summary.verified ? ('success' as const) : ('warning' as const),
    },
  ]
})

/** 明细表：链级长值（主体、签发者、有效期、链错误）。 */
const detailRows = computed<KeyValueRow[]>(() => {
  const result = data.value
  if (!result) {
    return []
  }
  const summary = result.chainSummary
  const rows: KeyValueRow[] = [
    { label: t('tools.cert-chain-fetch.results.subject'), value: summary.subject },
    { label: t('tools.cert-chain-fetch.results.issuer'), value: summary.issuer },
    {
      label: t('tools.cert-chain-fetch.results.validity'),
      value: `${summary.notBefore} → ${summary.notAfter}`,
    },
  ]
  if (summary.chainErrors.length > 0) {
    rows.push({
      label: t('tools.cert-chain-fetch.results.chainErrors'),
      value: summary.chainErrors.join(', '),
      level: 'danger',
    })
  }
  return rows
})

/** 证书：按链给出叶证书摘要。 */
function certRows(chain: FetchedChain): KeyValueRow[] {
  const cert = chain.certificate
  const yes = t('common.states.yes')
  const no = t('common.states.no')
  return [
    { label: t('tools.cert-chain-fetch.results.profile'), value: t(`tools.cert-chain-fetch.probes.${chain.id}`) },
    { label: t('tools.cert-chain-fetch.results.protocol'), value: `${chain.protocol} ${chain.version}` },
    { label: t('tools.cert-chain-fetch.results.role'), value: t(`tools.cert-chain-fetch.roles.${chain.role}`) },
    { label: t('tools.cert-chain-fetch.results.subject'), value: cert.subject },
    { label: t('tools.cert-chain-fetch.results.issuer'), value: cert.issuer },
    { label: t('tools.cert-chain-fetch.results.serial'), value: cert.serial },
    { label: t('tools.cert-chain-fetch.results.validity'), value: `${cert.notBefore} → ${cert.notAfter}` },
    { label: t('tools.cert-chain-fetch.results.certKey'), value: certKeyText(cert) },
    { label: t('tools.cert-chain-fetch.results.certSignature'), value: cert.signatureAlgorithm },
    {
      label: t('tools.cert-chain-fetch.results.chainValid'),
      value: cert.chainValid ? yes : no,
      level: cert.chainValid ? ('success' as const) : ('danger' as const),
    },
    {
      label: t('tools.cert-chain-fetch.results.verified'),
      value: cert.verified ? yes : no,
      level: cert.verified ? ('success' as const) : ('warning' as const),
    },
  ]
}

/** 公钥的展示文本。 */
function certKeyText(cert: ChainCertificate): string {
  const parts: string[] = []
  if (cert.keyAlgorithm) {
    parts.push(cert.keyAlgorithm)
  }
  if (cert.keyBits > 0) {
    parts.push(String(cert.keyBits))
  }
  if (cert.curve) {
    parts.push(cert.curve)
  }
  return parts.join(' ')
}

/** 结论徽章：拉到的链是否验证通过。 */
const verdict = computed(() => {
  const result = data.value
  if (!result) {
    return null
  }
  if (!result.chainSummary.chainValid) {
    return { level: 'danger' as const, label: t('tools.common.verdict.fail') }
  }
  if (!result.chainSummary.verified) {
    return { level: 'warning' as const, label: t('tools.common.verdict.warn') }
  }
  return { level: 'success' as const, label: t('tools.common.verdict.pass') }
})

function run(): void {
  const payload: Record<string, unknown> = { host: host.value, port: port.value }
  if (serverName.value.trim() !== '') {
    payload.serverName = serverName.value.trim()
  }
  if (selectedProbes.value.length > 0) {
    payload.probes = selectedProbes.value
  }
  void execute(payload)
}

function reset(): void {
  host.value = DEFAULT_EXAMPLE.host
  port.value = DEFAULT_EXAMPLE.port
  serverName.value = DEFAULT_EXAMPLE.serverName
  selectedProbes.value = []
  resetRun()
}
</script>

<template>
  <ToolPageLayout
    slug="cert-chain-fetch"
    name="证书链获取"
  >
    <template #panel>
      <ToolPanel>
        <template #input>
          <label class="field">
            <span class="field__label">{{ t('tools.cert-chain-fetch.fields.host') }}</span>
            <ElInput
              v-model="host"
              class="field__input"
              spellcheck="false"
              autocomplete="off"
            />
          </label>

          <label class="field">
            <span class="field__label">{{ t('tools.cert-chain-fetch.fields.port') }}</span>
            <ElInputNumber
              v-model="port"
              class="field__number"
              :min="1"
              :max="65535"
            />
          </label>
        </template>

        <template #options>
          <label class="field">
            <span class="field__label">{{ t('tools.cert-chain-fetch.fields.serverName') }}</span>
            <ElInput
              v-model="serverName"
              class="field__input"
              spellcheck="false"
              autocomplete="off"
            />
          </label>

          <div class="field">
            <span class="field__label">{{ t('tools.cert-chain-fetch.fields.probes') }}</span>
            <div class="checks">
              <ElCheckbox
                v-for="id in PROBE_IDS"
                :key="id"
                :model-value="selectedProbes.includes(id)"
                :label="t(`tools.cert-chain-fetch.probes.${id}`)"
                @change="selectedProbes = selectedProbes.includes(id) ? selectedProbes.filter((item) => item !== id) : [...selectedProbes, id]"
              />
            </div>
          </div>
        </template>

        <template #footer>
          <RunBar
            :running="running"
            :disabled="host.trim() === ''"
            @run="run"
            @reset="reset"
            @example="reset"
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
        :verdict="verdict"
        :title="t('tools.cert-chain-fetch.results.output')"
        :views="views"
        @retry="run"
      >
        <template #view="{ viewId }">
          <div
            v-if="viewId === 'summary' && data"
            class="fetch-summary"
          >
            <StatGrid :items="stats" />
            <KeyValueTable
              class="fetch-summary__details"
              :rows="detailRows"
            />
          </div>
          <SubTabs
            v-else-if="viewId === 'cert' && data"
            :tabs="chainTabs"
          >
            <template #panel="{ index }">
              <KeyValueTable
                v-if="chainAt(index)"
                :rows="certRows(chainAt(index)!)"
              />
            </template>
          </SubTabs>
          <SubTabs
            v-else-if="viewId === 'chain' && data"
            :tabs="chainTabs"
          >
            <template #panel="{ index }">
              <CertChainTable
                v-if="chainAt(index)?.chain"
                :chain="chainAt(index)!.chain!.chain"
                :missing-root="chainAt(index)!.chain!.missingRoot"
              />
            </template>
          </SubTabs>
          <div
            v-else-if="data"
            class="chains"
          >
            <ProductText
              v-for="(chain, index) in data.chains"
              :key="`${chain.id}-${index}`"
              :label="chainLabel(chain)"
              :content="chain.chainPem"
              :filename="chainFilename(index)"
              mime="application/x-pem-file"
            />
          </div>
        </template>
      </ResultPanel>
    </template>

    <template #usage>
      <p class="prose">
        {{ t('tools.cert-chain-fetch.description') }}
      </p>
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
.fetch-summary {
  display: flex;
  flex-direction: column;
  gap: var(--tb-space-3);
}

.chains {
  display: flex;
  flex-direction: column;
  gap: var(--tb-space-3);
}
</style>
