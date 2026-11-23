
<script setup lang="ts">
import { usePageContent } from '../siteContent'
const content = usePageContent()

import { inject, computed, type ComputedRef } from 'vue'
import { translations } from '../i18n/translations'

const t = inject<ComputedRef<typeof translations.ru>>('t')

const openRequest =
  inject<(productName?: string) => void>('openRequest')

interface Category {
  id: number
  image: string
}

const categories: Category[] = [
  { id: 1, image: '/images/executive.png' },
  { id: 2, image: '/images/workstations.png' },
  { id: 3, image: '/images/chairs.png' },
  { id: 4, image: '/images/meeting.png' },
  { id: 5, image: '/images/sofas.png' },
  { id: 6, image: '/images/storage.png' }
]

const translatedCategories = computed(() =>
  categories.map((category, index) => ({
    ...category,
    name: t?.value.categories.items[index] ?? ''
  }))
)

function requestCategory(categoryName: string) {
  openRequest?.(categoryName)
}
</script>

<template>
  <section id="products" class="categories">
    <h2>{{ content('categories', 'title', t?.categories.title) }}</h2>

    <div class="categories-grid">
      <button
        v-for="category in translatedCategories"
        :key="category.id"
        type="button"
        class="category-card"
        @click="requestCategory(category.name)"
      >
        <img :src="category.image" :alt="category.name" />

        <div class="category-info">
          <h3>{{ category.name }}</h3>
          <p>
            {{ content('categories', 'button', t?.categories.request) }}
            <i class="bi bi-arrow-right"></i>
          </p>
        </div>
      </button>
    </div>
  </section>
</template>

<style scoped>
.categories {
  padding: 60px 3%;
  background: white;
}

.categories h2 {
  font-size: 28px;
  margin-bottom: 30px;
  color: #191919;
}

.categories-grid {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 15px;
}

.category-card {
  display: block;
  width: 100%;
  padding: 0;
  border: none;
  background: transparent;
  text-align: left;
  font-family: inherit;
  cursor: pointer;

  position: relative;
  aspect-ratio: 3 / 2;
  border-radius: 12px;
  overflow: hidden;

  transition:
    transform 0.3s ease,
    box-shadow 0.3s ease;
}

.category-card img {
  display: block;
  width: 100%;
  height: 100%;
  object-fit: cover;
  transition: transform 0.3s ease;
}

.category-card:hover img {
  transform: scale(1.05);
}

.category-card::after {
  content: '';
  position: absolute;
  inset: 0;
  background: linear-gradient(
    transparent 40%,
    rgba(0, 0, 0, 0.65)
  );
}

.category-card:hover {
  transform: translateY(-6px);
  box-shadow: 0 10px 25px rgba(0, 0, 0, 0.12);
}

.category-card:focus-visible {
  outline: 3px solid #3158d8;
  outline-offset: 3px;
}

.category-info {
  position: absolute;
  bottom: 20px;
  left: 20px;
  z-index: 1;
  color: white;
}

.category-info h3 {
  font-size: 16px;
  margin: 0 0 8px;
}

.category-info p {
  font-size: 12px;
  margin: 0;
}

@media (max-width: 768px) {
  .categories-grid {
    grid-template-columns: 1fr;
  }

  .categories {
    padding: 40px 15px;
  }
}
</style>
