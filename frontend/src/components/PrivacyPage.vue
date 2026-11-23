<script setup lang="ts">
import type { Language } from '../i18n/translations'
import { siteCopy } from '../i18n/siteCopy'
import { languagePath, languages } from '../i18n/siteRoutes'

defineProps<{ language: Language }>()
</script>

<template>
  <article class="privacy-page">
    <a :href="languagePath(language)">{{ siteCopy[language].back }}</a>
    <nav class="privacy-languages" aria-label="Language">
      <a v-for="code in languages" :key="code" :href="languagePath(code, true)"
        :lang="code" :aria-current="code === language ? 'page' : undefined">{{ code.toUpperCase() }}</a>
    </nav>
    <h1>{{ siteCopy[language].privacy }}</h1>
    <p class="privacy-draft">{{ siteCopy[language].draft }}</p>
    <p>{{ siteCopy[language].data }}</p>
    <p>{{ siteCopy[language].purpose }}</p>
    <p>{{ siteCopy[language].storage }}</p>
  </article>
</template>

<style scoped>
.privacy-page { max-width: 720px; margin: 0 auto; padding: 48px 20px 72px; line-height: 1.65; }
.privacy-page a { color: #3158d8; }
.privacy-page h1 { line-height: 1.2; }
.privacy-languages { display: flex; gap: 14px; margin-top: 14px; }
.privacy-draft { padding: 12px 16px; border-radius: 8px; background: #f7f1ea; }
</style>
