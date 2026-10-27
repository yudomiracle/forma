
<script setup lang="ts">
import { ref, watch, onUnmounted } from 'vue'

const props = defineProps<{
  open: boolean
}>()

const emit = defineEmits<{
  close: []
}>()

const name = ref('')
const phone = ref('')
const email = ref('')
const comment = ref('')
const consent = ref(false)
const message = ref('')

function closeModal() {
  emit('close')
}

function handleKeydown(event: KeyboardEvent) {
  if (event.key === 'Escape') closeModal()
}

watch(
  () => props.open,
  (isOpen) => {
    document.body.style.overflow = isOpen ? 'hidden' : ''

    if (isOpen) {
      message.value = ''
      window.addEventListener('keydown', handleKeydown)
    } else {
      window.removeEventListener('keydown', handleKeydown)
    }
  }
)

onUnmounted(() => {
  document.body.style.overflow = ''
  window.removeEventListener('keydown', handleKeydown)
})

function submitRequest() {
  message.value = ''

  if (!name.value.trim() || !phone.value.trim()) {
    message.value = 'Заполните имя и телефон.'
    return
  }

  if (!consent.value) {
    message.value = 'Необходимо согласие на обработку данных.'
    return
  }

  // Здесь позже подключим POST /api/orders.
  // Пока не отправляем и не показываем ложный успех.
  message.value = 'Форма заполнена. Подключение отправки на сервер — следующий шаг.'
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
        class="modal-card"
        role="dialog"
        aria-modal="true"
        aria-labelledby="request-title"
      >
        <button
          class="modal-close"
          type="button"
          aria-label="Закрыть"
          @click="closeModal"
        >
          <i class="bi bi-x-lg"></i>
        </button>

        <div class="modal-heading">
          <span class="modal-label">FORMA</span>
          <h2 id="request-title">Оставить заявку</h2>
          <p>
            Расскажите, какая мебель вам нужна.
            Мы свяжемся с вами для обсуждения деталей.
          </p>
        </div>

        <form class="request-form" @submit.prevent="submitRequest">
          <div class="field">
            <label for="request-name">Ваше имя *</label>
            <input
              id="request-name"
              v-model="name"
              type="text"
              autocomplete="name"
              placeholder="Введите имя"
              required
            />
          </div>

          <div class="field">
            <label for="request-phone">Телефон *</label>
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
            <label for="request-comment">Комментарий</label>
            <textarea
              id="request-comment"
              v-model="comment"
              rows="3"
              placeholder="Что вас интересует?"
            ></textarea>
          </div>

          <label class="consent">
            <input v-model="consent" type="checkbox" required />
            <span>
              Согласен на обработку персональных данных
            </span>
          </label>

          <p v-if="message" class="form-message" role="status">
            {{ message }}
          </p>

          <button class="submit-btn" type="submit">
            Отправить заявку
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
</style>
