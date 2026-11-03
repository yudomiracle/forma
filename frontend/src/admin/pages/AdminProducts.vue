
<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'

type Language = 'ru' | 'kk' | 'en' | 'zh'

interface Product {
  id: number
  name: Record<Language, string>
  description: Record<Language, string>
  price: number
  category: string
  image: string
  active: boolean
}

const STORAGE_KEY = 'forma-admin-products-v2'

const categories = [
  'Столы',
  'Кресла',
  'Переговорные',
  'Мягкая мебель',
  'Системы хранения'
]

const languages: { code: Language; label: string }[] = [
  { code: 'ru', label: 'Русский' },
  { code: 'kk', label: 'Қазақша' },
  { code: 'en', label: 'English' },
  { code: 'zh', label: '中文' }
]

function emptyText(): Record<Language, string> {
  return {
    ru: '',
    kk: '',
    en: '',
    zh: ''
  }
}

function emptyProduct(): Product {
  return {
    id: 0,
    name: emptyText(),
    description: emptyText(),
    price: 0,
    category: 'Столы',
    image: '',
    active: true
  }
}

const products = ref<Product[]>([])
const search = ref('')
const categoryFilter = ref('Все категории')

const modalOpen = ref(false)
const editingId = ref<number | null>(null)
const activeLanguage = ref<Language>('ru')

const form = ref<Product>(emptyProduct())

const errorMessage = ref('')
const successMessage = ref('')
const imageLoading = ref(false)
const saving = ref(false)

onMounted(() => {
  loadProducts()
})

function loadProducts() {
  try {
    const saved = localStorage.getItem(STORAGE_KEY)

    if (!saved) {
      products.value = []
      return
    }

    const parsed: unknown = JSON.parse(saved)

    if (!Array.isArray(parsed)) {
      throw new Error('Неверный формат данных')
    }

    products.value = parsed as Product[]
  } catch (error) {
    console.error('Ошибка загрузки товаров:', error)

    errorMessage.value =
      'Не удалось загрузить сохранённые товары.'
  }
}

function persistProducts(items: Product[]): boolean {
  try {
    localStorage.setItem(
      STORAGE_KEY,
      JSON.stringify(items)
    )

    return true
  } catch (error) {
    console.error('Ошибка localStorage:', error)

    errorMessage.value =
      'Не удалось сохранить данные. Возможно, ' +
      'в браузере закончилось место. ' +
      'Попробуйте фотографию меньшего размера.'

    return false
  }
}

const filteredProducts = computed(() => {
  const query = search.value.trim().toLowerCase()

  return products.value.filter(product => {
    const categoryMatches =
      categoryFilter.value === 'Все категории' ||
      product.category === categoryFilter.value

    const searchMatches =
      !query ||
      Object.values(product.name).some(name =>
        name.toLowerCase().includes(query)
      ) ||
      product.category.toLowerCase().includes(query)

    return categoryMatches && searchMatches
  })
})

function openCreate() {
  editingId.value = null
  form.value = emptyProduct()

  errorMessage.value = ''
  successMessage.value = ''
  activeLanguage.value = 'ru'

  modalOpen.value = true
}

function openEdit(product: Product) {
  editingId.value = product.id

  form.value = {
  ...product,
  name: { ...product.name },
  description: { ...product.description }}

  errorMessage.value = ''
  successMessage.value = ''
  activeLanguage.value = 'ru'

  modalOpen.value = true
}

function closeModal() {
  if (saving.value || imageLoading.value) return

  modalOpen.value = false
  errorMessage.value = ''
}

async function handleImageUpload(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]

  if (!file) return

  errorMessage.value = ''

  const allowedTypes = [
    'image/png',
    'image/jpeg',
    'image/webp'
  ]

  if (!allowedTypes.includes(file.type)) {
    errorMessage.value =
      'Можно загружать только PNG, JPG или WEBP.'

    input.value = ''
    return
  }

  // Ограничение необходимо для временного
  // хранения фотографии в localStorage.
  if (file.size > 1.5 * 1024 * 1024) {
    errorMessage.value =
      'Фото слишком большое. Выберите файл до 1,5 МБ.'

    input.value = ''
    return
  }

  imageLoading.value = true

  try {
    const imageData = await readFileAsDataURL(file)

    form.value.image = imageData
  } catch (error) {
    console.error('Ошибка чтения фото:', error)

    errorMessage.value =
      'Не удалось прочитать фотографию.'
  } finally {
    imageLoading.value = false
    input.value = ''
  }
}

