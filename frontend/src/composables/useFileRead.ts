/** 文件预处理：取消、卸载与最新一次读取优先。 */
import { onScopeDispose, ref } from 'vue'

export function useFileRead() {
  const reading = ref(false)
  const readFailed = ref(false)
  let version = 0
  let reader: FileReader | null = null

  function cancelRead(): void {
    version += 1
    reader?.abort()
    reader = null
    reading.value = false
    readFailed.value = false
  }

  /** 取消、失败或过期时返回 null；仅当前读取能更新反馈。 */
  async function readAsBase64(file: File): Promise<string | null> {
    cancelRead()
    const currentVersion = version
    const current = new FileReader()
    reader = current
    reading.value = true
    try {
      const text = await new Promise<string>((resolve, reject) => {
        current.onload = () => {
          if (typeof current.result !== 'string') {
            reject(new Error('cannot read file'))
            return
          }
          resolve(current.result)
        }
        current.onerror = () => reject(new Error('cannot read file'))
        current.onabort = () => reject(new DOMException('aborted', 'AbortError'))
        current.readAsDataURL(file)
      })
      if (version !== currentVersion) {
        return null
      }
      return text.slice(text.indexOf(',') + 1)
    } catch {
      if (version === currentVersion) {
        readFailed.value = true
      }
      return null
    } finally {
      if (version === currentVersion) {
        reading.value = false
        reader = null
      }
    }
  }

  onScopeDispose(cancelRead)
  return { reading, readFailed, readAsBase64, cancelRead }
}
