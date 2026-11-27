<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { adminRequest } from '../api'

const status = ref<{ linked: boolean; available: boolean }>()
const botLink = ref('')
const busy = ref(false)
const error = ref('')

async function run(task: () => Promise<void>, message: string) {
  busy.value = true
  error.value = ''
  try {
    await task()
  } catch {
    error.value = message
  } finally {
    busy.value = false
  }
}

async function checkStatus() {
  await run(async () => {
    status.value = await adminRequest('/profile/telegram')
    if (status.value?.linked) botLink.value = ''
  }, 'Не удалось проверить Telegram.')
}

async function createLink() {
  await run(async () => {
    const { url } = await adminRequest<{ url: string }>('/profile/telegram', { method: 'POST' })
    botLink.value = url
  }, 'Не удалось получить ссылку для Telegram.')
}

async function disconnect() {
  await run(async () => {
    await adminRequest('/profile/telegram', { method: 'DELETE' })
    botLink.value = ''
    if (status.value) status.value.linked = false
  }, 'Не удалось отвязать Telegram.')
}

onMounted(checkStatus)
</script>

<template>
  <section class="editor-page editor-card editor-fields" :aria-busy="busy">
    <h2>Личный Telegram</h2>
    <p v-if="status?.linked">Telegram привязан. О новых заявках бот сообщает, если включена настройка «Новые заявки».</p>
    <p v-else-if="status && !status.available">Привязка Telegram пока не настроена на сервере.</p>
    <p v-else-if="status">Подключи бота, чтобы получать уведомления о новых заявках.</p>
    <p v-if="error" class="editor-error" role="alert">{{ error }}</p>
    <template v-if="botLink">
      <a :href="botLink" target="_blank" rel="noreferrer">Открыть бота в Telegram</a>
      <small>Нажми «Старт» у бота, затем проверь статус здесь. Ссылка действует 10 минут.</small>
    </template>
    <div class="telegram-actions">
      <button v-if="status?.available && !status.linked" type="button" class="accent" :disabled="busy" @click="createLink">
        {{ botLink ? 'Получить новую ссылку' : 'Привязать Telegram' }}
      </button>
      <button v-if="status?.linked" type="button" :disabled="busy" @click="disconnect">Отвязать Telegram</button>
      <button v-if="botLink || error" type="button" :disabled="busy" @click="checkStatus">Проверить статус</button>
    </div>
  </section>
</template>

<style src="../editor.css" scoped></style>
<style scoped>
.telegram-actions { display: flex; flex-wrap: wrap; gap: 8px; }
</style>
