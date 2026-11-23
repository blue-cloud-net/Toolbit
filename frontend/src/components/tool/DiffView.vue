<script setup lang="ts">
/**
 * 差异视图。
 *
 * 统一（unified）与并排（split）两种视图共用同一份行数据：
 * - 统一视图：每行一个变更标记 + 左右行号；
 * - 并排视图：左侧原文、右侧对比逐行对齐，单侧缺失时显式标注「（空）」；
 * - 上一处 / 下一处差异在变更块之间跳转；
 * - hunk 列表可直接跳到对应区块。
 *
 * 窄屏（≤640px）由 CSS 堆叠：并排视图的两列在窄屏下改为上下排列。
 */
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'

export type DiffOp = 'equal' | 'insert' | 'delete' | 'update'

export interface DiffLine {
  /** 变更类型。 */
  op: DiffOp
  /** 左侧行号；0 表示该侧没有对应行。 */
  leftLineNum: number
  /** 右侧行号；0 表示该侧没有对应行。 */
  rightLineNum: number
  /** 行文本。 */
  text: string
}

export interface DiffHunk {
  /** 区块在左侧的起始行号。 */
  leftStart: number
  /** 区块在右侧的起始行号。 */
  rightStart: number
  /** 区块内的行（含上下文行）。 */
  lines: DiffLine[]
}

defineOptions({ name: 'DiffView' })

const props = withDefaults(
  defineProps<{
    /** 差异行。 */
    lines: DiffLine[]
    /** 差异块列表；缺省时按变更块自动推导。 */
    hunks?: DiffHunk[]
    /** 左侧标题。 */
    leftLabel?: string
    /** 右侧标题。 */
    rightLabel?: string
  }>(),
  { hunks: () => [], leftLabel: '', rightLabel: '' },
)

const mode = defineModel<'unified' | 'split'>('mode', { default: 'unified' })

const { t } = useI18n()

/** 并排视图的一行；任一侧缺省表示该侧为空。 */
interface SplitRow {
  op: DiffOp
  left?: { num: number; text: string }
  right?: { num: number; text: string }
}

/** 变更块：连续的非常驻行视为一块。 */
interface ChangeBlock {
  /** 在当前视图行数组中的起始下标。 */
  start: number
  /** 块内行数。 */
  size: number
  /** 左侧起始行号。 */
  leftStart: number
  /** 右侧起始行号。 */
  rightStart: number
}

/** 视图实际展示的行：给出 hunk 时只展示区块内的行。 */
const effectiveLines = computed<DiffLine[]>(() => {
  if (props.hunks.length === 0) {
    return props.lines
  }
  return props.hunks.flatMap((hunk) => hunk.lines)
})

/** 并排视图的行：删除与新增按出现顺序两两配对。 */
const splitRows = computed<SplitRow[]>(() => {
  const rows: SplitRow[] = []
  let lefts: DiffLine[] = []
  let rights: DiffLine[] = []

  const flush = (): void => {
    const size = Math.max(lefts.length, rights.length)
    for (let index = 0; index < size; index += 1) {
      const left = lefts[index]
      const right = rights[index]
      rows.push({
        op: left && right ? 'update' : left ? 'delete' : 'insert',
        left: left ? { num: left.leftLineNum, text: left.text } : undefined,
        right: right ? { num: right.rightLineNum, text: right.text } : undefined,
      })
    }
    lefts = []
    rights = []
  }

  for (const line of effectiveLines.value) {
    if (line.op === 'equal') {
      flush()
      rows.push({
        op: 'equal',
        left: { num: line.leftLineNum, text: line.text },
        right: { num: line.rightLineNum, text: line.text },
      })
      continue
    }
    if (line.op === 'delete') {
      lefts.push(line)
      continue
    }
    if (line.op === 'insert') {
      rights.push(line)
      continue
    }
    // update：两侧同行，直接成对。
    flush()
    rows.push({
      op: 'update',
      left: { num: line.leftLineNum, text: line.text },
      right: { num: line.rightLineNum, text: line.text },
    })
  }
  flush()
  return rows
})

