<script setup lang="ts">
import { usePageContent } from '../siteContent'
const content = usePageContent()

import {
  ref,
  onMounted,
  onUnmounted,
  watch,
  inject,
  type Ref,
  type ComputedRef
} from 'vue'
import type { Language } from '../i18n/translations'
import { translations } from '../i18n/translations'

const language = inject<Ref<Language>>('language')
const t = inject<ComputedRef<typeof translations.ru>>('t')

const openRequest = inject<() => void>('openRequest')
const productSearch = inject<Ref<string>>('productSearch')
const search = productSearch ?? ref('')
const menuOpen = ref(false)
const headerVisible = ref(true)

let lastScrollY = 0
let pointerNearTop = false

function handleScroll() {
  const currentY = window.scrollY
  const difference = currentY - lastScrollY

  if (currentY <= 60) {
    headerVisible.value = true
  } else if (menuOpen.value || pointerNearTop) {
    headerVisible.value = true
  } else if (difference > 3) {
    headerVisible.value = false
  } else if (difference < -3) {
    headerVisible.value = true
  }

  lastScrollY = currentY
}

function submitSearch() {
  document.getElementById('our-products')?.scrollIntoView({
    behavior: 'smooth',
    block: 'start'
  })
}

function handleMouseMove(event: MouseEvent) {
  // Верхняя зона экрана раскрывает хедер
  if (event.clientY <= 25) {
    pointerNearTop = true
    headerVisible.value = true
  } else if (event.clientY > 120) {
    pointerNearTop = false
  }
}

function handleWindowLeave() {
  pointerNearTop = false
}

function closeMenu() {
  menuOpen.value = false
}

function toggleMenu() {
  menuOpen.value = !menuOpen.value
  headerVisible.value = true
}

function handleKeydown(event: KeyboardEvent) {
  if (event.key === 'Escape') {
    closeMenu()
  }
}

watch(menuOpen, (isOpen) => {
  if (isOpen) {
    headerVisible.value = true
  }
})

onMounted(() => {
  lastScrollY = window.scrollY

  window.addEventListener('scroll', handleScroll, { passive: true })
  window.addEventListener('mousemove', handleMouseMove, { passive: true })
  window.addEventListener('keydown', handleKeydown)
  document.addEventListener('mouseleave', handleWindowLeave)
})

onUnmounted(() => {
  window.removeEventListener('scroll', handleScroll)
  window.removeEventListener('mousemove', handleMouseMove)
  window.removeEventListener('keydown', handleKeydown)
  document.removeEventListener('mouseleave', handleWindowLeave)
})
</script>

<template>
  <div class="header-space" aria-hidden="true"></div>

  <div
    class="header-trigger"
    aria-hidden="true"
    @mouseenter="headerVisible = true"
  ></div>

  <header
    class="header"
    :class="{ 'header-hidden': !headerVisible && !menuOpen }"
  >
    <!-- Логотип -->
    <a href="#" class="logo" @click="closeMenu">
      <span class="logo-icon">
        <i class="bi bi-box"></i>
      </span>

      <span class="logo-text">
        forma<span class="logo-dot">.</span>
      </span>
    </a>

    <!-- Десктопная навигация -->
    <nav class="navigation">
      <a href="#about">{{ t?.nav.about }}</a>
      <a href="#our-products">{{ t?.nav.products }}</a>
      <a href="#partners">{{ t?.nav.partners }}</a>
      <a href="#contacts">{{ t?.nav.contacts }}</a>
    </nav>

    <!-- Поиск -->
<!-- Поиск -->
<form class="search-box" @submit.prevent="submitSearch">
  <i class="bi bi-search"></i>

  <input
    id="site-product-search"
    v-model="search"
    type="search"
    :placeholder="t?.nav.search"
    class="search"
    :aria-label="t?.nav.search"
  />

  <button
    type="submit"
    class="search-submit"
    aria-label="Найти товары"
  >
    <i class="bi bi-arrow-right"></i>
  </button>
