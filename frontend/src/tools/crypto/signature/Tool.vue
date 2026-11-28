<script setup lang="ts">
/**
 * 数字签名工具页。
 *
 * 输入只存在于组件局部状态；离开页面即丢弃，**不写**任何浏览器存储。
 */
import { ElInput } from 'element-plus/es/components/input/index'
import 'element-plus/es/components/input/style/css'
import { ElOption, ElSelect } from 'element-plus/es/components/select/index'
import 'element-plus/es/components/select/style/css'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'

import EncodingSelect from '@/components/tool/EncodingSelect.vue'
import KeyInput from '@/components/tool/KeyInput.vue'
import ProductText from '@/components/tool/ProductText.vue'
import ResultPanel, { type ResultView } from '@/components/tool/ResultPanel.vue'
import RunBar from '@/components/tool/RunBar.vue'
import StatGrid from '@/components/tool/StatGrid.vue'
import ToolPageLayout from '@/components/tool/ToolPageLayout.vue'
import ToolPanel from '@/components/tool/ToolPanel.vue'
import { buildSummary } from '@/components/tool/summary'
import { useToolRun } from '@/composables/useToolRun'
import { DEFAULT_EXAMPLE } from '@/tools/crypto/signature/example'

/** 后端 signature 工具的响应。 */
interface SignatureResult {
  valid?: boolean
  signature?: string
  algorithm: string
  hash: string
}

/** 常见问题条目。 */
interface FaqItem {
  q: string
  a: string
}

type Encoding = 'utf8' | 'hex' | 'base64' | 'base64url'

const { t, tm } = useI18n()

const ALGORITHMS = ['SM2', 'RSA', 'ECDSA', 'ED25519', 'ED448'] as const
/** 各算法支持的摘要（与后端 cryptosvc.SignHashes 保持一致）。 */
const HASHES: Record<string, readonly string[]> = {
  RSA: ['SHA256', 'SHA384', 'SHA512'],
  SM2: [],
  ECDSA: [],
  ED25519: [],
  ED448: [],
}

const algorithm = ref<string>('SM2')
const operation = ref<string>('sign')
const hash = ref<string>('SHA256')
const rsaPadding = ref<string>('pss')
const sm2UserId = ref('')
const message = ref('')
const messageEncoding = ref<Encoding>('utf8')
const key = ref('')
const keyFormat = ref('auto')
const keyPassphrase = ref('')
const publicKey = ref('')
const publicKeyFormat = ref('auto')
const signature = ref('')
const signatureEncoding = ref<Encoding>('base64')

const {
  state,
  data,
  meta,
  error,
  run: execute,
  reset: resetRun,
  bindInput,
  useAsInput,
} = useToolRun<SignatureResult>({ slug: 'signature' })

/** 结果区的「作为新输入」：把结果回填到主输入框（仅内存，不写存储）。 */
bindInput((text) => {
  message.value = text
})

const running = computed(() => state.value === 'loading')

/** 当前算法支持的摘要。 */
const availableHashes = computed(() => HASHES[algorithm.value] ?? [])

/** 是否显示 RSA 专属参数。 */
const isRSA = computed(() => algorithm.value === 'RSA')

/** 是否显示 SM2 专属参数。 */
const isSM2 = computed(() => algorithm.value === 'SM2')

/** 结果文本。 */
const resultText = computed(() => {
  const d = data.value
  if (!d) {
    return ''
  }
  if (d.signature) {
    return d.signature
  }
  if (typeof d.valid === 'boolean') {
    return d.valid ? t('tools.signature.results.valid') : t('tools.signature.results.invalid')
  }
  return ''
})

/** 摘要卡片：3 项关键字段。 */
const stats = computed(() =>
  buildSummary(
    data.value as unknown as Record<string, unknown> | null,
    [
      { key: 'algorithm', label: t('tools.signature.results.algorithm') },
      { key: 'hash', label: t('tools.signature.results.hash') },
      { key: 'valid', label: t('tools.signature.results.validity'), format: (v) => (v === undefined ? '' : (v ? t('tools.signature.results.valid') : t('tools.signature.results.invalid'))), booleanLevel: { true: 'success', false: 'danger' } },
    ],
    { yes: t('common.states.yes'), no: t('common.states.no') },
  ),
)

