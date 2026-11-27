<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { AdminApiError, adminRequest } from '../api'

interface AdminAccount {
  id: string
  email: string
  can_manage_accounts: boolean
}

const accounts = ref<AdminAccount[]>([])
const email = ref('')
const password = ref('')
const loading = ref(true)
const listError = ref(false)
const forbidden = ref(false)
const saving = ref(false)
const formError = ref('')
const created = ref('')
const deleting = ref(false)
const deleteError = ref('')
const deleted = ref('')

async function loadAccounts() {
  loading.value = true
  listError.value = false
  try {
    accounts.value = await adminRequest<AdminAccount[]>('/accounts')
  } catch (error) {
    forbidden.value = error instanceof AdminApiError && error.status === 403
    listError.value = !forbidden.value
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
      else if (error.fields.password) formError.value = 'Пароль должен содержать от 8 символов и занимать не более 72 байт.'
    }
  } finally {
    saving.value = false
  }
}

onMounted(loadAccounts)

async function deleteAccount(account: AdminAccount) {
  if (account.can_manage_accounts || deleting.value) return
  if (!window.confirm(`Удалить аккаунт ${account.email}? Администратор потеряет доступ к панели.`)) return
  deleting.value = true
  deleteError.value = ''
  deleted.value = ''
  try {
    await adminRequest(`/accounts/${encodeURIComponent(account.id)}`, { method: 'DELETE' })
    accounts.value = accounts.value.filter(item => item.id !== account.id)
    deleted.value = `Аккаунт ${account.email} удалён.`
  } catch (error) {
    if (error instanceof AdminApiError && error.status === 404) {
      await loadAccounts()
      deleteError.value = 'Аккаунт больше не найден. Список обновлён.'
    } else {
      deleteError.value = 'Не удалось удалить аккаунт.'
    }
  } finally {
    deleting.value = false
  }
}
</script>

<template>
  <div v-if="forbidden" class="editor-page editor-card" role="status">
    Управлять аккаунтами может только первый администратор FORMA.
  </div>
  <div v-else class="editor-page accounts-layout">
    <form v-if="!loading && !listError" class="editor-card editor-fields" @submit.prevent="createAccount">
      <h2>Добавить администратора</h2>
      <p>Новый администратор получит доступ к панели управления.</p>
      <label>Email<input v-model.trim="email" type="email" required maxlength="254" autocomplete="off" :disabled="saving" /></label>
      <label>Пароль<input v-model="password" type="password" required minlength="8" maxlength="72" placeholder="Не менее 8 символов" autocomplete="new-password" :disabled="saving" /></label>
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
        <li v-for="account in accounts" :key="account.id">
          <span>{{ account.email }}</span>
          <small v-if="account.can_manage_accounts">Главный администратор</small>
          <button v-else class="delete-account" type="button" :disabled="deleting || saving"
            :aria-label="`Удалить аккаунт ${account.email}`" @click="deleteAccount(account)">Удалить</button>
        </li>
      </ul>
      <p v-if="deleteError" class="editor-error" role="alert">{{ deleteError }}</p>
      <p v-if="deleted" role="status">{{ deleted }}</p>
    </section>
  </div>
</template>

<style src="../editor.css" scoped></style>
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
  margin-top: 8px;
}

.account-list li {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding: 10px 12px;
  border: 1px solid #e5e0d8;
  border-radius: 8px;
  background: #f8f6f2;
}

.account-list button.delete-account {
  padding: 6px 9px;
  color: #9e3426;
}
</style>