function readFileAsDataURL(file: File): Promise<string> {
  return new Promise((resolve, reject) => {
    const reader = new FileReader()

    reader.onload = () => {
      if (typeof reader.result === 'string') {
        resolve(reader.result)
      } else {
        reject(new Error('Некорректные данные файла'))
      }
    }

    reader.onerror = () => {
      reject(reader.error ?? new Error('Ошибка файла'))
    }

    reader.readAsDataURL(file)
  })
}

function removeImage() {
  form.value.image = ''
}

function saveProduct() {
  console.log('FORMA: нажата кнопка сохранения')

  if (saving.value || imageLoading.value) return

  errorMessage.value = ''
  successMessage.value = ''

  const russianName = form.value.name.ru.trim()
  const price = Number(form.value.price)

  if (!russianName) {
    errorMessage.value =
      'Введите название товара на русском языке.'

    activeLanguage.value = 'ru'
    return
  }

  if (!Number.isFinite(price) || price <= 0) {
    errorMessage.value =
      'Укажите цену товара больше нуля.'

    return
  }

  if (!form.value.category) {
    errorMessage.value =
      'Выберите категорию товара.'

    return
  }

  saving.value = true

  try {
    const productToSave: Product = {
    id: form.value.id,
    name: {
        ru: russianName,
        kk: form.value.name.kk,
        en: form.value.name.en,
        zh: form.value.name.zh
    },
    description: {
        ru: form.value.description.ru,
        kk: form.value.description.kk,
        en: form.value.description.en,
        zh: form.value.description.zh
    },
    price: price,
    category: form.value.category,
    image: form.value.image,
    active: form.value.active
    }

    const nextProducts = [...products.value]

    if (editingId.value !== null) {
      const index = nextProducts.findIndex(
        item => item.id === editingId.value
      )

      if (index === -1) {
        errorMessage.value =
          'Не удалось найти редактируемый товар.'
        return
      }

      nextProducts[index] = productToSave
    } else {
      const nextId =
        Math.max(0, ...nextProducts.map(item => item.id)) + 1

      productToSave.id = nextId
      nextProducts.push(productToSave)
    }

    // Сначала проверяем реальное сохранение.
    if (!persistProducts(nextProducts)) {
      return
    }

    // Только после успешной записи обновляем таблицу.
    products.value = nextProducts

    search.value = ''
    categoryFilter.value = 'Все категории'
    modalOpen.value = false

    successMessage.value =
      editingId.value === null
        ? 'Товар успешно добавлен!'
        : 'Товар успешно обновлён!'

    console.log('FORMA: товар сохранён', productToSave)
  } catch (error) {
    console.error('Ошибка сохранения товара:', error)

    errorMessage.value =
      'Произошла ошибка при сохранении товара.'
  } finally {
    saving.value = false
  }
}

function deleteProduct(product: Product) {
  if (!confirm(`Удалить товар «${product.name.ru}»?`)) {
    return
  }

  const nextProducts = products.value.filter(
    item => item.id !== product.id
  )

  if (persistProducts(nextProducts)) {
    products.value = nextProducts
    successMessage.value = 'Товар удалён.'
  }
}

function toggleStatus(product: Product) {
  const nextProducts = products.value.map(item =>
    item.id === product.id
      ? { ...item, active: !item.active }
      : item
  )

  if (persistProducts(nextProducts)) {
    products.value = nextProducts
  }
}

function formatPrice(value: number) {
  return new Intl.NumberFormat('ru-RU').format(value) + ' ₸'
}
</script>

