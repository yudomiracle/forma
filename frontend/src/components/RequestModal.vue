<script setup lang="ts">
import { ref, watch, onUnmounted, nextTick } from 'vue'
import { useTranslate } from '../i18n/useTranslate'
import { getFormError, getFormSuccess } from '../i18n/formErrors'

const { tr, language } = useTranslate()

const props = defineProps<{
  open: boolean
  productName?: string
  productId?: string
}>()

const emit = defineEmits<{
  close: []
}>()

const modalElement = ref<HTMLElement | null>(null)
let previousFocusedElement: HTMLElement | null = null

const name = ref('')
const phone = ref('')
const email = ref('')
const comment = ref('')
const consent = ref(false)
const message = ref('')
const isSubmitting = ref(false)

function closeModal() {
  if (isSubmitting.value) return

  const hasDraft = Boolean(
    name.value.trim() || phone.value.trim() ||
    email.value.trim() || comment.value.trim()
  )

  if (hasDraft && !window.confirm(
    'Закрыть заявку? Несохранённые данные будут потеряны.'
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

  if (name.value.trim().length < 2 || name.value.trim().length > 50) {
    message.value = 'Имя должно содержать от 2 до 50 символов.'
    return
  }

  const phoneDigits = phone.value.replace(/\D/g, '')

  if (
    !phone.value.trim().startsWith('+') ||
    phoneDigits.length < 10 ||
    phoneDigits.length > 15
  ) {
    message.value = 'Введите телефон в международном формате.'
    return
  }

  if (!consent.value) {
    message.value = 'Необходимо согласие на обработку данных.'
    return
  }

  if (comment.value.length > 500) {
    message.value = 'Комментарий не должен превышать 500 символов.'
    return
  }

  isSubmitting.value = true

  try {
    const response = await fetch('/api/orders', {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json'
      },
      body: JSON.stringify({
        product_id: props.productId || null,
        name: name.value.trim(),
        phone: phone.value.trim(),
        email: email.value.trim(),
        quantity: 1,
        comment: comment.value.trim(),
        lang: language.value,
        consent: consent.value,
        website: ''
      })
    })


if (!response.ok) {
  if (response.status === 429) {
    message.value = getFormError(
      language.value,
      'too_many_requests'
    )
    return
  }

  if (response.status === 400) {
    const data = await response.json().catch(() => null)

    const fields = data?.error?.fields

    if (fields && typeof fields === 'object') {
      const firstCode = Object.values(fields).find(
        (value): value is string =>
          typeof value === 'string'
      )

      if (firstCode) {
        message.value = getFormError(
          language.value,
          firstCode
        )
        return
      }
    }

    message.value = getFormError(
      language.value,
      'validation_error'
    )
    return
  }

  message.value = getFormError(
    language.value,
    'server_error'
  )
  return
}


    if (response.status !== 201) {
      message.value = 'Неожиданный ответ сервера. Проверьте статус заявки.'
      return
    }

    const data: { number: number } = await response.json()

    if (typeof data.number !== 'number') {
      message.value = 'Ответ сервера получен, но номер заявки отсутствует.'
      return
    }

    message.value = getFormSuccess(language.value, data.number)

    name.value = ''
    phone.value = ''
    email.value = ''
    comment.value = ''
    consent.value = false

  } catch (error) {
    console.error('Order submission error:', error)
    message.value = getFormError(language.value, 'network_error')
  } finally {
    isSubmitting.value = false
  }
}

</script>



<template>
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
        </div>

        <form class="request-form" @submit.prevent="submitRequest">
          <div class="field">
            <label for="request-name">
              {{ tr('Ваше имя') }} *
            </label>

            <input
              id="request-name"
              v-model="name"
              type="text"
              autocomplete="name"
              :placeholder="tr('Введите имя')"
              required
            />
          </div>

          <div class="field">
            <label for="request-phone">
              {{ tr('Телефон') }} *
            </label>

            <input
              id="request-phone"
              v-model="phone"
              type="tel"
              autocomplete="tel"
              placeholder="+7 777 123 45 67"
              required
            />
          </div>

          <div class="field">
            <label for="request-email">Email</label>

            <input
              id="request-email"
              v-model="email"
              type="email"
              autocomplete="email"
              placeholder="example@mail.com"
            />
          </div>

          <div class="field">
            <label for="request-comment">
              {{ tr('Комментарий') }}
            </label>

            <textarea
              id="request-comment"
              v-model="comment"
              rows="3"
              :placeholder="tr('Что вас интересует?')"
            ></textarea>
          </div>

          <label class="consent" for="request-consent">
            <input
              id="request-consent"
              v-model="consent"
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