/** 结果页签：摘要 / 产物。 */
const views = computed<ResultView[]>(() => [
  { id: 'summary' },
  { id: 'signature' },
])

/** 当前页签；默认停在「摘要」。 */
const activeView = ref('summary')

const faq = computed<FaqItem[]>(() => tm('tools.signature.faq') as FaqItem[])

/** 结论徽章：验签模式才有结论。 */
const verdict = computed(() => {
  const result = data.value
  if (!result || typeof result.valid !== 'boolean') {
    return null
  }
  return result.valid
    ? { level: 'success' as const, label: t('tools.common.verdict.pass') }
    : { level: 'danger' as const, label: t('tools.common.verdict.fail') }
})

/**
 * 必填项是否缺失。
 *
 * 空白输入不该打到后端：签名要原文 + 私钥，验签要原文 + 公钥 + 签名。
 */
const missingInput = computed(() => {
  if (message.value.trim() === '') {
    return true
  }
  if (operation.value === 'sign') {
    return key.value.trim() === ''
  }
  return publicKey.value.trim() === '' || signature.value.trim() === ''
})

/** 运行当前输入。 */
function run(): void {
  const payload: Record<string, unknown> = {
    algorithm: algorithm.value,
    operation: operation.value,
    message: { data: message.value, encoding: messageEncoding.value },
  }
  if (isRSA.value) {
    payload.hash = hash.value
    payload.rsaPadding = rsaPadding.value
  }
  if (isSM2.value && sm2UserId.value !== '') {
    payload.sm2UserId = sm2UserId.value
  }
  if (operation.value === 'sign') {
    payload.key = { data: key.value, format: keyFormat.value, passphrase: keyPassphrase.value }
  } else {
    payload.publicKey = { data: publicKey.value, format: publicKeyFormat.value }
    payload.signature = { data: signature.value, encoding: signatureEncoding.value }
  }
  void execute(payload)
}

/** 重置表单与结果。 */
function reset(): void {
  algorithm.value = 'SM2'
  operation.value = 'sign'
  hash.value = 'SHA256'
  rsaPadding.value = 'pss'
  sm2UserId.value = ''
  message.value = ''
  messageEncoding.value = 'utf8'
  key.value = ''
  keyFormat.value = 'auto'
  keyPassphrase.value = ''
  publicKey.value = ''
  publicKeyFormat.value = 'auto'
  signature.value = ''
  signatureEncoding.value = 'base64'
  resetRun()
}

/** 填入示例。 */
function fillExample(): void {
  algorithm.value = DEFAULT_EXAMPLE.algorithm
  operation.value = DEFAULT_EXAMPLE.operation
  message.value = DEFAULT_EXAMPLE.message
  messageEncoding.value = DEFAULT_EXAMPLE.messageEncoding
  // 签名私钥也一起填入：示例必须能直接跑通。
  key.value = DEFAULT_EXAMPLE.privateKey
  keyFormat.value = DEFAULT_EXAMPLE.privateKeyFormat
  keyPassphrase.value = ''
  resetRun()
}
</script>

