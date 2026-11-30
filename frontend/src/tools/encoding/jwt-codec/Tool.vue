<script setup lang="ts">
/**
 * JWT 编解码工具页。
 *
 * 输入只存在于组件局部状态；离开页面即丢弃，**不写**任何浏览器存储。
 *
 * 结果分五个页签：摘要 / 头部 / 载荷 / 签名 / 验签。
 *
 * 语义规则（全部来自 `jwtStatus.ts`，纯函数）：
 * - 「未检测」（没做验签尝试，或算法不受支持、密钥不可用而没法验签）
 *   用**中性**徽标 —— 既不是成功色，也不是错误色；
 * - `headerAlg.known=false`（算法不在受支持集合内）同样用中性样式；
 * - 未知码一律按中性处理，不会给出错误的颜色。
 */
import { ElInput } from 'element-plus/es/components/input/index'
import 'element-plus/es/components/input/style/css'
import { ElOption, ElSelect } from 'element-plus/es/components/select/index'
import 'element-plus/es/components/select/style/css'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'

import CodeEditor from '@/components/tool/CodeEditor.vue'
import KeyValueTable, { type KeyValueRow } from '@/components/tool/KeyValueTable.vue'
import ProductText from '@/components/tool/ProductText.vue'
import ResultPanel, { type ResultView } from '@/components/tool/ResultPanel.vue'
import RunBar from '@/components/tool/RunBar.vue'
import StatGrid, { type StatGridItem, type StatGridLevel } from '@/components/tool/StatGrid.vue'
import ToolPageLayout from '@/components/tool/ToolPageLayout.vue'
import ToolPanel from '@/components/tool/ToolPanel.vue'
import { useToolRun } from '@/composables/useToolRun'
import { EXAMPLES } from '@/tools/encoding/jwt-codec/example'
import {
  formatUnixTime,
  headerAlgBadge,
  keyKindKey,
  timeStatusBadge,
  verificationBadge,
  verificationReasonKey,
  type JwtBadgeLevel,
  type JwtCodecResult,
} from '@/tools/encoding/jwt-codec/jwtStatus'

/** 常见问题条目。 */
interface FaqItem {
  q: string
  a: string
}

type Operation = 'decode' | 'encode' | 'verify'
type Algorithm = 'HS256' | 'HS384' | 'HS512'

/**
 * 徽标级别 → 共享组件的语义级别。
 *
 * 语义色只能取共享组件的取值范围，工具页不另造颜色。
 */
const BADGE_LEVELS: Record<JwtBadgeLevel, StatGridLevel> = {
  ok: 'success',
  warn: 'warning',
  neutral: 'muted',
  bad: 'danger',
}

/** 空值占位符。 */
const PLACEHOLDER = '-'

const { t, tm } = useI18n()

const operation = ref<Operation>('decode')
const token = ref('')
const headerText = ref('')
const payloadText = ref('')
const secret = ref('')
const publicKey = ref('')
const algorithm = ref<Algorithm>('HS256')
const jsonError = ref('')

const { state, data, meta, error, run: execute, reset: resetRun } = useToolRun<JwtCodecResult>({
  slug: 'jwt-codec',
})

const running = computed(() => state.value === 'loading')
const faq = computed<FaqItem[]>(() => tm('tools.jwt-codec.faq') as FaqItem[])

/** 验签结论徽标。 */
const outcomeBadge = computed(() => verificationBadge(data.value?.verification?.outcome))

/** 时间状态徽标。 */
const timeBadge = computed(() => timeStatusBadge(data.value?.time?.status))

/** 头部算法徽标。 */
const algBadge = computed(() => headerAlgBadge(data.value?.headerAlg?.known))

/** 结果正文：生成时给出令牌，解析与校验时给出完整 JSON。 */
const resultText = computed(() => {
  const result = data.value
  if (!result) {
    return ''
  }
  if (result.token) {
    return result.token
  }
  return JSON.stringify(
    {
      header: result.header ?? {},
      payload: result.payload ?? {},
      signature: result.signature ?? '',
      verification: result.verification ?? null,
      time: result.time ?? null,
      headerAlg: result.headerAlg ?? null,
      valid: result.valid ?? null,
    },
    null,
    2,
  )
})