</form>

    <!-- Правая часть -->
    <div class="header-right">
      <a :href="'tel:' + content('contacts', 'phone', '+7 727 000 00 00').replace(/[^+0-9]/g, '')" class="phone">
        <i class="bi bi-telephone"></i>
        {{ content('contacts', 'phone', '+7 727 000 00 00') }}
      </a>

      <select
        v-if="language"
        v-model="language"
        class="language"
        aria-label="Язык сайта"
      >
        <option value="ru">RU</option>
        <option value="kk">KZ</option>
        <option value="en">EN</option>
        <option value="zh">CN</option>
      </select>

      <button
        type="button"
        class="request-btn"
        @click="openRequest?.()"
      >
        {{ t?.nav.request }}
      </button>
    </div>

    <!-- Анимированный гамбургер -->
    <button
      class="menu-toggle"
      :class="{ active: menuOpen }"
      type="button"
      :aria-expanded="menuOpen"
      :aria-label="menuOpen ? 'Закрыть меню' : 'Открыть меню'"
      aria-controls="mobile-navigation"
      @click="toggleMenu"
    >
      <span></span>
      <span></span>
      <span></span>
    </button>

    <!-- Мобильная навигация -->
    <Transition name="mobile-slide">
      <nav
        v-if="menuOpen"
        id="mobile-navigation"
        class="mobile-menu"
      >
        <a href="#about" @click="closeMenu">О компании</a>
        <a href="#our-products" @click="closeMenu">Товары</a>
        <a href="#partners" @click="closeMenu">Партнёры</a>
        <a href="#contacts" @click="closeMenu">Контакты</a>

        <button
          type="button"
          class="mobile-request"
          @click="closeMenu(); openRequest?.()"
        >
          Оставить заявку
          <i class="bi bi-arrow-up-right"></i>
        </button>
      </nav>
    </Transition>
  </header>
</template>

<style scoped>
/* Место под фиксированный хедер */
.header-space {
  height: 70px;
}

/* Невидимая зона появления */
.header-trigger {
  position: fixed;
  top: 0;
  left: 0;
  width: 100%;
  height: 12px;
  z-index: 999;
}

/* Основной хедер */
.header {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  z-index: 1000;

  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 20px;

  min-height: 70px;
  padding: 10px 3.3%;
  box-sizing: border-box;

  background: rgba(255, 255, 255, 0.94);
  backdrop-filter: blur(16px);
  -webkit-backdrop-filter: blur(16px);

  border-bottom: 1px solid rgba(0, 0, 0, 0.05);
  box-shadow: 0 4px 24px rgba(0, 0, 0, 0.025);

  transform: translateY(0);
  transition:
    transform 0.45s cubic-bezier(0.22, 1, 0.36, 1),
    box-shadow 0.3s ease;
}

/* Скрытое состояние */
.header-hidden {
  transform: translateY(-110%);
  pointer-events: none;
}

/* Логотип */
.logo {
  display: inline-flex;
  align-items: center;
  gap: 12px;
  text-decoration: none;
  flex-shrink: 0;
}

.logo-icon {
  width: 42px;
  height: 42px;
  background: #3158d8;
  border-radius: 12px;

  display: flex;
  align-items: center;
  justify-content: center;

  color: white;
  font-size: 25px;
}

.logo-text {
  font-size: 30px;
  font-weight: 800;
  letter-spacing: -1px;
  color: #191919;
  line-height: 1;
}

.logo-dot {
  color: #3158d8;
}

/* Навигация */
.navigation {
  display: flex;
  gap: 32px;
}

.navigation a,
.phone {
  display: inline-flex;
  align-items: center;
  gap: 8px;

  color: #333;
  font-size: 17px;
  text-decoration: none;
  white-space: nowrap;
  padding: 12px 0;

  transition: color 0.25s ease;
}

.navigation a:hover,
.phone:hover {
  color: #3158d8;
}

/* Поиск */
.search-box {
  display: flex;
  align-items: center;
  gap: 10px;

  padding: 0 12px;
  border: 1px solid #e5e5e5;
  border-radius: 10px;
  transition: border-color 0.25s ease;
}

.search-submit {
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 5px;
  border: none;
  background: transparent;
  color: #3158d8;
  cursor: pointer;
}

.search-box:focus-within {
  border-color: #3158d8;
}

.search-box i {
  color: #888;
  font-size: 16px;
}

.search {
  width: 200px;
  height: 42px;
  border: none;
  outline: none;
  padding: 0;
  background: transparent;
}

