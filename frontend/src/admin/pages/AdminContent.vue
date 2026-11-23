<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { AdminApiError, adminRequest } from '../api'
import { contentDraftKey, contentSections, defaultContent, safeContentLink, type ContentSection, type SiteContent } from '../../siteContent'
import type { Language } from '../../i18n/translations'

const emit = defineEmits<{ partners: [] }>()
const languages = { ru: 'RU', kk: 'KZ', en: 'EN', zh: '中文' }
const language = ref<Language>('ru')
const sectionId = ref<ContentSection>('hero')
const draft = ref<SiteContent>({})
const published = ref<SiteContent>({})
const ready = ref(false)
const loading = ref(true)
const saving = ref(false)
const photo = ref<File>()
const photoPreview = ref('')
const message = ref('')
const error = ref('')
const lastPublished = ref('')
const section = computed(() => contentSections.find(item => item.id === sectionId.value)!)
const hasChanges = computed(() => JSON.stringify(draft.value) !== JSON.stringify(published.value))
const photoUrl = computed(() => photoPreview.value || value(sectionId.value, 'image'))

onMounted(async () => {
  try {
    const result = await adminRequest<{ content: SiteContent; published_at: string | null }>('/content')
    published.value = result.content
    lastPublished.value = result.published_at ?? ''
    ready.value = true
  } catch {
    // The editor can still save drafts on the current browser.
  }
  draft.value = JSON.parse(JSON.stringify(published.value)) as SiteContent
  try {
    const saved = localStorage.getItem(contentDraftKey)
    if (saved) draft.value = JSON.parse(saved) as SiteContent
  } catch {
    error.value = 'Не удалось открыть сохранённый черновик.'
  } finally {
    loading.value = false
  }
})

onUnmounted(resetPhoto)

function value(section: ContentSection | 'seo', field: string) {
  return draft.value[language.value]?.[section]?.[field]
    ?? draft.value.ru?.[section]?.[field]
    ?? defaultContent(language.value)[section]?.[field]
    ?? ''
}

function setValue(section: ContentSection | 'seo', field: string, text: string) {
  const lang = draft.value[language.value] ??= {}
  const fields = lang[section] ??= {}
  fields[field] = text
}

function resetPhoto() {
  if (photoPreview.value) URL.revokeObjectURL(photoPreview.value)
  photo.value = undefined
  photoPreview.value = ''
}

function choosePhoto(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  if (!file) return
  if (!['image/jpeg', 'image/png', 'image/webp'].includes(file.type) || file.size > 5 * 1024 * 1024) {
    error.value = 'Выберите JPG, PNG или WebP размером до 5 МБ.'
    return
  }
  resetPhoto()
  photo.value = file
  photoPreview.value = URL.createObjectURL(file)
}

async function saveDraft() {
  if (saving.value) return false
  saving.value = true
  error.value = ''
  message.value = ''
  try {
    if (photo.value) {
      const body = new FormData()
      body.append('file', photo.value)
      const upload = await adminRequest<{ image_url: string }>('/uploads', { method: 'POST', body })
      setValue(sectionId.value, 'image', upload.image_url)
      resetPhoto()
    }
    localStorage.setItem(contentDraftKey, JSON.stringify(draft.value))
    message.value = 'Черновик сохранён в этом браузере.'
    return true
  } catch {
    error.value = 'Не удалось сохранить черновик. Проверьте загрузку изображения и доступ к хранилищу браузера.'
    return false
  } finally {
    saving.value = false
  }
}

async function publish() {
  if (!ready.value || saving.value) return
  for (const [lang, page] of Object.entries(draft.value) as [Language, SiteContent[Language]][]) {
    if ([...(page?.seo?.title ?? '')].length > 200 || [...(page?.seo?.description ?? '')].length > 500) {
      if (!photo.value) language.value = lang
      error.value = 'Проверьте SEO для ' + languages[lang] + '. Title — до 200 символов, Description — до 500.'
      return
    }
  }
  if (!await saveDraft()) return
  saving.value = true
  try {
    const result = await adminRequest<{ content: SiteContent; published_at: string }>('/content', {
      method: 'PUT', headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ content: draft.value }),
    })
    published.value = result.content
    draft.value = structuredClone(result.content)
    lastPublished.value = result.published_at
    localStorage.removeItem(contentDraftKey)
    message.value = 'Изменения опубликованы.'
  } catch (cause) {
    const field = cause instanceof AdminApiError ? Object.keys(cause.fields)[0] : undefined
    error.value = field
      ? 'Сервер отклонил поле ' + field + '. Черновик сохранён.'
      : 'Публикация не удалась. Черновик сохранён.'
  } finally {
    saving.value = false
  }
}

