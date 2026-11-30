<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import AdminProducts from './pages/AdminProducts.vue'
import AdminCategories from './pages/AdminCategories.vue'
import AdminOrders from './pages/AdminOrders.vue'
import AdminPartners from './pages/AdminPartners.vue'
import AdminContent from './pages/AdminContent.vue'
import AdminProfile from './pages/AdminProfile.vue'
import AdminAccounts from './pages/AdminAccounts.vue'
import { adminLogout, adminRequest, clearAdminToken } from './api'

type Section =
  | 'overview'
  | 'products'
  | 'categories'
  | 'orders'
  | 'partners'
  | 'content'
  | 'profile'
  | 'accounts'

interface OverviewOrder {
  id: string
  number: string
  created_at: string
}

interface OverviewOrders {
  items: OverviewOrder[]
  new_count: number
}

interface TelegramStatusResponse {
  connected: boolean | null
  bot_name: string | null
  last_error: string | null
}

const emit = defineEmits<{
  logout: []
}>()

const profileName = ref('Администратор')
function passwordChanged() {
  clearAdminToken()
  emit('logout')
}

const linkedOrderId = ref(window.location.pathname.match(/^\/admin\/orders\/([a-f0-9-]+)\/?$/i)?.[1])
const activeSection = ref<Section>(linkedOrderId.value ? 'orders' : 'overview')
const mobileMenuOpen = ref(false)
const logoutPending = ref(false)
const newOrdersCount = ref(0)
const topSearch = ref('')
const ordersSearch = ref('')
const telegramLoading = ref(false)
const telegramStatus = ref<TelegramStatusResponse>()
const telegramLabel = computed(() => {
  if (telegramLoading.value) return 'Проверяем подключение…'
  const status = telegramStatus.value
  if (status?.connected === true) return 'Telegram подключён'
  if (status?.connected === false) {
    return status.last_error === 'telegram is not configured'
      ? 'Telegram не настроен'
      : 'Токен бота отклонён'
  }
  return 'Не удалось проверить подключение'
})

const menuItems: {
  id: Section
  label: string
  icon: string
}[] = [
  { id: 'overview', label: 'Обзор', icon: 'bi-grid-1x2' },
  { id: 'products', label: 'Товары', icon: 'bi-box-seam' },
  { id: 'categories', label: 'Категории', icon: 'bi-tags' },
  { id: 'orders', label: 'Заявки', icon: 'bi-clipboard-check' },
  { id: 'partners', label: 'Партнёры', icon: 'bi-people' },
  { id: 'content', label: 'Контент сайта', icon: 'bi-file-text' },
  { id: 'accounts', label: 'Администраторы', icon: 'bi-person-plus' }
]

const currentTitle = computed(() =>
  activeSection.value === 'profile'
    ? 'Профиль'
    : menuItems.find(item => item.id === activeSection.value)?.label ?? 'Обзор'
)

const overviewOrders = ref<OverviewOrders>()
const productCount = ref<number>()
const categoryCount = ref<number>()
const partnerCount = ref<number>()
const overviewLoading = ref(false)
const overviewError = ref(false)
const orderDate = new Intl.DateTimeFormat('ru-KZ', { dateStyle: 'medium' })

const overviewStats = computed(() => [
  { section: 'orders', label: 'Новые заявки', icon: 'bi-envelope', value: overviewOrders.value?.new_count },
  { section: 'products', label: 'Всего товаров', icon: 'bi-box-seam', value: productCount.value },
  { section: 'categories', label: 'Категории', icon: 'bi-tags', value: categoryCount.value },
  { section: 'partners', label: 'Партнёры', icon: 'bi-people', value: partnerCount.value }
] as const)

onMounted(() => {
  if (activeSection.value === 'overview') void loadOverview()
  void refreshTelegramStatus()
})

async function refreshTelegramStatus() {
  if (telegramLoading.value) return
  telegramLoading.value = true
  try {
    telegramStatus.value = await adminRequest<TelegramStatusResponse>('/integrations/telegram/status')
  } catch {
    telegramStatus.value = undefined
  } finally {
    telegramLoading.value = false
  }
}

async function loadOverview() {
  if (overviewLoading.value) return
  overviewLoading.value = true
  overviewError.value = false

  const [orders, products, categories, partners] = await Promise.allSettled([
    adminRequest<OverviewOrders>('/orders?page=1'),
    adminRequest<{ total: number }>('/products?page=1'),
    adminRequest<unknown[]>('/categories'),
    adminRequest<unknown[]>('/partners')
  ])

  overviewOrders.value = orders.status === 'fulfilled' ? orders.value : undefined
  if (overviewOrders.value) newOrdersCount.value = overviewOrders.value.new_count
  productCount.value = products.status === 'fulfilled' ? products.value.total : undefined
  categoryCount.value = categories.status === 'fulfilled' ? categories.value.length : undefined
  partnerCount.value = partners.status === 'fulfilled' ? partners.value.length : undefined
  overviewError.value = [orders, products, categories, partners].some(result => result.status === 'rejected')
  overviewLoading.value = false
}

