<script setup lang="ts">
/**
 * 「按目标平台需要哪些文件」卡片。
 *
 * 证书类工具的产出最终要落到具体服务器上，而各平台要的**文件**并不一样：
 * Nginx 要「链 + 私钥」两个 PEM，Apache 要把证书与中间链拆成两个文件，
 * IIS / Tomcat / Java 则只要一个 PKCS#12 容器。
 *
 * 本卡片按平台列出：**需要的文件**（含角色与是否必需）、**证书链顺序**与**注意事项**。
 * 内容全部来自静态对照表（`platformMaterials.ts`）与前端词条，
 * 不做任何密码学计算，也不写浏览器存储。
 */
import { ElOption, ElSelect } from 'element-plus/es/components/select/index'
import 'element-plus/es/components/select/style/css'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

import { PLATFORM_IDS } from '@/tools/certificates/platformMaterials'
import { platformMaterialView } from '@/tools/certificates/platformMaterialList'

const props = withDefaults(
  defineProps<{
    /** 当前选中的平台标识。 */
    modelValue: string
    /** 可选平台；缺省为全部平台。 */
    platforms?: readonly string[]
  }>(),
  { platforms: undefined },
)

const emit = defineEmits<{
  'update:modelValue': [value: string]
}>()

const { t } = useI18n()

/** 下拉里的平台清单。 */
const options = computed<string[]>(() =>
  props.platforms ? [...props.platforms] : [...PLATFORM_IDS],
)

/** 当前平台的视图模型；未知平台为 undefined（此时不渲染清单）。 */
const view = computed(() => platformMaterialView(props.modelValue))

function onChange(value: string): void {
  emit('update:modelValue', value)
}
</script>

<template>
  <section class="platform-card">
    <h3 class="platform-card__title">
      {{ t('tools.common.platforms.title') }}
    </h3>
    <p class="platform-card__hint">
      {{ t('tools.common.platforms.hint') }}
    </p>

    <label class="field">
      <span class="field__label">{{ t('tools.common.platforms.selectLabel') }}</span>
      <ElSelect
        :model-value="modelValue"
        class="field__select"
        @update:model-value="onChange"
      >
        <ElOption
          v-for="id in options"
          :key="id"
          :label="t(`tools.common.platforms.platforms.${id}`)"
          :value="id"
        />
      </ElSelect>
    </label>

    <template v-if="view">
      <p class="platform-card__label">
        {{ t('tools.common.platforms.files') }}
      </p>
      <ul class="platform-card__files">
        <li
          v-for="file in view.files"
          :key="file.name"
          class="platform-card__file"
        >
          <code class="platform-card__name">{{ file.name }}</code>
          <span class="platform-card__role">{{ t(file.roleKey) }}</span>
          <span class="platform-card__flag">
            {{
              file.required
                ? t('tools.common.platforms.required')
                : t('tools.common.platforms.optional')
            }}
          </span>
        </li>
      </ul>

      <p class="platform-card__label">
        {{ t('tools.common.platforms.chainOrderLabel') }}
      </p>
      <p class="platform-card__text">
        {{ t(view.chainOrderKey) }}
      </p>

      <p class="platform-card__text platform-card__note">
        {{ t(view.noteKey) }}
      </p>
    </template>
  </section>
</template>

<style scoped>
.platform-card {
  display: flex;
  flex-direction: column;
  gap: var(--tb-space-2);
  padding: var(--tb-space-3);
  background: var(--tb-bg-elevated);
  border: 1px solid var(--tb-border);
  border-radius: var(--tb-radius-panel);
}

.platform-card__title {
  margin: 0;
  font-size: var(--tb-font-md);
  font-weight: 600;
  color: var(--tb-text);
}

.platform-card__hint {
  margin: 0;
  font-size: var(--tb-font-xs);
  color: var(--tb-text-tertiary);
}

.platform-card__label {
  margin: 0;
  font-size: var(--tb-font-xs);
  font-weight: 600;
  color: var(--tb-text-secondary);
}

.platform-card__files {
  display: flex;
  flex-direction: column;
  gap: var(--tb-space-1);
  margin: 0;
  padding: 0;
  list-style: none;
}

.platform-card__file {
  display: flex;
  flex-wrap: wrap;
  gap: var(--tb-space-2);
  align-items: baseline;
  font-size: var(--tb-font-xs);
  color: var(--tb-text-tertiary);
}

.platform-card__name {
  font-family: var(--tb-font-mono);
  color: var(--tb-text-secondary);
}

.platform-card__role {
  color: var(--tb-text-secondary);
}

.platform-card__flag {
  margin-left: auto;
}

.platform-card__text {
  margin: 0;
  line-height: 1.6;
}

.platform-card__note {
  padding-left: var(--tb-space-2);
  border-left: 2px solid var(--tb-border);
}
</style>
