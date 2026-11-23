<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { adminRequest } from '../api'

interface Profile {
  first_name: string
  last_name: string
  email: string
  phone: string
  avatar_url: string
  time_zone: string
  notifications: { orders: boolean; catalog: boolean; weekly: boolean }
  two_factor_enabled: boolean
}
interface Session { id: string; device: string; last_seen_at: string; current: boolean }

const emit = defineEmits<{ updated: [name: string]; passwordChanged: [] }>()
const profile = ref<Profile>()
const original = ref<Profile>()
const sessions = ref<Session[]>()
const busy = ref(false)
const status = ref('')
const error = ref('')
const currentPassword = ref('')
const newPassword = ref('')
const confirmation = ref('')
const avatarFile = ref<File>()
const name = computed(() => [profile.value?.first_name, profile.value?.last_name].filter(Boolean).join(' ') || 'Администратор')
const initials = computed(() => name.value.split(/\s+/).slice(0, 2).map(word => word[0]).join('').toUpperCase())
const json = (body: unknown) => ({ headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) })

function assign(value: Profile) {
  profile.value = value
  original.value = { ...value, notifications: { ...value.notifications } }
  emit('updated', name.value)
}

onMounted(async () => {
  try {
    assign(await adminRequest<Profile>('/profile'))
  } catch {
    error.value = 'Данные профиля станут доступны после подключения API.'
  }
  try {
    sessions.value = await adminRequest<Session[]>('/profile/sessions')
  } catch {
    sessions.value = undefined
  }
})

function chooseAvatar(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  if (!file) return
  if (!['image/png', 'image/jpeg', 'image/webp'].includes(file.type) || file.size > 5 * 1024 * 1024) {
    error.value = 'Выберите JPG, PNG или WebP размером до 5 МБ.'
    return
  }
  avatarFile.value = file
  error.value = ''
}

async function run(action: () => Promise<void>, fallback: string) {
  if (busy.value) return
  busy.value = true
  error.value = ''
  status.value = ''
  try { await action() } catch { error.value = fallback } finally { busy.value = false }
}

async function save() {
  const fields = profile.value
  if (!fields) return
  await run(async () => {
    if (avatarFile.value) {
      const body = new FormData()
      body.append('file', avatarFile.value)
      fields.avatar_url = (await adminRequest<{ image_url: string }>('/uploads', { method: 'POST', body })).image_url
      avatarFile.value = undefined
    }
    const { two_factor_enabled: _security, ...editable } = fields
    assign(await adminRequest<Profile>('/profile', { method: 'PUT', ...json(editable) }))
    status.value = 'Профиль сохранён.'
  }, 'Не удалось сохранить профиль.')
}

function cancel() {
  if (original.value) assign({ ...original.value, notifications: { ...original.value.notifications } })
  avatarFile.value = undefined
  error.value = ''
  status.value = ''
}

async function changePassword() {
  if (newPassword.value !== confirmation.value) {
    error.value = 'Пароли не совпадают.'
    return
  }
  await run(async () => {
    await adminRequest<void>('/profile/password', {
      method: 'PUT', ...json({ current_password: currentPassword.value, new_password: newPassword.value }),
    })
    currentPassword.value = newPassword.value = confirmation.value = ''
    emit('passwordChanged')
  }, 'Не удалось обновить пароль. Проверьте текущий пароль и требования к новому.')
}

async function revokeSessions() {
  await run(async () => {
    await adminRequest<void>('/profile/sessions/others', { method: 'DELETE' })
    sessions.value = sessions.value?.filter(session => session.current)
    status.value = 'Другие сеансы завершены.'
  }, 'Не удалось завершить другие сеансы.')
}
</script>