function openRecentOrder(id: string) {
  ordersSearch.value = ''
  linkedOrderId.value = id
  navigate('orders')
}

function handleNewCountChange(count: number) {
  newOrdersCount.value = count
}

function searchPanel() {
  const query = topSearch.value.trim()
  if (!query) return
  ordersSearch.value = query
  activeSection.value = 'orders'
  mobileMenuOpen.value = false
}

function navigate(section: Section) {
  if (section !== 'orders' && linkedOrderId.value) {
    history.replaceState(history.state, '', '/admin')
    linkedOrderId.value = undefined
  }
  activeSection.value = section
  mobileMenuOpen.value = false

  if (section === 'overview') {
    void loadOverview()
  }
}

async function logout(returnToSite = false) {
  if (logoutPending.value || !window.confirm('Выйти из админки FORMA?')) {
    return
  }

  logoutPending.value = true
  try {
    await adminLogout()
  } catch (error) {
    console.error('Ошибка выхода:', error)
  } finally {
    if (returnToSite) window.location.replace('/')
    else emit('logout')
  }
}
</script>

<template>
  <div class="admin-layout">
    <aside
      class="sidebar"
      :class="{ open: mobileMenuOpen }"
    >
      <div class="sidebar-brand">
        <div class="brand-icon" aria-hidden="true"><i class="bi bi-box-seam"></i></div>
        <span>forma<span class="brand-period">.</span></span>
      </div>

      <div class="menu-label">
        ГЛАВНОЕ МЕНЮ
      </div>

      <nav class="sidebar-nav">
        <button
          v-for="item in menuItems"
          :key="item.id"
          type="button"
          class="nav-item"
          :class="{ active: activeSection === item.id }"
          @click="navigate(item.id)"
        >
          <i :class="['bi', item.icon]"></i>
          <span>{{ item.label }}</span>

          <span
            v-if="item.id === 'orders' && newOrdersCount > 0"
            class="menu-count"
          >
            {{ newOrdersCount }}
          </span>
        </button>
      </nav>

      <div class="sidebar-bottom">
        <div class="telegram-indicator">
          <span class="telegram-dot" aria-hidden="true" :class="{ connected: !telegramLoading && telegramStatus?.connected === true }"></span>
          <div role="status">
            <strong>{{ telegramLabel }}</strong>
            <small v-if="!telegramLoading && telegramStatus?.connected && telegramStatus.bot_name">{{ telegramStatus.bot_name }}</small>
            <small v-else>Уведомления о новых заявках</small>
          </div>
          <button class="telegram-retry" type="button" :disabled="telegramLoading" aria-label="Проверить Telegram"
            title="Проверить Telegram" @click="refreshTelegramStatus">
            <i class="bi bi-arrow-clockwise" aria-hidden="true"></i>
          </button>
        </div>
        <button class="admin-profile" type="button" aria-label="Открыть профиль"
          :aria-current="activeSection === 'profile' ? 'page' : undefined" @click="navigate('profile')">
          <span class="avatar" aria-hidden="true">{{ profileName.charAt(0).toUpperCase() }}</span>
          <span>
            <strong>{{ profileName }}</strong>
            <small>FORMA Admin</small>
          </span>
        </button>

        <button
          type="button"
          class="logout-btn"
          :disabled="logoutPending"
          @click="logout()"
        >
          <i class="bi bi-box-arrow-right"></i>
          Выйти из аккаунта
        </button>
      </div>
    </aside>

    <div
      v-if="mobileMenuOpen"
      class="mobile-overlay"
      @click="mobileMenuOpen = false"
    ></div>

    <div class="main-area">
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

          <div class="topbar-breadcrumb">
            <span>Панель управления</span>
            <strong>{{ currentTitle }}</strong>
          </div>
        </div>

        <div class="topbar-right">
          <form class="topbar-search" @submit.prevent="searchPanel">
            <i class="bi bi-search"></i>
            <input v-model="topSearch" aria-label="Поиск по заявкам" placeholder="Поиск по заявкам..." />
          </form>
          <button class="topbar-bell" type="button" @click="navigate('orders')" title="Заявки"><i class="bi bi-bell"></i></button>
          <span class="admin-name">{{ profileName }}</span>
          <button class="topbar-avatar" type="button" aria-label="Открыть профиль"
            :aria-current="activeSection === 'profile' ? 'page' : undefined"
            @click="navigate('profile')">{{ profileName.charAt(0).toUpperCase() }}</button>
          <button class="topbar-exit" type="button" aria-label="Выйти из админки" title="Выйти из админки"
            :disabled="logoutPending" @click="logout(true)">
            <i class="bi bi-box-arrow-right" aria-hidden="true"></i>
            <span>Выйти</span>
          </button>
        </div>
      </header>

      <main class="dashboard">
        <div class="page-heading">
          <div>
            <h1>{{ currentTitle }}</h1>
            <p>Управление интернет-каталогом FORMA</p>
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

        <template v-if="activeSection === 'overview'">
          <div v-if="overviewError" class="overview-error">
            <span role="status">Не удалось загрузить сводку целиком.</span>
            <button class="text-button" type="button" @click="loadOverview">Повторить</button>
          </div>

          <section class="stats-grid" aria-label="Сводка" :aria-busy="overviewLoading">
            <button
              v-for="stat in overviewStats"
              :key="stat.label"
              class="stat-card"
              type="button"
              @click="navigate(stat.section)"
            >
              <span class="stat-top">
                <span>{{ stat.label }}</span>
                <i :class="['bi', stat.icon]" aria-hidden="true"></i>
              </span>
              <span class="stat-value">{{ stat.value ?? (overviewLoading ? '…' : '—') }}</span>
            </button>
          </section>

          <section class="panel" :aria-busy="overviewLoading">
            <div class="panel-heading">
              <h2>Последние заявки</h2>
              <button class="text-button" type="button" @click="navigate('orders')">Все заявки</button>
            </div>
            <ul v-if="overviewOrders?.items.length" class="recent-orders">
              <li v-for="order in overviewOrders.items.slice(0, 5)" :key="order.id">
                <button class="recent-order" type="button" @click="openRecentOrder(order.id)">
                  <span>{{ order.number }}</span>
                  <time :datetime="order.created_at">{{ orderDate.format(new Date(order.created_at)) }}</time>
                </button>
              </li>
            </ul>
            <p v-else class="dashboard-info">
              {{ overviewLoading ? 'Загружаем заявки…' : overviewOrders ? 'Заявок пока нет.' : 'Не удалось загрузить заявки.' }}
            </p>
          </section>
        </template>

        <!-- Реальные товары -->
        <AdminProducts
          v-else-if="activeSection === 'products'"
        />

        <AdminCategories v-else-if="activeSection === 'categories'" />

        <!-- Реальные заявки -->
        <AdminOrders
          v-else-if="activeSection === 'orders'"
          :linked-order-id="linkedOrderId"
          :external-search="ordersSearch"
          @new-count-change="handleNewCountChange"
          @telegram-sent="refreshTelegramStatus"
        />

        <AdminPartners
          v-else-if="activeSection === 'partners'"
        />

        <AdminContent v-else-if="activeSection === 'content'" @partners="navigate('partners')" />
        <AdminAccounts v-else-if="activeSection === 'accounts'" />
        <AdminProfile v-else-if="activeSection === 'profile'" @updated="profileName = $event" @password-changed="passwordChanged" />

        <!-- Будущие разделы -->
        <section
          v-else
          class="panel placeholder-page"
        >
          <i class="bi bi-tools"></i>

          <h2>Раздел «{{ currentTitle }}»</h2>

          <p>
            Подключим его после завершения
            следующего этапа API.
          </p>
        </section>
      </main>
    </div>
  </div>
