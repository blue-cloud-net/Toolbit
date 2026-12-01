<script setup lang="ts">
/**
 * 「关于」弹窗。
 *
 * 展示应用版本、构建信息、功能开关与**工具目录的状态**——
 * 目录的来源、哈希与更新时间让运维一眼看出当前跑的是哪份配置。
 *
 * 后端不可用时**降级**：只显示前端构建期版本，其余标注「服务信息不可用」。
 */
import { ElDialog } from 'element-plus/es/components/dialog/index'
import 'element-plus/es/components/dialog/style/css'
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'

import { fetchMeta } from '@/api/client'
import AppIcon from '@/components/common/AppIcon.vue'
import { displayVersion, setServerVersion } from '@/composables/useAboutDialog'
import { RELEASES_URL, REPO_URL } from '@/config/site'
import type { MetaResponse } from '@/types/api'

const props = defineProps<{
  /** 是否展开。 */
  modelValue: boolean
}>()

const emit = defineEmits<{
  (e: 'update:modelValue', value: boolean): void
}>()

const { t } = useI18n()

/** 服务元信息；为 null 表示尚未取到或取不到。 */
const meta = ref<MetaResponse | null>(null)
/** 是否已尝试拉取。 */
const loaded = ref(false)
/** 拉取失败。 */
const failed = ref(false)

const visible = computed({
  get: () => props.modelValue,
  set: (value: boolean) => emit('update:modelValue', value),
})

/** 目录来源的可读描述。 */
const catalogSource = computed(() => {
  const source = meta.value?.catalog.source
  if (!source) {
    return ''
  }
  return source === 'file' ? t('common.about.sourceFile') : t('common.about.sourceEmbedded')
})

/** 目录更新时刻。 */
const catalogUpdatedAt = computed(() => {
  const raw = meta.value?.catalog.updatedAt
  if (!raw) {
    return ''
  }
  const parsed = new Date(raw)
  return Number.isNaN(parsed.getTime()) ? raw : parsed.toLocaleString()
})

/** 拉取服务元信息。 */
async function load(): Promise<void> {
  try {
    const result = await fetchMeta()
    meta.value = result.data
    setServerVersion(result.data.version)
    failed.value = false
  } catch {
    failed.value = true
  } finally {
    loaded.value = true
  }
}

// 每次打开都重新拉取：服务端的版本与目录状态可能已经变了。
watch(
  () => props.modelValue,
  (open) => {
    if (open || !loaded.value) {
      void load()
    }
  },
  { immediate: true },
)
</script>

