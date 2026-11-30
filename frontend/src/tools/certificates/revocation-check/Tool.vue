<script setup lang="ts">
/**
 * 吊销状态检查工具页。
 *
 * 证书与吊销列表只存在于组件局部状态；离开页面即丢弃，
 * **不写**任何浏览器存储（AGENTS.md §4.11）。
 */
import { ElInput } from 'element-plus/es/components/input/index'
import 'element-plus/es/components/input/style/css'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'

import KeyValueTable, { type KeyValueRow } from '@/components/tool/KeyValueTable.vue'
import MaterialInput from '@/components/tool/MaterialInput.vue'
import ResultPanel from '@/components/tool/ResultPanel.vue'
import RunBar from '@/components/tool/RunBar.vue'
import StatGrid, { type StatGridItem } from '@/components/tool/StatGrid.vue'
import ToolPageLayout from '@/components/tool/ToolPageLayout.vue'
import ToolPanel from '@/components/tool/ToolPanel.vue'
import { useToolRun } from '@/composables/useToolRun'
import { DEFAULT_EXAMPLE } from '@/tools/certificates/revocation-check/example'

/** 后端 revocation-check 工具的响应。 */
interface RevocationResult {
  status: string
  signatureVerified: boolean
  serial: string
  revokedAt: string
  reasonCode: number
  reasonText: string
  crlNumber: number
  crlThisUpdate: string
  crlNextUpdate: string
}

/** 常见问题条目。 */
interface FaqItem {
  q: string
  a: string
}

const { t, tm } = useI18n()

const cert = ref('')
const certFormat = ref('auto')
const crl = ref('')
const crlFormat = ref('auto')
const issuer = ref('')
const issuerFormat = ref('auto')
const atTime = ref('')

const {
  state,
  data,
  meta,
  error,
  run: execute,
  reset: resetRun,
} = useToolRun<RevocationResult>({ slug: 'revocation-check' })

const running = computed(() => state.value === 'loading')

const faq = computed<FaqItem[]>(() => tm('tools.revocation-check.faq') as FaqItem[])

/** 摘要统计卡片（只放短值）。 */
const stats = computed<StatGridItem[]>(() => {
  const result = data.value
  if (!result) {
    return []
  }
  const items: StatGridItem[] = [
    {
      label: t('tools.revocation-check.results.status'),
      value: t(`tools.revocation-check.options.status.${result.status}`),
      level:
        result.status === 'good'
          ? ('success' as const)
          : result.status === 'revoked'
            ? ('danger' as const)
            : ('warning' as const),
    },
    {
      label: t('tools.revocation-check.results.signatureVerified'),
      value: result.signatureVerified ? t('common.states.yes') : t('common.states.no'),
      level: result.signatureVerified ? ('success' as const) : ('danger' as const),
    },
    { label: t('tools.revocation-check.results.crlNumber'), value: String(result.crlNumber) },
  ]
  return items
})

/** 明细行（序列号、时间串、吊销原因等长值）。 */
const detailRows = computed<KeyValueRow[]>(() => {
  const result = data.value
  if (!result) {
    return []
  }
  const rows: KeyValueRow[] = [
    { label: t('tools.revocation-check.results.serial'), value: result.serial },
    { label: t('tools.revocation-check.results.crlThisUpdate'), value: result.crlThisUpdate },
    { label: t('tools.revocation-check.results.crlNextUpdate'), value: result.crlNextUpdate },
  ]
  if (result.status === 'revoked') {
    rows.push({ label: t('tools.revocation-check.results.revokedAt'), value: result.revokedAt })
    rows.push({
      label: t('tools.revocation-check.results.reason'),
      value: result.reasonText || String(result.reasonCode),
    })
  }
  return rows
})

/** 结论徽章：按 CRL 状态给出结论。 */
const verdict = computed(() => {
  const result = data.value
  if (!result) {
    return null
  }
  if (result.status === 'good') {
    return { level: 'success' as const, label: t('tools.common.verdict.pass') }
  }
  if (result.status === 'revoked') {
    return { level: 'danger' as const, label: t('tools.common.verdict.fail') }
  }
  return { level: 'warning' as const, label: t('tools.common.verdict.unknown') }
})

/** 运行当前输入。 */
function run(): void {
  void execute({
    cert: { data: cert.value, format: certFormat.value },
    crl: { data: crl.value, format: crlFormat.value },
    ...(atTime.value.trim() ? { atTime: atTime.value.trim() } : {}),
    ...(issuer.value.trim()
      ? { issuer: { data: issuer.value, format: issuerFormat.value } }
      : {}),
  })
}

/** 重置表单与结果。 */
function reset(): void {
  cert.value = ''
  certFormat.value = 'auto'
  crl.value = ''
  crlFormat.value = 'auto'
  issuer.value = ''
  issuerFormat.value = 'auto'
  atTime.value = ''
  resetRun()
}

/** 填入示例。 */
function fillExample(): void {
  reset()
  cert.value = DEFAULT_EXAMPLE.cert
  crl.value = DEFAULT_EXAMPLE.crl
  issuer.value = DEFAULT_EXAMPLE.issuer
  atTime.value = DEFAULT_EXAMPLE.atTime
}
</script>

<template>
  <ToolPageLayout
    slug="revocation-check"
  >
    <template #panel>
      <ToolPanel>
        <template #input>
          <MaterialInput
            v-model="cert"
            v-model:format="certFormat"
            :label="t('tools.revocation-check.fields.cert')"
            :rows="6"
          />
          <MaterialInput
            v-model="crl"
            v-model:format="crlFormat"
            :label="t('tools.revocation-check.fields.crl')"
            :rows="6"
          />
          <MaterialInput
            v-model="issuer"
            v-model:format="issuerFormat"
            :label="t('tools.revocation-check.fields.issuer')"
            :rows="5"
          />
        </template>

        <template #options>
          <label class="field">
            <span class="field__label">{{ t('tools.revocation-check.fields.atTime') }}</span>
            <ElInput
              v-model="atTime"
              placeholder="2026-11-01T00:00:00Z"
              :aria-label="t('tools.revocation-check.fields.atTime')"
            />
          </label>
          <p class="field__hint">
            {{ t('tools.revocation-check.hints.atTime') }}
          </p>
        </template>

        <template #footer>
          <RunBar
            :running="running"
            :disabled="cert.trim() === '' || crl.trim() === ''"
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
        :meta="meta"
        :error="error"
        :verdict="verdict"
        :title="t('tools.revocation-check.results.output')"
        :copyable="false"
        hide-text
        @retry="run"
      >
        <template
          v-if="data"
          #extra
        >
          <StatGrid :items="stats" />
          <KeyValueTable :rows="detailRows" />
        </template>
      </ResultPanel>
    </template>

    <template #usage>
      <p class="prose">
        {{ t('tools.revocation-check.description') }}
      </p>
      <p
        v-if="data && !data.signatureVerified"
        class="prose"
      >
        {{ t('tools.revocation-check.hints.unverified') }}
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
