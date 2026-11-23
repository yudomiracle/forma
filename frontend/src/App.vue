
<script setup lang="ts">
import {
  ref,
  provide,
  computed,
  onMounted,
  onUnmounted,
  watchEffect
} from 'vue'

import { translations, type Language } from './i18n/translations'
import { useTranslate } from './i18n/useTranslate'
import { contentDraftKey, safeContentLink, type SiteContent } from './siteContent'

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
const previewLanguage = new URLSearchParams(window.location.search).get('forma-preview')
const isPreview = previewLanguage === 'ru' || previewLanguage === 'kk' || previewLanguage === 'en' || previewLanguage === 'zh'
const language = ref<Language>(isPreview ? previewLanguage : 'ru')
const siteContent = ref<SiteContent>({})
const pageContent = computed(() => ({ ...siteContent.value[language.value] }))
provide('pageContent', pageContent)
const project = computed(() => pageContent.value.projects)
const projectImage = computed(() => safeContentLink(project.value?.image || ''))
const contentRequest = new AbortController()

watchEffect(() => {
  document.title = pageContent.value.seo?.title || 'FORMA — Office Furniture'
  let meta = document.querySelector<HTMLMetaElement>('meta[name="description"]')
  if (!meta) {
    meta = document.createElement('meta')
    meta.name = 'description'
    document.head.append(meta)
  }
  meta.content = pageContent.value.seo?.description || translations[language.value].hero.description
})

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
  if (isPreview) {
    try { siteContent.value = JSON.parse(localStorage.getItem(contentDraftKey) || '{}') as SiteContent } catch { siteContent.value = {} }
    return
  }
  void fetch('/api/content', { signal: contentRequest.signal })
    .then(async response => { if (response.ok) siteContent.value = (await response.json()).content ?? {} })
    .catch(() => { /* Existing site copy is the fallback. */ })
})

onUnmounted(() => {
  contentRequest.abort()
  window.removeEventListener('keydown', handleGlobalKeydown)
})
</script>

<template>
  <a href="#main-content" class="skip-link">
    {{ tr('Перейти к содержимому') }}
  </a>

  <a v-if="isPreview" href="/admin" style="display:block;padding:12px;background:#f4ebe3;color:#49281d">Черновик · Вернуться в админку</a>
  <Header />

  <main id="main-content" tabindex="-1">
    <Hero />
    <Categories />
    <About />
    <Benefits />
    <Products />
    <section v-if="project?.title || project?.description" id="projects" class="site-projects">
      <h2>{{ project.title }}</h2>
      <p>{{ project.description }}</p>
      <img v-if="projectImage" :src="projectImage" :alt="project.alt || ''" loading="lazy" />
    </section>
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

<style scoped>
.site-projects { max-width: 1150px; margin: 0 auto; padding: 48px 20px; }
.site-projects img { width: 100%; max-height: 420px; object-fit: cover; border-radius: 12px; }
</style>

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