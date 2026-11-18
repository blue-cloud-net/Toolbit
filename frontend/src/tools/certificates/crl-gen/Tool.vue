<script setup lang="ts">
/**
 * 吊销列表生成工具页。
 *
 * 证书与私钥只存在于组件局部状态；离开页面即丢弃，
 * **不写**任何浏览器存储（AGENTS.md §4.11）。
 */
import { ElInputNumber } from 'element-plus/es/components/input-number/index'
import 'element-plus/es/components/input-number/style/css'
import { ElOption, ElSelect } from 'element-plus/es/components/select/index'
import 'element-plus/es/components/select/style/css'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'

import MaterialInput from '@/components/tool/MaterialInput.vue'
import KeyInput from '@/components/tool/KeyInput.vue'
import ResultPanel, { type ResultView } from '@/components/tool/ResultPanel.vue'
import RunBar from '@/components/tool/RunBar.vue'
import StatGrid, { type StatGridItem } from '@/components/tool/StatGrid.vue'
import ToolPageLayout from '@/components/tool/ToolPageLayout.vue'
import ToolPanel from '@/components/tool/ToolPanel.vue'
import { useToolRun } from '@/composables/useToolRun'
import {
  TEST_CA_CERT_PEM,
  TEST_CA_KEY_PEM,
  TEST_LEAF_CERT_PEM,
} from '@/tools/certificates/fixtures-v060'

/** 后端 crl-gen 工具的响应。 */
interface CRLGenResult {
  crlPem: string
  crlDerBase64: string
  issuerText: string
  number: number
  thisUpdate: string
  nextUpdate: string
  revokedCount: number
}

/** 常见问题条目。 */
interface FaqItem {
  q: string
  a: string
}

const REASONS = [
  { code: 0, key: 'unspecified' },
  { code: 1, key: 'keyCompromise' },
  { code: 2, key: 'cACompromise' },
  { code: 3, key: 'affiliationChanged' },
  { code: 4, key: 'superseded' },
  { code: 5, key: 'cessationOfOperation' },
  { code: 6, key: 'certificateHold' },
  { code: 8, key: 'removeFromCRL' },
  { code: 9, key: 'privilegeWithdrawn' },
  { code: 10, key: 'aACompromise' },
]

const { t, tm } = useI18n()

const issuerCert = ref('')
const issuerCertFormat = ref('auto')
const issuerKey = ref('')
const issuerKeyFormat = ref('pem')
const issuerPassphrase = ref('')
const revokedCert = ref('')
const revokedCertFormat = ref('auto')
const reasonCode = ref(1)
const nextUpdateDays = ref(30)

const {
  state,
  data,
  meta,
  error,
  run: execute,
  reset: resetRun,
} = useToolRun<CRLGenResult>({ slug: 'crl-gen' })

const running = computed(() => state.value === 'loading')

/** 结果文本。 */
const resultText = computed(() => {
  const result = data.value
  if (!result) {
    return ''
  }
  return [
    `${t('tools.crl-gen.results.issuer')}: ${result.issuerText}`,
    `${t('tools.crl-gen.results.number')}: ${result.number}`,
    `${t('tools.crl-gen.results.thisUpdate')}: ${result.thisUpdate}`,
    `${t('tools.crl-gen.results.nextUpdate')}: ${result.nextUpdate}`,
    `${t('tools.crl-gen.results.revokedCount')}: ${result.revokedCount}`,
    '',
    result.crlPem,
  ].join('\n')
})

const faq = computed<FaqItem[]>(() => tm('tools.crl-gen.faq') as FaqItem[])

/** 结果页签：摘要 / CRL。 */
const views = computed<ResultView[]>(() => [
  { id: 'summary' },
  { id: 'crl' },
])

/** 当前页签。 */
const activeView = ref('summary')

/** 摘要统计卡片。 */
const stats = computed<StatGridItem[]>(() => {
  const result = data.value
  if (!result) {
    return []
  }
  return [
    { label: t('tools.crl-gen.results.issuer'), value: result.issuerText },
    { label: t('tools.crl-gen.results.number'), value: String(result.number) },
    { label: t('tools.crl-gen.results.thisUpdate'), value: result.thisUpdate },
    { label: t('tools.crl-gen.results.nextUpdate'), value: result.nextUpdate },
    { label: t('tools.crl-gen.results.revokedCount'), value: String(result.revokedCount) },
  ]
})

