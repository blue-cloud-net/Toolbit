/**
 * 「关于」弹窗的开关状态。
 *
 * 弹窗有两个入口（页脚版本号、设置菜单「关于」），但只应存在**一个**实例，
 * 因此把开关状态放在模块级，弹窗组件挂在布局层。
 */
import { ref } from 'vue'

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