/** 当前视图下的行数组。 */
const viewRows = computed<DiffLine[]>(() =>
  mode.value === 'split'
    ? splitRows.value.map((row) => ({
        op: row.op,
        leftLineNum: row.left?.num ?? 0,
        rightLineNum: row.right?.num ?? 0,
        text: row.right?.text ?? row.left?.text ?? '',
      }))
    : effectiveLines.value,
)

/** 变更块列表（按当前视图的行下标）。 */
const changeBlocks = computed<ChangeBlock[]>(() => {
  const blocks: ChangeBlock[] = []
  viewRows.value.forEach((row, index) => {
    if (row.op === 'equal') {
      return
    }
    const last = blocks[blocks.length - 1]
    if (last && last.start + last.size === index) {
      last.size += 1
      return
    }
    blocks.push({
      start: index,
      size: 1,
      leftStart: row.leftLineNum,
      rightStart: row.rightLineNum,
    })
  })
  return blocks
})

/** hunk 列表：优先使用后端给出的区块。 */
const hunkList = computed(() => {
  if (props.hunks.length > 0) {
    return props.hunks.map((hunk, index) => ({
      label: `${hunk.leftStart}-${hunk.leftStart + hunk.lines.length - 1}`,
      target: hunk,
      index,
    }))
  }
  return changeBlocks.value.map((block, index) => ({
    label: `${block.leftStart}-${block.leftStart + block.size - 1}`,
    target: block,
    index,
  }))
})

/** 当前定位的变更块下标。 */
const activeBlock = ref(-1)

/** 当前变更块的序号提示。 */
const positionLabel = computed(() =>
  activeBlock.value < 0
    ? t('tools.common.diff.diffCount', { current: 0, total: changeBlocks.value.length })
    : t('tools.common.diff.diffCount', {
        current: activeBlock.value + 1,
        total: changeBlocks.value.length,
      }),
)

/** 变更块是否为空（两侧完全一致）。 */
const identical = computed(() => changeBlocks.value.length === 0)

/** 行的变更标记。 */
function marker(op: DiffOp): string {
  if (op === 'insert') {
    return '+'
  }
  if (op === 'delete') {
    return '-'
  }
  if (op === 'update') {
    return '~'
  }
  return ' '
}

/** 滚动到指定行并标记为当前差异。 */
function scrollToRow(index: number): void {
  const container = document.querySelector<HTMLElement>('.diff-view__body')
  const target = container?.querySelector<HTMLElement>(`[data-row="${index}"]`)
  target?.scrollIntoView?.({ block: 'center' })
}

/** 跳到指定变更块。 */
function gotoBlock(index: number): void {
  const blocks = changeBlocks.value
  if (blocks.length === 0) {
    return
  }
  const bounded = ((index % blocks.length) + blocks.length) % blocks.length
  const block = blocks[bounded]
  if (!block) {
    return
  }
  activeBlock.value = bounded
  scrollToRow(block.start)
}

/** 上一处差异。 */
function previousBlock(): void {
  gotoBlock(activeBlock.value - 1)
}

/** 下一处差异。 */
function nextBlock(): void {
  gotoBlock(activeBlock.value + 1)
}

/** 跳到指定 hunk。 */
function gotoHunk(index: number): void {
  const hunk = hunkList.value[index]
  if (!hunk) {
    return
  }
  const target = 'target' in hunk.target && 'lines' in hunk.target ? hunk.target : undefined
  const changed = target?.lines?.find((line) => line.op !== 'equal')
  const num = changed ? changed.rightLineNum || changed.leftLineNum : 0
  if (num > 0) {
    const container = document.querySelector<HTMLElement>('.diff-view__body')
    const byRight = container?.querySelector<HTMLElement>(`[data-right-num="${num}"]`)
    const byLeft = container?.querySelector<HTMLElement>(`[data-left-num="${num}"]`)
    const hit = byRight ?? byLeft
    if (hit) {
      hit.scrollIntoView?.({ block: 'center' })
      const blockIndex = changeBlocks.value.findIndex((block) =>
        block.leftStart === num || block.rightStart === num,
      )
      if (blockIndex >= 0) {
        activeBlock.value = blockIndex
      }
      return
    }
  }
  scrollToRow(0)
}
</script>

