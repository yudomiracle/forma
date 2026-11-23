<script setup lang="ts">
import { computed, ref, watch, onUnmounted, nextTick } from 'vue'
import { useTranslate } from '../i18n/useTranslate'
import { getFormError, getFormSuccess } from '../i18n/formErrors'

import { siteCopy } from '../i18n/siteCopy'
import { languagePath, localeNames } from '../i18n/siteRoutes'

const { tr, language } = useTranslate()
const copy = computed(() => siteCopy[language.value])

const props = defineProps<{
  open: boolean
  productName?: string
  productId?: string
  productPrice?: number
}>()

const emit = defineEmits<{
  close: []
}>()

const modalElement = ref<HTMLElement | null>(null)
let previousFocusedElement: HTMLElement | null = null

const name = ref('')
const phone = ref('')
const countryCode = ref('+7')
const quantity = ref<number | string>(1)
const website = ref('')
const success = ref('')
const fields = ['name', 'phone', 'email', 'quantity', 'comment', 'consent'] as const
type Field = typeof fields[number]
const errors = ref<Partial<Record<Field, string>>>({})
const dialingCodes = ['+7', '+86', '+1', '+44', '+49', '+90', '+971', '+998', '+996']
const fullPhone = computed(() => {
  const number = phone.value.trim()
  if (number.startsWith('+')) return number
  return number ? (countryCode.value === 'other' ? number : countryCode.value + number) : ''
})
const numberFormatter = computed(() => new Intl.NumberFormat(localeNames[language.value], {
  style: 'currency', currency: 'KZT', currencyDisplay: 'narrowSymbol', maximumFractionDigits: 0,
}))
const priceTotal = computed(() => {
  const count = Number(quantity.value)
  return props.productPrice !== undefined && Number.isInteger(count) && count >= 1 && count <= 999
    ? numberFormatter.value.format(props.productPrice * count)
    : ''
})

function fieldError(field: Field) {
  const code = errors.value[field]
  return code ? getFormError(language.value, code) : ''
}

function validateField(field: Field) {
  let code = ''
  switch (field) {
    case 'name':
      if (!name.value.trim()) code = 'required'
      else if ([...name.value.trim()].length < 2) code = 'too_short'
      else if ([...name.value.trim()].length > 50) code = 'too_long'
      break
    case 'phone': {
      const count = fullPhone.value.replace(/\D/g, '').length
      if (!phone.value.trim()) code = 'required'
      else if (!/^\+[0-9 ()-]+$/.test(fullPhone.value) || count < 10 || count > 15) code = 'invalid_format'
      break
    }
    case 'email':
      if (email.value.trim() && !/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email.value.trim())) code = 'invalid_format'
      break
    case 'quantity':
      if (props.productId && (!Number.isInteger(Number(quantity.value)) || Number(quantity.value) < 1 || Number(quantity.value) > 999)) code = 'out_of_range'
      break
    case 'comment':
      if ([...comment.value].length > 500) code = 'too_long'
      break
    case 'consent':
      if (!consent.value) code = 'consent_required'
      break
  }
  if (code) errors.value[field] = code
  else delete errors.value[field]
}
const email = ref('')
const comment = ref('')
const consent = ref(false)
const message = ref('')
const isSubmitting = ref(false)

function closeModal() {
  if (isSubmitting.value) return

  const hasDraft = Boolean(
    name.value.trim() || phone.value.trim() ||
    email.value.trim() || comment.value.trim() || Number(quantity.value) !== 1
  )

  if (hasDraft && !window.confirm(
    copy.value.discard
  )) return

  emit('close')
}

function handleModalKeydown(event: KeyboardEvent) {
  if (event.key === 'Escape') {
    event.preventDefault()
    closeModal()
    return
  }

  if (event.key !== 'Tab' || !modalElement.value) return

  const focusable = Array.from(
    modalElement.value.querySelectorAll<HTMLElement>(
      'button:not(:disabled), input:not(:disabled), textarea:not(:disabled), select:not(:disabled), a[href]'
    )
  ).filter(element => element.getClientRects().length > 0)

  if (!focusable.length) {
    event.preventDefault()
    return
  }

  const first = focusable[0]!
  const last = focusable[focusable.length - 1]!

  if (event.shiftKey && document.activeElement === first) {
    event.preventDefault()
    last.focus()
  } else if (
    !event.shiftKey &&
    document.activeElement === last
  ) {
    event.preventDefault()
    first.focus()
  }
}

