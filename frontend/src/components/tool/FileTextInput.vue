<script setup lang="ts">
/**
 * 文件文本输入。
 *
 * 支持拖放 / 选择文件，把文本内容读入输入框。
 * 内容只存在于组件局部状态，**不写**任何浏览器存储。
 */
import { ElUpload, type UploadFile } from 'element-plus/es/components/upload/index'
import 'element-plus/es/components/upload/style/css'
import { onBeforeUnmount, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'

const model = defineModel<string>({ required: true })

const props = withDefaults(
  defineProps<{
    /** 无障碍标签。 */
    label?: string
    /** 接受的文件类型（input 的 accept 属性）。 */
    accept?: string
    /** 单文件大小上限（字节）。 */
    maxBytes?: number
  }>(),
  { label: undefined, accept: undefined, maxBytes: 1024 * 1024 },
)

const { t } = useI18n()

const error = ref('')

/**
 * 读取版本号。
 *
 * 每次选择文件都递增：读取完成时只接受**当前版本**的结果。
 * 先选 A 后选 B 而 A 晚完成时，旧实现会用 A 覆盖 B——
 * 用户以为跑的是 B，实际输入的是 A。
 */
let readVersion = 0

/** 组件是否仍在挂载。 */
let mounted = true

onBeforeUnmount(() => {
  mounted = false
  // 递增版本：卸载后完成的读取不再回写。
  readVersion += 1
})

/** 外部编辑或清空后，旧文件读取不再回写。 */
function cancelRead(): void {
  readVersion += 1
  error.value = ''
}
watch(model, cancelRead, { flush: 'sync' })
defineExpose({ cancelRead })

/** 读取文件内容。 */
async function readFile(file: File): Promise<void> {
  error.value = ''
  readVersion += 1
  const version = readVersion

  if (file.size > props.maxBytes) {
    error.value = t('tools.common.file.tooLarge', { size: Math.round(props.maxBytes / 1024) })
    return
  }
  try {
    const text = await file.text()
    // 过期结果：期间又选了别的文件，或组件已卸载。
    if (version !== readVersion || !mounted) {
      return
    }
    model.value = text
  } catch {
    if (version !== readVersion || !mounted) {
      return
    }
    error.value = t('tools.common.file.readFailed')
  }
}

/** `ElUpload` 选中文件后读取文本。 */
function onChange(upload: UploadFile): void {
  if (upload.raw) {
    void readFile(upload.raw)
  }
}
</script>

<template>
  <div class="file-text">
    <ElUpload
      class="file-text__picker"
      drag
      action="#"
      :auto-upload="false"
      :show-file-list="false"
      :accept="accept"
      :on-change="onChange"
    >
      <!-- label 同样要落到 DOM：否则读屏用户只听到通用提示。 -->
      <span class="file-text__hint">
        <span
          v-if="props.label"
          class="file-text__label"
        >{{ props.label }}</span>
        <span>{{ t('tools.common.file.dropHint') }}</span>
      </span>
    </ElUpload>

    <p
      v-if="error"
      class="file-text__error"
      role="alert"
    >
      {{ error }}
    </p>
  </div>
</template>

<style scoped>
.file-text {
  display: flex;
  flex-direction: column;
  gap: var(--tb-space-1);
}

.file-text__hint {
  font-size: var(--tb-font-xs);
  color: var(--tb-text-tertiary);
}

.file-text__error {
  margin: 0;
  font-size: var(--tb-font-2xs);
  color: var(--tb-danger);
}
</style>