<template>
  <section class="editor-page">
    <div class="editor-card profile-summary">
      <div class="profile-avatar">
        <img v-if="profile?.avatar_url?.startsWith('/uploads/')" :src="profile.avatar_url" alt="" />
        <span v-else>{{ initials }}</span>
      </div>
      <div><strong>{{ name }}</strong><p>Администратор</p><small>{{ profile?.email }}</small></div>
      <label v-if="profile" class="photo-action">
        {{ avatarFile?.name || 'Изменить фото' }}
        <input type="file" accept="image/png,image/jpeg,image/webp" :disabled="busy" @change="chooseAvatar" />
      </label>
    </div>
    <nav class="profile-nav" aria-label="Разделы профиля">
      <a href="#profile-details">Настройки профиля</a>
      <a href="#profile-security">Безопасность</a>
      <a href="#profile-notifications">Уведомления</a>
    </nav>
    <p v-if="error" role="alert" class="editor-error">{{ error }}</p>
    <p v-if="status" role="status">{{ status }}</p>
    <div class="profile-columns">
      <div class="editor-side">
        <form id="profile-details" class="editor-card editor-fields" @submit.prevent="save">
          <h2>Личные данные</h2>
          <fieldset class="field-pairs" :disabled="busy || !profile">
            <template v-if="profile">
              <label>Имя<input v-model.trim="profile.first_name" maxlength="100" autocomplete="given-name" /></label>
              <label>Фамилия<input v-model.trim="profile.last_name" maxlength="100" autocomplete="family-name" /></label>
              <label>Email<input v-model.trim="profile.email" type="email" required autocomplete="email" /></label>
              <label>Телефон<input v-model.trim="profile.phone" type="tel" autocomplete="tel" /></label>
            </template>
            <template v-else>
              <label v-for="label in ['Имя','Фамилия','Email','Телефон']" :key="label">{{ label }}<input /></label>
            </template>
          </fieldset>
          <small>Роль: администратор</small>
        </form>
        <form id="profile-security" class="editor-card editor-fields" @submit.prevent="changePassword">
          <h2>Безопасность</h2>
          <fieldset class="editor-fields" :disabled="busy || !profile">
            <label>Текущий пароль<input v-model="currentPassword" type="password" autocomplete="current-password" required /></label>
            <div class="field-pairs">
              <label>Новый пароль<input v-model="newPassword" type="password" autocomplete="new-password" minlength="12" required /></label>
              <label>Повторите пароль<input v-model="confirmation" type="password" autocomplete="new-password" minlength="12" required /></label>
            </div>
            <button type="submit">Обновить пароль</button>
          </fieldset>
          <small>Двухфакторная защита: {{ profile ? (profile.two_factor_enabled ? 'включена' : 'выключена') : 'статус недоступен' }}</small>
        </form>
      </div>
      <aside class="editor-side">
        <div id="profile-notifications" class="editor-card editor-fields">
          <h2>Предпочтения</h2>
          <label>Язык интерфейса<input value="Русский (RU)" readonly /></label>
          <label>Часовой пояс
            <select v-if="profile" v-model="profile.time_zone" :disabled="busy">
              <option value="Asia/Qyzylorda">Казахстан · UTC+5</option>
              <option value="UTC">UTC</option>
              <option v-if="!['UTC','Asia/Qyzylorda'].includes(profile.time_zone)" :value="profile.time_zone">{{ profile.time_zone }}</option>
            </select>
            <input v-else disabled />
          </label>
          <h2>Уведомления</h2>
          <fieldset v-if="profile" class="editor-fields toggles" :disabled="busy">
            <label>Новые заявки<input v-model="profile.notifications.orders" type="checkbox" /></label>
            <label>Изменения каталога<input v-model="profile.notifications.catalog" type="checkbox" /></label>
            <label>Еженедельный отчёт<input v-model="profile.notifications.weekly" type="checkbox" /></label>
          </fieldset>
          <small v-else>Настройки загружаются из профиля.</small>
        </div>
        <div class="editor-card editor-fields">
          <h2>Активные сеансы</h2>
          <small v-if="!sessions">Список сеансов пока недоступен.</small>
          <small v-else-if="!sessions.length">Активных сеансов нет.</small>
          <div v-for="session in sessions" :key="session.id" class="profile-session">
            <strong>{{ session.device }}</strong>
            <small>{{ session.current ? 'Текущий сеанс' : new Date(session.last_seen_at).toLocaleString('ru-RU', { timeZone: profile?.time_zone || 'UTC' }) }}</small>
          </div>
          <button v-if="sessions" type="button" :disabled="busy || !sessions.some(session => !session.current)" @click="revokeSessions">Завершить другие сеансы</button>
        </div>
      </aside>
    </div>
    <div class="editor-toolbar profile-actions">
      <button class="accent" type="submit" form="profile-details" :disabled="busy || !profile">Сохранить изменения</button>
      <button type="button" :disabled="busy || !profile" @click="cancel">Отмена</button>
    </div>
  </section>
</template>

<style src="../editor.css" scoped></style>
