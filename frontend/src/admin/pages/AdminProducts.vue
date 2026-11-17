<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import {
  adminRequest,
  getAdminToken,
  clearAdminToken
} from '../api'

type Language = 'ru' | 'kk' | 'en' | 'zh'
type StatusFilter = 'all' | 'active' | 'hidden'

interface Translations {
  ru: string
  kk: string
  en: string
  zh: string
}

interface ProductPayload {
  name: Translations
  description: Translations
  price: number
  image_url: string
  is_active: boolean
  sort_order: number
  category_id?: string | null
}

interface Product extends ProductPayload {
  id: string
}

interface ProductList {
  items: Product[]
  total: number
  page: number
  page_size: number
}

interface ProductCategory {
  id: string
  name: Translations
  is_active: boolean
}

interface ApiError {
  error?: {
    code?: string
    message?: string
    fields?: Record<string, string>
  }
}

const languages: { code: Language; label: string }[] = [
  { code: 'ru', label: 'Русский' },
  { code: 'kk', label: 'Қазақша' },
  { code: 'en', label: 'English' },
  { code: 'zh', label: '中文' }
]

const PLACEHOLDER = '/uploads/placeholder.webp'

function emptyTranslations(): Translations {
  return { ru: '', kk: '', en: '', zh: '' }
}

function emptyProduct(): ProductPayload {
  return {
    name: emptyTranslations(),
    description: emptyTranslations(),
    price: 0,
    image_url: PLACEHOLDER,
    is_active: true,
    sort_order: 0,
    category_id: null
  }
}

const products = ref<Product[]>([])
const activeCount = ref<number | null>(null)
const hiddenCount = ref<number | null>(null)
const allCount = ref<number | null>(null)
const selectedTab = ref<'all' | 'active' | 'hidden'>('all')
const checkedIds = ref<string[]>([])
const productStatsLoading = ref(false)

const total = ref(0)
const page = ref(1)
const pageSize = ref(20)

const search = ref('')
const statusFilter = ref<StatusFilter>('all')
const categoryFilter = ref('')
const categories = ref<ProductCategory[] | null>(null)
const categoriesError = ref('')

const loading = ref(false)
const saving = ref(false)
const uploading = ref(false)
const actionId = ref<string | null>(null)

const modalOpen = ref(false)
const editingId = ref<string | null>(null)
const activeLanguage = ref<Language>('ru')
const form = ref<ProductPayload>(emptyProduct())

const imagePreview = ref('')
const selectedImageName = ref('')
const uploadSuccess = ref(false)

const errorMessage = ref('')
const successMessage = ref('')
const formError = ref('')
const fieldErrors = ref<Record<string, string>>({})

const totalPages = computed(() =>
  Math.max(1, Math.ceil(total.value / pageSize.value))
)

const pageStart = computed(() =>
  total.value === 0 ? 0 : (page.value - 1) * pageSize.value + 1
)

const pageEnd = computed(() =>
  Math.min(page.value * pageSize.value, total.value)
)

onMounted(() => {
  void loadProducts()
  void loadCounts()
  void loadCategories()
})

async function loadCategories() {
  categoriesError.value = ''
  try {
    categories.value = await adminRequest<ProductCategory[]>('/categories')
  } catch {
    categoriesError.value = 'Не удалось загрузить категории.'
  }
}

async function loadCounts() {
  productStatsLoading.value = true
  try {
    const [all, active, hidden] = await Promise.all([
      adminRequest<ProductList>('/products?page=1&status=all'),
      adminRequest<ProductList>('/products?page=1&status=active'),
      adminRequest<ProductList>('/products?page=1&status=hidden')
    ])
    allCount.value = all.total
    activeCount.value = active.total
    hiddenCount.value = hidden.total
  } catch (error) {
    console.warn('Не удалось получить счётчики товаров:', error)
  } finally {
    productStatsLoading.value = false
  }
}

function chooseTab(tab: 'all' | 'active' | 'hidden') {
  selectedTab.value = tab
  statusFilter.value = tab
  page.value = 1
  void loadProducts()
}

function toggleChecked(id: string) {
  checkedIds.value = checkedIds.value.includes(id)
    ? checkedIds.value.filter(value => value !== id)
    : [...checkedIds.value, id]
}

function toggleVisibleChecked() {
  const ids = products.value.map(product => product.id)
  if (ids.every(id => checkedIds.value.includes(id))) {
    checkedIds.value = checkedIds.value.filter(id => !ids.includes(id))
  } else {
    checkedIds.value = [...new Set([...checkedIds.value, ...ids])]
  }
}

