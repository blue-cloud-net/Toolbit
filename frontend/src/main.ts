import { createApp } from 'vue'
import { createPinia } from 'pinia'

import App from './App.vue'
import { i18n } from './i18n'
import { loadIconSets } from './icons/sets'
import { router } from './router'
import 'virtual:uno.css'
import './styles/tokens.css'
import './styles/base.css'
import './styles/forms.css'
import './styles/element-overrides.css'

const app = createApp(App)

// 图标数据是本地集合，装载后才能渲染（幂等，只装一次）
loadIconSets()

app.use(createPinia())
app.use(router)
app.use(i18n)

app.mount('#app')
