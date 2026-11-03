
<script setup lang="ts">
import { computed, ref } from 'vue'
import AdminProducts from './pages/AdminProducts.vue'
import { adminLogout } from './api'

type Section =
  | 'overview'
  | 'products'
  | 'orders'
  | 'partners'
  | 'content'

const emit = defineEmits<{
  logout: []
}>()

const activeSection = ref<Section>('overview')
const mobileMenuOpen = ref(false)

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

const currentTitle = computed(() => {
  return menuItems.find(
    item => item.id === activeSection.value
  )?.label ?? 'Обзор'
})

function navigate(section: Section) {
  activeSection.value = section
  mobileMenuOpen.value = false
}

async function logout() {
  if (!window.confirm('Вы хотите выйти из админки FORMA?')) {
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

const stats = [
  {
    label: 'Новые заявки',
    value: '12',
    icon: 'bi-envelope',
    change: '+12%'
  },
  {
    label: 'Товаров в каталоге',
    value: '48',
    icon: 'bi-box-seam',
    change: '+4'
  },
  {
    label: 'Выручка',
    value: '4,8 млн ₸',
    icon: 'bi-cash-stack',
    change: '+18%'
  },
  {
    label: 'Конверсия',
    value: '8,4%',
    icon: 'bi-graph-up-arrow',
    change: '+2,1%'
  }
]

const orders = [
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

const activities = [
  'Получена новая заявка',
  'Добавлен товар в каталог',
  'Обновлена информация о товаре',
  'Изменён статус заявки'
]

const chartValues = [
  18, 23, 20, 32, 28, 43,
  37, 51, 47, 62, 59, 72
]

const chartPoints = computed(() => {
  return chartValues.map((value, index) => {
    const x = 30 + index * 53
    const y = 185 - value * 2

    return `${x},${y}`
  }).join(' ')
})
</script>

<template>
  <div class="admin-layout">
    <!-- Боковое меню -->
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
        </button>
      </nav>

      <!-- Нижняя часть меню -->
      <div class="sidebar-bottom">
        <div class="admin-profile">
          <div class="avatar">A</div>

          <div>
            <strong>Администратор</strong>
            <small>FORMA Admin</small>
          </div>
        </div>

        <!-- КНОПКА ВЫХОДА -->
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

    <!-- Затемнение на мобильном -->
    <div
      v-if="mobileMenuOpen"
      class="mobile-overlay"
      @click="mobileMenuOpen = false"
    ></div>

    <!-- Основная область -->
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
            <p>
              Управление интернет-каталогом FORMA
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

        <!-- Главная страница -->
        <template v-if="activeSection === 'overview'">
          <div class="demo-notice">
            Демонстрационные показатели.
            Реальную аналитику подключим через API.
          </div>

          <section class="stats-grid">
            <div
              v-for="stat in stats"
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

              <div class="stat-change">
                {{ stat.change }}
              </div>
            </div>
          </section>

          <section class="analytics-grid">
            <div class="panel chart-panel">
              <div class="panel-heading">
                <h2>Динамика заявок</h2>
                <span>Последние 12 месяцев</span>
              </div>

              <svg
                class="chart"
                viewBox="0 0 650 220"
                preserveAspectRatio="none"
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
            </div>

            <div class="panel activity-panel">
              <div class="panel-heading">
                <h2>Активность</h2>
              </div>

              <div
                v-for="(activity, index) in activities"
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
              <h2>Последние заявки</h2>

              <button
                type="button"
                class="text-button"
                @click="navigate('orders')"
              >
                Смотреть все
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
                    v-for="order in orders"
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

        <!-- Товары -->
        <AdminProducts
          v-else-if="activeSection === 'products'"
        />

        <!-- Остальные страницы -->
        <section
          v-else
          class="panel placeholder-page"
        >
          <i class="bi bi-tools"></i>

          <h2>
            Раздел «{{ currentTitle }}»
          </h2>

          <p>
            Подключим этот раздел к Go API
            на следующем этапе.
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

/* Sidebar */

.sidebar {
  position: fixed;
  inset: 0 auto 0 0;
  width: 235px;
  box-sizing: border-box;
  display: flex;
  flex-direction: column;
  padding: 25px 15px;
  background: #202622;
  color: white;
  z-index: 30;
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
  width: 38px;
  height: 38px;
  display: grid;
  place-items: center;
  background: #bd603b;
  border-radius: 10px;
  font-size: 23px;
  font-weight: 800;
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

/* Нижняя часть sidebar */

.sidebar-bottom {
  margin-top: auto;
  border-top: 1px solid #394039;
  padding-top: 20px;
}

.admin-profile {
  display: flex;
  align-items: center;
  gap: 11px;
  padding: 9px 10px 17px;
}

.avatar,
.topbar-avatar {
  width: 38px;
  height: 38px;
  display: grid;
  place-items: center;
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

.logout-btn i {
  font-size: 18px;
}

.logout-btn:hover {
  background: #39342e;
  color: white;
}

/* Main */

.main-area {
  width: calc(100% - 235px);
  margin-left: 235px;
  min-width: 0;
}

.topbar {
  height: 73px;
  box-sizing: border-box;
  display: flex;
  justify-content: space-between;
  align-items: center;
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

.topbar-title {
  font-size: 13px;
  font-weight: 600;
}

.admin-name {
  font-size: 12px;
  font-weight: 600;
}

.menu-toggle {
  display: none;
  border: 0;
  background: transparent;
  font-size: 25px;
}

.dashboard {
  padding: 32px;
  max-width: 1500px;
  margin: 0 auto;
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
  padding: 11px 14px;
  margin-bottom: 20px;
  border-radius: 8px;
  background: #fff9e9;
  color: #927344;
  font-size: 12px;
}

/* Statistics */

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

.stat-change {
  margin-top: 9px;
  color: #388e5c;
  font-size: 11px;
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
  border-collapse: collapse;
  min-width: 650px;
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
  font-size: 40px;
  color: #bd603b;
}

.placeholder-page h2 {
  margin-top: 17px;
}

.placeholder-page p {
  color: #888;
  font-size: 13px;
}

.mobile-overlay {
  display: none;
}

/* Tablet */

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

/* Mobile */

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