</template>

<style scoped>
.brand-period {
  color: #d57850;
}

.telegram-indicator {
  display:flex;
  align-items:center;
  gap:9px;
  background:#2d3831;
  border-radius:10px;
  padding:12px 10px;
  margin-bottom:12px;
}

.telegram-indicator strong,.telegram-indicator small {
  display:block;
}

.telegram-indicator strong {
  font-size:11px;
}

.telegram-indicator small {
  font-size:10px;
  color:#a6b5a8;
  margin-top:4px;
}

.telegram-dot {
  width:11px;
  height:11px;
  border-radius:50%;
  background:#9a9784;
  flex-shrink:0;
}

.telegram-dot.connected {
  background:#3fac79;
}

.telegram-retry {
  margin-left: auto;
  padding: 4px;
  border: 0;
  background: transparent;
  color: inherit;
  cursor: pointer;
}

.telegram-retry:disabled {
  opacity: .55;
  cursor: wait;
}

.topbar-breadcrumb {
  display:flex;
  flex-direction:column;
  gap:3px;
  font-size:10px;
  color:#9b9b98;
}

.topbar-breadcrumb strong {
  font-size:13px;
  color:#222922;
}

.topbar-search {
  display:flex;
  align-items:center;
  gap:8px;
  padding:9px 12px;
  border:1px solid #e7e4e0;
  border-radius:9px;
  background:#faf9f7;
}

