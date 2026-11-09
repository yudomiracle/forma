
<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import AdminProducts from './pages/AdminProducts.vue'
import AdminOrders from './pages/AdminOrders.vue'
import { adminLogout, adminRequest } from './api'

type Section =
  | 'overview'
  | 'products'
  | 'orders'
  | 'partners'
  | 'content'

interface OrdersCountResponse {
  new_count: number
}

const emit = defineEmits<{
  logout: []
}>()

const activeSection = ref<Section>('overview')
const mobileMenuOpen = ref(false)
const newOrdersCount = ref(0)

const menuItems: {
  id: Section
  label: string
  icon: string
}[] = [
  { id: 'overview', label: 'Обзор', icon: 'bi-grid-1x2' },
  { id: 'products', label: 'Товары', icon: 'bi-box-seam' },
  { id: 'orders', label: 'Заявки', icon: 'bi-clipboard-check' },
  { id: 'partners', label: 'Партнёры', icon: 'bi-people' },
  { id: 'content', label: 'Контент сайта', icon: 'bi-file-text' }
]

const currentTitle = computed(() =>
  menuItems.find(item => item.id === activeSection.value)?.label ?? 'Обзор'
)

const demoStats = [
  {
    label: 'Товаров в каталоге',
    value: '48',
    icon: 'bi-box-seam',
    change: 'Демонстрация'
  },
  {
    label: 'Выручка',
    value: '4,8 млн ₸',
    icon: 'bi-cash-stack',
    change: 'Демонстрация'
  },
  {
    label: 'Конверсия',
    value: '8,4%',
    icon: 'bi-graph-up-arrow',
    change: 'Демонстрация'
  }
]

const demoOrders = [
  {
    id: '#0123',
    name: 'Айгерим Садыкова',
    product: 'Офисное кресло',
    amount: '185 000 ₸',
    status: 'Новая'
  },
  {
    id: '#0122',
    name: 'Данияр Ахметов',
    product: 'Стол руководителя',
    amount: '350 000 ₸',
    status: 'В работе'
  },
  {
    id: '#0121',
    name: 'Алия Нурланова',
    product: 'Переговорный стол',
    amount: '420 000 ₸',
    status: 'Завершена'
  }
]

const demoActivities = [
  'Получена новая заявка',
  'Добавлен товар в каталог',
  'Обновлена информация о товаре',
  'Изменён статус заявки'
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
  void refreshNewOrdersCount()
})

async function refreshNewOrdersCount() {
  try {
    const response = await adminRequest<OrdersCountResponse>(
      '/orders?page=1'
    )

    newOrdersCount.value = response.new_count
  } catch (error) {
    console.error('Не удалось загрузить счётчик заявок:', error)
  }
}

function handleNewCountChange(count: number) {
  newOrdersCount.value = count
}

function navigate(section: Section) {
  activeSection.value = section
  mobileMenuOpen.value = false

  if (section === 'overview') {
    void refreshNewOrdersCount()
  }
}