/** 运行当前输入。 */
function run(): void {
  const revoked = revokedCert.value.trim()
    ? [
        {
          cert: { data: revokedCert.value, format: revokedCertFormat.value },
          reasonCode: reasonCode.value,
        },
      ]
    : []
  void execute({
    issuerCert: { data: issuerCert.value, format: issuerCertFormat.value },
    issuerKey: {
      data: issuerKey.value,
      format: issuerKeyFormat.value,
      passphrase: issuerPassphrase.value,
    },
    revoked,
    // 契约要求 nextUpdate 是 RFC 3339 时间戳：
    // 「下次更新天数」控件必须真正参与请求，否则选 1 天与 3650 天没有区别。
    nextUpdate: nextUpdateTimestamp(),
  })
}

/**
 * 计算下次更新时间。
 *
 * 以当前时间为起点加天数，转成 RFC 3339。
 */
function nextUpdateTimestamp(): string {
  const days = Math.max(1, nextUpdateDays.value || 1)
  const at = new Date(Date.now() + days * 24 * 60 * 60 * 1000)
  return at.toISOString()
}

/** 重置表单与结果。 */
function reset(): void {
  issuerCert.value = ''
  issuerCertFormat.value = 'auto'
  issuerKey.value = ''
  issuerKeyFormat.value = 'pem'
  issuerPassphrase.value = ''
  revokedCert.value = ''
  revokedCertFormat.value = 'auto'
  reasonCode.value = 1
  nextUpdateDays.value = 30
  resetRun()
}

/** 填入示例。 */
function fillExample(): void {
  reset()
  issuerCert.value = TEST_CA_CERT_PEM
  issuerKey.value = TEST_CA_KEY_PEM
  revokedCert.value = TEST_LEAF_CERT_PEM
}
</script>

<template>
  <ToolPageLayout
    slug="crl-gen"
  >
    <template #panel>
      <ToolPanel>
        <template #input>
          <MaterialInput
            v-model="issuerCert"
            v-model:format="issuerCertFormat"
            :label="t('tools.crl-gen.fields.issuerCert')"
            :rows="6"
          />
          <KeyInput
            v-model="issuerKey"
            v-model:format="issuerKeyFormat"
            v-model:passphrase="issuerPassphrase"
            :label="t('tools.crl-gen.fields.issuerKey')"
            :formats="['pem', 'base64', 'hex']"
            show-passphrase
          />
          <MaterialInput
            v-model="revokedCert"
            v-model:format="revokedCertFormat"
            :label="t('tools.crl-gen.fields.revokedCert')"
            :rows="6"
          />
        </template>

        <template #options>
          <label class="field">
            <span class="field__label">{{ t('tools.crl-gen.fields.reasonCode') }}</span>
            <ElSelect
              v-model="reasonCode"
              class="field__select"
              :aria-label="t('tools.crl-gen.fields.reasonCode')"
            >
              <ElOption
                v-for="reason in REASONS"
                :key="reason.code"
                :label="`${reason.code} · ${t(`tools.crl-gen.options.reasons.${reason.key}`)}`"
                :value="reason.code"
              />
            </ElSelect>
          </label>

          <label class="field">
            <span class="field__label">{{ t('tools.crl-gen.fields.nextUpdateDays') }}</span>
            <ElInputNumber
              v-model="nextUpdateDays"
              class="field__number"
              :min="1"
              :max="3650"
            />
          </label>
        </template>

        <template #footer>
          <RunBar
            :running="running"
            :disabled="issuerCert === '' || issuerKey === ''"
            @run="run"
            @reset="reset"
            @example="fillExample"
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
        :title="t('tools.crl-gen.results.output')"
        :views="views"
        @retry="run"
      >
        <template #view="{ viewId }">
          <StatGrid
            v-if="viewId === 'summary'"
            :items="stats"
          />
          <pre
            v-else-if="data"
            class="product"
          ><code>{{ data.crlPem }}</code></pre>
        </template>
      </ResultPanel>
    </template>

    <template #usage>
      <p class="prose">
        {{ t('tools.crl-gen.description') }}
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
.product {
  margin: 0;
  padding: var(--tb-space-3);
  overflow-x: auto;
  font-family: var(--tb-font-mono);
  font-size: var(--tb-font-sm);
  line-height: 1.6;
  color: var(--tb-text);
  white-space: pre-wrap;
  word-break: break-all;
  background: var(--tb-bg-sunken);
  border-radius: var(--tb-radius-control);
}
</style>