/* Правая часть */
.header-right {
  display: flex;
  align-items: center;
  gap: 40px;
}

.language {
  padding: 12px;
  border: 1px solid #e5e5e5;
  border-radius: 12px;
  background: white;
  cursor: pointer;
}

.request-btn {
  padding: 13px 20px;
  background: #345bd6;
  color: white;
  text-decoration: none;
  white-space: nowrap;
  font-family: inherit;
  font-size: 14px;
  font-weight: 600;

  border: none;
  border-radius: 12px;
  outline: none;
  box-shadow: none;
  appearance: none;
  cursor: pointer;

  transition:
    background 0.25s ease,
    transform 0.25s ease;
}

.request-btn:focus:not(:focus-visible) {
  outline: none;
  box-shadow: none;
}

.request-btn:focus-visible {
  outline: 2px solid #3158d8;
  outline-offset: 3px;
}

.request-btn:hover {
  background: #2448bc;
  transform: translateY(-2px);
}

/* Гамбургер */
.menu-toggle {
  display: none;
  width: 42px;
  height: 42px;
  padding: 9px;

  border: none;
  background: transparent;
  cursor: pointer;
  flex-shrink: 0;
  position: relative;
  z-index: 2;
}

.menu-toggle span {
  display: block;
  width: 24px;
  height: 2px;
  margin: 5px auto;

  background: #191919;
  border-radius: 3px;

  transition:
    transform 0.35s ease,
    opacity 0.25s ease;
}

.menu-toggle.active span:nth-child(1) {
  transform: translateY(7px) rotate(45deg);
}

.menu-toggle.active span:nth-child(2) {
  opacity: 0;
  transform: scaleX(0);
}

.menu-toggle.active span:nth-child(3) {
  transform: translateY(-7px) rotate(-45deg);
}

/* Мобильное меню */
.mobile-menu {
  display: none;
}

/* Анимация появления меню */
.mobile-slide-enter-active,
.mobile-slide-leave-active {
  transition:
    opacity 0.3s ease,
    transform 0.35s ease;
}

.mobile-slide-enter-from,
.mobile-slide-leave-to {
  opacity: 0;
  transform: translateY(-18px);
}

/* Планшеты */
@media (max-width: 1100px) {
  .header-space {
    height: 64px;
  }

  .header {
  min-height: 64px;
  padding: 10px 20px;
  }

  .navigation,
  .search-box,
  .phone,
  .request-btn {
    display: none;
  }

  .header-right {
    margin-left: auto;
    gap: 12px;
  }

  .menu-toggle {
    display: block;
  }

  .mobile-menu {
    display: flex;
    flex-direction: column;

    position: absolute;
    top: 100%;
    left: 0;
    right: 0;

    padding: 12px 20px 20px;
    background: rgba(255, 255, 255, 0.98);

    box-shadow: 0 12px 24px rgba(0, 0, 0, 0.08);
    z-index: 100;
  }

  .mobile-menu a {
    padding: 14px 0;
    color: #191919;
    font-size: 15px;
    text-decoration: none;
    border-bottom: 1px solid #eeeeee;
  }

  .mobile-menu a:hover {
    color: #3158d8;
  }

  .mobile-menu .mobile-request {
    display: flex;
    justify-content: space-between;
    align-items: center;
    color: #3158d8;
    font-weight: 600;
    border-bottom: none;
  }
}

/* Телефоны */
@media (max-width: 600px) {
  .header {
    padding: 8px 15px;
  }

  .logo-icon {
    width: 36px;
    height: 36px;
    font-size: 21px;
    border-radius: 10px;
  }

  .logo-text {
    font-size: 25px;
  }

  .language {
    padding: 8px 10px;
    font-size: 12px;
  }

  .mobile-menu .mobile-request {
  display: flex;
  justify-content: space-between;
  align-items: center;
  width: 100%;
  padding: 14px 0;
  border: none;
  background: transparent;
  color: #3158d8;
  font: inherit;
  font-size: 15px;
  font-weight: 600;
  text-align: left;
  cursor: pointer;
}
}

/* Для пользователей с отключёнными анимациями */
@media (prefers-reduced-motion: reduce) {
  .header,
  .menu-toggle span,
  .mobile-slide-enter-active,
  .mobile-slide-leave-active {
    transition: none;
  }
}
</style>