<template>
  <ToolPageLayout
    slug="signature"
  >
    <template #panel>
      <ToolPanel>
        <template #input>
          <label class="field">
            <span class="field__label">{{ t('tools.signature.fields.message') }}</span>
            <ElInput
              v-model="message"
              type="textarea"
              class="field__textarea tb-mono"
              :rows="5"
              spellcheck="false"
              :aria-label="t('tools.signature.fields.message')"
            />
          </label>

          <KeyInput
            v-if="operation === 'sign'"
            v-model="key"
            v-model:format="keyFormat"
            v-model:passphrase="keyPassphrase"
            :label="t('tools.signature.fields.key')"
            show-passphrase
          />

          <template v-else>
            <KeyInput
              v-model="publicKey"
              v-model:format="publicKeyFormat"
              v-model:passphrase="keyPassphrase"
              :label="t('tools.signature.fields.publicKey')"
            />

            <label class="field">
              <span class="field__label">{{ t('tools.signature.fields.signature') }}</span>
              <ElInput
                v-model="signature"
                type="textarea"
                class="field__textarea tb-mono"
                :rows="3"
                spellcheck="false"
                :aria-label="t('tools.signature.fields.signature')"
              />
            </label>
          </template>
        </template>

        <template #options>
          <div class="field-row">
            <label class="field">
              <span class="field__label">{{ t('tools.signature.fields.algorithm') }}</span>
              <ElSelect
                v-model="algorithm"
                class="field__select"
                :aria-label="t('tools.signature.fields.algorithm')"
              >
                <ElOption
                  v-for="name in ALGORITHMS"
                  :key="name"
                  :label="t(`tools.signature.options.algorithm.${name}`)"
                  :value="name"
                />
              </ElSelect>
            </label>

            <label class="field">
              <span class="field__label">{{ t('tools.signature.fields.operation') }}</span>
              <ElSelect
                v-model="operation"
                class="field__select"
                :aria-label="t('tools.signature.fields.operation')"
              >
                <ElOption
                  :label="t('tools.signature.options.operation.sign')"
                  value="sign"
                />
                <ElOption
                  :label="t('tools.signature.options.operation.verify')"
                  value="verify"
                />
              </ElSelect>
            </label>

            <label
              v-if="availableHashes.length > 0"
              class="field"
            >
              <span class="field__label">{{ t('tools.signature.fields.hash') }}</span>
              <ElSelect
                v-model="hash"
                class="field__select"
                :aria-label="t('tools.signature.fields.hash')"
              >
                <ElOption
                  v-for="h in availableHashes"
                  :key="h"
                  :label="t(`tools.signature.options.hash.${h}`)"
                  :value="h"
                />
              </ElSelect>
            </label>

            <label
              v-if="isRSA"
              class="field"
            >
              <span class="field__label">{{ t('tools.signature.fields.rsaPadding') }}</span>
              <ElSelect
                v-model="rsaPadding"
                class="field__select"
                :aria-label="t('tools.signature.fields.rsaPadding')"
              >
                <ElOption
                  :label="t('tools.signature.options.rsaPadding.pss')"
                  value="pss"
                />
                <ElOption
                  :label="t('tools.signature.options.rsaPadding.pkcs1')"
                  value="pkcs1"
                />
              </ElSelect>
            </label>

            <label
              v-if="isSM2"
              class="field"
            >
              <span class="field__label">{{ t('tools.signature.fields.sm2UserId') }}</span>
              <ElInput
                v-model="sm2UserId"
                class="field__input tb-mono"
                autocomplete="off"
                :aria-label="t('tools.signature.fields.sm2UserId')"
              />
            </label>

            <label class="field">
              <span class="field__label">{{ t('tools.signature.fields.messageEncoding') }}</span>
              <EncodingSelect
                v-model="messageEncoding"
                :options="['utf8', 'hex', 'base64', 'base64url']"
              />
            </label>

            <label
              v-if="operation === 'verify'"
              class="field"
            >
              <span class="field__label">{{ t('tools.signature.fields.signatureEncoding') }}</span>
              <EncodingSelect
                v-model="signatureEncoding"
                :options="['base64', 'hex', 'base64url', 'utf8']"
              />
            </label>
          </div>
          <p class="field__hint">
            {{ t('tools.signature.hints.hash') }}
          </p>
        </template>

        <template #footer>
          <RunBar
            :running="running"
            :disabled="missingInput"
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
        :verdict="verdict"
        :title="t('tools.signature.results.output')"
        :copyable="false"
        :use-as-input="useAsInput"
        :views="views"
        @retry="run"
      >
        <template #view="{ viewId }">
          <StatGrid
            v-if="viewId === 'summary' && data"
            :items="stats"
          />

          <ProductText
            v-else-if="viewId === 'signature' && data"
            :label="t('tools.signature.views.signature')"
            :content="String(data.signature ?? '')"
          />
        </template>
      </ResultPanel>
    </template>

    <template #usage>
      <p class="prose">
        {{ t('tools.signature.description') }}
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
