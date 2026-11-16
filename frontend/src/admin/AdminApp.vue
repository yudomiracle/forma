
<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import AdminProducts from './pages/AdminProducts.vue'
import AdminCategories from './pages/AdminCategories.vue'
import AdminOrders from './pages/AdminOrders.vue'
import { adminLogout, adminRequest } from './api'

type Section =
  | 'overview'
  | 'products'
  | 'categories'
  | 'orders'
  | 'partners'
  | 'content'

interface OrderSummary {
  telegram_sent: boolean
}

interface OrdersResponse {
  items: OrderSummary[]
  new_count: number
}

const emit = defineEmits<{
  logout: []
}>()

const activeSection = ref<Section>('overview')
const mobileMenuOpen = ref(false)
const newOrdersCount = ref<number | null>(null)
const topSearch = ref('')
const ordersSearch = ref('')
const searchVersion = ref(0)

const telegramStatus = ref<
  'unknown' | 'sent' | 'failed'
>('unknown')

const menuItems: {
  id: Section
  title: string
  icon: string
}[] = [
  { id: 'overview', title: 'Обзор', icon: 'bi-grid-1x2' },
  { id: 'products', title: 'Товары', icon: 'bi-box-seam' },
  { id: 'categories', title: 'Категории', icon: 'bi-tags' },
  { id: 'orders', title: 'Заявки', icon: 'bi-chat-square-text' },
  { id: 'partners', title: 'Партнёры', icon: 'bi-people' },
  { id: 'content', title: 'Контент сайта', icon: 'bi-file-text' }
]

const currentTitle = computed(() => {
  return menuItems.find(
    item => item.id === activeSection.value
  )?.title ?? 'Обзор'
})

const telegramDescription = computed(() => {
  if (telegramStatus.value === 'sent') {
    return 'Отправка уведомлений подтверждена'
  }

  if (telegramStatus.value === 'failed') {
    return 'Ошибка последней отправки'
  }

  return 'Подключение не проверено'
})

const telegramHeading = computed(() => {
  return telegramStatus.value === 'sent'
    ? 'Telegram: уведомления работают'
    : 'Telegram: статус неизвестен'
})

const stats = [
  {
    title: 'Товаров в каталоге',
    value: '48',
    icon: 'bi-box-seam'
  },
  {
    title: 'Выручка',
    value: '4,8 млн ₸',
    icon: 'bi-cash-stack'
  },
  {
    title: 'Конверсия',
    value: '8,4%',
    icon: 'bi-graph-up-arrow'
  }
]

const activities = [
  'Новая заявка от клиента',
  'Изменение статуса заявки',
  'Добавление товара',
  'Обновление каталога'
]

const chartValues = [
  18, 23, 20, 32, 28, 43,
  37, 51, 47, 62, 59, 72
]

const chartPoints = computed(() =>
  chartValues.map((value, index) => {
    const x = 30 + index * 53
    const y = 185 - value * 2
    return `${x},${y}`
  }).join(' ')
)

onMounted(() => {
  void loadOverview()
})

async function loadOverview() {
  try {
    const response = await adminRequest<OrdersResponse>(
      '/orders?page=1'
    )

    newOrdersCount.value = response.new_count

    if (response.items.some(order => order.telegram_sent)) {
      telegramStatus.value = 'sent'
    }
  } catch (error) {
    console.error('Ошибка получения заявок:', error)
  }
}

function navigate(section: Section) {
  activeSection.value = section
  mobileMenuOpen.value = false

  if (section === 'overview') {
    void loadOverview()
  }
}

function searchPanel() {
  const query = topSearch.value.trim()

  if (!query) return

  ordersSearch.value = query
  searchVersion.value += 1
  navigate('orders')
}

function handleNewCount(count: number) {
  newOrdersCount.value = count
}

function handleTelegramSent() {
  telegramStatus.value = 'sent'
}

