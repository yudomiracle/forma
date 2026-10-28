
<script setup lang="ts">
import {
  ref,
  provide,
  computed,
  onMounted,
  onUnmounted
} from 'vue'

import { translations, type Language } from './i18n/translations'
import { useTranslate } from './i18n/useTranslate'

import Header from './components/Header.vue'
import Hero from './components/Hero.vue'
import Categories from './components/Categories.vue'
import About from './components/About.vue'
import Benefits from './components/Benefits.vue'
import Products from './components/Products.vue'
import Partners from './components/Partners.vue'
import Contacts from './components/Contacts.vue'
import Footer from './components/Footer.vue'
import RequestModal from './components/RequestModal.vue'

// Состояние приложения
const requestOpen = ref(false)
const selectedProduct = ref('')
const selectedProductId = ref('')
const productSearch = ref('')
const language = ref<Language>('ru')

// Ручные переводы
const t = computed(() => translations[language.value])

// Передаём состояние дочерним компонентам
provide('language', language)
provide('t', t)
provide('productSearch', productSearch)

// Автоматический перевод
const { tr } = useTranslate()

// Открытие формы заявки
function openRequest(productName = '', productId = '') {
  selectedProduct.value = productName
  selectedProductId.value = productId
  requestOpen.value = true
}

function closeRequest() {
  requestOpen.value = false
}

provide('openRequest', openRequest)

// Горячая клавиша "/" для поиска товаров
function handleGlobalKeydown(event: KeyboardEvent) {
  if (requestOpen.value) return

  const target = event.target as HTMLElement | null

  const isTyping =
    target?.matches('input, textarea, select') ||
    target?.isContentEditable

  if (event.key === '/' && !isTyping) {
    event.preventDefault()

    const searchInput = document.querySelector<HTMLInputElement>(
      '#site-product-search'
    )

    searchInput?.focus()
  }
}

onMounted(() => {
  window.addEventListener('keydown', handleGlobalKeydown)
})

onUnmounted(() => {
  window.removeEventListener('keydown', handleGlobalKeydown)
})
</script>

<template>
  <a href="#main-content" class="skip-link">
    {{ tr('Перейти к содержимому') }}
  </a>

  <Header />

  <main id="main-content" tabindex="-1">
    <Hero />
    <Categories />
    <About />
    <Benefits />
    <Products />
    <Partners />
    <Contacts />
  </main>

  <Footer />

  <RequestModal
    :open="requestOpen"
    :product-name="selectedProduct"
    :product-id="selectedProductId"
    @close="closeRequest"
  />
</template>

<style>
body {
  margin: 0;
  font-family: 'Inter', sans-serif;
}

#app {
  width: 100%;
  min-height: 100vh;
  margin: 0;
  padding: 0;
}

html {
  scroll-behavior: smooth;
  scroll-padding-top: 80px;
}
@media (prefers-reduced-motion: reduce) {
  html {
    scroll-behavior: auto;
  }
}

/* Видимый фокус при навигации клавиатурой */
:where(
  a,
  button,
  input,
  select,
  textarea,
  [tabindex]
):focus-visible {
  outline: 3px solid #3158d8;
  outline-offset: 3px;
}

/* Ссылки для пропуска навигации */
.skip-link {
  position: fixed;
  top: -100px;
  left: 16px;
  z-index: 10000;
  padding: 12px 20px;
  border-radius: 10px;
  background: #3158d8;
  color: white;
  text-decoration: none;
}

.skip-link:focus {
  top: 12px;
}

</style>