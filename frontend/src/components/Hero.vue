<script setup lang="ts">
import { usePageContent, safeContentLink } from '../siteContent'
const content = usePageContent()

import { ref, inject } from 'vue'
import type { ComputedRef } from 'vue'
import { translations } from '../i18n/translations'

const t = inject<ComputedRef<typeof translations.ru>>('t')

const openRequest = inject<() => void>('openRequest')
const mouseX = ref(0)
const mouseY = ref(0)

function handleMouseMove(event: MouseEvent) {
  if (window.innerWidth <= 768) return

  const rect = event.currentTarget as HTMLElement
  const bounds = rect.getBoundingClientRect()

  const x = (event.clientX - bounds.left) / bounds.width - 0.5
  const y = (event.clientY - bounds.top) / bounds.height - 0.5

  mouseX.value = x * 20
  mouseY.value = y * 20
}

function resetMouse() {
  mouseX.value = 0
  mouseY.value = 0
}
</script>

<template>
  <section
    class="hero"
    @mousemove="handleMouseMove"
    @mouseleave="resetMouse">
    <div class="hero-content">

      <!-- Анимированные векторные линии -->
      <div
        class="hero-decor"
        aria-hidden="true"
        :style="{
        transform: `translate3d(${mouseX}px, ${mouseY}px, 0)`}">
        <svg
          class="hero-vectors"
          viewBox="0 0 700 700"
          preserveAspectRatio="xMidYMid slice"
        >
          <defs>
            <linearGradient id="hero-line-gradient" x1="0" y1="0" x2="1" y2="0">
              <stop offset="0%" stop-color="#3158d8" stop-opacity="0" />
              <stop offset="45%" stop-color="#3158d8" stop-opacity="0.7" />
              <stop offset="100%" stop-color="#3158d8" stop-opacity="0" />
            </linearGradient>
          </defs>

          <path
            class="vector-line vector-line-1"
            d="M -100 450 C 120 180, 340 650, 800 230"
          />

          <path
            class="vector-line vector-line-2"
            d="M -100 520 C 180 240, 420 720, 800 300"
          />

          <path
            class="vector-line vector-line-3"
            d="M -100 360 C 140 90, 420 540, 800 120"
          />

          <path
            class="vector-line vector-line-4"
            d="M -100 600 C 160 320, 460 790, 800 390"
          />
        </svg>
      </div>

      <!-- Основной текст -->

      <div class="hero-text">
        <span class="hero-label">
          {{ content('hero', 'label', t?.hero.label) }}
        </span>

        <h1 class="hero-title">
          {{ content('hero', 'title', t?.hero.title) }}
        </h1>

        <p class="hero-description">
          {{ content('hero', 'description', t?.hero.description) }}
        </p>

        <div class="hero-buttons">
          <a :href="safeContentLink(content('hero', 'link'), '#our-products')" class="primary-btn">
            {{ content('hero', 'button', t?.hero.products) }}
            <i class="bi bi-arrow-right"></i>
          </a>

          <button
            type="button"
            class="secondary-btn"
            @click="openRequest?.()"
          >
            {{ t?.hero.request }}
          </button>
        </div>
      </div>

    </div>

    <div class="hero-image">
      <img
        :src="safeContentLink(content('hero', 'image'), '/images/hero-image.png')"
        :alt="content('hero', 'alt', 'Современный офис с мебелью FORMA')"
      />
    </div>
  </section>
</template>

<style scoped>
.hero {
  display: grid;
  grid-template-columns: 50% 50%;
  width: 100%;
  min-height: 900px;
  background: #ffffff;
  box-sizing: border-box;
}

/* Левая часть */
.hero-content {
  position: relative;
  display: flex;
  align-items: center;
  min-width: 0;
  padding: 70px clamp(30px, 5vw, 100px);
  overflow: hidden;
  isolation: isolate;
}

/* Синие линии */
.hero-decor {
  position: absolute;
  inset: 0;
  z-index: -1;
  pointer-events: none;
  overflow: hidden;
  transition: transform 0.35s ease-out;
  will-change: transform;
}

.hero-vectors {
  width: 100%;
  height: 100%;
  opacity: 0.8;
}

