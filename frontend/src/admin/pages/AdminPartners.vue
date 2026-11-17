<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { AdminApiError } from '../api'
import {
  deletePartner, loadAdminPartners, logoSizeLimit, logoTypes, partnerWebsite,
  readLocalPartners, sortPartners, uploadPartnerLogo, writePartner,
  type Partner, type ServerPartner,
} from '../../partnerCatalog'

const partners = ref<ServerPartner[]>([])
const localPartners = ref<Partner[]>([])
const migrated = ref<string[]>([])
const pendingLocalPartners = computed(() => sortPartners(localPartners.value).filter(local =>
  !migrated.value.includes(local.id) && !partners.value.some(server =>
    server.name.toLowerCase() === local.name.toLowerCase() &&
    partnerWebsite(server.website_url ?? '') === partnerWebsite(local.website)
  )
))
const editor = ref<HTMLDialogElement | null>(null)
const editingId = ref<string>()
const sourceId = ref<string>()
const form = ref({ name: '', website: '', logo: '', order: '10', visible: true })
const selectedFile = ref<File>()
const uploadedLogo = ref('')
const loading = ref(true)
const busy = ref(false)
const formError = ref('')
const actionError = ref('')
const storageError = ref('')
const loadError = ref('')
const message = ref('')
let previewUrl = ''

async function refresh() {
  loading.value = true
  loadError.value = ''
  try {
    partners.value = await loadAdminPartners()
  } catch {
    loadError.value = 'Не удалось загрузить партнёров. Проверьте, работает ли новый API.'
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  try {
    localPartners.value = readLocalPartners()
  } catch {
    storageError.value = 'Не удалось прочитать старые карточки из браузера.'
  }
  void refresh()
})

function resetLogo() {
  if (previewUrl) URL.revokeObjectURL(previewUrl)
  previewUrl = ''
  selectedFile.value = undefined
  uploadedLogo.value = ''
}

onUnmounted(resetLogo)

function openEditor(partner?: ServerPartner, local?: Partner) {
  resetLogo()
  editingId.value = partner?.id
  sourceId.value = local?.id
  const lastOrder = partners.value.at(-1)?.sort_order ?? 0
  form.value = {
    name: partner?.name ?? local?.name ?? '',
    website: partner?.website_url ?? local?.website ?? '',
    logo: partner?.logo_url ?? local?.logo ?? '',
    order: String(partner?.sort_order ?? local?.order ?? Math.min(lastOrder + 10, 2147483647)),
    visible: partner?.is_active ?? local?.visible ?? true,
  }
  formError.value = ''
  actionError.value = ''
  message.value = ''
  editor.value?.showModal()
}

function closeEditor() {
  if (busy.value) return
  resetLogo()
  editor.value?.close()
}

function selectLogo(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  if (!file) return
  if (!logoTypes.includes(file.type) || file.size === 0 || file.size > logoSizeLimit) {
    formError.value = 'Выберите PNG, JPEG или WebP размером до 5 МБ.'
    return
  }
  resetLogo()
  selectedFile.value = file
  previewUrl = URL.createObjectURL(file)
  form.value.logo = previewUrl
  formError.value = ''
}

async function localLogoFile(data: string): Promise<Blob> {
  if (!data.startsWith('data:image/svg+xml;base64,')) return fetch(data).then(response => response.blob())

  const image = new Image()
  image.src = data
  await image.decode()
  const scale = Math.min(1, 1024 / Math.max(image.naturalWidth, image.naturalHeight))
  const canvas = document.createElement('canvas')
  canvas.width = Math.max(1, Math.round(image.naturalWidth * scale))
  canvas.height = Math.max(1, Math.round(image.naturalHeight * scale))
  const context = canvas.getContext('2d')
  if (!context) throw new Error('Canvas unavailable')
  context.drawImage(image, 0, 0, canvas.width, canvas.height)
  return new Promise((resolve, reject) => canvas.toBlob(blob => {
    if (blob) resolve(blob)
    else reject(new Error('Could not convert SVG'))
  }, 'image/png'))
}

