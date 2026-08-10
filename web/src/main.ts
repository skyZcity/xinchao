import { createApp } from 'vue'
import { createPinia } from 'pinia'
import { VueQueryPlugin } from '@tanstack/vue-query'
import { vLoading } from 'element-plus'
import 'element-plus/dist/index.css'
import App from './App.vue'
import router from './router'
import './assets/styles/index.css'
import './assets/styles/transitions.css'

const app = createApp(App)
app.use(createPinia())
app.use(router)
app.use(VueQueryPlugin)
// Register only the loading directive on-demand; UI components are
// auto-imported per-use by unplugin-vue-components + ElementPlusResolver,
// which keeps the vendor bundle from pulling in the entire Element Plus library.
app.directive('loading', vLoading)
app.mount('#app')