function exportProductsCSV() {
  const cells = (value: unknown) => `"${String(value ?? '').replace(/"/g, '""')}"`
  const rows = [
    ['ID', 'Название', 'Цена', 'Статус', 'Изображение'],
    ...products.value.map(product => [
      product.id, product.name.ru, product.price,
      product.is_active ? 'Активен' : 'Скрыт', product.image_url
    ])
  ]
  const csv = '\uFEFF' + rows.map(row => row.map(cells).join(';')).join('\r\n')
  const url = URL.createObjectURL(new Blob([csv], { type: 'text/csv;charset=utf-8' }))
  const link = document.createElement('a')
  link.href = url
  link.download = 'forma-products.csv'
  link.click()
  URL.revokeObjectURL(url)
}

function getErrorMessage(error: unknown): string {
  return error instanceof Error
    ? error.message
    : 'Неизвестная ошибка'
}

function fieldErrorText(code: string): string {
  const messages: Record<string, string> = {
    required: 'Обязательное поле',
    too_long: 'Слишком длинный текст',
    out_of_range: 'Недопустимое значение',
    not_found: 'Категория больше не существует',
    invalid_format: 'Неверный формат'
  }

  return messages[code] ?? code
}

async function apiFetch<T>(
  path: string,
  options: RequestInit = {}
): Promise<T> {
  const token = getAdminToken()

  if (!token) {
    throw new Error('Войдите в админку заново.')
  }

  const headers = new Headers(options.headers)
  headers.set('Authorization', `Bearer ${token}`)

  const response = await fetch(`/api/admin${path}`, {
    ...options,
    headers
  })

  if (response.status === 401) {
    clearAdminToken()
    window.location.reload()
    throw new Error('Сессия истекла.')
  }

  if (!response.ok) {
    let data: ApiError | null = null

    try {
      data = await response.json() as ApiError
    } catch {
      // Сервер может ответить без JSON.
    }

    const fields = data?.error?.fields

    if (fields) {
      fieldErrors.value = fields

      const languageField = Object.keys(fields).find(key =>
        /^(name|description)\.(ru|kk|en|zh)$/.test(key)
      )

      if (languageField) {
        activeLanguage.value =
          languageField.split('.')[1] as Language
      }

      const details = Object.entries(fields)
        .map(([key, code]) => `${key}: ${fieldErrorText(code)}`)
        .join('; ')

      throw new Error(details)
    }

    throw new Error(
      data?.error?.message || `Ошибка HTTP ${response.status}`
    )
  }

  if (response.status === 204) {
    return undefined as T
  }

  return response.json() as Promise<T>
}

let productRequest = 0

async function loadProducts() {
  const request = ++productRequest
  loading.value = true
  errorMessage.value = ''

  try {
    const params = new URLSearchParams({
      page: String(page.value),
      status: statusFilter.value
    })

    if (search.value.trim()) {
      params.set('search', search.value.trim())
    }
    if (categoryFilter.value) {
      params.set('category_id', categoryFilter.value)
    }

    const result = await adminRequest<ProductList>(
      `/products?${params.toString()}`
    )

    if (request !== productRequest) return
    products.value = result.items
    total.value = result.total
    page.value = result.page
    pageSize.value = result.page_size
    checkedIds.value = []
  } catch (error) {
    if (request !== productRequest) return
    products.value = []
    total.value = 0
    checkedIds.value = []
    errorMessage.value =
      'Не удалось загрузить товары: ' + getErrorMessage(error)
  } finally {
    if (request === productRequest) loading.value = false
  }
}

function applyFilters() {
  selectedTab.value = statusFilter.value
  page.value = 1
  void loadProducts()
}

function changePage(direction: number) {
  const next = page.value + direction

  if (next < 1 || next > totalPages.value) return

  page.value = next
  void loadProducts()
}

function openCreate() {
  editingId.value = null
  form.value = emptyProduct()
  activeLanguage.value = 'ru'

  imagePreview.value = ''
  selectedImageName.value = ''
  uploadSuccess.value = false

  formError.value = ''
  fieldErrors.value = {}
  modalOpen.value = true
}

async function openEdit(product: Product) {
  errorMessage.value = ''
  actionId.value = product.id

  try {
    const current = await adminRequest<Product>(
      `/products/${encodeURIComponent(product.id)}`
    )

    editingId.value = current.id

    form.value = {
      name: {
        ru: current.name.ru ?? '',
        kk: current.name.kk ?? '',
        en: current.name.en ?? '',
        zh: current.name.zh ?? ''
      },
      description: {
        ru: current.description.ru ?? '',
        kk: current.description.kk ?? '',
        en: current.description.en ?? '',
        zh: current.description.zh ?? ''
      },
      price: current.price,
      image_url: current.image_url,
      is_active: current.is_active,
      sort_order: current.sort_order,
      category_id: current.category_id ?? null
    }

    // Исправлено: меняем значение ref через .value.
    imagePreview.value =
      current.image_url === PLACEHOLDER
        ? ''
        : current.image_url || ''

    selectedImageName.value = ''
    uploadSuccess.value = false
    activeLanguage.value = 'ru'

    formError.value = ''
    fieldErrors.value = {}
    modalOpen.value = true
  } catch (error) {
    errorMessage.value =
      'Не удалось открыть товар: ' + getErrorMessage(error)
  } finally {
    actionId.value = null
  }
}