function errorMessage(error: unknown, fallback: string) {
  if (!(error instanceof AdminApiError)) return fallback
  if (error.status === 404) return 'Запись или маршрут партнёров не найден на сервере.'
  if (error.status === 413) return 'Логотип превышает лимит сервера.'
  if (error.status === 415) return 'Сервер принимает PNG, JPEG и WebP.'
  if (error.fields.name) return 'Проверьте название компании.'
  if (error.fields.website_url) return 'Проверьте ссылку на сайт.'
  if (error.fields.logo_url) return 'Проверьте логотип компании.'
  return fallback
}

function applyServerPartner(partner: ServerPartner) {
  partners.value = [...partners.value.filter(item => item.id !== partner.id), partner]
    .sort((a, b) => a.sort_order - b.sort_order)
}

async function savePartner() {
  if (busy.value) return
  formError.value = ''
  const name = form.value.name.trim()
  const websiteInput = form.value.website.trim()
  const website = partnerWebsite(websiteInput)
  const order = Number(form.value.order)
  if (!name || [...name].length > 100) {
    formError.value = 'Введите название компании длиной до 100 символов.'
    return
  }
  if (websiteInput && (!website || website.length > 500)) {
    formError.value = 'Введите ссылку с https:// или http:// длиной до 500 символов.'
    return
  }
  if (!form.value.logo) {
    formError.value = 'Загрузите логотип компании.'
    return
  }
  if (!form.value.order || !Number.isInteger(order) || order < -2147483648 || order > 2147483647) {
    formError.value = 'Укажите целое число для порядка отображения.'
    return
  }

  busy.value = true
  try {
    if (!uploadedLogo.value) {
      const file = selectedFile.value ?? (form.value.logo.startsWith('data:') ? await localLogoFile(form.value.logo) : undefined)
      if (file) uploadedLogo.value = await uploadPartnerLogo(file)
    }
    const partner = await writePartner({
      name,
      website_url: website || null,
      logo_url: uploadedLogo.value || form.value.logo,
      sort_order: order,
      is_active: form.value.visible,
    }, editingId.value)
    applyServerPartner(partner)
    if (sourceId.value) migrated.value.push(sourceId.value)
    message.value = editingId.value ? 'Изменения сохранены.' : 'Партнёр добавлен на сервер.'
    resetLogo()
    editor.value?.close()
  } catch (error) {
    formError.value = errorMessage(error, 'Не удалось сохранить партнёра. Попробуйте снова.')
  } finally {
    busy.value = false
  }
}

async function toggleVisibility(partner: ServerPartner, event: Event) {
  const checkbox = event.target as HTMLInputElement
  if (busy.value) {
    checkbox.checked = partner.is_active
    return
  }
  busy.value = true
  message.value = ''
  actionError.value = ''
  try {
    const saved = await writePartner({
      name: partner.name,
      logo_url: partner.logo_url,
      website_url: partner.website_url,
      sort_order: partner.sort_order,
      is_active: checkbox.checked,
    }, partner.id)
    applyServerPartner(saved)
    message.value = saved.is_active ? 'Партнёр отображается на сайте.' : 'Партнёр скрыт с сайта.'
  } catch (error) {
    checkbox.checked = partner.is_active
    actionError.value = errorMessage(error, 'Не удалось изменить видимость партнёра.')
  } finally {
    busy.value = false
  }
}

async function removePartner(partner: ServerPartner) {
  if (busy.value || !window.confirm('Удалить партнёра «' + partner.name + '» с сервера?')) return
  busy.value = true
  message.value = ''
  actionError.value = ''
  try {
    await deletePartner(partner.id)
    partners.value = partners.value.filter(item => item.id !== partner.id)
    message.value = 'Партнёр удалён.'
  } catch (error) {
    actionError.value = errorMessage(error, 'Не удалось удалить партнёра.')
  } finally {
    busy.value = false
  }
}
</script>


