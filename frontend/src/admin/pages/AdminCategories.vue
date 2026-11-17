<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { AdminApiError, adminRequest } from '../api'
import type { Language } from '../../i18n/translations'

interface CategoryPayload {
  slug: string
  name: Record<Language, string>
  sort_order: number
  is_active: boolean
}

interface Category extends CategoryPayload {
  id: string
}

const languages = [
  { code: 'ru', label: 'Русский' },
  { code: 'kk', label: 'Қазақша' },
  { code: 'en', label: 'English' },
  { code: 'zh', label: '中文' },
] as const

const fieldMessages: Record<string, string> = {
  required: 'Заполните это поле.',
  too_short: 'Слишком короткое значение.',
  too_long: 'Слишком длинное значение.',
  invalid_format: 'Проверьте формат поля.',
  already_exists: 'Этот slug уже занят.',
}

const categories = ref<Category[]>([])
const editor = ref<HTMLDialogElement | null>(null)
const editingId = ref<string | null>(null)
const form = ref(emptyCategory())
const loading = ref(true)
const busy = ref(false)
const listError = ref('')
const formError = ref('')
const message = ref('')
const fieldErrors = ref<Record<string, string>>({})

function emptyCategory(): CategoryPayload {
  return { slug: '', name: { ru: '', kk: '', en: '', zh: '' }, sort_order: 0, is_active: true }
}

async function loadCategories() {
  loading.value = true
  listError.value = ''
  try {
    categories.value = await adminRequest<Category[]>('/categories')
  } catch {
    listError.value = 'Не удалось загрузить категории.'
  } finally {
    loading.value = false
  }
}

function openEditor(category?: Category) {
  editingId.value = category?.id ?? null
  form.value = category
    ? { slug: category.slug, name: { ...category.name }, sort_order: category.sort_order, is_active: category.is_active }
    : emptyCategory()
  fieldErrors.value = {}
  formError.value = ''
  message.value = ''
  editor.value?.showModal()
}

function closeEditor() {
  if (!busy.value) editor.value?.close()
}

function fieldMessage(field: string): string {
  const code = fieldErrors.value[field]
  return code ? fieldMessages[code] ?? 'Проверьте значение поля.' : ''
}

async function saveCategory() {
  if (busy.value) return
  formError.value = ''
  fieldErrors.value = {}
  const payload: CategoryPayload = {
    slug: form.value.slug.trim(),
    name: {
      ru: form.value.name.ru.trim(),
      kk: form.value.name.kk.trim(),
      en: form.value.name.en.trim(),
      zh: form.value.name.zh.trim(),
    },
    is_active: form.value.is_active,
    sort_order: form.value.sort_order,
  }
  if (!Number.isSafeInteger(payload.sort_order)) {
    fieldErrors.value.sort_order = 'invalid_format'
    return
  }

  const id = editingId.value
  busy.value = true
  try {
    await adminRequest<Category>(id ? `/categories/${encodeURIComponent(id)}` : '/categories', {
      method: id ? 'PUT' : 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(payload),
    })
    editor.value?.close()
    message.value = id ? 'Категория обновлена.' : 'Категория создана.'
    await loadCategories()
  } catch (error) {
    if (error instanceof AdminApiError) fieldErrors.value = error.fields
    formError.value = error instanceof AdminApiError && error.status === 404
      ? 'Эта категория больше не существует.'
      : Object.keys(fieldErrors.value).length
        ? 'Проверьте поля формы.'
        : 'Не удалось сохранить категорию.'
  } finally {
    busy.value = false
  }
}

async function deleteCategory(category: Category) {
  if (busy.value || !window.confirm(`Удалить категорию «${category.name.ru}»? Её товары останутся в каталоге без категории.`)) return
  listError.value = ''
  message.value = ''
  busy.value = true
  try {
    await adminRequest<void>(`/categories/${encodeURIComponent(category.id)}`, { method: 'DELETE' })
    message.value = 'Категория удалена.'
    await loadCategories()
  } catch (error) {
    if (error instanceof AdminApiError && error.status === 404) {
      await loadCategories()
    } else {
      listError.value = 'Не удалось удалить категорию.'
    }
  } finally {
    busy.value = false
  }
}

onMounted(loadCategories)
</script>

