<script setup lang="ts">
/**
 * 文件类型识别工具页。
 *
 * 输入只存在于组件局部状态；离开页面即丢弃，**不写**任何浏览器存储。
 */
import { ElInput } from 'element-plus/es/components/input/index'
import 'element-plus/es/components/input/style/css'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'

import FileDropZone from '@/components/tool/FileDropZone.vue'
import ProductText from '@/components/tool/ProductText.vue'
import ResultPanel, { type ResultView } from '@/components/tool/ResultPanel.vue'
import RunBar from '@/components/tool/RunBar.vue'
import StatGrid from '@/components/tool/StatGrid.vue'
import ToolPageLayout from '@/components/tool/ToolPageLayout.vue'
import ToolPanel from '@/components/tool/ToolPanel.vue'
import { buildSummary } from '@/components/tool/summary'
import { useToolRun } from '@/composables/useToolRun'
import { EXAMPLES } from '@/tools/data/file-analyze/example'

/** 后端 file-analyze 工具的响应。 */
interface FileAnalyzeResult {
  /** 文件名。 */
  fileName: string
  /** 字节数。 */
  size: number
  /** 媒体类型。 */
  mimeType: string
  /** 扩展名。 */
  extension: string
  /** 类型说明。 */
  description: string
  /** 是否文本类。 */
  isTextual: boolean
  /** 文件头十六进制。 */
  magicHex: string
  /** 摘要。 */
  digest: string
  /** 摘要算法。 */
  digestAlgorithm: string
}

/** 常见问题条目。 */
interface FaqItem {
  q: string
  a: string
}

const { t, tm } = useI18n()

const file = ref<File | null>(null)
const fileName = ref('')
const digestAlgorithm = ref('SHA256')

const { state, data, meta, error, run: execute, reset: resetRun } = useToolRun<FileAnalyzeResult>({
  slug: 'file-analyze',
})

const running = computed(() => state.value === 'loading')

/** 结果文本：摘要。 */
const resultText = computed(() => data.value?.digest ?? '')

/** 摘要卡片：6 项关键字段。 */
const stats = computed(() =>
  buildSummary(
    data.value as unknown as Record<string, unknown> | null,
    [
      { key: 'mimeType', label: t('tools.file-analyze.results.mimeType') },
      { key: 'extension', label: t('tools.file-analyze.results.extension') },
      { key: 'description', label: t('tools.file-analyze.results.description'), wide: true },
      { key: 'size', label: t('tools.file-analyze.results.size') },
      { key: 'magicHex', label: t('tools.file-analyze.results.magicHex'), wide: true },
      { key: 'digestAlgorithm', label: t('tools.file-analyze.results.digestAlgorithm') },
    ],
    { yes: t('common.states.yes'), no: t('common.states.no') },
  ),
)

/** 结果页签：摘要 / 产物。 */
const views = computed<ResultView[]>(() => [
  { id: 'summary' },
  { id: 'digest' },
])

/** 当前页签；默认停在「摘要」。 */
const activeView = ref('summary')

const faq = computed<FaqItem[]>(() => tm('tools.file-analyze.faq') as FaqItem[])

/**
 * 读取文件并转成 Base64。
 *
 * ⚠️ 读取过程必须**可取消**且**可识别过期**：
 *   - 读取发生在发请求之前，此前 running 还是 false，
 *     用户点「重置」停不下它；旧读取完成后仍会发请求，
 *     且 file.value 可能已被重置为 null 而抛错；
 *   - 快速选择 A 再选 B 时，A 晚完成会用 A 覆盖 B。
 *
 * 因此这里接受一个 AbortSignal 与版本号：
 * 取消或版本过期时拒绝，调用方据此放弃本次运行。
 */
function readAsBase64(target: File, signal: AbortSignal, version: number): Promise<string> {
  return new Promise((resolve, reject) => {
    const reader = new FileReader()
    const onAbort = (): void => {
      reader.abort()
      reject(new DOMException('aborted', 'AbortError'))
    }
    if (signal.aborted) {
      reject(new DOMException('aborted', 'AbortError'))
      return
    }
    signal.addEventListener('abort', onAbort, { once: true })

    reader.onerror = () => {
      signal.removeEventListener('abort', onAbort)
      reject(new Error('cannot read file'))
    }
    reader.onload = () => {
      signal.removeEventListener('abort', onAbort)
      // 过期结果：期间又选了别的文件。
      if (version !== readVersion) {
        reject(new DOMException('stale', 'AbortError'))
        return
      }
      const result = reader.result
      if (typeof result !== 'string') {
        reject(new Error('cannot read file'))
        return
      }
      const comma = result.indexOf(',')
      resolve(comma >= 0 ? result.slice(comma + 1) : result)
    }
    reader.readAsDataURL(target)
  })
}

/** 读取版本号：每次运行 / 重置都递增。 */
let readVersion = 0

/** 当前读取的取消器。 */
let readController: AbortController | null = null

/** 运行当前输入。 */
async function run(): Promise<void> {
  const target = file.value
  if (!target) {
    return
  }
  // 取消上一次未完成的读取。
  readController?.abort()
  const controller = new AbortController()
  readController = controller
  readVersion += 1
  const version = readVersion
  const name = fileName.value || target.name

  try {
    const encoded = await readAsBase64(target, controller.signal, version)
    // 读取期间可能已被重置或换文件。
    if (version !== readVersion || file.value !== target) {
      return
    }
    await execute({
      data: encoded,
      fileName: name,
      digestAlgorithm: digestAlgorithm.value,
    })
  } catch (err) {
    // 取消与过期不是错误：静默忽略。
    if (err instanceof DOMException && err.name === 'AbortError') {
      return
    }
    resetRun()
  }
}

/** 重置表单与结果。 */
function reset(): void {
  // 取消在途读取：否则它完成后仍会发请求。
  readController?.abort()
  readController = null
  readVersion += 1
  file.value = null
  fileName.value = ''
  digestAlgorithm.value = 'SHA256'
  resetRun()
}

/** 填入指定示例。 */
function fillExample(index: number): void {
  const example = EXAMPLES[index]
  if (!example) {
    return
  }
  fileName.value = example.data
  resetRun()
}
</script>

<template>
  <ToolPageLayout
    slug="file-analyze"
  >
    <template #panel>
      <ToolPanel>
        <template #input>
          <FileDropZone
            v-model="file"
            :label="t('tools.file-analyze.fields.data')"
          />
        </template>

        <template #options>
          <label class="field field--grow">
            <span class="field__label">{{ t('tools.file-analyze.fields.fileName') }}</span>
            <ElInput
              v-model="fileName"
              class="field__input tb-mono"
              autocomplete="off"
              :aria-label="t('tools.file-analyze.fields.fileName')"
              @keydown.enter.prevent="run"
            />
          </label>

          <p class="field__hint">
            {{ t('tools.file-analyze.hints.data') }}
          </p>
        </template>

        <template #footer>
          <RunBar
            :running="running"
            :examples="EXAMPLES"
            :slug="'file-analyze'"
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
        :views="views"
        :title="t('tools.file-analyze.results.digest')"
        @retry="run"
      >
        <template #view="{ viewId }">
          <template v-if="viewId === 'summary' && data">
            <StatGrid :items="stats" />
          </template>

          <ProductText
            v-else-if="viewId === 'digest' && data"
            :label="t('tools.file-analyze.views.digest')"
            :content="String(data.digest ?? '')"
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