function closeModal() {
  if (saving.value || uploading.value) return

  const confirmed = window.confirm(
    'Закрыть форму?\n\n' +
    'Все несохранённые изменения будут потеряны.'
  )

  if (!confirmed) return

  modalOpen.value = false
  imagePreview.value = ''
  selectedImageName.value = ''
  formError.value = ''
}

async function handleImageUpload(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]

  if (!file) return

  formError.value = ''
  uploadSuccess.value = false

  const allowed = [
    'image/png',
    'image/jpeg',
    'image/webp'
  ]

  if (!allowed.includes(file.type)) {
    formError.value = 'Выберите PNG, JPG или WEBP.'
    input.value = ''
    return
  }

  if (file.size > 5 * 1024 * 1024) {
    formError.value = 'Максимальный размер файла — 5 МБ.'
    input.value = ''
    return
  }

  uploading.value = true

  try {
    const data = new FormData()
    data.append('file', file)

    const result = await apiFetch<{ image_url: string }>(
      '/uploads',
      {
        method: 'POST',
        body: data
      }
    )

    if (!result.image_url) {
      throw new Error('Сервер не вернул адрес изображения.')
    }

    form.value.image_url = result.image_url
    imagePreview.value = result.image_url
    selectedImageName.value = file.name
    uploadSuccess.value = true
  } catch (error) {
    formError.value =
      'Ошибка загрузки фото: ' + getErrorMessage(error)
  } finally {
    uploading.value = false
    input.value = ''
  }
}

function removeImage() {
  imagePreview.value = ''
  selectedImageName.value = ''
  uploadSuccess.value = false
  form.value.image_url = PLACEHOLDER
}

function validateForm(): boolean {
  formError.value = ''
  fieldErrors.value = {}

  const name = form.value.name.ru.trim()
  const description = form.value.description.ru.trim()
  const price = Number(form.value.price)
  const sortOrder = Number(form.value.sort_order)

  if (!name || name.length > 150) {
    activeLanguage.value = 'ru'
    formError.value =
      'Название на русском обязательно, максимум 150 символов.'
    return false
  }

  if (!description || description.length > 1000) {
    activeLanguage.value = 'ru'
    formError.value =
      'Описание на русском обязательно, максимум 1000 символов.'
    return false
  }

  if (!Number.isSafeInteger(price) || price < 0) {
    formError.value = 'Цена должна быть целым числом от 0.'
    return false
  }

  if (!Number.isSafeInteger(sortOrder)) {
    formError.value = 'Порядок сортировки должен быть целым числом.'
    return false
  }

  if (!form.value.image_url.trim()) {
    formError.value = 'Загрузите изображение.'
    return false
  }

  return true
}

async function saveProduct() {
  if (saving.value || uploading.value) return
  if (!validateForm()) return

  saving.value = true

  try {
    const payload: ProductPayload = {
      name: {
        ru: form.value.name.ru.trim(),
        kk: form.value.name.kk.trim(),
        en: form.value.name.en.trim(),
        zh: form.value.name.zh.trim()
      },
      description: {
        ru: form.value.description.ru.trim(),
        kk: form.value.description.kk.trim(),
        en: form.value.description.en.trim(),
        zh: form.value.description.zh.trim()
      },
      price: Number(form.value.price),
      image_url: form.value.image_url,
      is_active: form.value.is_active,
      sort_order: Number(form.value.sort_order),
      category_id: form.value.category_id ?? null
    }

    if (editingId.value !== null) {
      await apiFetch<Product>(
        `/products/${encodeURIComponent(editingId.value)}`,
        {
          method: 'PUT',
          headers: {
            'Content-Type': 'application/json'
          },
          body: JSON.stringify(payload)
        }
      )

      successMessage.value = 'Товар обновлён в PostgreSQL.'
    } else {
      await apiFetch<Product>('/products', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json'
        },
        body: JSON.stringify(payload)
      })

      successMessage.value = 'Товар добавлен в PostgreSQL.'
    }

    modalOpen.value = false
    imagePreview.value = ''
    selectedImageName.value = ''

    page.value = 1
    search.value = ''
    statusFilter.value = 'all'

    await loadProducts()
    await loadCounts()
  } catch (error) {
    formError.value =
      'Не удалось сохранить товар: ' + getErrorMessage(error)
  } finally {
    saving.value = false
  }
}

async function deleteProduct(product: Product) {
  if (!window.confirm(
    `Удалить «${product.name.ru}» из базы данных?`
  )) return

  actionId.value = product.id

  try {
    await adminRequest<void>(
      `/products/${encodeURIComponent(product.id)}`,
      { method: 'DELETE' }
    )

    successMessage.value = 'Товар удалён.'
    await loadProducts()
    await loadCounts()
  } catch (error) {
    errorMessage.value = getErrorMessage(error)
  } finally {
    actionId.value = null
  }
}

