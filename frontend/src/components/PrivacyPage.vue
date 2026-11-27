<script setup lang="ts">
import type { Language } from '../i18n/translations'
import { siteCopy } from '../i18n/siteCopy'
import { languagePath, languages } from '../i18n/siteRoutes'

defineProps<{ language: Language }>()
const adminLabel = { ru: 'Вход в админку', kk: 'Әкімші панеліне кіру', en: 'Admin sign in', zh: '管理员登录' }
</script>

<template>
  <article class="privacy-page">
    <div class="privacy-links">
      <a :href="languagePath(language)">{{ siteCopy[language].back }}</a>
      <a class="privacy-admin" href="/admin">{{ adminLabel[language] }}</a>
    </div>
    <nav class="privacy-languages" aria-label="Language">
      <a v-for="code in languages" :key="code" :href="languagePath(code, true)"
        :lang="code" :aria-current="code === language ? 'page' : undefined">{{ code.toUpperCase() }}</a>
    </nav>
    <h1>{{ siteCopy[language].privacyTitle }}</h1>
    <p class="privacy-intro">{{ siteCopy[language].intro }}</p>
    <h2>{{ siteCopy[language].dataHeading }}</h2>
    <p>{{ siteCopy[language].data }}</p>
    <h2>{{ siteCopy[language].purposeHeading }}</h2>
    <p>{{ siteCopy[language].purpose }}</p>
    <h2>{{ siteCopy[language].storageHeading }}</h2>
    <p>{{ siteCopy[language].storage }}</p>
  </article>
</template>

<style scoped>
.privacy-page { max-width: 760px; margin: 0 auto; padding: 40px 24px 64px; color: #222723; line-height: 1.65; }
.privacy-page a { color: #3158d8; }
.privacy-links { display: flex; align-items: center; justify-content: space-between; gap: 12px; flex-wrap: wrap; }
.privacy-links .privacy-admin { padding: 6px 12px; border: 1px solid #cbd6f4; border-radius: 8px; text-decoration: none; }
.privacy-admin:hover { background: #eef3ff; }
.privacy-page h1 { margin: 28px 0 16px; font-size: clamp(1.8rem, 5vw, 2.7rem); line-height: 1.15; }
.privacy-languages { display: flex; gap: 14px; margin-top: 14px; }
.privacy-intro { padding: 14px 16px; border: 1px solid #ebe0d4; border-radius: 10px; background: #f7f1ea; }
.privacy-page h2 { font-size: 1.15rem; margin: 1.5em 0 .35em; }
@media (max-width: 480px) {
  .privacy-page { padding: 28px 16px 48px; }
}
</style>
