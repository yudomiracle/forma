
<script setup lang="ts">
import { ref } from 'vue'
import { adminLogin } from './api'

const emit = defineEmits<{
  success: []
}>()

const email = ref('')
const password = ref('')
const loading = ref(false)
const error = ref('')

async function login() {
  if (loading.value) return

  error.value = ''
  loading.value = true

  try {
    await adminLogin(email.value.trim(), password.value)
    emit('success')
  } catch (err) {
    error.value =
      err instanceof Error ? err.message : 'Ошибка входа'
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <main class="login-page">
    <div class="login-card">
      <div class="brand">FORMA</div>

      <h1>Вход в админ-панель</h1>
      <p>Управление товарами и заявками</p>

      <form @submit.prevent="login">
        <label>
          Email
          <input
            v-model="email"
            type="email"
            autocomplete="username"
            placeholder="admin@example.com"
            required
          />
        </label>

        <label>
          Пароль
          <input
            v-model="password"
            type="password"
            autocomplete="current-password"
            placeholder="Введите пароль"
            required
          />
        </label>

        <p v-if="error" class="error" role="alert">
          {{ error }}
        </p>

        <button type="submit" :disabled="loading">
          {{ loading ? 'Входим...' : 'Войти' }}
        </button>
      </form>
    </div>
  </main>
</template>

<style scoped>
.login-page {
  min-height: 100vh;
  display: grid;
  place-items: center;
  padding: 20px;
  background: #f5f3ef;
  font-family: Inter, Arial, sans-serif;
}

.login-card {
  box-sizing: border-box;
  width: 100%;
  max-width: 420px;
  background: #fff;
  padding: 36px;
  border-radius: 16px;
  box-shadow: 0 15px 50px rgba(0,0,0,.07);
}

.brand {
  font-size: 27px;
  font-weight: 800;
  color: #bd603b;
  letter-spacing: 2px;
}

h1 {
  margin: 25px 0 8px;
  font-size: 24px;
  color: #202622;
}

p {
  color: #888;
  font-size: 13px;
  margin-bottom: 25px;
}

form, label {
  display: flex;
  flex-direction: column;
}

form {
  gap: 18px;
}

label {
  gap: 8px;
  font-size: 13px;
  font-weight: 600;
}

input {
  box-sizing: border-box;
  width: 100%;
  padding: 13px;
  border: 1px solid #dedbd6;
  border-radius: 8px;
  font: inherit;
}

button {
  background: #bd603b;
  color: white;
  padding: 14px;
  border: none;
  border-radius: 8px;
  font-weight: 700;
  cursor: pointer;
}

button:disabled {
  opacity: .6;
  cursor: not-allowed;
}

.error {
  color: #b83e30;
  margin: 0;
}
</style>
