<script setup lang="ts">
/**
 * 代码编辑框。
 *
 * 相比普通 `textarea`，多了行号栏、Tab 缩进与大文本友好。
 *
 * 行号**不再单独成框**：它只是编辑区左侧的一条窄轨，与输入区**共用同一个外框**，
 * 中间只用一条细分隔线区分；当前行在窄轨里高亮，并随文本滚动同步。
 *
 * 显示行号时输入区**不自动折行**（`wrap="off"`），否则一个逻辑行会摊成多个视觉行，
 * 行号与内容的对应关系就断了；需要软折行的工具可用 `wrap="soft"`，
 * 此时行号自动隐藏。
 *
 * 内容只存在于组件局部状态：**不写**任何浏览器存储。
 */
import { computed, nextTick, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'

import { ElCheckbox } from 'element-plus/es/components/checkbox/index'
import 'element-plus/es/components/checkbox/style/css'

/** 行号窄轨最多渲染的行数；超出部分不再编号，避免超大输入拖慢渲染。 */
const MAX_GUTTER_LINES = 20000

/** 缩进宽度（空格数）。 */
const INDENT = '  '

const model = defineModel<string>({ required: true })

const { t } = useI18n()

const props = withDefaults(
  defineProps<{
    /** 行数上限；超出后只渲染可见部分。 */
    maxRows?: number
    /** 是否显示行号。 */
    showLineNumbers?: boolean
    /**
     * 折行方式。
     *
     * `off` —— 不折行，长行横向滚动（显示行号时的唯一选择）；
     * `soft` —— 按宽度折行，此时行号自动隐藏。
     */
    wrap?: 'off' | 'soft'
    /** 是否只读。 */
    readonly?: boolean
    /** 无障碍标签。 */
    label?: string
    /** 占位提示。 */
    placeholder?: string
    /** 校验结论；由 useValidation 提供。 */
    validation?: { level: 'success' | 'error'; message: string } | null
  }>(),
  {
    maxRows: 20,
    showLineNumbers: true,
    wrap: 'off',
    readonly: false,
    label: undefined,
    placeholder: undefined,
    validation: null,
  },
)

/** 实际是否渲染行号：软折行时行号会失真，一律隐藏。 */
const withLineNumbers = computed(() => props.showLineNumbers && props.wrap !== 'soft')

const textarea = ref<HTMLTextAreaElement | null>(null)
const gutter = ref<HTMLElement | null>(null)

/**
 * 是否捕获 Tab 键。
 *
 * 捕获后 Tab 插入缩进、**不再**移动焦点：只用键盘的用户会因此
 * **无法离开**编辑框。因此提供开关，关闭后 Tab 恢复为焦点导航。
 */
const tabCaptures = ref(true)

/** 光标位置（1 基）。 */
const cursorLine = ref(1)
const cursorColumn = ref(1)

/** 总行数。 */
const lineCount = computed(() => model.value.split('\n').length)

/** 行号位数，决定窄轨宽度。 */
const gutterDigits = computed(() => String(lineCount.value).length)

/** 行号文本：合成单段文本，避免逐行生成 DOM 节点。 */
const gutterText = computed(() => {
  const count = Math.min(lineCount.value, MAX_GUTTER_LINES)
  const numbers: string[] = []
  for (let i = 1; i <= count; i += 1) {
    numbers.push(String(i))
  }
  return numbers.join('\n')
})

/** 当前行的行号（1 基）。 */
const gutterCurrent = computed(() => String(cursorLine.value))

/** 字符数（Unicode 码点数）。 */
const charCount = computed(() => Array.from(model.value).length)

/** 字节数（UTF-8）。 */
const byteCount = computed(() => new TextEncoder().encode(model.value).length)

/**
 * 根据光标偏移更新行列号。
 *
 * 列号按 **Unicode 码点** 计（与状态栏的字符数一致），
 * 这样后端按字符计的位置能直接落到这里。
 */
function updateCursor(): void {
  const el = textarea.value
  if (!el) {
    return
  }
  const offset = el.selectionStart ?? 0
  const before = model.value.slice(0, offset)
  const parts = before.split('\n')
  cursorLine.value = parts.length
  cursorColumn.value = Array.from(parts[parts.length - 1] ?? '').length + 1
}

/**
 * 行号窄轨跟随文本域滚动。
 * 两者行高一致（同一 `--tb-editor-line-h`），滚动时行号与内容始终对齐。
 */
function syncGutter(): void {
  const el = textarea.value
  const rail = gutter.value
  if (!el || !rail) {
    return
  }
  rail.scrollTop = el.scrollTop
}

/** 处理按键：Tab 缩进、Ctrl / ⌘ + Enter 运行。 */
function onKeydown(event: KeyboardEvent): void {
  if (event.key === 'Tab' && !props.readonly) {
    // Shift+Tab **不**插入缩进：它是「向前移动焦点」的约定键，
    // 捕获它会让键盘用户彻底无法离开编辑框。
    if (event.shiftKey) {
      return
    }
    // 捕获开关关闭时，Tab 恢复为常规焦点导航。
    if (!tabCaptures.value) {
      return
    }
    event.preventDefault()
    insertIndent()
    return
  }

  if ((event.ctrlKey || event.metaKey) && event.key === 'Enter') {
    event.preventDefault()
    emit('run')
  }
}

/**
 * 在光标处插入缩进。
 *
 * 选中了多行时**按行缩进**：逐行前移缩进，原文不被替换。
 * 此前无论选区多大都只插入两个空格，多行选区直接被清空。
 */
function insertIndent(): void {
  const el = textarea.value
  if (!el) {
    return
  }

  const start = el.selectionStart
  const end = el.selectionEnd
  const text = model.value

  if (start !== end) {
    const lineStart = text.lastIndexOf('\n', start - 1) + 1
    const lineEnd = text.indexOf('\n', end)
    const tail = lineEnd === -1 ? text.length : lineEnd
    const block = text.slice(lineStart, tail)
    const indented = block
      .split('\n')
      .map((line) => (line === '' ? line : INDENT + line))
      .join('\n')

    model.value = text.slice(0, lineStart) + indented + text.slice(tail)

    void Promise.resolve().then(() => {
      el.selectionStart = lineStart
      el.selectionEnd = lineStart + indented.length
    })
    return
  }

  model.value = `${text.slice(0, start)}${INDENT}${text.slice(end)}`

  // 光标位置在 Vue 渲染后才会更新，这里主动修正。
  void Promise.resolve().then(() => {
    el.selectionStart = start + INDENT.length
    el.selectionEnd = start + INDENT.length
  })
}

const emit = defineEmits<{
  /** Ctrl / ⌘ + Enter。 */
  run: []
}>()

/**
 * 把「行 + 列」换算成字符偏移。
 *
 * 行、列均为 **1 基**，列按 Unicode 码点计；越界时收敛到有效范围。
 */
function offsetOfPosition(line: number, column: number): number {
  const lines = model.value.split('\n')
  const targetLine = Math.min(Math.max(Math.trunc(line) || 1, 1), lines.length)
  let offset = 0
  for (let i = 0; i < targetLine - 1; i += 1) {
    offset += (lines[i] ?? '').length + 1
  }
  const chars = Array.from(lines[targetLine - 1] ?? '')
  const targetColumn = Math.min(Math.max(Math.trunc(column) || 1, 1), chars.length + 1)
  offset += chars.slice(0, targetColumn - 1).join('').length
  return offset
}

/**
 * 定位并选中一段文本。
 *
 * 供「按后端报错位置跳转」「按结果回填」使用：
 * `length` 为要选中的码点数，0 表示只放光标。
 */
function focusPosition(line: number, column: number, length = 0): void {
  const el = textarea.value
  if (!el) {
    return
  }
  const start = offsetOfPosition(line, column)
  const chars = Array.from(model.value)
  const end = Math.min(start + Math.max(Math.trunc(length) || 0, 0), chars.length)
  el.focus()
  el.selectionStart = start
  el.selectionEnd = end
  updateCursor()
}

/** 取当前选区（无选区时 start 与 end 相同）。 */
function getSelection(): { text: string; start: number; end: number } {
  const el = textarea.value
  if (!el) {
    return { text: '', start: 0, end: 0 }
  }
  const start = el.selectionStart ?? 0
  const end = el.selectionEnd ?? start
  return { text: model.value.slice(start, end), start, end }
}

/** 用给定文本替换当前选区；光标停在替换后的末尾。 */
function replaceSelection(text: string): void {
  const el = textarea.value
  if (!el) {
    return
  }
  const start = el.selectionStart ?? 0
  const end = el.selectionEnd ?? start
  model.value = model.value.slice(0, start) + text + model.value.slice(end)
  void nextTick(() => {
    const next = textarea.value
    if (!next) {
      return
    }
    next.selectionStart = start + text.length
    next.selectionEnd = start + text.length
    updateCursor()
  })
}

defineExpose({ focusPosition, getSelection, replaceSelection })

onMounted(() => {
  syncGutter()
})

watch(model, () => {
  void nextTick(syncGutter)
})

watch(lineCount, (count) => {
  if (cursorLine.value > count) {
    cursorLine.value = count
  }
})
</script>

<template>
  <div class="code-editor">
    <div
      class="code-editor__frame"
      :class="{ 'code-editor__frame--gutter': withLineNumbers }"
      :style="{ '--tb-editor-digits': gutterDigits }"
    >
      <div
        v-if="withLineNumbers"
        ref="gutter"
        class="code-editor__gutter"
        aria-hidden="true"
      >
        <pre class="code-editor__gutter-numbers">{{ gutterText }}</pre>
        <span
          class="code-editor__gutter-current"
          :style="{ '--tb-editor-cursor-line': cursorLine }"
        >{{ gutterCurrent }}</span>
      </div>

      <textarea
        ref="textarea"
        v-model="model"
        class="code-editor__area tb-mono"
        :rows="maxRows"
        :wrap="wrap"
        spellcheck="false"
        autocomplete="off"
        autocapitalize="off"
        :readonly="readonly"
        :aria-label="label"
        :placeholder="placeholder"
        @keydown="onKeydown"
        @keyup="updateCursor"
        @click="updateCursor"
        @select="updateCursor"
        @scroll="syncGutter"
      />
    </div>

    <footer class="code-editor__status">
      <span class="code-editor__status-item">
        {{ t('tools.common.editor.line', { line: cursorLine, column: cursorColumn }) }}
      </span>
      <span class="code-editor__status-item">
        {{ t('tools.common.editor.stats', { chars: charCount, bytes: byteCount, lines: lineCount }) }}
      </span>
      <label
        v-if="!readonly"
        class="code-editor__status-item code-editor__tab-toggle"
      >
        <ElCheckbox
          v-model="tabCaptures"
          size="small"
          :aria-label="t('tools.common.editor.tabCapture')"
        >
          {{ t('tools.common.editor.tabCapture') }}
        </ElCheckbox>
      </label>
    </footer>

    <p
      v-if="validation"
      class="code-editor__validation"
      :class="`code-editor__validation--${validation.level}`"
      role="status"
    >
      {{ validation.message }}
    </p>
  </div>
</template>

<style scoped>
.code-editor {
  display: grid;
  gap: var(--tb-space-2);
}

/*
 * 外框：行号窄轨与输入区共用的**同一个**边框。
 * 窄轨是网格的第一列，输入区是第二列，两者之间只有一条细分隔线。
 */
.code-editor__frame {
  --tb-editor-line-h: calc(var(--tb-font-sm) * 1.6);

  display: grid;
  grid-template-columns: auto minmax(0, 1fr);
  border: 1px solid var(--tb-border);
  border-radius: var(--tb-radius-control);
  background: var(--tb-bg-sunken);
  overflow: hidden;
}

/* 不显示行号时，窄轨整列不参与布局。 */
.code-editor__frame:not(.code-editor__frame--gutter) {
  grid-template-columns: minmax(0, 1fr);
}

/* 行号窄轨：与输入区同高，宽度随行号位数自适应。 */
.code-editor__gutter {
  position: relative;
  width: calc(
    var(--tb-editor-digits, 1) * 1ch + var(--tb-space-2) * 2 + 1px
  );
  overflow: hidden;
  padding: var(--tb-space-2) var(--tb-space-2);
  font-family: var(--tb-font-mono);
  font-size: var(--tb-font-sm);
  line-height: var(--tb-editor-line-h);
  color: var(--tb-text-tertiary);
  text-align: right;
  background: var(--tb-bg-sunken);
  border-right: 1px solid var(--tb-border);
  user-select: none;
}

/*
 * 行号文本绝对定位：窄轨因此不贡献网格行高，
 * 编辑区高度只由 `rows`（maxRows）决定。
 */
.code-editor__gutter-numbers {
  position: absolute;
  z-index: 1;
  top: var(--tb-space-2);
  right: var(--tb-space-2);
  left: var(--tb-space-2);
  margin: 0;
  font: inherit;
  white-space: pre;
}

/*
 * 当前行高亮：**盖在行号之上**的一层。
 * 它自己带上当前行号，所以行号不会被高亮条吞掉 ——
 * 底色只是行号背后的一块，行号文字画在底色之上（z-index 更高）。
 */
.code-editor__gutter-current {
  position: absolute;
  z-index: 2;
  top: calc(
    var(--tb-space-2) + (var(--tb-editor-cursor-line) - 1) * var(--tb-editor-line-h)
  );
  right: 0;
  left: 0;
  height: var(--tb-editor-line-h);
  padding-right: var(--tb-space-2);
  color: var(--tb-text);
  font-weight: 600;
  line-height: var(--tb-editor-line-h);
  text-align: right;
  background: var(--tb-bg-active);
  pointer-events: none;
}

.code-editor__area {
  display: block;
  width: 100%;
  min-width: 0;
  padding: var(--tb-space-2) var(--tb-space-3);
  font-family: var(--tb-font-mono);
  font-size: var(--tb-font-sm);
  line-height: var(--tb-editor-line-h);
  color: var(--tb-text);
  background: transparent;
  border: none;
  border-radius: 0;
  resize: vertical;
  tab-size: 2;
}

.code-editor__area:read-only {
  color: var(--tb-text-secondary);
}

/*
 * 聚焦：焦点圈画在**整个外框**上（含行号窄轨），
 * 而不是只给输入区画一圈 —— 否则窄轨被排除在外，看着像两个控件。
 * `outline-offset: -2px` 让焦点圈落在边框内侧，不会溢出外框。
 */
.code-editor__frame:focus-within {
  outline: 2px solid var(--tb-primary);
  outline-offset: -2px;
}

/* 行号窄轨的分隔线随焦点一起变色，窄轨才算在焦点范围内。 */
.code-editor__frame:focus-within .code-editor__gutter {
  border-right-color: var(--tb-primary);
}

/* 焦点圈由外框承担，文本域本身不再单独描边。 */
.code-editor__area:focus-visible {
  outline: none;
}

.code-editor__status {
  display: flex;
  flex-wrap: wrap;
  justify-content: space-between;
  gap: var(--tb-space-1) var(--tb-space-3);
  padding: 0 var(--tb-space-1);
  font-family: var(--tb-font-mono);
  font-size: var(--tb-font-2xs);
  color: var(--tb-text-tertiary);
}

.code-editor__status-item {
  white-space: nowrap;
}

.code-editor__validation {
  margin: 0;
  font-size: var(--tb-font-2xs);
}

.code-editor__validation--success {
  color: var(--tb-success);
}

.code-editor__validation--error {
  color: var(--tb-danger);
}
</style>