/**
 * 当前操作的必填项是否齐备。
 *
 * 缺项时不发请求：生成需要头部、载荷与密钥三者，解析与校验需要令牌。
 * 密钥在验签时**不是**必填（HS 用 secret，RS / PS / ES 用公钥，
 * 实际用哪个取决于令牌头部的 alg，要解析令牌后才知道），
 * 缺密钥是**结论**而不是请求错误，因此不在这里拦。
 */
const canRun = computed(() => {
  if (operation.value === 'encode') {
    return (
      headerText.value.trim() !== '' &&
      payloadText.value.trim() !== '' &&
      secret.value !== ''
    )
  }
  return token.value.trim() !== ''
})

/**
 * 结果是否值得**整体**复制。
 *
 * 生成模式的结果就是一段令牌，整体复制有意义；
 * 解析与校验的结果是多段明细（头部、载荷、签名、验签明细、时间状态），
 * 每一段都有自己的复制入口，总框再拼一份没有价值。
 */
const canCopyResult = computed(() => Boolean(data.value?.token))

/** 摘要卡片：验签结论、时间状态、头部算法、密钥类型与签名。 */
const stats = computed<StatGridItem[]>(() => {
  const result = data.value
  if (!result) {
    return []
  }
  const items: StatGridItem[] = [
    {
      label: t('tools.jwt-codec.results.verification.outcome'),
      value: t(outcomeBadge.value.key),
      level: BADGE_LEVELS[outcomeBadge.value.level],
      hint: t(verificationReasonKey(result.verification?.reason)),
    },
    {
      label: t('tools.jwt-codec.results.time.status'),
      value: t(timeBadge.value.key),
      level: BADGE_LEVELS[timeBadge.value.level],
      hint: result.time?.status ?? PLACEHOLDER,
    },
    {
      label: t('tools.jwt-codec.results.headerAlg.title'),
      value: result.headerAlg?.value || PLACEHOLDER,
      level: BADGE_LEVELS[algBadge.value.level],
      hint: t(algBadge.value.key),
    },
    {
      label: t('tools.jwt-codec.results.verification.keyKind'),
      value: t(keyKindKey(result.verification?.keyKind)),
      level: 'muted',
      hint: result.verification?.keyKind || PLACEHOLDER,
    },
  ]
  if (result.signature) {
    items.push({
      label: t('tools.jwt-codec.results.signature'),
      value: result.signature,
      wide: true,
    })
  }
  return items
})

/** 验签明细行。 */
const verificationRows = computed<KeyValueRow[]>(() => {
  const result = data.value
  if (!result) {
    return []
  }
  const verification = result.verification
  const algorithm = verification?.algorithm || result.headerAlg?.value || ''
  return [
    {
      label: t('tools.jwt-codec.results.verification.outcome'),
      value: t(outcomeBadge.value.key),
      level: BADGE_LEVELS[outcomeBadge.value.level],
      hint: verification?.outcome || PLACEHOLDER,
    },
    {
      label: t('tools.jwt-codec.results.verification.reason'),
      value: t(verificationReasonKey(verification?.reason)),
      hint: verification?.reason || PLACEHOLDER,
    },
    {
      label: t('tools.jwt-codec.results.verification.algorithm'),
      value: algorithm || PLACEHOLDER,
      level: BADGE_LEVELS[algBadge.value.level],
      hint: t(algBadge.value.key),
    },
    {
      label: t('tools.jwt-codec.results.verification.keyKind'),
      value: t(keyKindKey(verification?.keyKind)),
      level: 'muted',
      hint: verification?.keyKind || PLACEHOLDER,
    },
    {
      label: t('tools.jwt-codec.results.verification.attempted'),
      value: verification?.attempted
        ? t('tools.jwt-codec.results.verification.yes')
        : t('tools.jwt-codec.results.verification.no'),
      level: 'muted',
    },
  ]
})