<template>
  <section class="admin-products">
    <div class="toolbar">
      <div class="filters">
        <input
          v-model="search"
          type="search"
          class="search-input"
          placeholder="Поиск товаров..."
        />

        <select v-model="categoryFilter">
          <option>Все категории</option>

          <option
            v-for="category in categories"
            :key="category"
          >
            {{ category }}
          </option>
        </select>
      </div>

      <button
        type="button"
        class="primary-btn"
        @click="openCreate"
      >
        <i class="bi bi-plus-lg"></i>
        Добавить товар
      </button>
    </div>

    <div class="demo-note">
      Демоверсия: товары и фотографии сохраняются
      в браузере. К базе данных пока не подключено.
    </div>

    <p
      v-if="successMessage && !modalOpen"
      class="success-message"
      role="status"
    >
      <i class="bi bi-check-circle"></i>
      {{ successMessage }}
    </p>

    <p
      v-if="errorMessage && !modalOpen"
      class="error-message"
      role="alert"
    >
      {{ errorMessage }}
    </p>

    <div class="table-container">
      <table>
        <thead>
          <tr>
            <th>Товар</th>
            <th>Категория</th>
            <th>Цена</th>
            <th>Статус</th>
            <th>Действия</th>
          </tr>
        </thead>

        <tbody>
          <tr
            v-for="product in filteredProducts"
            :key="product.id"
          >
            <td>
              <div class="product-info">
                <div class="product-image">
                  <img
                    v-if="product.image"
                    :src="product.image"
                    :alt="product.name.ru"
                  />

                  <i
                    v-else
                    class="bi bi-image"
                  ></i>
                </div>

                <div>
                  <strong>{{ product.name.ru }}</strong>
                  <small>ID: {{ product.id }}</small>
                </div>
              </div>
            </td>

            <td>{{ product.category }}</td>

            <td class="price">
              {{ formatPrice(product.price) }}
            </td>

            <td>
              <button
                type="button"
                class="status"
                :class="{ inactive: !product.active }"
                @click="toggleStatus(product)"
              >
                {{ product.active ? 'Активен' : 'Скрыт' }}
              </button>
            </td>

            <td>
              <div class="actions">
                <button
                  type="button"
                  title="Редактировать"
                  @click="openEdit(product)"
                >
                  <i class="bi bi-pencil"></i>
                </button>

                <button
                  type="button"
                  class="delete-btn"
                  title="Удалить"
                  @click="deleteProduct(product)"
                >
                  <i class="bi bi-trash"></i>
                </button>
              </div>
            </td>
          </tr>

          <tr v-if="filteredProducts.length === 0">
            <td colspan="5" class="empty">
              Товары не найдены
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- Модальное окно -->
    <div
      v-if="modalOpen"
      class="modal-backdrop"
      @click.self="closeModal"
    >
      <div
        class="editor-modal"
        role="dialog"
        aria-modal="true"
        aria-labelledby="product-editor-title"
      >
        <div class="modal-header">
          <h2 id="product-editor-title">
            {{
              editingId === null
                ? 'Добавить товар'
                : 'Редактировать товар'
            }}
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

        <form
          novalidate
          @submit.prevent="saveProduct"
        >
          <div class="language-tabs">
            <button
              v-for="lang in languages"
              :key="lang.code"
              type="button"
              :class="{
                active: activeLanguage === lang.code
              }"
              @click="activeLanguage = lang.code"
            >
              {{ lang.label }}
            </button>
          </div>

          <div class="form-fields">
            <label>
              Название товара
              ({{ activeLanguage.toUpperCase() }})

              <input
                v-model="form.name[activeLanguage]"
                type="text"
                placeholder="Название товара"
              />
            </label>

            <label>
              Описание товара
              ({{ activeLanguage.toUpperCase() }})

              <textarea
                v-model="form.description[activeLanguage]"
                rows="3"
                placeholder="Описание товара"
              ></textarea>
            </label>

            <div class="form-row">
              <label>
                Цена, ₸

                <input
                  v-model.number="form.price"
                  type="number"
                  min="1"
                  placeholder="150000"
                />
              </label>

              <label>
                Категория

                <select v-model="form.category">
                  <option
                    v-for="category in categories"
                    :key="category"
                  >
                    {{ category }}
                  </option>
                </select>
              </label>
            </div>

            <!-- Загрузка фотографии -->
            <div class="upload-section">
              <span class="field-title">
                Фотография товара
              </span>

              <label class="upload-area">
                <i class="bi bi-cloud-arrow-up upload-icon"></i>

                <strong>Выбрать фотографию</strong>

                <span>
                  Нажмите, чтобы открыть файлы компьютера
                </span>

                <small>
                  PNG, JPG, WEBP — до 1,5 МБ
                </small>

                <input
                  type="file"
                  accept=".png,.jpg,.jpeg,.webp,image/png,image/jpeg,image/webp"
                  :disabled="imageLoading"
                  @change="handleImageUpload"
                />
              </label>

              <p v-if="imageLoading" class="uploading">
                Загрузка фотографии...
              </p>

              <div
                v-if="form.image"
                class="image-preview"
              >
                <img
                  :src="form.image"
                  alt="Предпросмотр фотографии товара"
                />

                <button
                  type="button"
                  class="remove-image"
                  @click="removeImage"
                >
                  <i class="bi bi-trash"></i>
                  Удалить фото
                </button>
              </div>
            </div>

            <label class="checkbox-label">
              <input
                v-model="form.active"
                type="checkbox"
              />

              Показывать товар
            </label>

            <p
              v-if="errorMessage"
              class="error-message"
              role="alert"
            >
              {{ errorMessage }}
            </p>
          </div>

          <div class="modal-actions">
            <button
              type="button"
              class="cancel-btn"
              @click="closeModal"
            >
              Отмена
            </button>

            <!-- Прямой вызов функции: не зависит от submit -->
            <button
              type="button"
              class="primary-btn"
              :disabled="saving || imageLoading"
              @click.stop="saveProduct"
            >
              <i class="bi bi-check-lg"></i>

              {{
                saving
                  ? 'Сохранение...'
                  : 'Сохранить товар'
              }}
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