async function preview() {
  if (!await saveDraft()) return
  const url = '/?forma-preview=' + language.value
  window.location.assign(url)
}
</script>

<template>
  <section class="editor-page">
    <div class="editor-toolbar">
      <button type="button" :disabled="loading || saving" @click="preview">Предпросмотр ↗</button>
      <button class="accent" type="button" :disabled="!ready || saving || (!hasChanges && !photo)" @click="publish">Опубликовать изменения</button>
    </div>
    <div class="editor-card summary">
      <div><strong>Главная страница</strong><p>{{ hasChanges || photo ? 'Есть неопубликованные изменения' : 'Изменений нет' }}</p></div>
      <small v-if="lastPublished">Опубликовано {{ new Date(lastPublished).toLocaleString('ru-RU') }}</small>
    </div>
    <p v-if="error" role="alert" class="editor-error">{{ error }}</p>
    <p v-if="message" role="status">{{ message }}</p>
    <p v-if="loading" role="status">Загружаем контент…</p>
    <div v-else class="content-columns">
      <nav aria-label="Разделы страницы">
        <h2>Разделы страницы</h2>
        <div class="section-list">
          <button v-for="item in contentSections" :key="item.id" type="button"
            :class="{ selected: sectionId === item.id }" :aria-pressed="sectionId === item.id"
            :disabled="saving || (!!photo && sectionId !== item.id)" @click="sectionId = item.id">{{ item.label }}</button>
        </div>
      </nav>
      <div class="editor-card">
        <h2>{{ section.label }}</h2>
        <div class="editor-tabs" aria-label="Язык контента">
          <button v-for="(label, code) in languages" :key="code" type="button" :disabled="saving || !!photo"
            :class="{ selected: language === code }" :aria-pressed="language === code" @click="language = code">{{ label }}</button>
        </div>
        <button v-if="sectionId === 'partners'" type="button" @click="emit('partners')">Управление логотипами партнёров</button>
        <form class="editor-fields" @submit.prevent="saveDraft">
          <label v-for="(label, field) in section.fields" :key="field">
            {{ label }}
            <template v-if="field === 'image'">
              <img v-if="photoUrl" class="cover-preview" :src="safeContentLink(photoUrl) || (photo ? photoUrl : undefined)" alt="Предпросмотр изображения" />
              <input type="file" accept="image/png,image/jpeg,image/webp" :disabled="saving" @change="choosePhoto" />
              <button v-if="photo" type="button" :disabled="saving" @click="resetPhoto">Отменить замену</button>
            </template>
            <textarea v-else-if="String(field).startsWith('description') || field === 'footer'" rows="3"
              :value="value(sectionId, String(field))" :disabled="saving" @input="setValue(sectionId, String(field), ($event.target as HTMLTextAreaElement).value)" />
            <input v-else :value="value(sectionId, String(field))" :disabled="saving"
              @input="setValue(sectionId, String(field), ($event.target as HTMLInputElement).value)" />
          </label>
          <button class="accent" :disabled="saving">Сохранить черновик</button>
        </form>
      </div>
      <aside class="editor-side">
        <div class="editor-card">
          <h2>Публикация</h2>
          <p>{{ hasChanges ? 'Статус: черновик' : 'Изменений нет' }}</p>
          <small v-if="!ready">Публикация станет доступна после подключения API контента.</small>
        </div>
        <div class="editor-card editor-fields">
          <h2>SEO страницы</h2>
          <label>Title<input maxlength="200" :value="value('seo', 'title')" :disabled="saving" @input="setValue('seo', 'title', ($event.target as HTMLInputElement).value)" /></label>
          <label>Description<textarea rows="3" maxlength="500" :value="value('seo', 'description')" :disabled="saving" @input="setValue('seo', 'description', ($event.target as HTMLTextAreaElement).value)" /></label>
        </div>
      </aside>
    </div>
  </section>
</template>

<style src="../editor.css" scoped></style>
