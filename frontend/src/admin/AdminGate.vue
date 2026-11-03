
<script setup lang="ts">
import { ref } from 'vue'
import AdminApp from './AdminApp.vue'
import AdminLogin from './AdminLogin.vue'
import { isAdminLoggedIn } from './api'

const loggedIn = ref(isAdminLoggedIn())

function handleLogin() {
  loggedIn.value = true
}

function handleLogout() {
  loggedIn.value = false
}
</script>

<template>
  <AdminApp v-if="loggedIn" @logout="handleLogout" />
  <AdminLogin v-else @success="handleLogin" />
</template>
