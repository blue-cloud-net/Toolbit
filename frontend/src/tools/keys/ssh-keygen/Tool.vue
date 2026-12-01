<script setup lang="ts">
/**
 * SSH 密钥生成工具页。
 *
 * 输入只存在于组件局部状态；离开页面即丢弃，**不写**任何浏览器存储。
 */
import { ElInput } from 'element-plus/es/components/input/index'
import 'element-plus/es/components/input/style/css'
import { ElInputNumber } from 'element-plus/es/components/input-number/index'
import 'element-plus/es/components/input-number/style/css'
import { ElOption, ElSelect } from 'element-plus/es/components/select/index'
import 'element-plus/es/components/select/style/css'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'

import ProductText from '@/components/tool/ProductText.vue'
import ResultPanel, { type ResultView } from '@/components/tool/ResultPanel.vue'
import RunBar from '@/components/tool/RunBar.vue'
import StatGrid from '@/components/tool/StatGrid.vue'
import ToolPageLayout from '@/components/tool/ToolPageLayout.vue'
import ToolPanel from '@/components/tool/ToolPanel.vue'
import { buildSummary } from '@/components/tool/summary'
import { useToolRun } from '@/composables/useToolRun'
import { EXAMPLES } from '@/tools/keys/ssh-keygen/example'

/** 后端 ssh-keygen 工具的响应。 */
interface SSHKeygenResult {
  /** 算法。 */
  algorithm: string
  /** 私钥（OpenSSH 格式）。 */
  privateKey: string
  /** 公钥（OpenSSH 格式）。 */
  publicKey: string
  /** authorized_keys 行。 */
  authorizedKey: string
  /** 指纹。 */
  fingerprint: string
  /** 注释。 */
  comment: string
  /** 密钥位数。 */
  bits: number
}

/** 常见问题条目。 */
interface FaqItem {
  q: string
  a: string
}

const { t, tm } = useI18n()

const algorithm = ref('Ed25519')
const bits = ref(3072)
const comment = ref('toolbit@example.com')

const { state, data, meta, error, run: execute, reset: resetRun } = useToolRun<SSHKeygenResult>({
  slug: 'ssh-keygen',
})

const running = computed(() => state.value === 'loading')

/** 摘要卡片：4 项关键字段。 */
const stats = computed(() =>
  buildSummary(
    data.value as unknown as Record<string, unknown> | null,
    [
      { key: 'algorithm', label: t('tools.ssh-keygen.results.algorithm') },
      ...(data.value?.algorithm === 'RSA' ? [{ key: 'bits', label: t('tools.ssh-keygen.results.bits') }] : []),
      { key: 'comment', label: t('tools.ssh-keygen.results.comment') },
      { key: 'fingerprint', label: t('tools.ssh-keygen.results.fingerprint'), wide: true },
    ],
    { yes: t('common.states.yes'), no: t('common.states.no') },
  ),
)

/** 结果页签：摘要 / 私钥 / 公钥。 */
const views = computed<ResultView[]>(() => [
  { id: 'summary', label: t('tools.ssh-keygen.views.summary') },
  { id: 'key' },
  { id: 'publicKey' },
])

/** 当前页签；默认停在「摘要」。 */
const activeView = ref('summary')

const faq = computed<FaqItem[]>(() => tm('tools.ssh-keygen.faq') as FaqItem[])

/**
 * 必填项是否缺失。
 *
 * 注释会写进公钥（`ssh-rsa AAAA… comment`），是这份密钥材料的组成部分：
 * 空白输入不该打到后端。
 */
const missingInput = computed(() => comment.value.trim() === '')

/** 运行当前输入。 */
function run(): void {
  // 输入框的回车快捷键绕过 RunBar 的 disabled，因此这里再守一道。
  if (comment.value.trim() === '') {
    return
  }
  void execute({
    algorithm: algorithm.value,
    bits: bits.value,
    comment: comment.value,
  })
}

// ⚠️ **不**自动运行：
// 改注释也会重新生成随机密钥对——用户可能刚复制完旧公钥就去修正文案，
// 结果拿到的是**另一对**密钥。密钥生成必须是一个明确的动作。

/** 重置表单与结果。 */
function reset(): void {
  algorithm.value = 'Ed25519'
  bits.value = 3072
  comment.value = 'toolbit@example.com'
  resetRun()
}

/** 填入指定示例。 */
function fillExample(index: number): void {
  const example = EXAMPLES[index]
  if (!example) {
    return
  }
  algorithm.value = example.algorithm
  resetRun()
}
</script>

<template>
  <ToolPageLayout
    slug="ssh-keygen"
  >
    <template #panel>
      <ToolPanel>
        <template #input>
          <label class="field">
            <span class="field__label">{{ t('tools.ssh-keygen.fields.algorithm') }}</span>
            <ElSelect
              v-model="algorithm"
              class="field__select"
              :aria-label="t('tools.ssh-keygen.fields.algorithm')"
            >
              <ElOption
                :label="t('tools.ssh-keygen.options.algorithm.Ed25519')"
                value="Ed25519"
              />
              <ElOption
                :label="t('tools.ssh-keygen.options.algorithm.RSA')"
                value="RSA"
              />
            </ElSelect>
          </label>

          <label
            v-if="algorithm === 'RSA'"
            class="field"
          >
            <span class="field__label">{{ t('tools.ssh-keygen.fields.bits') }}</span>
            <ElInputNumber
              v-model="bits"
              class="field__select"
              :min="2048"
              :max="8192"
              :step="1024"
              :aria-label="t('tools.ssh-keygen.fields.bits')"
            />
          </label>

          <label class="field field--grow">
            <span class="field__label">{{ t('tools.ssh-keygen.fields.comment') }}</span>
            <ElInput
              v-model="comment"
              class="field__input tb-mono"
              autocomplete="off"
              :aria-label="t('tools.ssh-keygen.fields.comment')"
              @keydown.enter.prevent="run"
            />
          </label>

          <p class="field__hint">
            {{ t('tools.ssh-keygen.hints.privateKey') }}
          </p>
        </template>

        <template #footer>
          <RunBar
            :running="running"
            :disabled="missingInput"
            :examples="EXAMPLES"
            :slug="'ssh-keygen'"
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
        :meta="meta"
        :error="error"
        :views="views"
        :title="t('tools.ssh-keygen.results.privateKey')"
        :copyable="false"
        @retry="run"
      >
        <template #view="{ viewId }">
          <template v-if="viewId === 'summary' && data">
            <StatGrid :items="stats" />
          </template>

          <ProductText
            v-else-if="viewId === 'key' && data"
            :label="t('tools.ssh-keygen.views.key')"
            :content="String(data.privateKey ?? '')"
          />

          <!--
            公钥必须一并给出：典型用途是把公钥写进远端的 authorized_keys，
            只给私钥的话，下一步直接被截断。
          -->
          <ProductText
            v-else-if="viewId === 'publicKey' && data"
            :label="t('tools.ssh-keygen.views.publicKey')"
            :content="String(data.publicKey ?? '')"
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