async function logout() {
  const confirmed = window.confirm(
    'Вы действительно хотите выйти из FORMA Admin?'
  )

  if (!confirmed) return

  try {
    await adminLogout()
  } catch (error) {
    console.error('Ошибка выхода:', error)
  } finally {
    emit('logout')
  }
}
</script>

<template>
  <div class="admin-layout">
    <!-- БОКОВОЕ МЕНЮ -->
    <aside
      class="sidebar"
      :class="{ open: mobileMenuOpen }"
    >
      <!-- ФИРМЕННЫЙ ЛОГОТИП -->
      <div class="sidebar-brand">
        <div class="brand-icon" aria-hidden="true">
          <svg
            viewBox="0 0 32 32"
            width="26"
            height="26"
            fill="none"
            xmlns="http://www.w3.org/2000/svg"
          >
            <path
              d="M16 3.5 27 9.7v12.6L16 28.5 5 22.3V9.7L16 3.5Z"
              stroke="white"
              stroke-width="1.7"
              stroke-linejoin="round"
            />
            <path
              d="M5 9.7 16 16l11-6.3M16 16v12.5"
              stroke="white"
              stroke-width="1.7"
              stroke-linejoin="round"
            />
            <path
              d="M11 7 22 13.3"
              stroke="white"
              stroke-width="1.3"
              opacity=".65"
            />
          </svg>
        </div>

        <span class="brand-name">
          forma<span class="brand-dot">.</span>
        </span>
      </div>

      <div class="menu-heading">
        УПРАВЛЕНИЕ
      </div>

      <nav class="sidebar-nav" aria-label="Меню администратора">
        <button
          v-for="item in menuItems"
          :key="item.id"
          type="button"
          class="nav-item"
          :class="{ active: activeSection === item.id }"
          @click="navigate(item.id)"
        >
          <i :class="['bi', item.icon]"></i>
          <span>{{ item.title }}</span>

          <span
            v-if="item.id === 'orders' && newOrdersCount !== null && newOrdersCount > 0"
            class="orders-count"
          >
            {{ newOrdersCount }}
          </span>
        </button>
      </nav>

      <div class="sidebar-bottom">
        <!-- TELEGRAM -->
        <div class="telegram-card">
          <div class="telegram-title">
            <span
              class="telegram-dot"
              :class="{ connected: telegramStatus === 'sent' }"
            ></span>
            <strong>{{ telegramHeading }}</strong>
          </div>

          <small>{{ telegramDescription }}</small>

          <button
            type="button"
            class="telegram-link"
            @click="navigate('orders')"
          >
            Проверить заявки
            <i class="bi bi-arrow-right"></i>
          </button>
        </div>

        <div class="admin-profile">
          <div class="avatar">AK</div>
          <div>
            <strong>Администратор</strong>
            <small>FORMA Admin</small>
          </div>
        </div>

        <button
          type="button"
          class="logout-btn"
          @click="logout"
        >
          <i class="bi bi-box-arrow-right"></i>
          Выйти из аккаунта
        </button>
      </div>
    </aside>

    <!-- ЗАТЕМНЕНИЕ ДЛЯ ТЕЛЕФОНА -->
    <div
      v-if="mobileMenuOpen"
      class="mobile-overlay"
      @click="mobileMenuOpen = false"
    ></div>

    <div class="main-area">
      <!-- ВЕРХНЯЯ ПАНЕЛЬ -->
      <header class="topbar">
        <div class="topbar-left">
          <button
            type="button"
            class="menu-toggle"
            aria-label="Открыть меню"
            @click="mobileMenuOpen = !mobileMenuOpen"
          >
            <i class="bi bi-list"></i>
          </button>

          <div class="mobile-brand">
            <span class="mobile-brand-icon">
              <i class="bi bi-box-seam"></i>
            </span>
            <strong>forma.</strong>
          </div>

          <div class="breadcrumbs">
            <span>Панель управления</span>
            <strong>{{ currentTitle }}</strong>
          </div>
        </div>

        <div class="topbar-right">
          <!-- ПОИСК -->
          <form
            class="top-search"
            @submit.prevent="searchPanel"
          >
            <button
              type="submit"
              aria-label="Искать заявки"
            >
              <i class="bi bi-search"></i>
            </button>

            <input
              v-model="topSearch"
              type="search"
              placeholder="Поиск по заявкам..."
              aria-label="Поиск по заявкам"
            />
          </form>

          <button
            type="button"
            class="notification-button"
            title="Открыть заявки"
            aria-label="Открыть заявки"
            @click="navigate('orders')"
          >
            <i class="bi bi-bell"></i>
            <span
              v-if="newOrdersCount !== null && newOrdersCount > 0"
              class="notification-dot"
            ></span>
          </button>

          <div class="top-avatar">AK</div>
        </div>
      </header>

      <!-- СОДЕРЖИМОЕ -->
      <main class="dashboard">
        <div class="page-heading">
          <div>
            <h1>{{ currentTitle }}</h1>

            <p v-if="activeSection === 'overview'">
              Общая информация о работе FORMA
            </p>

            <p v-else-if="activeSection === 'products'">
              Управляйте ассортиментом, ценами и публикацией товаров
            </p>

            <p v-else-if="activeSection === 'orders'">
              Обращения клиентов и коммерческие предложения
            </p>

            <p v-else-if="activeSection === 'partners'">
              Управление партнёрами компании
            </p>

            <p v-else>
              Редактирование информации на сайте
            </p>
          </div>

          <button
            v-if="activeSection === 'overview'"
            type="button"
            class="primary-btn"
            @click="navigate('products')"
          >
            <i class="bi bi-plus-lg"></i>
            Добавить товар
          </button>
        </div>

        <!-- ОБЗОР -->
        <template v-if="activeSection === 'overview'">
          <p class="demo-note">
            На главной странице показатели товаров, выручки,
            конверсии и график пока демонстрационные.
            Счётчик новых заявок поступает из API.
          </p>

          <div class="stats-grid">
            <div class="stat-card">
              <div class="stat-top">
                <span>Новые заявки</span>
                <i class="bi bi-envelope"></i>
              </div>

              <div class="stat-value">
                {{ newOrdersCount === null ? '—' : newOrdersCount }}
              </div>

              <small>Данные из PostgreSQL</small>
            </div>

            <div
              v-for="stat in stats"
              :key="stat.title"
              class="stat-card"
            >
              <div class="stat-top">
                <span>{{ stat.title }}</span>
                <i :class="['bi', stat.icon]"></i>
              </div>

              <div class="stat-value">{{ stat.value }}</div>
              <small class="demo-label">Демонстрация</small>
            </div>
          </div>

          <div class="analytics-grid">
            <section class="panel chart-panel">
              <div class="panel-heading">
                <h2>Динамика заявок</h2>
                <span>Демо-график</span>
              </div>

              <svg
                viewBox="0 0 650 220"
                preserveAspectRatio="none"
                class="chart"
                role="img"
                aria-label="Демонстрационный график заявок"
              >
                <line
                  v-for="y in [45, 90, 135, 180]"
                  :key="y"
                  x1="25"
                  :y1="y"
                  x2="635"
                  :y2="y"
                  stroke="#eceae5"
                  stroke-dasharray="4 5"
                />

                <polyline
                  :points="chartPoints"
                  fill="none"
                  stroke="#bd603b"
                  stroke-width="3"
                  stroke-linecap="round"
                  stroke-linejoin="round"
                />
              </svg>

              <div class="chart-months">
                <span>Янв</span>
                <span>Мар</span>
                <span>Май</span>
                <span>Июл</span>
                <span>Сен</span>
                <span>Ноя</span>
              </div>
            </section>

            <section class="panel activity-panel">
              <div class="panel-heading">
                <h2>Активность</h2>
                <span>Демо</span>
              </div>

              <div
                v-for="activity in activities"
                :key="activity"
                class="activity-item"
              >
                <span class="activity-dot"></span>
                {{ activity }}
              </div>
            </section>
          </div>

          <section class="panel quick-actions">
            <h2>Быстрые действия</h2>

            <div class="quick-buttons">
              <button
                type="button"
                @click="navigate('orders')"
              >
                <i class="bi bi-chat-square-text"></i>
                Открыть заявки
              </button>

              <button
                type="button"
                @click="navigate('products')"
              >
                <i class="bi bi-box-seam"></i>
                Открыть товары
              </button>
            </div>
          </section>
        </template>

        <!-- ТОВАРЫ -->
        <AdminProducts
          v-else-if="activeSection === 'products'"
        />

        <AdminCategories v-else-if="activeSection === 'categories'" />

        <!-- ЗАЯВКИ -->
        <AdminOrders
          v-else-if="activeSection === 'orders'"
          :key="searchVersion"
          :external-search="ordersSearch"
          @new-count-change="handleNewCount"
          @telegram-sent="handleTelegramSent"
        />

        <!-- БУДУЩИЕ РАЗДЕЛЫ -->
        <section v-else class="panel placeholder">
          <i class="bi bi-tools"></i>
          <h2>Раздел «{{ currentTitle }}»</h2>
          <p>Подключим после завершения API второго этапа.</p>
        </section>
      </main>
    </div>
  </div>
