<script setup lang="ts">
/**
 * 权限计算工具页。
 *
 * 输入只存在于组件局部状态；离开页面即丢弃，**不写**任何浏览器存储。
 */
import { ElCheckbox } from 'element-plus/es/components/checkbox/index'
import 'element-plus/es/components/checkbox/style/css'
import { ElInput } from 'element-plus/es/components/input/index'
import 'element-plus/es/components/input/style/css'
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'

import ProductText from '@/components/tool/ProductText.vue'
import ResultPanel, { type ResultView } from '@/components/tool/ResultPanel.vue'
import RunBar from '@/components/tool/RunBar.vue'
import StatGrid from '@/components/tool/StatGrid.vue'
import ToolPageLayout from '@/components/tool/ToolPageLayout.vue'
import ToolPanel from '@/components/tool/ToolPanel.vue'
import { buildSummary } from '@/components/tool/summary'
import { useAutoRun } from '@/composables/useAutoRun'
import { useToolRun } from '@/composables/useToolRun'
import { EXAMPLES, type PermBit, type PermClass } from '@/tools/system/chmod-calc/example'

/** 一个权限类别的明细。 */
interface PermClassInfo {
  /** 类别名：user / group / other。 */
  class: string
  /** 是否可读。 */
  read: boolean
  /** 是否可写。 */
  write: boolean
  /** 是否可执行。 */
  execute: boolean
  /** 符号形式的三个字符。 */
  symbol: string
  /** 该类别的数字形式（4 / 2 / 1）。 */
  numeric: number
  /** 文字说明。 */
  meaning: string
}

/** 后端 chmod-calc 工具的响应。 */
interface ChmodCalcResult {
  /** 八进制形式，如 `755`。 */
  octal: string
  /** 符号形式，如 `rwxr-xr-x`。 */
  symbolic: string
  /** 三个权限类别的明细。 */
  classes: PermClassInfo[]
}

/** 常见问题条目。 */
interface FaqItem {
  q: string
  a: string
}

const { t, tm } = useI18n()

/** 受支持的权限类别；顺序与服务端一致。 */
const CLASSES: readonly PermClass[] = ['user', 'group', 'other']

/** 受支持的权限位；顺序与服务端一致。 */
const BITS: readonly PermBit[] = ['read', 'write', 'execute']

const mode = ref('755')
const user = ref<PermBit[]>([])
const group = ref<PermBit[]>([])
const other = ref<PermBit[]>([])

const { state, data, meta, error, run: execute, reset: resetRun } = useToolRun<ChmodCalcResult>({
  slug: 'chmod-calc',
})

const running = computed(() => state.value === 'loading')

/**
 * 是否可以运行。
 *
 * 八进制权限是唯一的必填项；三个权限位复选框是它的等价输入，
 * 全空时没有可计算的权限，不必打到后端。
 */
const canRun = computed(
  () =>
    mode.value.trim() !== '' ||
    user.value.length > 0 ||
    group.value.length > 0 ||
    other.value.length > 0,
)

/**
 * 结果总框**不**提供「复制全部」。
 *
 * 八进制权限是一个单值产物，产物页里的 `ProductText` 已经带复制按钮，
 * 总框再挂一个只是同一份内容的重复入口。
 */

/** 摘要卡片：1 项关键字段。 */
const stats = computed(() =>
  buildSummary(
    data.value as unknown as Record<string, unknown> | null,
    [
      { key: 'octal', label: t('tools.chmod-calc.results.octal') },
    ],
    { yes: t('common.states.yes'), no: t('common.states.no') },
  ),
)

/** 结果页签：摘要 / 产物。 */
const views = computed<ResultView[]>(() => [
  { id: 'summary' },
  { id: 'octal' },
])

/** 当前页签；默认停在「摘要」。 */
const activeView = ref('summary')

/** 三个权限类别的明细。 */
const classes = computed<PermClassInfo[]>(() => data.value?.classes ?? [])

const faq = computed<FaqItem[]>(() => tm('tools.chmod-calc.faq') as FaqItem[])

/** 类别名的显示文案。 */
function classLabel(value: string): string {
  return t(`tools.chmod-calc.options.class.${value}`)
}

/** 某类别当前勾选的权限位。 */
function bitsFor(value: PermClass): PermBit[] {
  if (value === 'user') {
    return user.value
  }
  if (value === 'group') {
    return group.value
  }
  return other.value
}

