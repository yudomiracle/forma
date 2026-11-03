import { createApp } from 'vue'
import App from './App.vue'
import AdminGate from './admin/AdminGate.vue'

const isAdminRoute =
  window.location.pathname === '/admin' ||
  window.location.pathname.startsWith('/admin/')

createApp(isAdminRoute ? AdminGate : App).mount('#app')