</template>

<style scoped>
.admin-layout {
  display: flex;
  min-height: 100vh;
  background: #f5f3ef;
  color: #222922;
  font-family: Inter, Arial, sans-serif;
}

button,
input {
  font: inherit;
}

button {
  cursor: pointer;
}

/* Боковая панель */

.sidebar {
  position: fixed;
  inset: 0 auto 0 0;
  z-index: 30;
  display: flex;
  flex-direction: column;
  box-sizing: border-box;
  width: 235px;
  padding: 22px 14px;
  background: #202722;
  color: #fff;
}

.sidebar-brand {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 0 9px;
  margin-bottom: 48px;
}

.brand-icon {
  display: grid;
  place-items: center;
  width: 38px;
  height: 38px;
  background: #bd603b;
  border-radius: 9px;
}

.brand-name {
  font-size: 26px;
  font-weight: 800;
  letter-spacing: -1px;
}

.brand-dot {
  color: #bd603b;
}

.menu-heading {
  padding: 0 12px;
  margin-bottom: 14px;
  font-size: 10px;
  letter-spacing: 1.4px;
  color: #8f9b92;
}

.sidebar-nav {
  display: flex;
  flex-direction: column;
  gap: 5px;
}

.nav-item {
  display: flex;
  align-items: center;
  gap: 12px;
  width: 100%;
  padding: 13px 12px;
  border: none;
  border-radius: 8px;
  background: transparent;
  color: #bdc5bf;
  text-align: left;
  font-size: 13px;
}