watch(
  () => props.open,
  (isOpen) => {
    document.body.style.overflow = isOpen ? 'hidden' : ''

    if (isOpen) {
      message.value = ''
      success.value = ''
      errors.value = {}
      quantity.value = 1
      countryCode.value = language.value === 'zh' ? '+86' : language.value === 'en' ? 'other' : '+7'
      previousFocusedElement = document.activeElement as HTMLElement

      nextTick(() => {
        modalElement.value?.querySelector<HTMLElement>('input')?.focus()
      })
    } else {
      nextTick(() => {
        previousFocusedElement?.focus()
      })
    }
  },
  { immediate: true }
)

onUnmounted(() => {
  document.body.style.overflow = ''
})


async function submitRequest() {
  if (isSubmitting.value) return
  message.value = ''
  for (const field of fields) validateField(field)
  if (Object.keys(errors.value).length) {
    await nextTick()
    modalElement.value?.querySelector<HTMLElement>('[aria-invalid="true"]')?.focus()
    return
  }

  isSubmitting.value = true
  try {
    const response = await fetch('/api/orders', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        product_id: props.productId || null,
        name: name.value.trim(),
        phone: fullPhone.value.replace(/[ ()-]/g, ''),
        email: email.value.trim(),
        quantity: props.productId ? Number(quantity.value) : 1,
        comment: comment.value.trim(),
        lang: language.value,
        consent: consent.value,
        website: website.value,
      }),
    })

    if (response.status === 400) {
      const data = await response.json().catch(() => null)
      for (const [field, code] of Object.entries(data?.error?.fields ?? {})) {
        if (fields.includes(field as Field) && typeof code === 'string') errors.value[field as Field] = code
      }
      const code = data?.error?.fields?.product_id
      message.value = getFormError(language.value, typeof code === 'string' ? code : 'validation_error')
      return
    }
    if (response.status !== 201) {
      message.value = getFormError(language.value, response.status === 429 ? 'too_many_requests' : 'server_error')
      return
    }
    const data = await response.json()
    success.value = typeof data.number === 'number' ? getFormSuccess(language.value, data.number) : getFormError(language.value, 'success')
    name.value = phone.value = email.value = comment.value = website.value = ''
    consent.value = false
    quantity.value = 1
    emit('close')
  } catch {
    message.value = getFormError(language.value, 'network_error')
  } finally {
    isSubmitting.value = false
  }
}

</script>