<template>
  <section class="partners-page">
    <div class="partner-actions">
      <button class="button button-primary" type="button" :disabled="loading || busy || !!loadError" @click="openEditor()">
        <i class="bi bi-plus-lg" aria-hidden="true"></i>
        Добавить партнёра
      </button>
    </div>

    <p v-if="actionError || storageError" class="alert alert-error" role="alert">{{ actionError || storageError }}</p>
    <p v-if="message" class="alert alert-success" role="status">{{ message }}</p>

    <p v-if="loading" role="status">Загрузка партнёров…</p>
    <p v-else-if="loadError" class="alert alert-error" role="alert">
      {{ loadError }}
      <button type="button" class="button button-outline" @click="refresh">Повторить</button>
    </p>
    <div v-else-if="!partners.length" class="empty-state">На сервере пока нет партнёров.</div>
    <div v-else class="partner-grid">
      <article v-for="partner in partners" :key="partner.id" class="partner-card">
        <div class="partner-card-top">
          <div class="logo-frame">
            <img v-if="partner.logo_url" :src="partner.logo_url" alt="" />
            <i v-else class="bi bi-image" aria-hidden="true"></i>
          </div>
          <div class="company-details">
            <h3>{{ partner.name }}</h3>
            <a v-if="partnerWebsite(partner.website_url ?? '')" :href="partnerWebsite(partner.website_url ?? '')" target="_blank" rel="noopener noreferrer">
              {{ partner.website_url }}
            </a>
            <span v-else>Сайт не указан</span>
          </div>
        </div>
        <div class="partner-settings">
          <span>Порядок {{ partner.sort_order }}</span>
          <label class="checkbox">
            <input type="checkbox" :checked="partner.is_active" :disabled="busy" @change="toggleVisibility(partner, $event)" />
            Показывать на сайте
          </label>
        </div>
        <div class="card-footer">
          <button class="button button-outline" type="button" :disabled="busy" @click="openEditor(partner)">Редактировать</button>
          <button class="button delete-button" type="button" :disabled="busy" @click="removePartner(partner)">Удалить</button>
        </div>
      </article>
    </div>

    <details v-if="!loading && !loadError && pendingLocalPartners.length" class="migration">
      <summary>Перенести карточки из браузера ({{ pendingLocalPartners.length }})</summary>
      <ul>
        <li v-for="partner in pendingLocalPartners" :key="partner.id">
          <span>{{ partner.name }}</span>
          <button class="button button-outline" type="button" :disabled="busy" @click="openEditor(undefined, partner)">Перенести</button>
        </li>
      </ul>
    </details>

    <dialog ref="editor" class="edit-modal" aria-labelledby="partner-modal-title" @cancel.prevent="closeEditor">
      <div class="modal-head">
        <h2 id="partner-modal-title">{{ editingId ? 'Редактировать партнёра' : sourceId ? 'Перенести партнёра' : 'Новый партнёр' }}</h2>
        <button class="button button-outline" type="button" aria-label="Закрыть" :disabled="busy" @click="closeEditor">
          <i class="bi bi-x-lg" aria-hidden="true"></i>
        </button>
      </div>
      <form novalidate @submit.prevent="savePartner">
        <fieldset class="form-content" :disabled="busy">
          <label>
            Название компании
            <input v-model="form.name" name="company" maxlength="100" type="text" required />
          </label>
          <label>
            Ссылка на сайт (необязательно)
            <input v-model="form.website" type="url" placeholder="https://example.com" maxlength="500" />
          </label>
          <div class="logo-picker">
            <label>
              {{ form.logo ? 'Заменить логотип' : 'Загрузить логотип' }}
              <input type="file" :accept="logoTypes.join(',')" aria-describedby="partner-logo-hint" @change="selectLogo" />
            </label>
            <small id="partner-logo-hint">PNG, JPEG или WebP, до 5 МБ</small>
            <img v-if="form.logo" class="logo-preview" :src="form.logo" alt="Предпросмотр логотипа" />
          </div>
          <label>
            Порядок отображения
            <input :value="form.order" type="number" step="1" required @input="form.order = ($event.target as HTMLInputElement).value" />
            <small>Карточки с меньшим числом идут первыми.</small>
          </label>
          <label class="checkbox">
            <input v-model="form.visible" type="checkbox" />
            Показывать на сайте
          </label>
          <p v-if="formError" class="alert alert-error" role="alert">{{ formError }}</p>
        </fieldset>
        <div class="modal-actions">
          <button class="button button-outline" type="button" :disabled="busy" @click="closeEditor">Отмена</button>
          <button class="button button-primary" type="submit" :disabled="busy">{{ busy ? 'Сохранение…' : 'Сохранить' }}</button>
        </div>
      </form>
    </dialog>
  </section>
</template>