async function toggleStatus(product: Product) {
  actionId.value = product.id

  try {
    const current = await adminRequest<Product>(
      `/products/${encodeURIComponent(product.id)}`
    )

    const payload: ProductPayload = {
      name: current.name,
      description: current.description,
      price: current.price,
      image_url: current.image_url,
      is_active: !current.is_active,
      sort_order: current.sort_order,
      ...(current.category_id !== undefined
        ? { category_id: current.category_id }
        : {})
    }

    await apiFetch<Product>(
      `/products/${encodeURIComponent(product.id)}`,
      {
        method: 'PUT',
        headers: {
          'Content-Type': 'application/json'
        },
        body: JSON.stringify(payload)
      }
    )

    successMessage.value = payload.is_active
      ? 'Товар опубликован.'
      : 'Товар скрыт.'

    await loadProducts()
    await loadCounts()
  } catch (error) {
    errorMessage.value = getErrorMessage(error)
  } finally {
    actionId.value = null
  }
}

function formatPrice(price: number): string {
  return new Intl.NumberFormat('ru-RU').format(price) + ' ₸'
}

function onImageError(event: Event) {
  const image = event.target as HTMLImageElement
  image.style.display = 'none'
}
</script>

<template>
  <section class="admin-products">
    <div class="products-top-actions">
      <span class="products-hint">Управляйте ассортиментом, ценами и публикацией товаров</span>
      <div class="products-action-buttons">
        <button type="button" class="secondary-btn" :disabled="!products.length" @click="exportProductsCSV"><i class="bi bi-download"></i> Экспорт CSV</button>
        <button type="button" class="primary-btn" @click="openCreate"><i class="bi bi-plus-lg"></i> Добавить товар</button>
      </div>
    </div>
    <p v-if="productStatsLoading" class="products-hint">Обновляем показатели каталога...</p>
    <div class="product-stat-grid">
      <div class="product-stat"><strong>{{ allCount ?? '—' }}</strong><small>Всего товаров</small></div>
      <div class="product-stat"><strong>{{ activeCount ?? '—' }}</strong><small>Опубликованы</small></div>
      <div class="product-stat"><strong>{{ hiddenCount ?? '—' }}</strong><small>Скрыты</small></div>
    </div>
    <div class="product-tabs" role="group" aria-label="Фильтр товаров">
      <button type="button" :class="{ active: selectedTab === 'all' }" @click="chooseTab('all')">Все товары {{ allCount ?? '' }}</button>
      <button type="button" :class="{ active: selectedTab === 'active' }" @click="chooseTab('active')">Активные {{ activeCount ?? '' }}</button>
      <button type="button" :class="{ active: selectedTab === 'hidden' }" @click="chooseTab('hidden')">Скрытые {{ hiddenCount ?? '' }}</button>
    </div>
    <form class="filters" @submit.prevent="applyFilters">
      <div class="products-search"><i class="bi bi-search"></i><input v-model="search" type="search" placeholder="Поиск по названию..." aria-label="Поиск товаров" /></div>
      <select v-model="statusFilter" aria-label="Статус товара" @change="applyFilters"><option value="all">Все статусы</option><option value="active">Активные</option><option value="hidden">Скрытые</option></select>
      <select v-model="categoryFilter" aria-label="Категория товара" @change="applyFilters">
        <option value="">Все категории</option>
        <option value="none">Без категории</option>
        <option v-for="category in categories" :key="category.id" :value="category.id">
          {{ category.name.ru }}{{ category.is_active ? '' : ' (скрыта)' }}
        </option>
      </select>
      <button type="submit" class="secondary-btn">Найти</button>
    </form>
    <p v-if="categoriesError" class="error-message" role="alert">
      {{ categoriesError }} <button type="button" class="secondary-btn" @click="loadCategories">Повторить</button>
    </p>
    <p v-if="successMessage" class="success-message" role="status">{{ successMessage }}</p>
    <p v-if="errorMessage && !modalOpen" class="error-message" role="alert">{{ errorMessage }}</p>
    <div class="table-container">
      <table>
        <thead><tr><th><input type="checkbox" aria-label="Выделить страницу" :checked="products.length > 0 && products.every(p => checkedIds.includes(p.id))" @change="toggleVisibleChecked" /></th><th>Товар</th><th>Цена, ₸</th><th>Переводы</th><th>Статус</th><th>Действия</th></tr></thead>
        <tbody>
          <tr v-if="loading"><td colspan="6" class="empty">Загрузка товаров...</td></tr>
          <template v-else>
            <tr v-for="product in products" :key="product.id">
              <td><input type="checkbox" :checked="checkedIds.includes(product.id)" :aria-label="`Выбрать ${product.name.ru}`" @change="toggleChecked(product.id)" /></td>
              <td><div class="product-cell"><div class="product-image"><i class="bi bi-image"></i><img v-if="product.image_url && product.image_url !== PLACEHOLDER" :src="product.image_url" :alt="product.name.ru" @error="onImageError" /></div><div class="product-details"><strong>{{ product.name.ru }}</strong><small>{{ product.id.slice(0, 8) }} · RU / KZ / EN / 中文</small></div></div></td>
              <td class="price">{{ formatPrice(product.price) }}</td>
              <td><div class="translations"><span v-for="lang in languages" :key="lang.code" :class="{ complete: Boolean(product.name[lang.code] && product.description[lang.code]) }">{{ lang.code.toUpperCase() }}</span></div></td>
              <td><button type="button" class="status" :class="{ inactive: !product.is_active }" :disabled="actionId === product.id" @click="toggleStatus(product)">{{ product.is_active ? 'Активен' : 'Скрыт' }}</button></td>
              <td><div class="actions"><button type="button" title="Редактировать" :disabled="actionId !== null" @click="openEdit(product)"><i class="bi bi-pencil"></i></button><button type="button" class="delete-btn" title="Удалить" :disabled="actionId !== null" @click="deleteProduct(product)"><i class="bi bi-trash"></i></button></div></td>
            </tr>
            <tr v-if="!products.length"><td colspan="6" class="empty">Товары не найдены</td></tr>
          </template>
        </tbody>
      </table>
    </div>
    <div class="mobile-products">
      <p v-if="loading">Загрузка товаров...</p>
      <article v-for="product in products" :key="product.id" class="mobile-product-card">
        <div class="mobile-product-image"><img v-if="product.image_url && product.image_url !== PLACEHOLDER" :src="product.image_url" :alt="product.name.ru" @error="onImageError" /><i v-else class="bi bi-image"></i><span :class="{ inactive: !product.is_active }">{{ product.is_active ? 'Активен' : 'Скрыт' }}</span></div>
        <div class="mobile-product-details"><strong>{{ product.name.ru }}</strong><small>{{ product.id.slice(0, 8) }}</small><div class="mobile-product-price"><b>{{ formatPrice(product.price) }}</b></div><div class="mobile-product-foot"><span>RU / KZ / EN / 中文</span><div><button type="button" @click="openEdit(product)" aria-label="Редактировать"><i class="bi bi-pencil"></i></button><button type="button" @click="toggleStatus(product)" :disabled="actionId !== null" aria-label="Изменить статус"><i class="bi bi-eye"></i></button><button type="button" @click="deleteProduct(product)" :disabled="actionId !== null" aria-label="Удалить"><i class="bi bi-trash"></i></button></div></div></div>
      </article>
    </div>
    <div class="pagination"><span>{{ pageStart }}–{{ pageEnd }} из {{ total }} товаров</span><div class="pagination-actions"><button type="button" :disabled="page <= 1 || loading" @click="changePage(-1)">Назад</button><span>{{ page }} / {{ totalPages }}</span><button type="button" :disabled="page >= totalPages || loading" @click="changePage(1)">Далее</button></div></div>
    <div
      v-if="modalOpen"
      class="modal-backdrop"
      @click.self="closeModal"
    >
      <div
        class="editor-modal"
        role="dialog"
        aria-modal="true"
        aria-labelledby="editor-title"
      >
        <div class="modal-header">
          <h2 id="editor-title">
            {{ editingId ? 'Редактировать товар' : 'Добавить товар' }}
          </h2>

          <button
            type="button"
            class="close-btn"
            aria-label="Закрыть"
            @click="closeModal"
          >
            <i class="bi bi-x-lg"></i>
          </button>
        </div>

        <form novalidate @submit.prevent="saveProduct">
          <div class="language-tabs">
            <button
              v-for="lang in languages"
              :key="lang.code"
              type="button"
              :class="{ active: activeLanguage === lang.code }"
              @click="activeLanguage = lang.code"
            >
              {{ lang.label }}
            </button>
          </div>

          <div class="form-fields">
            <label>
              Название товара ({{ activeLanguage.toUpperCase() }})
              <input
                v-model="form.name[activeLanguage]"
                type="text"
                maxlength="150"
                placeholder="Введите название"
              />
            </label>

            <p
              v-if="fieldErrors[`name.${activeLanguage}`]"
              class="field-error"
            >
              {{
                fieldErrorText(
                  fieldErrors[`name.${activeLanguage}`] ?? ''
                )
              }}
            </p>

            <label>
              Описание ({{ activeLanguage.toUpperCase() }})
              <textarea
                v-model="form.description[activeLanguage]"
                maxlength="1000"
                rows="4"
                placeholder="Введите описание товара"
              ></textarea>
            </label>

            <p
              v-if="fieldErrors[`description.${activeLanguage}`]"
              class="field-error"
            >
              {{
                fieldErrorText(
                  fieldErrors[`description.${activeLanguage}`] ?? ''
                )
              }}
            </p>

            <div class="form-row">
              <label>
                Цена, ₸
                <input
                  v-model.number="form.price"
                  type="number"
                  min="0"
                  step="1"
                />
              </label>

              <label>
                Порядок сортировки
                <input
                  v-model.number="form.sort_order"
                  type="number"
                  step="1"
                />
              </label>
            </div>

            <label>
              Категория
              <select v-model="form.category_id" :disabled="categories === null">
                <option :value="null">Без категории</option>
                <option
                  v-if="form.category_id && !categories?.some(category => category.id === form.category_id)"
                  :value="form.category_id"
                  disabled
                >Текущая категория</option>
                <option v-for="category in categories" :key="category.id" :value="category.id">
                  {{ category.name.ru }}{{ category.is_active ? '' : ' (скрыта)' }}
                </option>
              </select>
            </label>
            <p v-if="fieldErrors.category_id" class="field-error">{{ fieldErrorText(fieldErrors.category_id) }}</p>
            <p v-if="categoriesError" class="field-error">
              {{ categoriesError }} <button type="button" class="secondary-btn" @click="loadCategories">Повторить</button>
            </p>

            <div class="upload-section">
              <strong>Фотография товара</strong>

              <label class="upload-area">
                <i class="bi bi-cloud-arrow-up"></i>

                <span>
                  {{
                    uploading
                      ? 'Загрузка фотографии...'
                      : 'Выбрать фотографию с компьютера'
                  }}
                </span>

                <small>PNG, JPG или WEBP — до 5 МБ</small>

                <input
                  type="file"
                  accept=".png,.jpg,.jpeg,.webp,image/png,image/jpeg,image/webp"
                  :disabled="uploading || saving"
                  @change="handleImageUpload"
                />
              </label>

              <div v-if="imagePreview" class="image-preview">
                <img
                  :src="imagePreview"
                  alt="Предпросмотр товара"
                />

                <div class="preview-info">
                  <span v-if="selectedImageName">
                    {{ selectedImageName }}
                  </span>

                  <span v-if="uploadSuccess" class="uploaded-status">
                    <i class="bi bi-check-circle"></i>
                    Фотография загружена на сервер
                  </span>

                  <button
                    type="button"
                    class="remove-image"
                    @click="removeImage"
                  >
                    <i class="bi bi-trash"></i>
                    Убрать фото
                  </button>
                </div>
              </div>

              <p class="image-hint">
                Фото загружается на Go-сервер после выбора файла.
                Адрес сохраняется вместе с товаром.
              </p>
            </div>

            <label class="checkbox-label">
              <input
                v-model="form.is_active"
                type="checkbox"
              />
              Показывать товар на сайте
            </label>

            <p v-if="formError" class="error-message" role="alert">
              {{ formError }}
            </p>
          </div>

          <div class="modal-actions">
            <button
              type="button"
              class="secondary-btn"
              @click="closeModal"
            >
              Отмена
            </button>

            <button
              type="button"
              class="primary-btn"
              :disabled="saving || uploading"
              @click="saveProduct"
            >
              <i class="bi bi-check-lg"></i>
              {{ saving ? 'Сохранение...' : 'Сохранить товар' }}
            </button>
          </div>
        </form>
      </div>
    </div>
  </section>