.vector-line {
  fill: none;
  stroke: url(#hero-line-gradient);
  stroke-width: 2;
  stroke-linecap: round;
  stroke-dasharray: 650 850;
  opacity: 0;
  animation: vectorFlow 9s ease-in-out infinite;
}

.vector-line-1 {
  animation-delay: 0s;
}

.vector-line-2 {
  animation-delay: 1.5s;
  stroke-width: 1.5;
}

.vector-line-3 {
  animation-delay: 3s;
  stroke-width: 2.5;
}

.vector-line-4 {
  animation-delay: 4.5s;
  stroke-width: 1;
}

@keyframes vectorFlow {
  0% {
    stroke-dashoffset: 1500;
    opacity: 0;
  }

  25% {
    opacity: 0.65;
  }

  70% {
    opacity: 0.45;
  }

  100% {
    stroke-dashoffset: 0;
    opacity: 0;
  }
}

/* Текст поверх линий */
.hero-text {
  position: relative;
  z-index: 1;
  width: 100%;
  animation: heroAppear 0.9s ease-out both;
}

@keyframes heroAppear {
  from {
    opacity: 0;
    transform: translateY(25px);
  }

  to {
    opacity: 1;
    transform: translateY(0);
  }
}

.hero-label {
  display: block;
  margin-bottom: 12px;
  font-size: 15px;
  font-weight: 700;
  color: #3158d8;
  letter-spacing: 0.3px;
}

.hero-title {
  margin: 0 0 20px;
  font-size: clamp(34px, 4vw, 54px);
  font-weight: 700;
  line-height: 1.12;
  letter-spacing: -1.5px;
  color: #1d1d1d;
  white-space: pre-line;
}

.hero-description {
  max-width: 370px;
  margin: 0 0 30px;
  font-size: 15px;
  line-height: 1.65;
  color: #777777;
}

/* Кнопки */
.hero-buttons {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
}

.hero-buttons a,
.hero-buttons button {
  display: inline-flex;
  justify-content: center;
  align-items: center;
  gap: 10px;
  min-width: 150px;
  height: 47px;
  padding: 0 18px;
  box-sizing: border-box;
  border-radius: 11px;
  font-size: 14px;
  font-weight: 600;
  text-decoration: none;
  transition: background 0.25s ease, transform 0.25s ease;
}

.primary-btn {
  background: #3158d8;
  color: #ffffff;
  border: 1px solid #3158d8;
}

.primary-btn:hover {
  background: #2447bb;
  transform: translateY(-3px);
}

.secondary-btn {
  background: #ffffff;
  color: #333333;
  border: 1px solid #dddddd;
}

.secondary-btn:hover {
  background: #f5f5f5;
  transform: translateY(-3px);
}

/* Правая фотография */
.hero-image {
  min-width: 0;
  min-height: 665px;
  overflow: hidden;
}

.hero-image img {
  display: block;
  width: 100%;
  height: 100%;
  min-height: 665px;
  object-fit: cover;
  object-position: center;
}

/* Планшеты */
@media (max-width: 1024px) {
  .hero {
    min-height: 600px;
  }

  .hero-content {
    padding: 45px 7%;
  }

  .hero-title {
    font-size: clamp(30px, 3.7vw, 42px);
  }

  .hero-image,
  .hero-image img {
    min-height: 565px;
  }
}

/* Телефоны */
@media (max-width: 768px) {
  .hero {
    grid-template-columns: 1fr;
    min-height: 0;
  }

  .hero-content {
    padding: 55px 15px 52px;
  }

  .hero-label {
    margin-bottom: 14px;
    font-size: 11px;
  }

  .hero-title {
    margin-bottom: 16px;
    font-size: clamp(28px, 7vw, 36px);
    line-height: 1.1;
    letter-spacing: -0.7px;
  }

  .hero-description {
    max-width: 100%;
    margin-bottom: 28px;
    font-size: 13px;
    line-height: 1.5;
  }

  .hero-buttons {
    flex-direction: column;
    width: 100%;
    gap: 10px;
  }

  .hero-buttons a,
  .hero-buttons button {
    width: 100%;
    height: 42px;
    font-size: 12px;
  }

  .hero-image,
  .hero-image img {
    width: 100%;
    height: auto;
    min-height: 0;
  }

  .hero-vectors {
    opacity: 0.45;
  }
}

/* Уважение к настройкам уменьшения анимации */
@media (prefers-reduced-motion: reduce) {
  .vector-line,
  .hero-text {
    animation: none;
    opacity: 1;
  }
}

@media (max-width: 768px) {
  .hero-decor {
    transform: none !important;
  }
}

@media (prefers-reduced-motion: reduce) {
  .hero-decor {
    transform: none !important;
    transition: none;
  }
}

</style>
