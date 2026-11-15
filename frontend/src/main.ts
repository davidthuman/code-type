import { createApp } from 'vue'
import { createPinia } from 'pinia'

import App from './App.vue'
import router from './router'

import OpenVue from 'openvue/config'
import { CustomTheme } from './theme.ts'
import '@openvue/openicons/primeicons.css'

const app = createApp(App)

app.use(createPinia())
app.use(router)

app.use(OpenVue, {
  theme: {
    preset: CustomTheme,
    options: {
      darkModeSelector: '.my-app-dark',
    },
  },
})

app.mount('#app')
