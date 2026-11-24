<script setup lang="ts">
/**
 * 密钥生成工具页。
 *
 * 生成的私钥只存在于组件局部状态；离开页面即丢弃，
 * **不写**任何浏览器存储（AGENTS.md §4.11）。
 */
import { ElCheckbox } from 'element-plus/es/components/checkbox/index'
import 'element-plus/es/components/checkbox/style/css'
import { ElInput } from 'element-plus/es/components/input/index'
import 'element-plus/es/components/input/style/css'
import { ElOption, ElOptionGroup, ElSelect } from 'element-plus/es/components/select/index'
import 'element-plus/es/components/select/style/css'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'

import DownloadButton from '@/components/tool/DownloadButton.vue'
import ResultPanel, { type ResultView } from '@/components/tool/ResultPanel.vue'
import RunBar from '@/components/tool/RunBar.vue'
import StatGrid, { type StatGridItem } from '@/components/tool/StatGrid.vue'
import ToolPageLayout from '@/components/tool/ToolPageLayout.vue'
import ToolPanel from '@/components/tool/ToolPanel.vue'
import { useToolRun } from '@/composables/useToolRun'
import { DEFAULT_EXAMPLE } from '@/tools/keys/keygen/example'
import {
  buildAlgorithmGroups,
  isPQCAlgorithm,
  isPQCKEMAlgorithm,
} from '@/tools/pqcAlgorithms'

/** 后端 keygen 工具的响应。 */
interface KeyGenResult {
  privateKey: { pem: string; derBase64?: string }
  publicKey: { pem: string; derBase64?: string }
  algorithm: string
  bits: number
  curve: string
}

/** 常见问题条目。 */
interface FaqItem {
  q: string
  a: string
}

const { t, tm } = useI18n()

/** 算法下拉的分组（传统 / 后量子签名 / 后量子密钥封装）。 */
const ALGORITHM_GROUPS = buildAlgorithmGroups(
  ['RSA', 'SM2', 'EC', 'Ed25519', 'Ed448', 'X25519', 'X448'],
  true,
)
const BITS = [1024, 2048, 3072, 4096] as const
const CURVES = ['P-256', 'P-384', 'P-521', 'SM2'] as const
const PRIVATE_FORMATS = ['pkcs8', 'pkcs1'] as const
const PUBLIC_FORMATS = ['spki'] as const
const PBE_CIPHERS = ['AES-256-CBC', 'DES-EDE3-CBC'] as const

const algorithm = ref<string>('RSA')
const bits = ref<number>(2048)
const curve = ref<string>('P-256')
const privateFormat = ref<string>('pkcs8')
const publicFormat = ref<string>('spki')
const encrypt = ref(false)
const pbeCipher = ref<string>('AES-256-CBC')
const passphrase = ref('')

const {
  state,
  data,
  meta,
  error,
  run: execute,
  reset: resetRun,
} = useToolRun<KeyGenResult>({ slug: 'keygen' })

const running = computed(() => state.value === 'loading')

/** 是否是 RSA 算法。 */
const isRSA = computed(() => algorithm.value === 'RSA')

/** 是否是椭圆曲线类算法。 */
const isCurve = computed(() => algorithm.value === 'EC' || algorithm.value === 'SM2')

/** 是否是后量子算法（ML-DSA / SLH-DSA / ML-KEM）。 */
const isPQC = computed(() => isPQCAlgorithm(algorithm.value))

/** 是否是只能做密钥封装的后量子算法（ML-KEM）。 */
const isKEM = computed(() => isPQCKEMAlgorithm(algorithm.value))

/** 结果文本：私钥与公钥分区展示。 */
const resultText = computed(() => {
  const result = data.value
  if (!result) {
    return ''
  }
  return [
    `# ${t('tools.keygen.results.privateKey')}`,
    result.privateKey.pem,
    '',
    `# ${t('tools.keygen.results.publicKey')}`,
    result.publicKey.pem,
  ].join('\n')
})

const faq = computed<FaqItem[]>(() => tm('tools.keygen.faq') as FaqItem[])