/** 时间状态行：本地化时间 + 原始 Unix 秒。 */
const timeRows = computed<KeyValueRow[]>(() => {
  const result = data.value
  if (!result) {
    return []
  }
  const time = result.time
  return [
    {
      label: t('tools.jwt-codec.results.time.status'),
      value: t(timeBadge.value.key),
      level: BADGE_LEVELS[timeBadge.value.level],
      hint: time?.status || PLACEHOLDER,
    },
    {
      label: t('tools.jwt-codec.results.time.iat'),
      value: formatUnixTime(time?.iat) || PLACEHOLDER,
      hint: time?.iat ? t('tools.jwt-codec.results.time.unixSeconds', { seconds: time.iat }) : '',
    },
    {
      label: t('tools.jwt-codec.results.time.exp'),
      value: formatUnixTime(time?.exp) || PLACEHOLDER,
      hint: time?.exp ? t('tools.jwt-codec.results.time.unixSeconds', { seconds: time.exp }) : '',
    },
    {
      label: t('tools.jwt-codec.results.time.nbf'),
      value: formatUnixTime(time?.nbf) || PLACEHOLDER,
      hint: time?.nbf ? t('tools.jwt-codec.results.time.unixSeconds', { seconds: time.nbf }) : '',
    },
    {
      label: t('tools.jwt-codec.results.time.now'),
      value: formatUnixTime(time?.now) || PLACEHOLDER,
      hint: time?.now ? t('tools.jwt-codec.results.time.unixSeconds', { seconds: time.now }) : '',
    },
  ]
})

/** 头部 JSON 文本。 */
const headerJson = computed(() => JSON.stringify(data.value?.header ?? {}, null, 2))

/** 载荷 JSON 文本。 */
const payloadJson = computed(() => JSON.stringify(data.value?.payload ?? {}, null, 2))

/** 签名文本。 */
const signatureText = computed(() => data.value?.signature ?? '')

/** 结果页签：摘要 / 头部 / 载荷 / 签名 / 验签。 */
const views = computed<ResultView[]>(() => [
  { id: 'summary', label: t('tools.jwt-codec.views.summary') },
  { id: 'header', label: t('tools.jwt-codec.views.header') },
  { id: 'payload', label: t('tools.jwt-codec.views.payload') },
  { id: 'signature', label: t('tools.jwt-codec.views.signature') },
  { id: 'verification', label: t('tools.jwt-codec.views.verification') },
])

/** 当前页签；默认停在「摘要」。 */
const activeView = ref('summary')

/** 解析 JSON 对象；内容不是对象时返回 undefined。 */
function parseJsonObject(text: string): Record<string, unknown> | undefined {
  try {
    const parsed: unknown = JSON.parse(text)
    if (parsed === null || typeof parsed !== 'object' || Array.isArray(parsed)) {
      return undefined
    }
    return parsed as Record<string, unknown>
  } catch {
    return undefined
  }
}

/** 运行当前输入。 */
function run(): void {
  jsonError.value = ''

  // 空白 / 缺项输入不发请求：按钮、快捷键与「作为新输入」都走这里。
  if (!canRun.value) {
    return
  }

  if (operation.value === 'encode') {
    const header = parseJsonObject(headerText.value)
    const payload = parseJsonObject(payloadText.value)
    if (!header || !payload) {
      jsonError.value = t('tools.jwt-codec.hints.invalidJson')
      return
    }
    void execute({
      operation: operation.value,
      header,
      payload,
      secret: secret.value,
      algorithm: algorithm.value,
    })
    return
  }

  void execute({
    operation: operation.value,
    token: token.value,
    // HS 系列取 secret，RS / PS / ES 系列取公钥；服务端按令牌头部的 alg 决定用哪个。
    secret: operation.value === 'verify' ? secret.value : '',
    publicKey: operation.value === 'verify' ? publicKey.value : '',
  })
}

/** 重置表单与结果。 */
function reset(): void {
  operation.value = 'decode'
  token.value = ''
  headerText.value = ''
  payloadText.value = ''
  secret.value = ''
  publicKey.value = ''
  algorithm.value = 'HS256'
  jsonError.value = ''
  resetRun()
}

/** 填入指定示例。 */
function fillExample(index: number): void {
  const example = EXAMPLES[index]
  if (!example) {
    return
  }
  operation.value = example.operation
  token.value = example.token
  headerText.value = example.header
  payloadText.value = example.payload
  publicKey.value = ''
  secret.value = example.secret
  algorithm.value = example.algorithm
  jsonError.value = ''
  resetRun()
}

/** Ctrl / ⌘ + Enter 触发运行。 */
function onKeydown(event: KeyboardEvent): void {
  if ((event.ctrlKey || event.metaKey) && event.key === 'Enter') {
    event.preventDefault()
    run()
  }
}
</script>

