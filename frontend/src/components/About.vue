
<script setup lang="ts">
import { usePageContent, safeContentLink } from '../siteContent'
const content = usePageContent()

import { inject, computed, type ComputedRef } from 'vue'
import { translations } from '../i18n/translations'

const t = inject<ComputedRef<typeof translations.ru>>('t')

const stats = computed(() => [
  {
    value: '10+',
    label: content('about', 'stat1', t?.value.about.stats[0])
  },
  {
    value: '500+',
    label: content('about', 'stat2', t?.value.about.stats[1])
  },
  {
    value: '1000+',
    label: content('about', 'stat3', t?.value.about.stats[2])
  },
  {
    value: '20 000+',
    label: content('about', 'stat4', t?.value.about.stats[3])
  }
])
</script>

<template>
  <section id="about" class="about">
    <div class="about-image">
      <img
        :src="safeContentLink(content('about', 'image'), '/images/workstations.png')"
        :alt="content('about', 'alt', t?.about.imageAlt)"
      />
    </div>

    <div class="about-content">
      <h2>{{ content('about', 'title', t?.about.title) }}</h2>

      <p>{{ content('about', 'description', t?.about.description) }}</p>

      <div class="about-stats">
        <div
          v-for="stat in stats"
          :key="stat.value"
          class="stat"
        >
          <h3>{{ stat.value }}</h3>
          <span>{{ stat.label }}</span>
        </div>
      </div>
    </div>
  </section>
</template>

<style scoped>
.about {
  display: grid;
  grid-template-columns: 1fr 1fr;
  align-items: center;
  padding: 60px 3%;
  background: #ffffff;
  gap: 50px;
}

.about-image img {
  display: block;
  object-fit: cover;
  width: 100%;
  height: auto;
  border-radius: 10px;
}

.about-content h2 {
  font-size: 30px;
  line-height: 1.25;
  margin: 0 0 20px;
  color: #191919;
}

.about-content p {
  font-size: 15px;
  line-height: 1.7;
  margin: 0 0 30px;
  color: #777;
}

.about-stats {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 20px;
  max-width: 440px;
}

.stat h3 {
  font-size: 34px;
  color: #345bd6;
  margin: 0 0 5px;
}

.stat span {
  font-size: 13px;
  color: #777;
}

/* Планшеты */
@media (max-width: 1024px) {
  .about {
    grid-template-columns: 1fr;
    gap: 30px;
    padding: 60px 3%;
  }

  .about-image img {
    max-height: 450px;
  }

  .about-content h2 {
    font-size: 26px;
  }

  .about-stats {
    gap: 25px;
  }

  .stat h3 {
    font-size: 30px;
  }
}

/* Телефоны */
@media (max-width: 600px) {
  .about {
    padding: 45px 15px;
    gap: 25px;
  }

  .about-image img {
    max-height: 300px;
  }

  .about-content h2 {
    font-size: 25px;
    line-height: 1.3;
  }

  .about-content p {
    font-size: 14px;
  }

  .about-stats {
    gap: 20px 15px;
  }

  .stat h3 {
    font-size: 27px;
  }

  .stat span {
    font-size: 12px;
    line-height: 1.4;
  }
}
</style>