<template>
  <p v-if="success && !open" class="request-success" role="status">{{ success }}</p>
  <Transition name="modal">
    <div
      v-if="open"
      class="modal-overlay"
      @click.self="closeModal"
    >
      <div
        ref="modalElement"
        class="modal-card"
        role="dialog"
        aria-modal="true"
        aria-labelledby="request-title"
        @keydown="handleModalKeydown"
      >
        <div class="modal-heading">
          <span class="modal-label">FORMA</span>

          <h2 id="request-title">
            {{ tr('Оставить заявку') }}
          </h2>

          <p>
            {{ tr('Расскажите, какая мебель вам нужна. Мы свяжемся с вами для обсуждения деталей.') }}
          </p>

          <p v-if="productName" class="selected-product">
            {{ tr('Выбранный товар') }}: {{ productName }}
          </p>
          <p v-if="productPrice !== undefined">{{ copy.unit }}: {{ numberFormatter.format(productPrice) }}</p>
        </div>

        <form class="request-form" novalidate @submit.prevent="submitRequest">
          <div class="field">
            <label for="request-name">
              {{ tr('Ваше имя') }} *
            </label>

            <input
              id="request-name"
              v-model="name"
              :aria-invalid="!!errors.name" aria-describedby="error-name" @blur="validateField('name')"
              type="text"
              autocomplete="name"
              :placeholder="tr('Введите имя')"
              required
            />
            <small v-if="errors.name" id="error-name" class="request-error">{{ fieldError('name') }}</small>
          </div>

          <div class="field">
            <label for="request-phone">
              {{ tr('Телефон') }} *
            </label>

            <div class="phone-fields">
              <select v-model="countryCode" :aria-label="copy.code" @change="errors.phone && validateField('phone')">
                <option v-for="code in dialingCodes" :key="code" :value="code">{{ code }}</option>
                <option value="other">{{ copy.other }}</option>
              </select>
              <input id="request-phone" v-model="phone" type="tel" autocomplete="tel"
                :placeholder="countryCode === 'other' ? '+44 7700 900000' : '777 123 45 67'"
                :aria-invalid="!!errors.phone" aria-describedby="error-phone" @blur="validateField('phone')" required />
            </div>
            <small v-if="errors.phone" id="error-phone" class="request-error">{{ fieldError('phone') }}</small>
          </div>

          <div class="field">
            <label for="request-email">Email</label>

            <input
              id="request-email"
              v-model="email"
              :aria-invalid="!!errors.email" aria-describedby="error-email" @blur="validateField('email')"
              type="email"
              autocomplete="email"
              placeholder="example@mail.com"
            />
            <small v-if="errors.email" id="error-email" class="request-error">{{ fieldError('email') }}</small>
          </div>
          <div v-if="productId" class="field">
            <label for="request-quantity">{{ copy.quantity }} *</label>
            <input id="request-quantity" v-model.number="quantity" type="number" min="1" max="999" step="1"
              :aria-invalid="!!errors.quantity" aria-describedby="error-quantity" @blur="validateField('quantity')" required />
            <small v-if="errors.quantity" id="error-quantity" class="request-error">{{ fieldError('quantity') }}</small>
            <strong v-if="priceTotal">{{ copy.total }}: {{ priceTotal }}</strong>
          </div>
          <div class="field">
            <label for="request-comment">
              {{ tr('Комментарий') }}
            </label>

            <textarea
              id="request-comment"
              v-model="comment"
              maxlength="500" :aria-invalid="!!errors.comment" aria-describedby="error-comment" @blur="validateField('comment')"
              rows="3"
              :placeholder="tr('Что вас интересует?')"
            ></textarea>
            <small v-if="errors.comment" id="error-comment" class="request-error">{{ fieldError('comment') }}</small>
          </div>
          <div class="request-trap" aria-hidden="true"><input v-model="website" autocomplete="off" tabindex="-1" name="website" /></div>

          <label class="consent" for="request-consent">
            <input
              id="request-consent"
              v-model="consent"
              :aria-invalid="!!errors.consent" aria-describedby="error-consent" @change="validateField('consent')"
              type="checkbox"
              required
            />

            <span>
              {{
                language === 'zh'
                  ? '我同意处理我的个人信息'
                  : tr('Согласен на обработку персональных данных')
              }}
            </span>
          </label>
          <small v-if="errors.consent" id="error-consent" class="request-error">{{ fieldError('consent') }}</small>
          <a :href="languagePath(language, true)" target="_blank" rel="noopener">{{ copy.privacy }}</a>

          <p v-if="message" class="form-message" role="status">
            {{ message }}
          </p>
            <button
              class="submit-btn"
              type="submit"
              :disabled="isSubmitting"
            >
              {{
                isSubmitting
                  ? tr('Отправка...')
                  : tr('Отправить заявку')
              }}
              <i class="bi bi-arrow-right"></i>
            </button>
        </form>
      </div>
    </div>
  </Transition>
</template>