/** 切换某类别的一个权限位。 */
function toggleBit(value: PermClass, bit: PermBit): void {
  const list = bitsFor(value)
  const index = list.indexOf(bit)
  if (index >= 0) {
    list.splice(index, 1)
  } else {
    list.push(bit)
  }
  // 复选框是**唯一**事实来源：数值形式同步重算，
  // 避免「界面勾选」与「实际生效权限」不一致。
  syncModeFromBits()
}

/**
 * 由复选框状态重算八进制权限。
 */
function syncModeFromBits(): void {
  const octal =
    classBitsToDigit(user.value) * 64 +
    classBitsToDigit(group.value) * 8 +
    classBitsToDigit(other.value)
  mode.value = octal.toString(8).padStart(3, '0')
}

/** 某个类别的权限位合成一位八进制数字。 */
function classBitsToDigit(bits: PermBit[]): number {
  let digit = 0
  if (bits.includes('read')) {
    digit += 4
  }
  if (bits.includes('write')) {
    digit += 2
  }
  if (bits.includes('execute')) {
    digit += 1
  }
  return digit
}

/**
 * 由八进制权限解析出各类别的权限位。
 */
function parseModeBits(octal: string): { user: PermBit[]; group: PermBit[]; other: PermBit[] } {
  const clean = octal.trim()
  if (!/^[0-7]{3}$/.test(clean)) {
    return { user: [], group: [], other: [] }
  }
  const digits = clean.split('').map((d) => Number.parseInt(d, 10))
  return {
    user: bitsFromDigit(digits[0] ?? 0),
    group: bitsFromDigit(digits[1] ?? 0),
    other: bitsFromDigit(digits[2] ?? 0),
  }
}

/** 由一位八进制数字还原权限位。 */
function bitsFromDigit(digit: number): PermBit[] {
  const bits: PermBit[] = []
  if (digit & 4) {
    bits.push('read')
  }
  if (digit & 2) {
    bits.push('write')
  }
  if (digit & 1) {
    bits.push('execute')
  }
  return bits
}

/** 从八进制权限同步复选框状态。 */
function syncBitsFromMode(): void {
  const parsed = parseModeBits(mode.value)
  user.value = parsed.user
  group.value = parsed.group
  other.value = parsed.other
}

/** 某类别是否具备某个权限位。 */
function bitOn(item: PermClassInfo, bit: PermBit): boolean {
  if (bit === 'read') {
    return item.read
  }
  if (bit === 'write') {
    return item.write
  }
  return item.execute
}

/** 权限说明的显示文案；词条缺失时回退到服务端返回的说明。 */
function meaningText(item: PermClassInfo): string {
  const key = `tools.chmod-calc.options.numeric.${item.numeric}`
  const translated = t(key)
  return translated === key ? item.meaning : translated
}

/** 运行当前输入。 */
function run(): void {
  void execute({
    mode: mode.value,
    // ⚠️ 三个列表**总是**给出（包括空数组）：
    // 服务端用「是否给出」区分「沿用 mode」与「覆盖为零」，
    // 空数组必须表达「零权限」而不是「不覆盖」。
    user: [...user.value],
    group: [...group.value],
    other: [...other.value],
  })
}

/** 输入变化后自动运行（catalog 的 autoRun 为 true 时生效）。 */
useAutoRun({
  slug: 'chmod-calc',
  run,
  watch: [mode, user, group, other],
  enabled: () => canRun.value,
})

/** 数值与复选框始终同步；同步监听避免重置后留待执行的更新。 */
watch(mode, syncBitsFromMode, { immediate: true, flush: 'sync' })

/** 重置表单与结果。 */
function reset(): void {
  mode.value = '755'
  syncBitsFromMode()
  resetRun()
}

/** 填入指定示例。 */
function fillExample(index: number): void {
  const example = EXAMPLES[index]
  if (!example) {
    return
  }
  mode.value = example.mode
  syncBitsFromMode()
  resetRun()
}
</script>