<template>
  <div class="diff-view">
    <div class="diff-view__toolbar">
      <div
        class="diff-view__modes"
        role="group"
        :aria-label="t('tools.common.diff.modeLabel')"
      >
        <button
          type="button"
          class="diff-view__mode"
          :class="{ 'diff-view__mode--active': mode === 'unified' }"
          :aria-pressed="mode === 'unified'"
          @click="mode = 'unified'"
        >
          {{ t('tools.common.diff.unified') }}
        </button>
        <button
          type="button"
          class="diff-view__mode"
          :class="{ 'diff-view__mode--active': mode === 'split' }"
          :aria-pressed="mode === 'split'"
          @click="mode = 'split'"
        >
          {{ t('tools.common.diff.split') }}
        </button>
      </div>
      <div class="diff-view__nav">
        <button
          type="button"
          class="diff-view__nav-button"
          :aria-label="t('tools.common.diff.prevDiff')"
          :title="t('tools.common.diff.prevDiff')"
          :disabled="changeBlocks.length === 0"
          @click="previousBlock"
        >
          ‹
        </button>
        <span class="diff-view__position">{{ positionLabel }}</span>
        <button
          type="button"
          class="diff-view__nav-button"
          :aria-label="t('tools.common.diff.nextDiff')"
          :title="t('tools.common.diff.nextDiff')"
          :disabled="changeBlocks.length === 0"
          @click="nextBlock"
        >
          ›
        </button>
      </div>
    </div>

    <p
      v-if="identical"
      class="diff-view__empty"
    >
      {{ t('tools.common.diff.identical') }}
    </p>

    <template v-else>
      <div
        v-if="hunkList.length > 0"
        class="diff-view__hunks"
      >
        <span class="diff-view__hunks-label">{{ t('tools.common.diff.hunks') }}</span>
        <button
          v-for="(hunk, index) in hunkList"
          :key="`${hunk.label}-${index}`"
          type="button"
          class="diff-view__hunk"
          @click="gotoHunk(index)"
        >
          {{ hunk.label }}
        </button>
      </div>

      <div class="diff-view__body">
        <div
          v-for="(row, index) in viewRows"
          :key="index"
          class="diff-view__row"
          :class="[
            `diff-view__row--${row.op}`,
            { 'diff-view__row--split': mode === 'split' },
            { 'diff-view__row--active': activeBlock >= 0 && index === changeBlocks[activeBlock]?.start },
          ]"
          :data-row="index"
          :data-op="row.op"
          :data-left-num="row.leftLineNum"
          :data-right-num="row.rightLineNum"
        >
          <template v-if="mode === 'unified'">
            <span class="diff-view__num">{{ row.leftLineNum || '' }}</span>
            <span class="diff-view__num">{{ row.rightLineNum || '' }}</span>
            <span class="diff-view__marker">{{ marker(row.op) }}</span>
            <span class="diff-view__text">{{ row.text }}</span>
          </template>
          <template v-else>
            <div
              class="diff-view__side"
              :class="{ 'diff-view__side--empty': !splitRows[index]?.left }"
            >
              <span class="diff-view__num">{{ splitRows[index]?.left?.num ?? '' }}</span>
              <span class="diff-view__text">{{ splitRows[index]?.left?.text ?? '' }}</span>
              <span
                v-if="!splitRows[index]?.left"
                class="diff-view__empty-side"
              >{{ t('tools.common.diff.emptySide') }}</span>
            </div>
            <div
              class="diff-view__side"
              :class="{ 'diff-view__side--empty': !splitRows[index]?.right }"
            >
              <span class="diff-view__num">{{ splitRows[index]?.right?.num ?? '' }}</span>
              <span class="diff-view__text">{{ splitRows[index]?.right?.text ?? '' }}</span>
              <span
                v-if="!splitRows[index]?.right"
                class="diff-view__empty-side"
              >{{ t('tools.common.diff.emptySide') }}</span>
            </div>
          </template>
        </div>
      </div>
    </template>
  </div>