<template>
  <section class="admin-categories">
    <div class="toolbar">
      <button type="button" class="primary" :disabled="busy" @click="openEditor()">
        <i class="bi bi-plus-lg" aria-hidden="true"></i> Добавить категорию
      </button>
    </div>
    <p v-if="message" role="status" class="success">{{ message }}</p>
    <p v-if="listError" role="alert" class="error">
      {{ listError }}
      <button type="button" :disabled="loading || busy" @click="loadCategories">Обновить список</button>
    </p>
    <p v-if="loading" role="status">Загрузка категорий…</p>
    <ul v-else-if="categories.length" class="category-list">
      <li v-for="category in categories" :key="category.id" class="category">
        <div>
          <strong>{{ category.name.ru }}</strong>
          <div class="details">{{ category.slug }} · Порядок {{ category.sort_order }}</div>
        </div>
        <span class="status" :class="{ hidden: !category.is_active }">
          {{ category.is_active ? 'На сайте' : 'Скрыта' }}
        </span>
        <div class="actions">
          <button type="button" :disabled="busy" @click="openEditor(category)">Редактировать</button>
          <button type="button" class="danger" :disabled="busy" @click="deleteCategory(category)">Удалить</button>
        </div>
      </li>
    </ul>
    <p v-else-if="!listError">Категорий пока нет.</p>

    <dialog ref="editor" class="editor" aria-labelledby="category-title" @cancel.prevent="closeEditor">
      <div class="editor-header">
        <h2 id="category-title">{{ editingId ? 'Редактировать категорию' : 'Новая категория' }}</h2>
        <button type="button" aria-label="Закрыть" :disabled="busy" @click="closeEditor">
          <i class="bi bi-x-lg" aria-hidden="true"></i>
        </button>
      </div>
      <form @submit.prevent="saveCategory">
        <fieldset :disabled="busy" class="fields">
          <label>
            Slug категории
            <input v-model="form.slug" required minlength="2" maxlength="60" pattern="[a-z0-9]+(\x2d[a-z0-9]+)*" placeholder="office-chairs" />
            <small>Латинские строчные буквы, цифры и дефис.</small>
            <span v-if="fieldMessage('slug')" class="error">{{ fieldMessage('slug') }}</span>
          </label>
          <label v-for="language in languages" :key="language.code">
            Название · {{ language.label }}
            <input v-model="form.name[language.code]" :required="language.code === 'ru'" maxlength="100" :lang="language.code" />
            <span v-if="fieldMessage('name.' + language.code)" class="error">
              {{ fieldMessage('name.' + language.code) }}
            </span>
          </label>
          <label>
            Порядок сортировки
            <input v-model.number="form.sort_order" type="number" step="1" required />
            <span v-if="fieldMessage('sort_order')" class="error">{{ fieldMessage('sort_order') }}</span>
          </label>
          <label class="checkbox"><input v-model="form.is_active" type="checkbox" /> Показывать в фильтре сайта</label>
        </fieldset>
        <p v-if="formError" class="error form-error" role="alert">{{ formError }}</p>
        <div class="editor-footer">
          <button type="button" :disabled="busy" @click="closeEditor">Отмена</button>
          <button type="submit" class="primary" :disabled="busy">{{ busy ? 'Сохранение…' : 'Сохранить' }}</button>
        </div>
      </form>
    </dialog>
  </section>
</template>

<style scoped>
.admin-categories { color: #272b27; }
.toolbar, .actions, .editor-header, .editor-footer { display: flex; align-items: center; gap: 8px; }
.toolbar, .editor-footer { justify-content: flex-end; }
.toolbar { margin-bottom: 14px; }
button { border: 1px solid #e7e3dd; border-radius: 8px; padding: 9px 12px; background: #fff; color: inherit; font: inherit; font-size: 12px; cursor: pointer; }
button:disabled { opacity: .5; cursor: not-allowed; }
.primary { background: #bc603b; border-color: #bc603b; color: #fff; font-weight: 600; }
.primary:hover:not(:disabled) { background: #a85030; }
.danger, .error { color: #ad4932; }
.success { color: #2a8050; }
.category-list { list-style: none; padding: 0; margin: 0; display: grid; gap: 8px; }
.category { display: grid; grid-template-columns: minmax(0, 1fr) auto auto; align-items: center; gap: 12px; padding: 14px 16px; border: 1px solid #e9e5df; border-radius: 11px; background: #fff; overflow-wrap: anywhere; }
.details { color: #67635d; font-size: 12px; margin-top: 4px; }
.status { background: #f6e9e3; color: #904727; padding: 6px 9px; border-radius: 6px; font-size: 12px; }
.status.hidden { background: #efeeeb; color: #67635d; }
.editor { border: 0; padding: 0; border-radius: 13px; width: min(500px, calc(100% - 30px)); max-height: 92dvh; color: inherit; }
.editor::backdrop { background: rgb(10 15 12 / 60%); }
.editor-header { justify-content: space-between; padding: 16px 20px; border-bottom: 1px solid #eee; }
.editor-header h2 { margin: 0; font-size: 18px; }
.fields { border: 0; margin: 0; padding: 16px 20px; display: grid; gap: 10px; min-width: 0; }
.fields label { display: grid; gap: 4px; font-size: 12px; font-weight: 600; }
.fields input:not([type="checkbox"]) { box-sizing: border-box; width: 100%; border: 1px solid #e7e3dd; border-radius: 7px; padding: 9px; font: inherit; }
.fields small { font-weight: 400; color: #67635d; }
.fields .checkbox { display: flex; align-items: center; gap: 6px; }
.checkbox input { accent-color: #bc603b; }
.editor-footer { padding: 14px 20px; border-top: 1px solid #eee; }
.form-error { margin: 0 20px 12px; font-size: 13px; }
@media (max-width: 570px) {
  .category { grid-template-columns: minmax(0, 1fr) auto; }
  .actions { grid-column: 1 / -1; flex-wrap: wrap; }
}
</style>