</template>

<style scoped>
.admin-products {
  width: 100%;
}

button, input, select, textarea {
  font: inherit;
}

button {
  cursor: pointer;
}

button:disabled {
  opacity: .5;
  cursor: not-allowed;
}

.toolbar, .filters, .pagination, .pagination-actions {
  display: flex;
  align-items: center;
  gap: 12px;
}

.toolbar, .pagination {
  justify-content: space-between;
}

.toolbar {
  margin-bottom: 16px;
}

.filters input, .filters select, .form-fields input:not([type="checkbox"]):not([type="file"]), .form-fields textarea, .form-fields select {
  box-sizing: border-box;
  width: 100%;
  padding: 12px;
  border: 1px solid #e4e1dc;
  border-radius: 8px;
  background: white;
}

.filters input {
  min-width: 200px;
}

.primary-btn, .secondary-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 9px;
  padding: 12px 17px;
  border-radius: 8px;
  font-size: 12px;
  font-weight: 600;
}

.primary-btn {
  border: 0;
  background: #bd603b;
  color: white;
}

.secondary-btn {
  border: 1px solid #e4e1dc;
  background: #f5f3ef;
  color: #292d29;
}

.info-note, .image-hint {
  padding: 12px;
  border-radius: 8px;
  background: #f1f7f2;
  color: #477453;
  font-size: 12px;
}