.nav-item i {
  font-size: 17px;
}

.nav-item:hover {
  background: #303b33;
  color: white;
}

.nav-item.active {
  background: #354039;
  color: white;
  font-weight: 600;
}

.nav-item.active i {
  color: #d7734a;
}

.orders-count {
  margin-left: auto;
  padding: 4px 7px;
  border-radius: 20px;
  background: #bd603b;
  color: #fff;
  font-size: 10px;
}

.sidebar-bottom {
  margin-top: auto;
}

.telegram-card {
  padding: 15px 12px;
  margin-bottom: 15px;
  border-radius: 10px;
  background: #2c362f;
}

.telegram-title {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 11px;
}

.telegram-dot {
  width: 11px;
  height: 11px;
  flex-shrink: 0;
  border-radius: 50%;
  background: #a6a6a6;
}

.telegram-dot.connected {
  background: #28a76a;
  box-shadow: 0 0 0 3px rgba(40, 167, 106, .12);
}

.telegram-card small {
  display: block;
  margin-top: 8px;
  color: #aab5ac;
  font-size: 10px;
  line-height: 1.5;
}

.telegram-link {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  margin-top: 12px;
  padding: 0;
  border: none;
  background: transparent;
  color: #e2a288;
  font-size: 11px;
}

.admin-profile {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 17px 7px;
  border-top: 1px solid #3b453d;
}

