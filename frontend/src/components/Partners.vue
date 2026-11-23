
<template>
  <section id="partners" class="partners">
    <div class="partners-container">
      <h2>{{ content('partners', 'title', tr('Нам доверяют')) }}</h2>

      <p v-if="loading" class="partners-empty" role="status">{{ tr('Загрузка партнёров…') }}</p>
      <p v-else-if="loadError" class="partners-empty" role="alert">{{ tr('Не удалось загрузить партнёров.') }}</p>
      <div v-else-if="partners.length" class="partners-grid">
        <component
          :is="partner.website_url ? 'a' : 'div'"
          v-for="partner in partners"
          :key="partner.id"
          :href="partner.website_url || undefined"
          :target="partner.website_url ? '_blank' : undefined"
          :rel="partner.website_url ? 'noopener noreferrer' : undefined"
          class="partner-card"
        >
          <img :src="partner.logo_url" alt="" loading="lazy" />
          <span>{{ partner.name }}</span>
        </component>
      </div>
      <p v-else class="partners-empty">{{ tr('Список партнёров пока пуст') }}</p>
    </div>
  </section>
</template>



<script setup lang="ts">
import { usePageContent } from '../siteContent'
const content = usePageContent()

import { onMounted, onUnmounted, ref } from 'vue'
import { useTranslate } from '../i18n/useTranslate'
import { loadPublicPartners, partnerWebsite, type PublicPartner } from '../partnerCatalog'

const { tr } = useTranslate()

const partners = ref<PublicPartner[]>([])
const loading = ref(true)
const loadError = ref(false)
const controller = new AbortController()

onMounted(async () => {
  try {
    const list = await loadPublicPartners(controller.signal)
    partners.value = list.map(partner => ({
      ...partner,
      website_url: partnerWebsite(partner.website_url ?? '') || null,
    }))
  } catch {
    if (!controller.signal.aborted) loadError.value = true
  } finally {
    if (!controller.signal.aborted) loading.value = false
  }
})

onUnmounted(() => controller.abort())
</script>


<style scoped>
.partners {
  padding: 90px 3%;
  background: #fafaf9;
}

.partners-container {
  max-width: 1500px;
  margin: 0 auto;
}

.partners h2 {
  text-align: center;
  font-size: 38px;
  margin: 0 0 50px;
  color: #191919;
}

.partners-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 20px;
}

.partner-card {
  min-height: 90px;
  display: flex;
  flex-direction: column;
  gap: 8px;
  align-items: center;
  justify-content: center;
  padding: 15px;
  background: white;
  border: 1px solid #e8e8e8;
  border-radius: 14px;
  color: #999;
  font-size: 17px;
  font-weight: 600;
  text-align: center;
  overflow-wrap: anywhere;
  transition: transform 0.3s ease, color 0.3s ease;
  text-decoration: none;
}

.partner-card img {
  width: min(145px, 100%);
  height: 44px;
  object-fit: contain;
}

.partners-empty {
  margin: 0;
  text-align: center;
  color: #666;
}

a.partner-card:hover {
  transform: translateY(-4px);
  color: #3158d8;
  border-color:#3158d8
}

@media (max-width: 900px) {
  .partners-grid {
    grid-template-columns: repeat(2, 1fr);
  }
}

@media (max-width: 600px) {
  .partners {
    padding: 55px 15px;
  }

  .partners h2 {
    font-size: 28px;
  }

  .partners-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 12px;
  }

  .partner-card {
    font-size: 13px;
    min-height: 70px;
  }
}
</style>