<template>
  <ToolPageLayout
    slug="jwt-codec"
  >
    <template #panel>
      <ToolPanel>
        <template #input>
          <label
            v-if="operation !== 'encode'"
            class="field"
          >
            <span class="field__label">{{ t('tools.jwt-codec.fields.token') }}</span>
            <ElInput
              v-model="token"
              type="textarea"
              class="field__textarea tb-mono"
              :rows="3"
              spellcheck="false"
              :aria-label="t('tools.jwt-codec.fields.token')"
              @keydown="(event) => onKeydown(event as KeyboardEvent)"
            />
          </label>

          <label
            v-if="operation === 'encode'"
            class="field"
          >
            <span class="field__label">{{ t('tools.jwt-codec.fields.header') }}</span>
            <CodeEditor
              v-model="headerText"
              :label="t('tools.jwt-codec.fields.header')"
              :max-rows="8"
              @run="run"
            />
          </label>

          <label
            v-if="operation === 'encode'"
            class="field"
          >
            <span class="field__label">{{ t('tools.jwt-codec.fields.payload') }}</span>
            <CodeEditor
              v-model="payloadText"
              :label="t('tools.jwt-codec.fields.payload')"
              :max-rows="10"
              @run="run"
            />
          </label>

          <p
            v-if="jsonError"
            class="input-error"
          >
            {{ jsonError }}
          </p>

          <p
            v-else-if="!canRun"
            class="field__hint"
          >
            {{
              t(
                operation === 'encode'
                  ? 'tools.jwt-codec.hints.missingEncodeFields'
                  : 'tools.jwt-codec.hints.missingToken',
              )
            }}
          </p>

          <p class="field__hint">
            {{ t('tools.jwt-codec.hints.input') }}
          </p>
        </template>

        <template #options>
          <div class="field-row">
            <label class="field">
              <span class="field__label">{{ t('tools.jwt-codec.fields.operation') }}</span>
              <ElSelect
                v-model="operation"
                class="field__select"
                :aria-label="t('tools.jwt-codec.fields.operation')"
              >
                <ElOption
                  :label="t('tools.jwt-codec.options.operation.decode')"
                  value="decode"
                />
                <ElOption
                  :label="t('tools.jwt-codec.options.operation.encode')"
                  value="encode"
                />
                <ElOption
                  :label="t('tools.jwt-codec.options.operation.verify')"
                  value="verify"
                />
              </ElSelect>
            </label>

            <label
              v-if="operation === 'encode'"
              class="field"
            >
              <span class="field__label">{{ t('tools.jwt-codec.fields.algorithm') }}</span>
              <ElSelect
                v-model="algorithm"
                class="field__select"
                :aria-label="t('tools.jwt-codec.fields.algorithm')"
              >
                <ElOption
                  label="HS256"
                  value="HS256"
                />
                <ElOption
                  label="HS384"
                  value="HS384"
                />
                <ElOption
                  label="HS512"
                  value="HS512"
                />
              </ElSelect>
            </label>
          </div>

          <label
            v-if="operation !== 'decode'"
            class="field"
          >
            <span class="field__label">{{ t('tools.jwt-codec.fields.secret') }}</span>
            <ElInput
              v-model="secret"
              type="password"
              class="field__input"
              autocomplete="off"
              spellcheck="false"
            />
          </label>
          <p
            v-if="operation !== 'decode'"
            class="field__hint"
          >
            {{ t('tools.jwt-codec.hints.secret') }}
          </p>

          <label
            v-if="operation === 'verify'"
            class="field"
          >
            <span class="field__label">{{ t('tools.jwt-codec.fields.publicKey') }}</span>
            <ElInput
              v-model="publicKey"
              type="textarea"
              class="field__textarea tb-mono"
              :rows="5"
              autocomplete="off"
              spellcheck="false"
              :aria-label="t('tools.jwt-codec.fields.publicKey')"
            />
          </label>
          <p
            v-if="operation === 'verify'"
            class="field__hint"
          >
            {{ t('tools.jwt-codec.hints.publicKey') }}
          </p>

          <p class="field__hint">
            {{ t('tools.jwt-codec.hints.algorithm') }}
          </p>
        </template>

        <template #footer>
          <RunBar
            :running="running"
            :disabled="!canRun"
            :examples="EXAMPLES"
            :slug="'jwt-codec'"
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
        :title="t('tools.jwt-codec.results.output')"
        :views="views"
        :copyable="canCopyResult"
        @retry="run"
      >
        <template #view="{ viewId }">
          <StatGrid
            v-if="viewId === 'summary' && data"
            :items="stats"
          />

          <ProductText
            v-else-if="viewId === 'header' && data"
            :label="t('tools.jwt-codec.views.header')"
            :content="headerJson"
            filename="jwt-header.json"
            mime="application/json;charset=utf-8"
          />

          <ProductText
            v-else-if="viewId === 'payload' && data"
            :label="t('tools.jwt-codec.views.payload')"
            :content="payloadJson"
            filename="jwt-payload.json"
            mime="application/json;charset=utf-8"
          />

          <ProductText
            v-else-if="viewId === 'signature' && data"
            :label="t('tools.jwt-codec.results.signature')"
            :content="signatureText"
            filename="jwt-signature.txt"
            mime="text/plain;charset=utf-8"
          />

          <div
            v-else-if="viewId === 'verification' && data"
            class="verify"
          >
            <div class="verify__verdict">
              <span
                class="badge"
                :class="`badge--${outcomeBadge.level}`"
              >{{ t(outcomeBadge.key) }}</span>
              <span class="verify__reason">
                {{ t(verificationReasonKey(data.verification?.reason)) }}
              </span>
            </div>

            <h3 class="verify__title">
              {{ t('tools.jwt-codec.results.verification.section') }}
            </h3>
            <KeyValueTable
              :rows="verificationRows"
              :mono="false"
            />

            <h3 class="verify__title">
              {{ t('tools.jwt-codec.results.time.section') }}
            </h3>
            <KeyValueTable
              :rows="timeRows"
              :mono="false"
            />
          </div>
        </template>
      </ResultPanel>
    </template>

    <template #usage>
      <p class="prose">
        {{ t('tools.jwt-codec.hints.output') }}
      </p>
      <p class="prose">
        {{ t('tools.jwt-codec.hints.verdict') }}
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
.input-error {
  margin: 0;
  font-size: var(--tb-font-xs);
  color: var(--tb-danger);
}