</template>

<style scoped>
.diff-view {
  display: flex;
  flex-direction: column;
  gap: var(--tb-space-2);
  min-width: 0;
}

.diff-view__toolbar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: var(--tb-space-2);
}

.diff-view__modes {
  display: inline-flex;
  padding: 2px;
  background: var(--tb-bg-sunken);
  border-radius: var(--tb-radius-pill);
}

.diff-view__mode {
  padding: 2px var(--tb-space-3);
  font-size: var(--tb-font-xs);
  color: var(--tb-text-secondary);
  background: transparent;
  border: none;
  border-radius: var(--tb-radius-pill);
  cursor: pointer;
}

.diff-view__mode--active {
  color: var(--tb-primary-contrast);
  background: var(--tb-primary);
}

.diff-view__nav {
  display: inline-flex;
  align-items: center;
  gap: var(--tb-space-1);
  font-size: var(--tb-font-xs);
  color: var(--tb-text-secondary);
}

.diff-view__nav-button {
  min-width: 1.75rem;
  padding: 0 var(--tb-space-1);
  color: var(--tb-text-secondary);
  background: var(--tb-bg-sunken);
  border: 1px solid var(--tb-border);
  border-radius: var(--tb-radius-control);
  cursor: pointer;
}

.diff-view__nav-button:disabled {
  color: var(--tb-text-tertiary);
  cursor: not-allowed;
}

.diff-view__position {
  min-width: 7rem;
  text-align: center;
}

.diff-view__hunks {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--tb-space-1);
  font-size: var(--tb-font-xs);
  color: var(--tb-text-secondary);
}

.diff-view__hunks-label {
  color: var(--tb-text-tertiary);
}

.diff-view__hunk {
  padding: 1px var(--tb-space-2);
  font-family: var(--tb-font-mono);
  font-size: var(--tb-font-2xs);
  color: var(--tb-primary);
  background: var(--tb-primary-soft);
  border: none;
  border-radius: var(--tb-radius-control);
  cursor: pointer;
}

.diff-view__body {
  max-height: 480px;
  overflow: auto;
  font-family: var(--tb-font-mono);
  font-size: var(--tb-font-xs);
  border: 1px solid var(--tb-border);
  border-radius: var(--tb-radius-control);
}

.diff-view__row {
  display: grid;
  grid-template-columns: 3rem 3rem 1rem 1fr;
  align-items: baseline;
  min-width: 0;
}

.diff-view__row--split {
  grid-template-columns: 1fr 1fr;
}

.diff-view__row--active {
  outline: 1px solid var(--tb-primary);
  outline-offset: -1px;
}

.diff-view__num {
  padding: 0 var(--tb-space-1);
  color: var(--tb-text-tertiary);
  text-align: right;
  user-select: none;
}

.diff-view__marker {
  color: var(--tb-text-tertiary);
  user-select: none;
}

.diff-view__text {
  padding: 0 var(--tb-space-2);
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}

.diff-view__row--insert .diff-view__text,
.diff-view__row--update .diff-view__text {
  color: var(--tb-success);
}

.diff-view__row--delete .diff-view__text {
  color: var(--tb-danger);
}

.diff-view__side {
  display: grid;
  grid-template-columns: 3rem 1fr;
  align-items: baseline;
  min-width: 0;
  padding-right: var(--tb-space-2);
}

.diff-view__side--empty {
  background: var(--tb-bg-sunken);
}

.diff-view__empty-side {
  grid-column: 2;
  padding: 0 var(--tb-space-2);
  color: var(--tb-text-tertiary);
  font-style: italic;
}

.diff-view__empty {
  margin: 0;
  font-size: var(--tb-font-xs);
  color: var(--tb-text-tertiary);
}

@media (max-width: 640px) {
  .diff-view__row--split {
    grid-template-columns: 1fr;
  }
}
</style>