.info-note {
  margin-bottom: 16px;
}

.success-message, .error-message {
  padding: 12px;
  border-radius: 8px;
  font-size: 12px;
}

.success-message {
  background: #e8f6ed;
  color: #237b49;
}

.error-message, .field-error {
  background: #fff0ed;
  color: #b83e30;
}

.field-error {
  margin: -8px 0 0;
  font-size: 11px;
}

.table-container {
  overflow-x: auto;
  background: white;
  border: 1px solid #ebe8e2;
  border-radius: 12px;
}

table {
  width: 100%;
  min-width: 660px;
  border-collapse: collapse;
  text-align: left;
}

th, td {
  padding: 15px;
  border-bottom: 1px solid #efede9;
  font-size: 12px;
}

th {
  background: #faf9f7;
  color: #888;
  font-weight: 500;
}

.product-cell {
  display: flex;
  align-items: center;
  gap: 12px;
}

.product-image {
  position: relative;
  display: grid;
  place-items: center;
  width: 55px;
  height: 50px;
  flex-shrink: 0;
  overflow: hidden;
  border-radius: 8px;
  background: #eee;
  color: #aaa;
}

.product-image img {
  position: absolute;
  inset: 0;
  z-index: 1;
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.product-details strong, .product-details small {
  display: block;
}

.product-details small {
  margin-top: 6px;
  color: #999;
}

.price {
  font-weight: 700;
}

.translations {
  display: flex;
  gap: 5px;
  flex-wrap: wrap;
}

.translations span {
  padding: 5px;
  border-radius: 4px;
  background: #eee;
  color: #aaa;
  font-size: 10px;
}

.translations span.complete {
  background: #e4f4e9;
  color: #36885a;
}

.status {
  padding: 7px 11px;
  border: 0;
  border-radius: 20px;
  background: #e4f4e9;
  color: #36885a;
}

.status.inactive {
  background: #f0efec;
  color: #888;
}

.actions {
  display: flex;
  gap: 8px;
}

.actions button {
  padding: 9px;
  border: 1px solid #eee;
  border-radius: 7px;
  background: white;
}

.actions .delete-btn {
  color: #c44c42;
}

.empty {
  padding: 35px;
  text-align: center;
  color: #999;
}

.pagination {
  padding: 18px 0;
  color: #888;
  font-size: 12px;
}

.pagination-actions button {
  padding: 9px 13px;
  border: 1px solid #e5e2dc;
  border-radius: 7px;
  background: white;
}

.modal-backdrop {
  position: fixed;
  inset: 0;
  z-index: 1000;
  display: grid;
  place-items: center;
  padding: 16px;
  background: rgba(20, 25, 22, .55);
}

.editor-modal {
  width: 100%;
  max-width: 650px;
  max-height: 92vh;
  overflow-y: auto;
  border-radius: 14px;
  background: white;
  box-shadow: 0 20px 60px rgba(0, 0, 0, .18);
}

.modal-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 22px 25px;
  border-bottom: 1px solid #eee;
}