<template>
  <ToolPageLayout
    slug="chmod-calc"
  >
    <template #panel>
      <ToolPanel>
        <template #input>
          <label class="field">
            <span class="field__label">{{ t('tools.chmod-calc.fields.mode') }}</span>
            <ElInput
              v-model="mode"
              class="field__input tb-mono"
              autocomplete="off"
              placeholder="755"
              :aria-label="t('tools.chmod-calc.fields.mode')"
            />
          </label>

          <p class="field__hint">
            {{ t('tools.chmod-calc.hints.mode') }}
          </p>
        </template>

        <template #options>
          <fieldset
            v-for="item in CLASSES"
            :key="item"
            class="field"
          >
            <legend class="field__label">
              {{ classLabel(item) }}
            </legend>
            <div class="bit-list">
              <ElCheckbox
                v-for="bit in BITS"
                :key="bit"
                class="field__checkbox"
                :model-value="bitsFor(item).includes(bit)"
                @change="toggleBit(item, bit)"
              >
                {{ t(`tools.chmod-calc.options.bit.${bit}`) }}
              </ElCheckbox>
            </div>
          </fieldset>

          <p class="field__hint">
            {{ t('tools.chmod-calc.hints.bits') }}
          </p>
        </template>

        <template #footer>
          <RunBar
            :running="running"
            :disabled="!canRun"
            :examples="EXAMPLES"
            :slug="'chmod-calc'"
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
        :title="t('tools.chmod-calc.results.octal')"
        :copyable="false"
        @retry="run"
      >
        <template #view="{ viewId }">
          <template v-if="viewId === 'summary' && data">
            <StatGrid :items="stats" />

            <ul class="classes">
              <li
                v-for="item in classes"
                :key="item.class"
                class="perm"
              >
                <div class="perm__head">
                  <span class="perm__class">
                    {{ classLabel(item.class) }}
                  </span>
                  <span class="perm__symbol tb-mono">
                    {{ item.symbol }}
                  </span>
                  <span class="perm__numeric tb-mono">
                    {{ item.numeric }}
                  </span>
                </div>

                <div class="perm__bits">
                  <span
                    v-for="bit in BITS"
                    :key="bit"
                    class="perm__bit"
                    :class="{ 'perm__bit--on': bitOn(item, bit) }"
                  >
                    {{ t(`tools.chmod-calc.options.bit.${bit}`) }}
                  </span>
                </div>

                <p class="perm__meaning">
                  {{ meaningText(item) }}
                </p>
              </li>
            </ul>
          </template>

          <ProductText
            v-else-if="viewId === 'octal' && data"
            :label="t('tools.chmod-calc.views.octal')"
            :content="String(data.octal ?? '')"
          />
        </template>
      </ResultPanel>
    </template>

    <template #usage>
      <p class="prose">
        {{ t('tools.chmod-calc.hints.output') }}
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
.bit-list {
  display: flex;
  flex-wrap: wrap;
  gap: var(--tb-space-2) var(--tb-space-4);
}





.classes {
  display: flex;
  flex-direction: column;
  gap: var(--tb-space-2);
  margin: var(--tb-space-3) 0 0;
  padding: 0;
  list-style: none;
}

.perm {
  padding: var(--tb-space-2) var(--tb-space-3);
  background: var(--tb-bg-sunken);
  border: 1px solid var(--tb-border);
  border-radius: var(--tb-radius-control);
}

.perm__head {
  display: flex;
  flex-wrap: wrap;
  gap: var(--tb-space-2);
  font-size: var(--tb-font-sm);
}

.perm__class {
  color: var(--tb-text);
}

.perm__symbol {
  color: var(--tb-text-secondary);
}

.perm__numeric {
  color: var(--tb-text-tertiary);
}

.perm__bits {
  display: flex;
  flex-wrap: wrap;
  gap: var(--tb-space-1) var(--tb-space-2);
  margin-top: var(--tb-space-1);
}

.perm__bit {
  padding: 0 var(--tb-space-2);
  font-size: var(--tb-font-xs);
  color: var(--tb-text-tertiary);
  background: var(--tb-bg-elevated);
  border: 1px solid var(--tb-border);
  border-radius: var(--tb-radius-pill);
}

.perm__bit--on {
  color: var(--tb-success);
  border-color: color-mix(in srgb, var(--tb-success) 40%, var(--tb-border));
}

.perm__meaning {
  margin: var(--tb-space-1) 0 0;
  font-size: var(--tb-font-xs);
  color: var(--tb-text-secondary);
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
</style>
