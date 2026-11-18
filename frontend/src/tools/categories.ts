/**
 * 分类图标映射。
 *
 * catalog 的分类 `icon` 字段是字符串（如 `lock`、`code`），
 * 这里把它映射到 Iconify 图标名。侧栏与工具卡片共用此表，
 * 避免两处各写一份而漂移。
 */
import type { IconName } from '@/components/common/AppIcon.vue'

/** 分类 icon 字段 → 图标名。 */
export const CATEGORY_ICONS: Record<string, IconName> = {
  lock: 'lucide:lock',
  shield: 'lucide:shield-alert',
  key: 'lucide:key-round',
  certificate: 'lucide:certificate',
  code: 'lucide:code',
  indent: 'lucide:list-indent-increase',
  text: 'lucide:text',
  data: 'lucide:database',
  monitor: 'lucide:monitor',
  connection: 'lucide:waypoints',
  document: 'lucide:file-text',
}

/** 取分类图标名；未知值回落到 `document`。 */
export function categoryIcon(icon: string | undefined): IconName {
  if (!icon) {
    return 'lucide:file-text'
  }
  return CATEGORY_ICONS[icon] ?? 'lucide:file-text'
}
