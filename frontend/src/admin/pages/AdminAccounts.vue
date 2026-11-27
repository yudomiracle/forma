<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { AdminApiError, adminRequest } from '../api'

interface AdminAccount {
  id: string
  email: string
}

const accounts = ref<AdminAccount[]>([])
const email = ref('')
const password = ref('')
const loading = ref(true)
const listError = ref(false)
const saving = ref(false)
const formError = ref('')
const created = ref('')

async function loadAccounts() {
  loading.value = true
  listError.value = false
  try {
    accounts.value = await adminRequest<AdminAccount[]>('/accounts')
  } catch {
    listError.value = true
  } finally {
    loading.value = false
  }
}

async function createAccount() {
  saving.value = true
  formError.value = ''
  created.value = ''
  try {
    const account = await adminRequest<AdminAccount>('/accounts', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ email: email.value, password: password.value })
    })
    email.value = ''
    password.value = ''
    created.value = `Создан аккаунт ${account.email}.`
    await loadAccounts()
  } catch (error) {
    formError.value = 'Не удалось добавить администратора.'
    if (error instanceof AdminApiError) {
      if (error.fields.email === 'already_exists') formError.value = 'Этот email уже используется.'
      else if (error.fields.email) formError.value = 'Введи корректный email.'
      else if (error.fields.password) formError.value = 'Пароль должен содержать от 12 символов и занимать не более 72 байт.'
    }
  } finally {
    saving.value = false
  }
}

onMounted(loadAccounts)
</script>

<template>
  <div class="accounts-layout">
    <form class="editor-card editor-fields" @submit.prevent="createAccount">
      <h2>Добавить администратора</h2>
      <p>Новый администратор получит полный доступ к панели управления.</p>
      <label>Email<input v-model.trim="email" type="email" required maxlength="254" autocomplete="off" :disabled="saving" /></label>
      <label>Пароль<input v-model="password" type="password" required minlength="12" maxlength="72" autocomplete="new-password" :disabled="saving" /></label>
      <button class="accent" type="submit" :disabled="saving">{{ saving ? 'Сохраняем…' : 'Создать аккаунт' }}</button>
      <p v-if="formError" class="editor-error" role="alert">{{ formError }}</p>
      <p v-if="created" role="status">{{ created }}</p>
    </form>

    <section class="editor-card editor-fields" :aria-busy="loading">
      <h2>Администраторы</h2>
      <p v-if="loading" role="status">Загружаем аккаунты…</p>
      <template v-else-if="listError">
        <p class="editor-error" role="alert">Не удалось загрузить аккаунты.</p>
        <button type="button" @click="loadAccounts">Повторить</button>
      </template>
      <ul v-else class="account-list">
        <li v-for="account in accounts" :key="account.id">{{ account.email }}</li>
      </ul>
    </section>
  </div>
</template>

<style scoped>
.accounts-layout {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(min(100%, 300px), 1fr));
  align-items: start;
  gap: 20px;
}

.account-list {
  margin: 0;
  padding: 0;
  list-style: none;
  overflow-wrap: anywhere;
}

.account-list li + li {
  margin-top: 12px;
}
</style>