<style scoped>
.phone-fields { display: grid; grid-template-columns: minmax(0, .36fr) minmax(0, 1fr); gap: 8px; }
.phone-fields select { min-width: 0; padding: 8px; border: 1px solid #ddd; border-radius: 8px; background: white; font: inherit; }
.request-error { color: #a2392d; }
.request-trap { position: absolute; left: -10000px; }
.request-success { position: fixed; z-index: 1002; bottom: 18px; left: 50%; transform: translateX(-50%); width: max-content; max-width: calc(100% - 30px); box-sizing: border-box; padding: 12px 18px; border-radius: 10px; background: #eaf6ed; color: #153e24; box-shadow: 0 3px 16px #0002; }

.modal-overlay {
  position: fixed;
  inset: 0;
  z-index: 5000;
  display: flex;
  justify-content: center;
  align-items: center;
  padding: 20px;
  background: rgba(12, 20, 40, 0.55);
  backdrop-filter: blur(6px);
  overflow-y: auto;
}

.modal-card {
  position: relative;
  width: 100%;
  max-width: 480px;
  max-height: calc(100dvh - 40px);
  overflow-y: auto;
  padding: 36px;
  box-sizing: border-box;
  border-radius: 22px;
  background: #ffffff;
  box-shadow: 0 24px 80px rgba(0, 0, 0, 0.18);
}

.modal-close {
  position: absolute;
  top: 18px;
  right: 18px;
  width: 36px;
  height: 36px;
  border: none;
  border-radius: 10px;
  background: #f3f4f6;
  color: #333;
  cursor: pointer;
}

.modal-heading {
  margin-bottom: 26px;
}

.modal-label {
  display: block;
  margin-bottom: 10px;
  color: #3158d8;
  font-size: 12px;
  font-weight: 800;
  letter-spacing: 2px;
}

.modal-heading h2 {
  margin: 0 0 10px;
  color: #191919;
  font-size: 29px;
  font-weight: 750;
}

.modal-heading p {
  margin: 0;
  color: #777;
  font-size: 14px;
  line-height: 1.6;
}

.request-form {
  display: flex;
  flex-direction: column;
  gap: 17px;
}

.field {
  display: flex;
  flex-direction: column;
  gap: 7px;
}

.field label {
  color: #333;
  font-size: 13px;
  font-weight: 600;
}

.field input,
.field textarea {
  width: 100%;
  padding: 13px 14px;
  box-sizing: border-box;
  border: 1px solid #e1e4eb;
  border-radius: 11px;
  outline: none;
  background: #fff;
  color: #191919;
  font: inherit;
  font-size: 14px;
  transition: border-color 0.2s ease;
}

.field input:focus,
.field textarea:focus {
  border-color: #3158d8;
}

.field textarea {
  resize: vertical;
}

.consent {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  color: #666;
  font-size: 12px;
  line-height: 1.5;
  cursor: pointer;
}

.consent input {
  margin-top: 3px;
  accent-color: #3158d8;
}

.form-message {
  margin: 0;
  color: #3158d8;
  font-size: 13px;
  line-height: 1.5;
}

.submit-btn {
  display: flex;
  justify-content: center;
  align-items: center;
  gap: 12px;
  width: 100%;
  min-height: 48px;
  border: none;
  border-radius: 11px;
  background: #3158d8;
  color: #fff;
  font-size: 14px;
  font-weight: 600;
  cursor: pointer;
  transition: background 0.25s ease, transform 0.25s ease;
}

.submit-btn:hover {
  background: #2447bb;
  transform: translateY(-2px);
}

/* Плавное появление */
.modal-enter-active,
.modal-leave-active {
  transition: opacity 0.3s ease;
}

.modal-enter-active .modal-card,
.modal-leave-active .modal-card {
  transition: transform 0.3s ease;
}

.modal-enter-from,
.modal-leave-to {
  opacity: 0;
}

.modal-enter-from .modal-card,
.modal-leave-to .modal-card {
  transform: translateY(25px) scale(0.97);
}

@media (max-width: 600px) {
  .modal-card {
    padding: 28px 20px;
    border-radius: 16px;
  }

  .modal-heading h2 {
    font-size: 25px;
  }
}

@media (prefers-reduced-motion: reduce) {
  .modal-enter-active,
  .modal-leave-active,
  .modal-enter-active .modal-card,
  .modal-leave-active .modal-card {
    transition: none;
  }
}

.selected-product {
  margin-top: 12px !important;
  padding: 10px 12px;
  border-radius: 10px;
  background: #edf2ff;
  color: #3158d8 !important;
  font-size: 13px;
  font-weight: 600;
}

</style>