async function logout() {
  if (!window.confirm('Выйти из админки FORMA?')) {
    return
  }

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
    <aside
      class="sidebar"
      :class="{ open: mobileMenuOpen }"
    >
      <div class="sidebar-brand">
        <div class="brand-icon">F</div>
        <span>forma</span>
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
        <div class="admin-profile">
          <div class="avatar">A</div>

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

          <span class="topbar-title">
            Панель управления
          </span>
        </div>

        <div class="topbar-right">
          <span class="admin-name">Администратор</span>
          <div class="topbar-avatar">A</div>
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

        <!-- Dashboard -->
        <template v-if="activeSection === 'overview'">
          <div class="demo-notice">
            На главной странице график, выручка, конверсия
            и последние заявки пока демонстрационные.
            Реальные заявки находятся в разделе «Заявки».
          </div>

          <section class="stats-grid">
            <div class="stat-card">
              <div class="stat-top">
                <span>Новые заявки</span>
                <i class="bi bi-envelope"></i>
              </div>

              <div class="stat-value">
                {{ newOrdersCount }}
              </div>

              <div class="real-data-label">
                Данные из PostgreSQL
              </div>
            </div>

            <div
              v-for="stat in demoStats"
              :key="stat.label"
              class="stat-card"
            >
              <div class="stat-top">
                <span>{{ stat.label }}</span>
                <i :class="['bi', stat.icon]"></i>
              </div>

              <div class="stat-value">
                {{ stat.value }}
              </div>

              <div class="demo-label">
                {{ stat.change }}
              </div>
            </div>
          </section>

          <section class="analytics-grid">
            <div class="panel chart-panel">
              <div class="panel-heading">
                <h2>Динамика заявок</h2>
                <span>Демо-график</span>
              </div>

              <svg
                class="chart"
                viewBox="0 0 650 220"
                preserveAspectRatio="none"
                role="img"
                aria-label="Демонстрационная динамика заявок"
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
            </div>

            <div class="panel activity-panel">
              <div class="panel-heading">
                <h2>Активность</h2>
                <span>Демо</span>
              </div>

              <div
                v-for="(activity, index) in demoActivities"
                :key="index"
                class="activity-item"
              >
                <div class="activity-dot"></div>
                <span>{{ activity }}</span>
              </div>
            </div>
          </section>

          <section class="panel orders-panel">
            <div class="panel-heading">
              <h2>Последние заявки (демо)</h2>

              <button
                type="button"
                class="text-button"
                @click="navigate('orders')"
              >
                Реальные заявки
              </button>
            </div>

            <div class="table-wrap">
              <table>
                <thead>
                  <tr>
                    <th>Номер</th>
                    <th>Клиент</th>
                    <th>Товар</th>
                    <th>Сумма</th>
                    <th>Статус</th>
                  </tr>
                </thead>

                <tbody>
                  <tr
                    v-for="order in demoOrders"
                    :key="order.id"
                  >
                    <td>{{ order.id }}</td>
                    <td>{{ order.name }}</td>
                    <td>{{ order.product }}</td>
                    <td>{{ order.amount }}</td>
                    <td>
                      <span class="order-status">
                        {{ order.status }}
                      </span>
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
          </section>
        </template>

        <!-- Реальные товары -->
        <AdminProducts
          v-else-if="activeSection === 'products'"
        />

        <!-- Реальные заявки -->
        <AdminOrders
          v-else-if="activeSection === 'orders'"
          @new-count-change="handleNewCountChange"
        />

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
}

.avatar,
.topbar-avatar {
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

.admin-profile strong,
.admin-profile small {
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

.topbar-left,
.topbar-right {
  display: flex;
  align-items: center;
  gap: 14px;
}

.topbar-title,
.admin-name {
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

.demo-notice {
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
  margin-top: 23px;
  font-size: 26px;
  font-weight: 800;
}

.real-data-label,
.demo-label {
  margin-top: 9px;
  font-size: 11px;
}

.real-data-label {
  color: #388e5c;
}

.demo-label {
  color: #9b8d77;
}

.panel {
  min-width: 0;
  padding: 22px;
  background: white;
  border: 1px solid #ebe8e2;
  border-radius: 12px;
}

.analytics-grid {
  display: grid;
  grid-template-columns: 1.7fr 1fr;
  gap: 20px;
  margin-bottom: 20px;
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

.panel-heading span {
  color: #999;
  font-size: 11px;
}

.chart {
  width: 100%;
  height: 220px;
}

.chart-months {
  display: flex;
  justify-content: space-between;
  margin-top: 5px;
  color: #aaa;
  font-size: 10px;
}

.activity-item {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 16px 0;
  border-bottom: 1px solid #f0efeb;
  font-size: 12px;
}

.activity-dot {
  width: 9px;
  height: 9px;
  flex-shrink: 0;
  background: #bd603b;
  border-radius: 50%;
}

.orders-panel {
  margin-bottom: 20px;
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

th,
td {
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

  .analytics-grid {
    grid-template-columns: 1fr;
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

  .chart {
    height: 180px;
  }
}
</style>