.topbar-search input {
  font:inherit;
  border:0;
  background:transparent;
  outline:0;
  width:195px;
  font-size:11px;
}

.topbar-bell {
  border:0;
  background:transparent;
  color:#515c53;
}

.dashboard-info {
  color:#84847f;
  font-size:12px;
  margin:0;
}

@media(max-width:700px) {
  .topbar-search input {
    width:100px
  }
  .topbar-search {
    padding:7px
  }
  .topbar-bell {
    display:none
  }
}

.admin-layout {
  display: flex;
  min-height: 100vh;
  background: #f5f3ef;
  color: #202622;
  font-family: Inter, Arial, sans-serif;
}

button {
  font: inherit;
  cursor: pointer;
}

.sidebar {
  position: fixed;
  inset: 0 auto 0 0;
  z-index: 30;
  display: flex;
  flex-direction: column;
  width: 235px;
  box-sizing: border-box;
  padding: 25px 15px;
  background: #202622;
  color: white;
}

.sidebar-brand {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 0 12px;
  margin-bottom: 48px;
  font-size: 28px;
  font-weight: 800;
  letter-spacing: -1px;
}

.brand-icon {
  display: grid;
  place-items: center;
  width: 38px;
  height: 38px;
  background: #bd603b;
  border-radius: 10px;
  font-size: 23px;
}

.menu-label {
  padding: 0 12px;
  margin-bottom: 15px;
  color: #839087;
  font-size: 10px;
  letter-spacing: 1.5px;
}

.sidebar-nav {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.nav-item {
  display: flex;
  align-items: center;
  gap: 13px;
  width: 100%;
  padding: 14px 15px;
  border: 0;
  border-radius: 9px;
  background: transparent;
  color: #b9c0ba;
  text-align: left;
  font-size: 13px;
}

.nav-item i {
  font-size: 17px;
}

.nav-item:hover {
  background: #303a33;
  color: white;
}

.nav-item.active {
  background: #bd603b;
  color: white;
  font-weight: 600;
}

.menu-count {
  display: grid;
  place-items: center;
  min-width: 20px;
  height: 20px;
  margin-left: auto;
  padding: 0 5px;
  border-radius: 10px;
  background: #f3d3c6;
  color: #8b3c26;
  font-size: 10px;
  font-weight: 800;
}

.sidebar-bottom {
  margin-top: auto;
  padding-top: 20px;
  border-top: 1px solid #394039;
}

.admin-profile {
  display: flex;
  align-items: center;
  gap: 11px;
  padding: 9px 10px 17px;
  width: 100%;
  text-align: left;
  border: 0;
  border-radius: 8px;
  background: transparent;
  color: inherit;
  font: inherit;
  cursor: pointer;
}

.admin-profile:hover, .admin-profile[aria-current="page"] {
  background: #343d35;
}

.topbar-avatar {
  border: 0;
  cursor: pointer;
}

.avatar, .topbar-avatar {
  display: grid;
  place-items: center;
  width: 38px;
  height: 38px;
  flex-shrink: 0;
  border-radius: 50%;
  background: #e5c7b8;
  color: #8b4329;
  font-weight: 700;
}

.admin-profile strong, .admin-profile small {
  display: block;
}

.admin-profile strong {
  font-size: 12px;
}

.admin-profile small {
  margin-top: 4px;
  color: #9ca69e;
  font-size: 10px;
}

.logout-btn {
  display: flex;
  align-items: center;
  gap: 12px;
  width: 100%;
  padding: 13px 15px;
  border: 0;
  border-radius: 9px;
  background: transparent;
  color: #edb3a0;
  text-align: left;
  font-size: 13px;
}

.logout-btn:hover {
  background: #39342e;
  color: white;
}

.main-area {
  width: calc(100% - 235px);
  min-width: 0;
  margin-left: 235px;
}

.topbar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  height: 73px;
  box-sizing: border-box;
  padding: 0 32px;
  background: white;
  border-bottom: 1px solid #e9e6e0;
}

.topbar-left, .topbar-right {
  display: flex;
  align-items: center;
  gap: 14px;
}