button,
input,
select,
textarea {
  font: inherit;
}

button {
  cursor: pointer;
}

.toolbar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 15px;
  margin-bottom: 16px;
}

.filters {
  display: flex;
  gap: 12px;
}

.search-input,
.filters select {
  background: white;
  border: 1px solid #e6e3de;
  border-radius: 8px;
  padding: 12px;
}

.search-input {
  min-width: 220px;
}

.primary-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 9px;
  border: 0;
  background: #bd603b;
  color: white;
  border-radius: 8px;
  padding: 12px 18px;
  font-weight: 600;
}

.primary-btn:hover {
  background: #a74d2d;
}

.primary-btn:disabled {
  opacity: .55;
  cursor: not-allowed;
}

.demo-note {
  padding: 12px;
  margin-bottom: 16px;
  border-radius: 8px;
  background: #fff8e8;
  color: #94733d;
  font-size: 12px;
}

.success-message,
.error-message {
  padding: 12px;
  border-radius: 8px;
  font-size: 13px;
}

.success-message {
  background: #e7f6ec;
  color: #237b49;
}

.error-message {
  background: #fff0ed;
  color: #b83e30;
}

.table-container {
  background: white;
  border: 1px solid #e9e6e2;
  border-radius: 12px;
  overflow-x: auto;
}

table {
  width: 100%;
  min-width: 680px;
  border-collapse: collapse;
  text-align: left;
}

th,
td {
  padding: 16px;
  border-bottom: 1px solid #f1efec;
  font-size: 12px;
}

th {
  color: #888;
  background: #faf9f7;
}

.product-info {
  display: flex;
  align-items: center;
  gap: 12px;
}

.product-info strong {
  display: block;
}

.product-info small {
  display: block;
  margin-top: 5px;
  color: #999;
}

.product-image {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 56px;
  height: 50px;
  flex-shrink: 0;
  background: #f1f1ef;
  border-radius: 8px;
  overflow: hidden;
}

.product-image img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.price {
  font-weight: 700;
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
  text-align: center;
  padding: 35px;
  color: #999;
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
  background: transparent;
  border: 0;
}

.language-tabs {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
  padding: 20px 25px 0;
}

.language-tabs button {
  padding: 9px 13px;
  background: white;
  border: 1px solid #e5e5e5;
  border-radius: 7px;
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

.form-fields input:not([type="checkbox"]):not([type="file"]),
.form-fields select,
.form-fields textarea {
  width: 100%;
  box-sizing: border-box;
  padding: 12px;
  border: 1px solid #e5e5e5;
  border-radius: 8px;
}

.form-row {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 15px;
}

.upload-section {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.field-title {
  font-size: 12px;
  font-weight: 600;
}

.upload-area {
  position: relative;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 8px;
  min-height: 145px;
  padding: 20px;
  border: 2px dashed #d9c0b5;
  border-radius: 10px;
  background: #fdf9f6;
  text-align: center;
  cursor: pointer;
}

.upload-area:hover {
  border-color: #bd603b;
  background: #fff5ef;
}

.upload-icon {
  font-size: 30px;
  color: #bd603b;
}

.upload-area strong {
  font-size: 13px;
}

.upload-area span,
.upload-area small {
  color: #888;
  font-size: 11px;
}

.upload-area input[type="file"] {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  opacity: 0;
  cursor: pointer;
}

.uploading {
  font-size: 12px;
  color: #bd603b;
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
  height: 95px;
  object-fit: contain;
  background: #f6f5f2;
  border-radius: 7px;
}

.remove-image {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  border: 0;
  background: transparent;
  color: #c44c42;
  font-size: 12px;
}

.form-fields .checkbox-label {
  flex-direction: row !important;
  align-items: center;
}

.modal-actions {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
  padding: 18px 25px;
  border-top: 1px solid #eee;
}

.cancel-btn {
  padding: 12px 18px;
  border: 0;
  border-radius: 8px;
  background: #f1f0ed;
}

@media (max-width: 650px) {
  .toolbar,
  .filters {
    flex-direction: column;
    align-items: stretch;
  }

  .search-input {
    min-width: 0;
  }

  .form-row {
    grid-template-columns: 1fr;
  }

  .modal-header,
  .form-fields,
  .modal-actions {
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
</style>