.modal-header h2 {
  margin: 0;
  font-size: 20px;
}

.close-btn {
  border: 0;
  background: transparent;
  font-size: 17px;
}

.language-tabs {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  padding: 20px 25px 0;
}

.language-tabs button {
  padding: 9px 13px;
  border: 1px solid #e5e5e5;
  border-radius: 7px;
  background: white;
}

.language-tabs button.active {
  background: #bd603b;
  color: white;
  border-color: #bd603b;
}

.form-fields {
  display: flex;
  flex-direction: column;
  gap: 17px;
  padding: 20px 25px;
}

.form-fields label:not(.upload-area) {
  display: flex;
  flex-direction: column;
  gap: 8px;
  font-size: 12px;
  font-weight: 600;
}

.form-row {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 15px;
}

.form-fields .checkbox-label {
  flex-direction: row !important;
  align-items: center;
}

.upload-section {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.upload-section strong {
  font-size: 12px;
}

.upload-area {
  position: relative;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 8px;
  min-height: 135px;
  border: 2px dashed #d9c0b5;
  border-radius: 10px;
  background: #fdf9f6;
  text-align: center;
  cursor: pointer;
}

.upload-area i {
  color: #bd603b;
  font-size: 28px;
}

.upload-area small, .upload-area span {
  font-size: 12px;
}

.upload-area input[type="file"] {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  opacity: 0;
  cursor: pointer;
}

.image-preview {
  display: flex;
  align-items: center;
  gap: 15px;
  padding: 12px;
  border: 1px solid #eee;
  border-radius: 9px;
}

.image-preview img {
  width: 110px;
  height: 90px;
  object-fit: contain;
}

.preview-info {
  display: flex;
  flex-direction: column;
  gap: 10px;
  min-width: 0;
  overflow-wrap: anywhere;
  font-size: 12px;
}

.uploaded-status {
  color: #237b49;
  font-weight: 600;
}

.remove-image {
  border: 0;
  background: transparent;
  color: #c44c42;
  text-align: left;
}

.modal-actions {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
  padding: 18px 25px;
  border-top: 1px solid #eee;
}

@media (max-width: 650px) {
  .toolbar, .filters {
    align-items: stretch;
    flex-direction: column;
  }
  .filters input {
    min-width: 0;
  }
  .form-row {
    grid-template-columns: 1fr;
  }
  .modal-header, .form-fields, .modal-actions {
    padding-left: 16px;
    padding-right: 16px;
  }
  .language-tabs {
    padding-left: 16px;
    padding-right: 16px;
  }
  .modal-actions {
    flex-direction: column;
  }
}

/* Dashboard-style catalog: preserves existing editor and API methods. */ .products-top-actions {
  display:flex;
  align-items:center;
  justify-content:space-between;
  gap:14px;
  margin-bottom:16px
}

.products-hint {
  color:#90918b;
  font-size:12px
}

.products-action-buttons {
  display:flex;
  gap:9px
}

.product-stat-grid {
  display:grid;
  grid-template-columns:repeat(3,minmax(0,1fr));
  gap:10px;
  margin:18px 0
}

.product-stat {
  padding:17px 15px;
  background:white;
  border:1px solid #ebe7e2;
  border-radius:9px;
  display:flex;
  flex-direction:column;
  gap:9px
}

.product-stat strong {
  font-size:25px
}

.product-stat small {
  color:#92928b;
  font-size:11px
}

.product-tabs {
  display:flex;
  gap:25px;
  border-bottom:1px solid #e6e2dc;
  overflow:auto;
  margin-bottom:14px
}

.product-tabs button {
  border:0;
  background:transparent;
  padding:12px 0;
  white-space:nowrap;
  color:#97958f;
  font-size:11px;
  border-bottom:2px solid transparent
}

.product-tabs button.active {
  border-bottom-color:#bd603b;
  color:#252924;
  font-weight:700
}

.products-search {
  display:flex;
  align-items:center;
  gap:9px;
  flex:1;
  background:#fff;
  border:1px solid #e7e4e0;
  border-radius:8px;
  padding-left:12px
}

.products-search input {
  min-width:0!important;
  border:0!important;
  background:transparent!important;
  flex:1;
  outline:0
}

.filters {
  display:flex;
  align-items:center;
  gap:10px;
  margin-bottom:17px
}

.filters select {
  min-width:140px
}

.table-container {
  border:1px solid #eae8e2
}

.table-container th {
  background:#f0efec;
  font-size:10px
}

.table-container td {
  font-size:11px
}

.product-image {
  width:72px;
  height:56px
}

.product-details strong {
  font-size:12px
}

.product-details small {
  font-size:10px
}

.mobile-products {
  display:none
}

.mobile-product-card {
  background:white;
  border:1px solid #eae6df;
  border-radius:10px;
  overflow:hidden
}

.mobile-product-image {
  position:relative;
  height:150px;
  background:#f0eee9;
  display:grid;
  place-items:center
}

.mobile-product-image img {
  position:absolute;
  inset:0;
  display:block;
  width:100%;
  height:100%;
  object-fit:cover
}

.mobile-product-image>span {
  position:absolute;
  left:12px;
  top:12px;
  background:#f7e8df;
  color:#bd603b;
  padding:6px 11px;
  border-radius:5px;
  font-size:10px
}

.mobile-product-image>span.inactive {
  background:#eee;
  color:#898989
}

.mobile-product-details {
  padding:12px
}

.mobile-product-details strong,.mobile-product-details small {
  display:block
}

.mobile-product-details strong {
  font-size:12px
}

.mobile-product-details small {
  font-size:10px;
  color:#999;
  margin:5px 0
}

.mobile-product-price {
  padding:9px 0;
  font-size:15px
}

.mobile-product-foot {
  display:flex;
  justify-content:space-between;
  align-items:center;
  border-top:1px solid #eee;
  padding-top:9px;
  color:#999;
  font-size:10px
}

.mobile-product-foot button {
  border:0;
  background:transparent;
  color:#7a6c61;
  padding:6px
}

.mobile-product-foot>div {
  display:flex
}

@media(max-width:800px) {
  .products-top-actions {
    flex-direction:column;
    align-items:flex-start
  }
  .table-container {
    display:none
  }
  .mobile-products {
    display:grid;
    grid-template-columns:repeat(2,minmax(0,1fr));
    gap:12px
  }
  .filters {
    flex-wrap:wrap
  }
  .products-search {
    flex:1 1 100%
  }
  .product-tabs {
    gap:18px
  }
  .product-stat {
    padding:12px
  }
  .product-stat strong {
    font-size:21px
  }
}

@media(max-width:440px) {
  .mobile-products {
    grid-template-columns:1fr
  }
  .products-action-buttons {
    width:100%
  }
  .products-action-buttons button {
    flex:1
  }
  .product-stat-grid {
    gap:7px
  }
  .product-stat small {
    font-size:10px
  }
}
@media (min-width:361px) and (max-width:440px) {
  .mobile-products {
    grid-template-columns: repeat(2,minmax(0,1fr));
  }
}
</style>