.avatar,
.top-avatar {
  display: grid;
  place-items: center;
  width: 34px;
  height: 34px;
  flex-shrink: 0;
  border-radius: 50%;
  background: #e8e2d9;
  color: #58544d;
  font-size: 10px;
  font-weight: 700;
}

.admin-profile strong,
.admin-profile small {
  display: block;
}

.admin-profile strong {
  font-size: 12px;
}

.admin-profile small {
  margin-top: 4px;
  color: #9faa9f;
  font-size: 10px;
}

.logout-btn {
  display: flex;
  align-items: center;
  gap: 11px;
  width: 100%;
  padding: 12px;
  border: none;
  border-radius: 8px;
  background: transparent;
  color: #efb39d;
  text-align: left;
  font-size: 12px;
}

.logout-btn:hover {
  background: #353e36;
}

/* Верхняя панель */

.main-area {
  width: calc(100% - 235px);
  min-width: 0;
  margin-left: 235px;
}

.topbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 20px;
  height: 72px;
  box-sizing: border-box;
  padding: 0 30px;
  background: #fff;
  border-bottom: 1px solid #ebe8e2;
}

.topbar-left,
.topbar-right {
  display: flex;
  align-items: center;
  gap: 18px;
  min-width: 0;
}

.breadcrumbs {
  display: flex;
  flex-direction: column;
  gap: 5px;
}

.breadcrumbs span {
  color: #999;
  font-size: 10px;
}

.breadcrumbs strong {
  font-size: 13px;
}

.top-search {
  display: flex;
  align-items: center;
  width: 230px;
  padding: 0 10px;
  border: 1px solid #e9e5de;
  border-radius: 9px;
  background: #faf9f7;
}

.top-search button {
  border: 0;
  background: transparent;
  color: #888;
}

.top-search input {
  width: 100%;
  min-width: 0;
  padding: 11px 6px;
  border: none;
  outline: none;
  background: transparent;
  font-size: 11px;
}

.notification-button {
  position: relative;
  padding: 8px;
  border: none;
  background: transparent;
  color: #555;
}

.notification-dot {
  position: absolute;
  top: 4px;
  right: 3px;
  width: 6px;
  height: 6px;
  background: #bd603b;
  border-radius: 50%;
}

.menu-toggle,
.mobile-brand {
  display: none;
}

/* Основная область */

.dashboard {
  max-width: 1500px;
  margin: 0 auto;
  padding: 30px;
}

.page-heading {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  margin-bottom: 24px;
}

.page-heading h1 {
  margin: 0 0 7px;
  font-size: 27px;
}

.page-heading p {
  margin: 0;
  color: #999;
  font-size: 12px;
}

.primary-btn {
  display: inline-flex;
  align-items: center;
  gap: 9px;
  padding: 12px 17px;
  border: none;
  border-radius: 8px;
  background: #bd603b;
  color: #fff;
  font-size: 12px;
  font-weight: 600;
}

.demo-note {
  padding: 12px;
  margin-bottom: 19px;
  border-radius: 8px;
  background: #fff8eb;
  color: #927344;
  font-size: 12px;
}

.stats-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 15px;
  margin-bottom: 20px;
}

.stat-card,
.panel {
  min-width: 0;
  padding: 20px;
  border: 1px solid #ebe8e2;
  border-radius: 11px;
  background: white;
}