/** 结果页签：摘要 / 私钥 / 公钥 / 下载。 */
const views = computed<ResultView[]>(() => [
  { id: 'summary', label: t('tools.keygen.views.summary') },
  { id: 'private', label: t('tools.keygen.views.private') },
  { id: 'public', label: t('tools.keygen.views.public') },
  { id: 'downloads', label: t('tools.keygen.views.downloads') },
])

/** 当前页签。 */
const activeView = ref('summary')

/** 摘要统计卡片。 */
const stats = computed<StatGridItem[]>(() => {
  const result = data.value
  if (!result) {
    return []
  }
  const items: StatGridItem[] = [
    { label: t('tools.keygen.results.algorithm'), value: result.algorithm },
  ]
  if (result.curve) {
    items.push({ label: t('tools.keygen.results.curve'), value: result.curve })
  } else if (result.bits) {
    items.push({ label: t('tools.keygen.results.bits'), value: `${result.bits} bit` })
  }
  items.push({
    label: t('tools.keygen.results.privateFormat'),
    value: privateFormat.value,
  })
  items.push({
    label: t('tools.keygen.results.publicFormat'),
    value: publicFormat.value,
  })
  return items
})

/** 某个页签对应的产物文本。 */
function productText(viewId: string): string {
  const result = data.value
  if (!result) {
    return ''
  }
  if (viewId === 'private') {
    return result.privateKey.pem
  }
  if (viewId === 'public') {
    return result.publicKey.pem
  }
  return ''
}

/** 运行当前输入。 */
function run(): void {
  void execute({
    algorithm: algorithm.value,
    bits: isRSA.value ? bits.value : 0,
    curve: isCurve.value ? curve.value : '',
    privateFormat: privateFormat.value,
    publicFormat: publicFormat.value,
    encrypt: encrypt.value
      ? { cipher: pbeCipher.value, passphrase: passphrase.value }
      : null,
  })
}

/** 重置表单与结果。 */
function reset(): void {
  algorithm.value = 'RSA'
  bits.value = 2048
  curve.value = 'P-256'
  privateFormat.value = 'pkcs8'
  publicFormat.value = 'spki'
  encrypt.value = false
  pbeCipher.value = 'AES-256-CBC'
  passphrase.value = ''
  resetRun()
}

/** 填入示例。 */
function fillExample(): void {
  algorithm.value = DEFAULT_EXAMPLE.algorithm
  bits.value = DEFAULT_EXAMPLE.bits
  curve.value = DEFAULT_EXAMPLE.curve
  privateFormat.value = 'pkcs8'
  publicFormat.value = 'spki'
  encrypt.value = DEFAULT_EXAMPLE.encrypt
  pbeCipher.value = 'AES-256-CBC'
  passphrase.value = ''
  resetRun()
}
</script>

