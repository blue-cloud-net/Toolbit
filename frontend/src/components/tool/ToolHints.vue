<script setup lang="ts">
/**
 * 工具页「提示」列表。
 *
 * 各工具的 `tools.<slug>.hints.*` 词条是**使用说明**：讲清输入该怎么给、
 * 输出该怎么用。词条里的 `**…**` 会被渲染成加粗片段，
 * 因此这里按标记切段渲染，而不是直接把原文丢进 `v-html`。
 *
 * 本组件只做展示：不含密码学计算，也不写浏览器存储。
 */
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

const props = defineProps<{
  /** 提示词条的**完整** i18n 键列表（如 `tools.pfx-pack.hints.binary`）。 */
  keys: readonly string[]
}>()

const { t } = useI18n()

/** 文本片段；`bold` 为真时渲染成加粗。 */
interface Segment {
  text: string
  bold: boolean
}

/** 按 `**…**` 切段。 */
function splitBold(text: string): Segment[] {
  const segments: Segment[] = []
  const pattern = /\*\*([^*]+)\*\*/g
  let last = 0
  let match = pattern.exec(text)
  while (match !== null) {
    if (match.index > last) {
      segments.push({ text: text.slice(last, match.index), bold: false })
    }
    segments.push({ text: match[1] ?? '', bold: true })
    last = match.index + match[0].length
    match = pattern.exec(text)
  }
  if (last < text.length) {
    segments.push({ text: text.slice(last), bold: false })
  }
  return segments
}

/** 每条提示渲染成片段序列。 */
const items = computed(() =>
  props.keys.map((key) => ({
    key,
    segments: splitBold(t(key)),
  })),
)
</script>

<template>
  <ul class="tool-hints">
    <li
      v-for="item in items"
      :key="item.key"
      class="tool-hints__item"
    >
      <template
        v-for="(segment, index) in item.segments"
        :key="index"
      >
        <strong v-if="segment.bold">{{ segment.text }}</strong>
        <template v-else>
          {{ segment.text }}
        </template>
      </template>
    </li>
  </ul>
</template>

<style scoped>
.tool-hints {
  display: flex;
  flex-direction: column;
  gap: var(--tb-space-1);
  margin: 0;
  padding: 0;
  list-style: none;
}

.tool-hints__item {
  position: relative;
  padding-left: var(--tb-space-3);
  font-size: var(--tb-font-xs);
  line-height: 1.6;
  color: var(--tb-text-tertiary);
}

.tool-hints__item::before {
  position: absolute;
  top: 0.6em;
  left: 0;
  width: 4px;
  height: 4px;
  content: '';
  background: var(--tb-border-strong);
  border-radius: 50%;
}

.tool-hints__item :deep(strong) {
  color: var(--tb-text-secondary);
}
</style>