.stat-top {
  display: flex;
  justify-content: space-between;
  gap: 8px;
  color: #888;
  font-size: 11px;
}

.stat-top i {
  color: #bd603b;
  font-size: 17px;
}

.stat-value {
  margin-top: 20px;
  font-size: 25px;
  font-weight: 800;
}

.stat-card small {
  display: block;
  margin-top: 8px;
  color: #39875c;
  font-size: 10px;
}

.stat-card small.demo-label {
  color: #9d917b;
}

.analytics-grid {
  display: grid;
  grid-template-columns: 1.7fr 1fr;
  gap: 20px;
  margin-bottom: 20px;
}

.panel-heading {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  margin-bottom: 15px;
}

.panel-heading h2,
.quick-actions h2 {
  margin: 0;
  font-size: 15px;
}

.panel-heading span {
  color: #999;
  font-size: 11px;
}

.chart {
  width: 100%;
  height: 210px;
}

.chart-months {
  display: flex;
  justify-content: space-between;
  color: #aaa;
  font-size: 10px;
}

.activity-item {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 16px 0;
  border-bottom: 1px solid #efefec;
  font-size: 12px;
}

.activity-dot {
  width: 8px;
  height: 8px;
  flex-shrink: 0;
  border-radius: 50%;
  background: #bd603b;
}

.quick-buttons {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  margin-top: 18px;
}

.quick-buttons button {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 12px 15px;
  border: 1px solid #e9e5de;
  border-radius: 8px;
  background: #faf9f7;
  color: #bd603b;
  font-size: 12px;
}

.placeholder {
  padding: 55px 20px;
  text-align: center;
}

.placeholder > i {
  color: #bd603b;
  font-size: 36px;
}

.placeholder p {
  color: #999;
  font-size: 12px;
}

.mobile-overlay {
  display: none;
}

/* Планшет */

@media (max-width: 1100px) {
  .stats-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .analytics-grid {
    grid-template-columns: 1fr;
  }

  .dashboard {
    padding: 24px;
  }
}

/* Телефон */

@media (max-width: 700px) {
  .sidebar {
    transform: translateX(-100%);
    transition: transform .2s;
  }

  .sidebar.open {
    transform: translateX(0);
  }

  .mobile-overlay {
    display: block;
    position: fixed;
    inset: 0;
    z-index: 20;
    background: rgba(0, 0, 0, .45);
  }

  .main-area {
    width: 100%;
    margin-left: 0;
  }

  .topbar {
    height: 64px;
    padding: 0 16px;
  }

  .menu-toggle {
    display: block;
    padding: 4px;
    border: 0;
    background: transparent;
    font-size: 24px;
  }

  .mobile-brand {
    display: flex;
    align-items: center;
    gap: 8px;
    font-size: 19px;
  }

  .mobile-brand-icon {
    display: grid;
    place-items: center;
    width: 29px;
    height: 29px;
    border-radius: 7px;
    background: #bd603b;
    color: white;
  }

  .breadcrumbs {
    display: none;
  }

  .topbar-right {
    gap: 8px;
  }

  .top-search {
    width: 150px;
  }

  .top-avatar {
    width: 30px;
    height: 30px;
  }

  .dashboard {
    padding: 17px;
  }

  .page-heading {
    align-items: flex-start;
    flex-direction: column;
  }

  .page-heading h1 {
    font-size: 25px;
  }

  .stats-grid {
    grid-template-columns: 1fr 1fr;
    gap: 10px;
  }

  .stat-card,
  .panel {
    padding: 15px;
  }

  .stat-value {
    font-size: 22px;
  }

  .chart {
    height: 170px;
  }
}

@media (max-width: 400px) {
  .top-search {
    width: 110px;
  }

  .top-search input {
    font-size: 10px;
  }

  .stats-grid {
    grid-template-columns: 1fr 1fr;
  }
}
</style>
