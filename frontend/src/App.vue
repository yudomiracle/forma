
<script setup lang="ts">
import {
  ref,
  provide,
  computed,
  onMounted,
  onUnmounted,
  watchEffect,
  watch
} from 'vue'

import { translations, type Language } from './i18n/translations'
import { useTranslate } from './i18n/useTranslate'
import { siteCopy } from './i18n/siteCopy'
import { isLanguage, languagePath, languages, localeNames, preferredLanguage } from './i18n/siteRoutes'
import { contentDraftKey, safeContentLink, type PageContent, type SiteContent } from './siteContent'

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
import PrivacyPage from './components/PrivacyPage.vue'

// Состояние приложения
const requestOpen = ref(false)
const selectedProduct = ref('')
const selectedProductId = ref('')
const selectedProductPrice = ref<number>()
const productSearch = ref('')
const previewLanguage = new URLSearchParams(window.location.search).get('forma-preview')
const isPreview = isLanguage(previewLanguage)
const routeParts = window.location.pathname.split('/').filter(Boolean)
const isPrivacy = routeParts.at(-1) === 'privacy'
const language = ref<Language>(isLanguage(routeParts[0]) ? routeParts[0] : preferredLanguage())
if (isPreview) language.value = previewLanguage
const siteContent = ref<SiteContent>({})
const pageContent = computed<PageContent>(() => {
  const russian = siteContent.value.ru ?? {}
  const translated = siteContent.value[language.value] ?? {}
  const result: PageContent = {}
  const sections = new Set([...Object.keys(russian), ...Object.keys(translated)] as (keyof PageContent)[])
  for (const section of sections) {
    const fields: Record<string, string> = {}
    for (const source of [russian[section], translated[section]]) {
      for (const [key, value] of Object.entries(source ?? {})) {
        if (typeof value === 'string' && value.trim()) fields[key] = value
      }
    }
    result[section] = fields
  }
  return result
})
provide('pageContent', pageContent)
const project = computed(() => pageContent.value.projects)
const projectImage = computed(() => safeContentLink(project.value?.image || ''))
const contentRequest = new AbortController()

function setHeadMeta(attribute: 'name' | 'property', key: string, value: string) {
  let element = document.head.querySelector<HTMLMetaElement>(`meta[${attribute}="${key}"]`)
  if (!element) {
    element = document.createElement('meta')
    element.setAttribute(attribute, key)
    document.head.append(element)
  }
  element.content = value
}

function syncLanguageUrl(replace: boolean) {
  const next = languagePath(language.value, isPrivacy)
  if (isPreview || window.location.pathname.replace(/\/$/, '') === next) return
  const url = next + window.location.search + window.location.hash
  if (replace) history.replaceState(history.state, '', url)
  else history.pushState(history.state, '', url)
}

function readLanguageUrl() {
  const value = window.location.pathname.split('/')[1]
  if (isLanguage(value)) language.value = value
}

watch(language, value => {
  if (isPreview) return
  try { localStorage.setItem('forma-language', value) } catch { /* URL still carries the language. */ }
  syncLanguageUrl(false)
})

watchEffect(() => {
  const currentLanguage = language.value
  const copy = siteCopy[currentLanguage]
  const title = isPrivacy ? copy.privacy + ' · FORMA' : pageContent.value.seo?.title || copy.title
  const description = isPrivacy ? copy.data : pageContent.value.seo?.description || translations[currentLanguage].hero.description
  const url = new URL(languagePath(currentLanguage, isPrivacy), window.location.origin).href
  document.documentElement.lang = currentLanguage === 'zh' ? 'zh-Hans' : currentLanguage
  document.title = title
  setHeadMeta('name', 'description', description)
  setHeadMeta('property', 'og:title', title)
  setHeadMeta('property', 'og:description', description)
  setHeadMeta('property', 'og:url', url)
  setHeadMeta('property', 'og:type', 'website')
  setHeadMeta('property', 'og:locale', localeNames[currentLanguage].replace('-', '_'))
  if (isPreview || isPrivacy) setHeadMeta('name', 'robots', 'noindex')

  document.head.querySelectorAll('link[rel="canonical"], link[hreflang]').forEach(link => link.remove())
  const canonical = document.createElement('link')
  canonical.rel = 'canonical'
  canonical.href = url
  document.head.append(canonical)
  for (const code of [...languages, 'x-default'] as const) {
    const link = document.createElement('link')
    link.rel = 'alternate'
    link.hreflang = code
    link.href = new URL(languagePath(code === 'x-default' ? 'ru' : code, isPrivacy), window.location.origin).href
    document.head.append(link)
  }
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
function openRequest(productName = '', productId = '', price?: number) {
  selectedProduct.value = productName
  selectedProductId.value = productId
  selectedProductPrice.value = price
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
  syncLanguageUrl(true)
  window.addEventListener('popstate', readLanguageUrl)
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
  window.removeEventListener('popstate', readLanguageUrl)
})
</script>

<template>
  <a href="#main-content" class="skip-link">
    {{ tr('Перейти к содержимому') }}
  </a>

  <a v-if="isPreview" href="/admin" style="display:block;padding:12px;background:#f4ebe3;color:#49281d">Черновик · Вернуться в админку</a>
  <Header v-if="!isPrivacy" />

  <main id="main-content" tabindex="-1">
    <PrivacyPage v-if="isPrivacy" :language="language" />
    <template v-else>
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
    </template>
  </main>

  <Footer v-if="!isPrivacy" />

  <RequestModal
    v-if="!isPrivacy"
    :open="requestOpen"
    :product-name="selectedProduct"
    :product-id="selectedProductId"
    :product-price="selectedProductPrice"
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
