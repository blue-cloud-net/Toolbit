<script setup lang="ts">
import { ElConfigProvider } from 'element-plus/es/components/config-provider/index'
import en from 'element-plus/es/locale/lang/en'
import zhCn from 'element-plus/es/locale/lang/zh-cn'
import { useI18n } from 'vue-i18n'
import { RouterView } from 'vue-router'

const { locale } = useI18n()
</script>

<template>
  <ElConfigProvider :locale="locale === 'zh-CN' ? zhCn : en">
    <RouterView />
  </ElConfigProvider>
</template>
