/**
 * 「关于」弹窗的开关状态。
 *
 * 弹窗有两个入口（页脚版本号、设置菜单「关于」），但只应存在**一个**实例，
 * 因此把开关状态放在模块级，弹窗组件挂在布局层。
 */
import { computed, ref } from 'vue'

import { APP_VERSION } from '@/config/site'

const serverVersion = ref('')
const versionPattern = /^v?\d+\.\d+\.\d+(?:-[\w.-]+)?(?:\+[\w.-]+)?$/

export const displayVersion = computed(() => {
  const version = versionPattern.test(serverVersion.value) ? serverVersion.value : APP_VERSION
  return versionPattern.test(version) ? `v${version.replace(/^v/, '')}` : version
})

export function setServerVersion(version: string): void {
  serverVersion.value = version
}

/** 弹窗是否展开。 */
const open = ref(false)

/** 打开「关于」弹窗。 */
export function openAbout(): void {
  open.value = true
}

/** 关闭「关于」弹窗。 */
export function closeAbout(): void {
  open.value = false
}

/** 读取「关于」弹窗的开关状态（只读）。 */
export function useAboutDialog(): { open: typeof open } {
  return { open }
}