.prose {
  margin: 0;
  font-size: var(--tb-font-sm);
  color: var(--tb-text-secondary);
}

.faq {
  margin: 0;
  font-size: var(--tb-font-sm);
}

.faq__q {
  margin-top: var(--tb-space-2);
  font-weight: 600;
  color: var(--tb-text);
}

.faq__a {
  margin: var(--tb-space-1) 0 0;
  color: var(--tb-text-secondary);
}

/* 验签页签：结论徽标 + 明细表。 */
.verify {
  display: flex;
  flex-direction: column;
  gap: var(--tb-space-3);
  min-width: 0;
}

.verify__verdict {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--tb-space-2);
}

.verify__reason {
  font-size: var(--tb-font-sm);
  color: var(--tb-text-secondary);
}

.verify__title {
  margin: 0;
  font-size: var(--tb-font-sm);
  font-weight: 600;
  color: var(--tb-text-secondary);
}

/*
 * 结论徽标：语义色取自设计令牌。
 * 中性（未检测 / 不受支持的算法）用次要文字色，不与成功色或错误色混淆。
 */
.badge {
  display: inline-flex;
  align-items: center;
  padding: var(--tb-space-1) var(--tb-space-3);
  font-size: var(--tb-font-sm);
  font-weight: 600;
  border: 1px solid;
  border-radius: var(--tb-radius-control);
}

.badge--ok {
  color: var(--tb-success);
  background: color-mix(in srgb, var(--tb-success) 12%, var(--tb-bg-elevated));
  border-color: color-mix(in srgb, var(--tb-success) 40%, var(--tb-border));
}

.badge--warn {
  color: var(--tb-warning);
  background: color-mix(in srgb, var(--tb-warning) 12%, var(--tb-bg-elevated));
  border-color: color-mix(in srgb, var(--tb-warning) 40%, var(--tb-border));
}

.badge--bad {
  color: var(--tb-danger);
  background: color-mix(in srgb, var(--tb-danger) 12%, var(--tb-bg-elevated));
  border-color: color-mix(in srgb, var(--tb-danger) 40%, var(--tb-border));
}

.badge--neutral {
  color: var(--tb-text-secondary);
  background: var(--tb-bg-sunken);
  border-color: var(--tb-border);
}
</style>