.topbar-exit {
  display: inline-flex;
  flex: none;
  align-items: center;
  justify-content: center;
  gap: 6px;
  min-width: 38px;
  height: 38px;
  padding: 0 12px;
  border: 1px solid #e9e6e0;
  border-radius: 8px;
  background: #fff;
  color: #8b4329;
  font-size: 13px;
}

.topbar-exit:hover:not(:disabled) {
  background: #f7ede7;
}

.topbar-exit:disabled, .logout-btn:disabled {
  opacity: .6;
  cursor: wait;
}

.topbar-title, .admin-name {
  font-size: 13px;
  font-weight: 600;
}

.menu-toggle {
  display: none;
  border: 0;
  background: transparent;
  font-size: 25px;
}

.dashboard {
  max-width: 1500px;
  margin: 0 auto;
  padding: 32px;
}

.page-heading {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 20px;
  margin-bottom: 25px;
}

.page-heading h1 {
  margin: 0 0 7px;
  font-size: 27px;
}

.page-heading p {
  margin: 0;
  color: #91918d;
  font-size: 12px;
}

.primary-btn {
  display: inline-flex;
  align-items: center;
  gap: 10px;
  padding: 13px 18px;
  border: 0;
  border-radius: 8px;
  background: #bd603b;
  color: white;
  font-size: 12px;
  font-weight: 600;
}

.overview-error {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
  padding: 12px 14px;
  margin-bottom: 20px;
  border-radius: 8px;
  background: #fff9e9;
  color: #927344;
  font-size: 12px;
}

.stats-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 18px;
  margin-bottom: 20px;
}

.stat-card {
  min-width: 0;
  padding: 22px;
  background: white;
  border: 1px solid #ebe8e2;
  border-radius: 12px;
  color: inherit;
  text-align: left;
}

.stat-card:hover {
  border-color: #bd603b;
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
  font-size: 19px;
}

.stat-value {
  display: block;
  margin-top: 23px;
  font-size: 26px;
  font-weight: 800;
}

.panel {
  min-width: 0;
  padding: 22px;
  background: white;
  border: 1px solid #ebe8e2;
  border-radius: 12px;
}

.panel-heading {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 10px;
  margin-bottom: 18px;
}

.panel-heading h2 {
  margin: 0;
  font-size: 15px;
}

.recent-orders {
  margin: 0;
  padding: 0;
  list-style: none;
}

.recent-orders li {
  border-top: 1px solid #efede9;
}

.recent-order {
  display: flex;
  width: 100%;
  justify-content: space-between;
  gap: 12px;
  padding: 12px 0;
  border: 0;
  background: transparent;
  color: inherit;
  text-align: left;
  font-size: 13px;
}

.recent-order:hover {
  color: #bd603b;
}

.recent-order time {
  color: #6e716d;
}

.text-button {
  border: 0;
  background: transparent;
  color: #bd603b;
  font-size: 12px;
}

.table-wrap {
  overflow-x: auto;
}

table {
  width: 100%;
  min-width: 650px;
  border-collapse: collapse;
  text-align: left;
}

th, td {
  padding: 15px;
  border-bottom: 1px solid #efede9;
  font-size: 12px;
}

th {
  background: #faf9f7;
  color: #888;
  font-weight: 500;
}

.order-status {
  display: inline-block;
  padding: 6px 10px;
  border-radius: 20px;
  background: #f8eee7;
  color: #a65b39;
  font-size: 11px;
}

.placeholder-page {
  padding: 60px 20px;
  text-align: center;
}

.placeholder-page > i {
  color: #bd603b;
  font-size: 40px;
}

.placeholder-page p {
  color: #888;
  font-size: 13px;
}

.mobile-overlay {
  display: none;
}

@media (max-width: 1100px) {
  .stats-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
  .dashboard {
    padding: 24px;
  }
}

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
    height: 65px;
    padding: 0 18px;
    gap: 8px;
  }
  .topbar-left {
    min-width: 0;
  }
  .topbar-right {
    gap: 8px;
  }
  .topbar-breadcrumb {
    min-width: 0;
  }
  .topbar-breadcrumb strong {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .topbar-exit {
    padding: 0;
  }
  .topbar-exit span {
    display: none;
  }
  .menu-toggle {
    display: block;
  }
  .admin-name {
    display: none;
  }
  .dashboard {
    padding: 18px;
  }
  .page-heading {
    align-items: flex-start;
    flex-direction: column;
  }
  .page-heading h1 {
    font-size: 24px;
  }
  .stats-grid {
    grid-template-columns: 1fr;
    gap: 12px;
  }
  .panel {
    padding: 16px;
  }
}
</style>
