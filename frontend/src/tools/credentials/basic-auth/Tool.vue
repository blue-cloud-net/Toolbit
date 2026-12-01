<script setup lang="ts">
/**
 * HTTP Basic 凭据工具页。
 *
 * 输入只存在于组件局部状态；离开页面即丢弃，
 * **不写**任何浏览器存储（AGENTS.md §4.11）。
 */
import { ElInput } from 'element-plus/es/components/input/index'
import 'element-plus/es/components/input/style/css'
import { ElOption, ElSelect } from 'element-plus/es/components/select/index'
import 'element-plus/es/components/select/style/css'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'

import ProductText from '@/components/tool/ProductText.vue'
import ResultPanel, { type ResultView } from '@/components/tool/ResultPanel.vue'
import RunBar from '@/components/tool/RunBar.vue'
import SensitiveInput from '@/components/tool/SensitiveInput.vue'
import StatGrid from '@/components/tool/StatGrid.vue'
import ToolPageLayout from '@/components/tool/ToolPageLayout.vue'
import ToolPanel from '@/components/tool/ToolPanel.vue'
import { buildSummary } from '@/components/tool/summary'
import { useToolRun } from '@/composables/useToolRun'
import { EXAMPLES } from '@/tools/credentials/basic-auth/example'
import type { BasicAuthResult } from '@/types/credentials'

/** 常见问题条目。 */
interface FaqItem {
  q: string
  a: string
}

/** 操作：encode | decode。 */
type Operation = 'encode' | 'decode'

const { t, tm } = useI18n()

const operation = ref<Operation>('encode')
const username = ref('')
const password = ref('')
const header = ref('')

const { state, data, meta, error, run: execute, reset: resetRun } = useToolRun<BasicAuthResult>({
  slug: 'basic-auth',
})

const running = computed(() => state.value === 'loading')
const faq = computed<FaqItem[]>(() => tm('tools.basic-auth.faq') as FaqItem[])

/** 摘要卡片：3 项关键字段。 */
const stats = computed(() =>
  buildSummary(
    data.value as unknown as Record<string, unknown> | null,
    [
      { key: 'operation', label: t('tools.basic-auth.results.operation') },
      { key: 'charset', label: t('tools.basic-auth.results.charset') },
      {
        key: 'nonAscii',
        label: t('tools.basic-auth.results.nonAscii'),
        booleanLevel: { true: 'warning', false: 'muted' },
      },
    ],
    { yes: t('common.states.yes'), no: t('common.states.no') },
  ),
)

/** 结果页签：摘要 / 凭据。 */
const views = computed<ResultView[]>(() => [{ id: 'summary' }, { id: 'credentials' }])

/** 当前页签；默认停在「摘要」。 */
const activeView = ref('summary')

/** 非 ASCII 凭据需要服务端声明字符集，给出提示。 */
const charsetNote = computed(() => {
  if (!data.value?.nonAscii) {
    return ''
  }
  return t('tools.basic-auth.hints.nonAscii')
})

/**
 * 必填项是否缺失。
 *
 * 空白输入不该打到后端：编码要用户名与密码，解码要 Authorization 头。
 */
const missingFields = computed(() => {
  if (operation.value === 'decode') {
    return header.value.trim() === '' ? t('tools.basic-auth.fields.header') : ''
  }
  return [
    username.value.trim() === '' ? t('tools.basic-auth.fields.username') : '',
    password.value.trim() === '' ? t('tools.basic-auth.fields.password') : '',
  ].filter(Boolean).join(t('tools.common.run.fieldSeparator'))
})
const missingInput = computed(() => missingFields.value !== '')

/** 运行当前输入。 */
function run(): void {
  if (operation.value === 'decode') {
    void execute({ operation: 'decode', header: header.value })
    return
  }
  void execute({
    operation: 'encode',
    username: username.value,
    password: password.value,
  })
}

/** 重置表单与结果。 */
function reset(): void {
  operation.value = 'encode'
  username.value = ''
  password.value = ''
  header.value = ''
  resetRun()
}

/** 填入示例。 */
function fillExample(index: number): void {
  const example = EXAMPLES[index]
  if (!example) {
    return
  }
  operation.value = example.operation as Operation
  username.value = example.username
  password.value = example.password
  header.value = example.header
  resetRun()
}
</script>

<template>
  <ToolPageLayout
    slug="basic-auth"
  >
    <template #panel>
      <ToolPanel>
        <template #input>
          <template v-if="operation === 'encode'">
            <label class="field">
              <span class="field__label">{{ t('tools.basic-auth.fields.username') }}</span>
              <ElInput
                v-model="username"
                class="field__input tb-mono"
                autocomplete="off"
                :aria-label="t('tools.basic-auth.fields.username')"
              />
            </label>
            <p class="field__hint">
              {{ t('tools.basic-auth.hints.username') }}
            </p>

            <label class="field">
              <span class="field__label">{{ t('tools.basic-auth.fields.password') }}</span>
              <SensitiveInput
                v-model="password"
                :label="t('tools.basic-auth.fields.password')"
              />
            </label>
            <p class="field__hint">
              {{ t('tools.basic-auth.hints.password') }}
            </p>
          </template>

          <label
            v-else
            class="field"
          >
            <span class="field__label">{{ t('tools.basic-auth.fields.header') }}</span>
            <ElInput
              v-model="header"
              type="textarea"
              class="field__textarea tb-mono"
              :rows="3"
              spellcheck="false"
              autocomplete="off"
              :aria-label="t('tools.basic-auth.fields.header')"
            />
          </label>
          <p class="field__hint">
            {{ t('tools.basic-auth.hints.header') }}
          </p>
        </template>

        <template #options>
          <label class="field">
            <span class="field__label">{{ t('tools.basic-auth.fields.operation') }}</span>
            <ElSelect
              v-model="operation"
              class="field__select"
              :aria-label="t('tools.basic-auth.fields.operation')"
            >
              <ElOption
                :label="t('tools.basic-auth.options.operation.encode')"
                value="encode"
              />
              <ElOption
                :label="t('tools.basic-auth.options.operation.decode')"
                value="decode"
              />
            </ElSelect>
          </label>
          <p class="field__hint">
            {{ t('tools.basic-auth.hints.operation') }}
          </p>
        </template>

        <template #footer>
          <RunBar
            :running="running"
            :disabled="missingInput"
            :missing-fields="missingFields"
            :examples="EXAMPLES"
            slug="basic-auth"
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
        :title="t('tools.basic-auth.results.header')"
        :views="views"
        :copyable="false"
        @retry="run"
      >
        <template #view="{ viewId }">
          <StatGrid
            v-if="viewId === 'summary' && data"
            :items="stats"
          />

          <div
            v-else-if="viewId === 'credentials' && data"
            class="credentials"
          >
            <ProductText
              :label="t('tools.basic-auth.views.header')"
              :content="data.header"
            />
            <ProductText
              :label="t('tools.basic-auth.views.username')"
              :content="data.username"
            />
            <ProductText
              :label="t('tools.basic-auth.views.password')"
              :content="data.password"
            />
          </div>
        </template>
      </ResultPanel>
      <p
        v-if="charsetNote"
        class="prose"
      >
        {{ charsetNote }}
      </p>
    </template>

    <template #usage>
      <p class="prose">
        {{ t('tools.basic-auth.hints.privacy') }}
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
.credentials {
  display: flex;
  flex-direction: column;
  gap: var(--tb-space-3);
  min-width: 0;
}
</style>
