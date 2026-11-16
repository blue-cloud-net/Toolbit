<script setup lang="ts">
/**
 * 结果区内的**子页签**容器。
 *
 * 用于「一个结果区里有多个同类条目」的场景：例如同一站点抓到多条
 * 证书链时，让「证书」与「证书链」两个页签各自按链分开显示。
 *
 * 与 `ResultPanel` 自带的页签**不是**一回事：
 * `ResultPanel` 的页签切的是**结果分区**，本组件切的是**同一分区内
 * 的条目**。
 *
 * 只有一项时**不渲染**页签栏（直接显示内容）：一项内容不需要切换。
 */
import { ElTabPane, ElTabs } from 'element-plus/es/components/tabs/index'
import 'element-plus/es/components/tabs/style/css'
import { computed, ref, watch } from 'vue'

/** 子页签项。 */
export interface SubTab {
  /** 页签标识。 */
  key: string
  /** 页签标题（已本地化）。 */
  label: string
}

const props = defineProps<{
  /** 子页签项。 */
  tabs: SubTab[]
}>()

/** 当前子页签。 */
const active = ref(props.tabs[0]?.key ?? '')

// 项变化时把选中项拉回合法范围（否则页签会空着）。
watch(
  () => props.tabs.map((item) => item.key),
  (keys) => {
    if (!keys.includes(active.value)) {
      active.value = keys[0] ?? ''
    }
  },
)

/** 是否需要渲染页签栏。 */
const showTabs = computed(() => props.tabs.length > 1)
</script>

<template>
  <div class="sub-tabs">
    <ElTabs
      v-if="showTabs"
      v-model="active"
      class="sub-tabs__bar"
    >
      <ElTabPane
        v-for="item in props.tabs"
        :key="item.key"
        :label="item.label"
        :name="item.key"
      >
        <slot
          v-if="item.key === active"
          :key="item.key"
          name="panel"
          :index="props.tabs.indexOf(item)"
        />
      </ElTabPane>
    </ElTabs>
    <div
      v-else
      class="sub-tabs__single"
    >
      <slot
        :key="props.tabs[0]?.key"
        name="panel"
        :index="0"
      />
    </div>
  </div>
</template>

<style scoped>
.sub-tabs {
  display: flex;
  flex-direction: column;
  gap: var(--tb-space-2);
  min-width: 0;
}

.sub-tabs__bar {
  min-width: 0;
}

.sub-tabs__single {
  min-width: 0;
}
</style>