<style scoped>
.partners-page { width: 100%; color: #272b27; }
button, input { font: inherit; }
button { cursor: pointer; }
button:disabled { opacity: .45; cursor: not-allowed; }
.partner-actions { display: flex; justify-content: flex-end; margin: -72px 0 26px; min-height: 46px; }
.button { display: inline-flex; align-items: center; justify-content: center; gap: 9px; padding: 11px 15px; border-radius: 8px; font-size: 12px; font-weight: 600; border: 1px solid transparent; }
.button-primary { background: #bc603b; color: #fff; }
.button-primary:hover { background: #a85030; }
.button-outline { background: #fff; color: #333; border-color: #e7e3dd; }
.migration { margin: 18px 0; padding: 14px; border: 1px solid #e9e5df; border-radius: 8px; background: #fff; }
.migration summary { cursor: pointer; }
.migration ul { list-style: none; padding: 0; margin: 12px 0 0; }
.migration li { display: flex; align-items: center; justify-content: space-between; gap: 12px; padding: 6px 0; overflow-wrap: anywhere; }
.alert { padding: 12px; border-radius: 8px; font-size: 12px; }
.alert-error { background: #fff0eb; color: #ad4932; }
.alert-success { background: #e8f5ed; color: #2a8050; }
.partner-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(min(100%, 245px), 1fr)); gap: 12px; }
.partner-card { background: #fff; border: 1px solid #e9e5df; border-radius: 11px; padding: 16px; min-width: 0; }
.partner-card-top { display: flex; gap: 12px; align-items: center; margin-bottom: 16px; }
.logo-frame { display: grid; place-items: center; flex: 0 0 58px; height: 46px; background: #faf9f7; border: 1px solid #efede9; border-radius: 8px; color: #85817c; }
.logo-frame img { width: 48px; height: 36px; object-fit: contain; }
.company-details { min-width: 0; overflow-wrap: anywhere; }
.company-details h3 { margin: 0 0 5px; font-size: 13px; }
.company-details a, .company-details span { font-size: 11px; color: #6c6862; }
.company-details a:hover { color: #a85030; }
.partner-settings { display: flex; flex-wrap: wrap; align-items: center; gap: 8px 16px; font-size: 12px; }
.checkbox { display: flex; align-items: center; gap: 7px; cursor: pointer; }
.checkbox input { margin: 0; accent-color: #bc603b; }
.card-footer { display: flex; flex-wrap: wrap; gap: 8px; border-top: 1px solid #eeebe8; margin-top: 14px; padding-top: 12px; }
.delete-button { background: transparent; color: #ad4932; }
.delete-button:hover { background: #fff0eb; }
.empty-state { padding: 45px 18px; text-align: center; border: 1px dashed #dfdad2; background: #fff; border-radius: 12px; font-size: 13px; }
.edit-modal { color: inherit; background: #fff; border: 0; border-radius: 13px; width: min(510px, calc(100% - 30px)); max-height: 92dvh; padding: 0; overflow: auto; }
.edit-modal::backdrop { background: rgba(10, 15, 12, .6); }
.modal-head { display: flex; justify-content: space-between; align-items: center; gap: 12px; padding: 20px; border-bottom: 1px solid #eee; }
.modal-head h2 { font-size: 19px; margin: 0; }
.form-content { display: grid; gap: 14px; padding: 20px; border: 0; margin: 0; min-width: 0; }
.form-content label:not(.checkbox) { display: flex; flex-direction: column; gap: 7px; }
.form-content label { font-size: 12px; font-weight: 600; }
.form-content input:not([type="checkbox"]) { width: 100%; box-sizing: border-box; border-radius: 7px; border: 1px solid #e6e3de; padding: 10px; }
.form-content small { color: #6c6862; font-weight: 400; font-size: 11px; }
.form-content p { margin: 0; }
.logo-picker { display: grid; gap: 7px; }
.logo-preview { width: 132px; height: 68px; box-sizing: border-box; padding: 6px; object-fit: contain; background: #faf9f7; border: 1px solid #efede9; border-radius: 8px; }
.modal-actions { display: flex; justify-content: flex-end; gap: 9px; border-top: 1px solid #eee; padding: 16px 20px; }
@media (max-width: 680px) {
  .partner-actions { margin: 0 0 18px; justify-content: flex-start; }
}
</style>