<template>
  <ToolPageLayout
    slug="keygen"
  >
    <template #panel>
      <ToolPanel>
        <template #input>
          <label class="field">
            <span class="field__label">{{ t('tools.keygen.fields.algorithm') }}</span>
            <ElSelect
              v-model="algorithm"
              class="field__select"
              :aria-label="t('tools.keygen.fields.algorithm')"
              @change="resetRun()"
            >
              <ElOptionGroup
                v-for="group in ALGORITHM_GROUPS"
                :key="group.key"
                :label="t(`tools.keygen.options.algorithmGroups.${group.key}`)"
              >
                <ElOption
                  v-for="name in group.algorithms"
                  :key="name"
                  :label="t(`tools.keygen.options.algorithms.${name}`)"
                  :value="name"
                />
              </ElOptionGroup>
            </ElSelect>
          </label>

          <div class="field-row">
            <label
              v-if="isRSA"
              class="field"
            >
              <span class="field__label">{{ t('tools.keygen.fields.bits') }}</span>
              <ElSelect
                v-model="bits"
                class="field__select"
                :aria-label="t('tools.keygen.fields.bits')"
              >
                <ElOption
                  v-for="n in BITS"
                  :key="n"
                  :label="String(n)"
                  :value="n"
                />
              </ElSelect>
            </label>

            <label
              v-if="isCurve"
              class="field"
            >
              <span class="field__label">{{ t('tools.keygen.fields.curve') }}</span>
              <ElSelect
                v-model="curve"
                class="field__select"
                :aria-label="t('tools.keygen.fields.curve')"
              >
                <ElOption
                  v-for="name in CURVES"
                  :key="name"
                  :label="String(name)"
                  :value="name"
                />
              </ElSelect>
            </label>
          </div>

          <div class="field-row">
            <label class="field">
              <span class="field__label">{{ t('tools.keygen.fields.privateFormat') }}</span>
              <ElSelect
                v-model="privateFormat"
                class="field__select"
                :aria-label="t('tools.keygen.fields.privateFormat')"
              >
                <ElOption
                  v-for="name in PRIVATE_FORMATS"
                  :key="name"
                  :label="String(name)"
                  :value="name"
                />
              </ElSelect>
            </label>

            <label class="field">
              <span class="field__label">{{ t('tools.keygen.fields.publicFormat') }}</span>
              <ElSelect
                v-model="publicFormat"
                class="field__select"
                :aria-label="t('tools.keygen.fields.publicFormat')"
              >
                <ElOption
                  v-for="name in PUBLIC_FORMATS"
                  :key="name"
                  :label="String(name)"
                  :value="name"
                />
              </ElSelect>
            </label>
          </div>

          <p class="field__hint">
            {{ t('tools.keygen.hints.format') }}
          </p>

          <p
            v-if="isPQC && !isKEM"
            class="field__hint"
          >
            {{ t('tools.keygen.hints.pqcSigning') }}
          </p>

          <p
            v-if="isKEM"
            class="field__hint"
          >
            {{ t('tools.keygen.hints.pqcKEM') }}
          </p>
        </template>

        <template #options>
          <ElCheckbox
            v-model="encrypt"
            class="field__checkbox"
          >
            {{ t('tools.keygen.fields.encrypt') }}
          </ElCheckbox>

          <template v-if="encrypt">
            <label class="field">
              <span class="field__label">{{ t('tools.keygen.fields.pbeCipher') }}</span>
              <ElSelect
                v-model="pbeCipher"
                class="field__select"
                :aria-label="t('tools.keygen.fields.pbeCipher')"
              >
                <ElOption
                  v-for="name in PBE_CIPHERS"
                  :key="name"
                  :label="String(name)"
                  :value="name"
                />
              </ElSelect>
            </label>

            <label class="field">
              <span class="field__label">{{ t('tools.keygen.fields.passphrase') }}</span>
              <ElInput
                v-model="passphrase"
                type="password"
                class="field__input"
                autocomplete="off"
                :aria-label="t('tools.keygen.fields.passphrase')"
              />
            </label>
          </template>

          <p class="field__hint">
            {{ t('tools.keygen.hints.encrypt') }}
          </p>
        </template>

        <template #footer>
          <RunBar
            :running="running"
            :disabled="encrypt && passphrase === ''"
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
        :title="t('tools.keygen.results.keys')"
        :views="views"
        @retry="run"
      >
        <template #view="{ viewId }">
          <StatGrid
            v-if="viewId === 'summary'"
            :items="stats"
          />
          <div
            v-else-if="viewId === 'downloads' && data"
            class="downloads"
          >
            <p class="downloads__hint">
              {{ t('tools.keygen.results.downloadHint') }}
            </p>
            <div class="downloads__row">
              <DownloadButton
                filename="private.pem"
                :content="data.privateKey.pem"
                mime="application/x-pem-file"
                :label="t('tools.keygen.results.downloadPrivate')"
              />
              <DownloadButton
                filename="public.pem"
                :content="data.publicKey.pem"
                mime="application/x-pem-file"
                :label="t('tools.keygen.results.downloadPublic')"
              />
            </div>
          </div>
          <pre
            v-else-if="productText(viewId) !== ''"
            class="product"
          ><code>{{ productText(viewId) }}</code></pre>
        </template>
      </ResultPanel>
    </template>

    <template #usage>
      <p class="prose">
        {{ t('tools.keygen.description') }}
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

/* 下载区：两个产物并排，窄屏自动换行。 */
.downloads {
  display: flex;
  flex-direction: column;
  gap: var(--tb-space-2);
}

.downloads__hint {
  margin: 0;
  font-size: var(--tb-font-xs);
  color: var(--tb-text-tertiary);
}

.downloads__row {
  display: flex;
  flex-wrap: wrap;
  gap: var(--tb-space-2);
}
</style>
