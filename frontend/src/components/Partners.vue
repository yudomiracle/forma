
<template>
  <section id="partners" class="partners">
    <div class="partners-container">
      <h2>{{ tr('Нам доверяют') }}</h2>

      <div class="partners-grid">
        <a
          v-for="partner in partners"
          :key="partner.id"
          :href="partner.url"
          target="_blank"
          rel="noopener noreferrer"
          class="partner-card"
        >
          {{ partner.name }}
        </a>
      </div>
    </div>
  </section>
</template>



<script setup lang="ts">
import { useTranslate } from '../i18n/useTranslate'

const { tr } = useTranslate()

interface Partner {
  id: number
  name: string
  url: string
}

const partners: Partner[] = [
  { id: 1, name: 'BI Group', url: 'https://bi.group/' },
  { id: 2, name: 'Smart Point', url: 'https://smartpoint.kz/' },
  { id: 3, name: 'KPMG', url: 'https://www.kpmg.com/kz/' },
  { id: 4, name: 'Astana Hub', url: 'https://astanahub.com' },
  { id: 5, name: 'Samruk-Kazyna', url: 'https://www.sk.kz/' },
  { id: 6, name: 'KazMunayGas', url: 'https://www.kmg.kz/' },
  { id: 7, name: 'AlatauCity Bank', url: 'https://alataucitybank.kz/ru' },
  { id: 8, name: 'Spaces', url: 'https://spaces.com.kz/en/' }
]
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
  transition: transform 0.3s ease, color 0.3s ease;
  text-decoration: none;
  cursor: pointer;
}

.partner-card:hover {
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