<template>
  <ElDialog
    v-model="visible"
    :title="t('common.about.title')"
    width="min(520px, calc(100vw - 32px))"
    align-center
  >
    <div class="about">
      <div class="about__head">
        <span
          class="about__logo"
          aria-hidden="true"
        >
          <AppIcon
            name="lucide:lock"
            :size="20"
          />
        </span>
        <div>
          <p class="about__name">
            {{ t('common.about.appName') }}
          </p>
          <p class="about__version">
            {{ displayVersion }}
          </p>
        </div>
      </div>

      <p
        v-if="failed"
        class="about__hint"
      >
        {{ t('common.about.unavailable') }}
      </p>

      <template v-if="meta && !failed">
        <dl class="about__list">
          <div class="about__row">
            <dt>{{ t('common.about.commit') }}</dt>
            <dd>{{ meta.commit || '—' }}</dd>
          </div>
          <div class="about__row">
            <dt>{{ t('common.about.builtAt') }}</dt>
            <dd>{{ meta.builtAt || '—' }}</dd>
          </div>
          <div class="about__row">
            <dt>{{ t('common.about.goVersion') }}</dt>
            <dd>{{ meta.goVersion || '—' }}</dd>
          </div>
          <div class="about__row">
            <dt>{{ t('common.about.apiVersion') }}</dt>
            <dd>{{ meta.apiVersion }}</dd>
          </div>
          <div class="about__row">
            <dt>{{ t('common.about.catalog') }}</dt>
            <dd>
              v{{ meta.catalog.schemaVersion }} ·
              {{ t('common.about.tools', { total: meta.catalog.total, enabled: meta.catalog.enabled }) }}
            </dd>
          </div>
          <div class="about__row">
            <dt>{{ t('common.about.catalogSource') }}</dt>
            <dd>
              {{ catalogSource }}
              <span
                v-if="meta.catalog.path"
                class="about__path"
              >{{ meta.catalog.path }}</span>
            </dd>
          </div>
          <div class="about__row">
            <dt>{{ t('common.about.catalogHash') }}</dt>
            <dd><code>{{ meta.catalog.hash || '—' }}</code></dd>
          </div>
          <div class="about__row">
            <dt>{{ t('common.about.catalogUpdatedAt') }}</dt>
            <dd>{{ catalogUpdatedAt || '—' }}</dd>
          </div>
        </dl>

        <div class="about__features">
          <span
            class="about__chip"
            :class="{ 'about__chip--off': !meta.features.network }"
          >{{ t('common.about.featureNetwork') }}</span>
          <span
            class="about__chip"
            :class="{ 'about__chip--off': !meta.features.stats }"
          >{{ t('common.about.featureStats') }}</span>
          <span
            class="about__chip"
            :class="{ 'about__chip--off': !meta.features.rateLimit }"
          >{{ t('common.about.featureRateLimit') }}</span>
        </div>
      </template>

      <p
        v-else-if="failed"
        class="about__hint"
      >
        {{ t('common.about.unavailable') }}
      </p>

      <p
        v-else-if="loaded"
        class="about__hint"
      >
        {{ t('common.about.loading') }}
      </p>
    </div>

    <template #footer>
      <div class="about__actions">
        <a
          class="about__link"
          :href="RELEASES_URL"
          target="_blank"
          rel="noopener noreferrer"
        >
          {{ t('common.footer.versionLink') }}
          <AppIcon
            name="lucide:external-link"
            :size="12"
          />
        </a>
        <a
          class="about__link"
          :href="REPO_URL"
          target="_blank"
          rel="noopener noreferrer"
        >
          {{ t('common.footer.github') }}
          <AppIcon
            name="lucide:external-link"
            :size="12"
          />
        </a>
      </div>
    </template>
  </ElDialog>
</template>

<style scoped>
.about {
  display: flex;
  flex-direction: column;
  gap: var(--tb-space-4);
}

.about__head {
  display: flex;
  align-items: center;
  gap: var(--tb-space-3);
}

.about__logo {
  display: grid;
  place-items: center;
  width: 40px;
  height: 40px;
  border-radius: var(--tb-radius-md);
  background: var(--tb-brand-soft);
  color: var(--tb-brand);
}

.about__name {
  margin: 0;
  font-size: var(--tb-font-lg);
  font-weight: 600;
}

.about__version {
  margin: 0;
  font-family: var(--tb-font-mono);
  font-size: var(--tb-font-sm);
  color: var(--tb-text-tertiary);
}

.about__list {
  display: flex;
  flex-direction: column;
  gap: var(--tb-space-2);
  margin: 0;
}

.about__row {
  display: grid;
  grid-template-columns: minmax(96px, 34%) 1fr;
  gap: var(--tb-space-3);
  align-items: baseline;
}

.about__row dt {
  font-size: var(--tb-font-sm);
  color: var(--tb-text-tertiary);
}

.about__row dd {
  margin: 0;
  font-size: var(--tb-font-sm);
  word-break: break-all;
}

.about__path {
  display: block;
  font-family: var(--tb-font-mono);
  font-size: var(--tb-font-xs);
  color: var(--tb-text-tertiary);
}

.about__features {
  display: flex;
  flex-wrap: wrap;
  gap: var(--tb-space-2);
}

.about__chip {
  padding: 2px var(--tb-space-2);
  border: 1px solid var(--tb-border);
  border-radius: var(--tb-radius-sm);
  font-size: var(--tb-font-xs);
  color: var(--tb-text-secondary);
}

.about__chip--off {
  color: var(--tb-text-tertiary);
  text-decoration: line-through;
}

.about__hint {
  margin: 0;
  font-size: var(--tb-font-sm);
  color: var(--tb-text-tertiary);
}

.about__link {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  color: var(--tb-accent);
}

.about__actions {
  display: flex;
  flex-wrap: wrap;
  gap: var(--tb-space-4);
}
</style>
