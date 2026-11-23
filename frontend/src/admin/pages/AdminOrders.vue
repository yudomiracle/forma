<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { adminRequest } from '../api'

type OrderStatus =
  | 'new'
  | 'in_progress'
  | 'done'
  | 'cancelled'

type StatusFilter = OrderStatus | ''

interface Order {
  id: string
  number: string
  product_id: string | null
  product_name: string | null
  product_price: number | null
  quantity: number
  total: number | null
  customer_name: string
  customer_phone: string
  customer_email: string | null
  comment: string | null
  lang: string
  status: OrderStatus
  telegram_sent: boolean
  created_at: string
  updated_at: string
}

interface OrdersResponse {
  items: Order[]
  total: number
  page: number
  page_size: number
  new_count: number
}

const props = withDefaults(defineProps<{ externalSearch?: string; linkedOrderId?: string }>(), {
  externalSearch: ''
})
const emit = defineEmits<{
  newCountChange: [count: number]
  telegramSent: []
}>()

const orders = ref<Order[]>([])
const search = ref(props.externalSearch)
const activeTab = ref<'all' | OrderStatus>('all')
const MAX_SEARCH_PAGES = 50
const limitedResults = ref(false)
const statusCounts = ref<Record<OrderStatus, number>>({
  new: 0, in_progress: 0, done: 0, cancelled: 0
})
const searchLoading = ref(false)
watch(() => props.externalSearch, value => {
  search.value = value
  void applyFilters()
})
const selectedOrder = ref<Order | null>(null)

const page = ref(1)
const pageSize = ref(20)
const total = ref(0)
const newCount = ref(0)

const statusFilter = ref<StatusFilter>('')
const dateFrom = ref('')
const dateTo = ref('')

const loading = ref(false)
const detailsLoading = ref(false)
const actionLoading = ref(false)
const notifying = ref(false)

const errorMessage = ref('')
const successMessage = ref('')
const detailError = ref('')

const detailsOpen = ref(false)

const statuses: {
  value: OrderStatus
  label: string
}[] = [
  { value: 'new', label: 'Новая' },
  { value: 'in_progress', label: 'В работе' },
  { value: 'done', label: 'Завершена' },
  { value: 'cancelled', label: 'Отменена' }
]

const visibleOrders = computed(() => {
  const term = search.value.trim().toLocaleLowerCase()
  if (!term) return orders.value
  return orders.value.filter(order => [
    order.number, order.customer_name, order.customer_phone,
    order.customer_email || '', order.product_name || '',
    order.comment || ''
  ].join(' ').toLocaleLowerCase().includes(term))
})

const totalPages = computed(() =>
  Math.max(1, Math.ceil(total.value / pageSize.value))
)

const rangeStart = computed(() =>
  total.value === 0 ? 0 : (page.value - 1) * pageSize.value + 1
)

const rangeEnd = computed(() =>
  Math.min(page.value * pageSize.value, total.value)
)

const allowedTransitions: Record<OrderStatus, OrderStatus[]> = {
  new: ['in_progress', 'cancelled'],
  in_progress: ['done', 'cancelled'],
  done: [],
  cancelled: []
}

const nextStatuses = computed(() => {
  if (!selectedOrder.value) return []
  return allowedTransitions[selectedOrder.value.status]
})

onMounted(() => {
  void loadOrders()
  if (props.linkedOrderId) void openDetails(props.linkedOrderId)
})

function selectTab(tab: 'all' | OrderStatus) {
  activeTab.value = tab
  statusFilter.value = tab === 'all' ? '' : tab
  page.value = 1
  void loadOrders()
}

async function refreshCounts() {
  const statusValues: OrderStatus[] = ['new', 'in_progress', 'done', 'cancelled']
  await Promise.all(statusValues.map(async status => {
    try {
      const response = await adminRequest<OrdersResponse>(
        `/orders?page=1&status=${status}`
      )
      statusCounts.value[status] = response.total
    } catch (error) {
      console.warn('Счётчик заявок недоступен:', status, error)
    }
  }))
}

function exportCSV() {
  if (!visibleOrders.value.length) return
  const escapeCell = (value: unknown): string =>
    `"${String(value ?? '').replace(/"/g, '""')}"`
  const rows = [
    ['Номер', 'Дата', 'Клиент', 'Телефон', 'Email', 'Товар', 'Сумма', 'Статус'],
    ...visibleOrders.value.map(o => [
      o.number, formatDate(o.created_at), o.customer_name,
      o.customer_phone, o.customer_email, o.product_name,
      o.total, statusLabel(o.status)
    ])
  ]
  const csv = '\uFEFF' + rows.map(row => row.map(escapeCell).join(';')).join('\r\n')
  const blob = new Blob([csv], { type: 'text/csv;charset=utf-8' })
  const url = URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = url
  link.download = 'forma-orders.csv'
  link.click()
  URL.revokeObjectURL(url)
}

function getErrorMessage(error: unknown): string {
  if (error instanceof Error) return error.message
  return 'Неизвестная ошибка'
}

function statusLabel(status: OrderStatus): string {
  return statuses.find(item => item.value === status)?.label ?? status
}

function formatMoney(value: number | null): string {
  if (value === null) return '—'

  return new Intl.NumberFormat('ru-RU').format(value) + ' ₸'
}

function formatDate(value: string): string {
  if (!value) return '—'

  const date = new Date(value)

  if (Number.isNaN(date.getTime())) return value

  return new Intl.DateTimeFormat('ru-RU', {
    day: '2-digit',
    month: '2-digit',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit'
  }).format(date)
}

function isValidDateRange(): boolean {
  if (dateFrom.value && dateTo.value && dateFrom.value > dateTo.value) {
    errorMessage.value =
      'Дата начала не может быть позже даты окончания.'
    return false
  }

  return true
}

async function loadOrders() {
  if (!isValidDateRange()) return

  loading.value = true
  errorMessage.value = ''

  try {
    const params = new URLSearchParams({
      page: String(page.value)
    })

    if (statusFilter.value) {
      params.set('status', statusFilter.value)
    }

    if (dateFrom.value) {
      params.set('date_from', dateFrom.value)
    }

    if (dateTo.value) {
      params.set('date_to', dateTo.value)
    }

    const result = await adminRequest<OrdersResponse>(
      `/orders?${params.toString()}`
    )

    orders.value = result.items
    limitedResults.value = false
    // API не поддерживает поиск по клиенту. При поиске подгружаем
    // дополнительные страницы, максимум 1000 заявок.
    if (search.value.trim()) {
      searchLoading.value = true
      const numberOfPages = Math.ceil(result.total / result.page_size)
      const additionalPages = Math.min(numberOfPages, MAX_SEARCH_PAGES)
      const allOrders: Order[] = []
      for (let p = 1; p <= additionalPages; p++) {
        const scanParams = new URLSearchParams(params)
        scanParams.set('page', String(p))
        const scan = await adminRequest<OrdersResponse>(
          `/orders?${scanParams.toString()}`
        )
        allOrders.push(...scan.items)
      }
      orders.value = allOrders
      limitedResults.value = numberOfPages > MAX_SEARCH_PAGES
      searchLoading.value = false
    }
    total.value = result.total
    page.value = result.page
    pageSize.value = result.page_size
    newCount.value = result.new_count

    emit('newCountChange', result.new_count)
    await refreshCounts()
  } catch (error) {
    console.error('Ошибка получения заявок:', error)
    errorMessage.value =
      'Не удалось загрузить заявки: ' + getErrorMessage(error)
  } finally {
    searchLoading.value = false
    loading.value = false
  }
}

function applyFilters() {
  if (!isValidDateRange()) return

  page.value = 1
  void loadOrders()
}

function resetFilters() {
  statusFilter.value = ''
  activeTab.value = 'all'
  search.value = ''
  dateFrom.value = ''
  dateTo.value = ''
  page.value = 1
  void loadOrders()
}

function changePage(direction: number) {
  const next = page.value + direction

  if (next < 1 || next > totalPages.value) return

  page.value = next
  void loadOrders()
}

let detailRequest = 0

async function openDetails(order: Order | string) {
  const request = ++detailRequest
  const orderId = typeof order === 'string' ? order : order.id
  detailsOpen.value = true
  detailsLoading.value = true
  detailError.value = ''
  selectedOrder.value = typeof order === 'string' ? null : order

  try {
    const data = await adminRequest<Order>(
      `/orders/${encodeURIComponent(orderId)}`
    )

    if (request === detailRequest) selectedOrder.value = data
  } catch (error) {
    if (request !== detailRequest) return
    detailError.value =
      'Не удалось обновить данные заявки: ' +
      getErrorMessage(error)
  } finally {
    if (request === detailRequest) detailsLoading.value = false
  }
}

function closeDetails() {
  if (actionLoading.value || notifying.value) return

  detailRequest++
  detailsLoading.value = false
  detailsOpen.value = false
  selectedOrder.value = null
  detailError.value = ''
}

async function changeStatus(nextStatus: OrderStatus) {
  const order = selectedOrder.value

  if (!order || actionLoading.value) return

  if (!allowedTransitions[order.status].includes(nextStatus)) {
    detailError.value = 'Этот переход статуса недоступен.'
    return
  }

  const confirmed = window.confirm(
    `Изменить статус заявки ${order.number} на «${statusLabel(nextStatus)}»?`
  )

  if (!confirmed) return

  actionLoading.value = true
  detailError.value = ''

  try {
    const updated = await adminRequest<Order>(
      `/orders/${encodeURIComponent(order.id)}`,
      {
        method: 'PATCH',
        headers: {
          'Content-Type': 'application/json'
        },
        body: JSON.stringify({
          status: nextStatus
        })
      }
    )

    selectedOrder.value = updated
    successMessage.value =
      `Статус заявки ${updated.number} изменён на «${statusLabel(updated.status)}».`

    await loadOrders()
  } catch (error) {
    console.error('Ошибка изменения статуса:', error)
    detailError.value = getErrorMessage(error)
  } finally {
    actionLoading.value = false
  }
}

async function notifyTelegram() {
  const order = selectedOrder.value

  if (!order || notifying.value) return

  const confirmed = window.confirm(
    `Повторно отправить заявку ${order.number} в Telegram?`
  )

  if (!confirmed) return

  notifying.value = true
  detailError.value = ''

  try {
    const result = await adminRequest<{ telegram_sent: boolean }>(
      `/orders/${encodeURIComponent(order.id)}/notify`,
      {
        method: 'POST'
      }
    )

    if (!result.telegram_sent) {
      throw new Error('Сервер не подтвердил отправку уведомления.')
    }

    selectedOrder.value = {
      ...order,
      telegram_sent: true
    }

    successMessage.value =
      `Уведомление по заявке ${order.number} отправлено в Telegram.`

    emit('telegramSent')
    await loadOrders()
  } catch (error) {
    console.error('Ошибка Telegram:', error)
    detailError.value =
      'Не удалось отправить уведомление. ' + getErrorMessage(error)
  } finally {
    notifying.value = false
  }
}

function contactHref(phone: string): string {
  return `tel:${phone.replace(/[^\d+]/g, '')}`
}
</script>
<template>
  <section class="admin-orders">
    <div class="section-head">
      <div>
        <p class="eyebrow">Обращения клиентов и коммерческие предложения</p>
      </div>
      <div class="head-actions">
        <button class="light-btn" type="button" :disabled="!visibleOrders.length" @click="exportCSV">
          <i class="bi bi-download"></i> Экспорт CSV
        </button>
        <button class="accent-btn" type="button" @click="loadOrders">
          <i class="bi bi-arrow-clockwise"></i> Обновить заявки
        </button>
      </div>
    </div>

    <div class="metric-grid">
      <button type="button" class="metric-card" @click="selectTab('new')">
        <strong>{{ newCount }}</strong><small>Новые заявки</small>
      </button>
      <button type="button" class="metric-card" @click="selectTab('in_progress')">
        <strong>{{ statusCounts.in_progress }}</strong><small>В работе</small>
      </button>
      <button type="button" class="metric-card" @click="selectTab('done')">
        <strong>{{ statusCounts.done }}</strong><small>Завершены</small>
      </button>
      <button type="button" class="metric-card" @click="selectTab('cancelled')">
        <strong>{{ statusCounts.cancelled }}</strong><small>Отменены</small>
      </button>
    </div>

    <div class="tabs" role="group" aria-label="Тип заявок">
      <button :class="{ active: activeTab === 'all' }" type="button" @click="selectTab('all')">Все заявки</button>
      <button :class="{ active: activeTab === 'new' }" type="button" @click="selectTab('new')">Новые {{ newCount }}</button>
      <button :class="{ active: activeTab === 'in_progress' }" type="button" @click="selectTab('in_progress')">В работе</button>
      <button :class="{ active: activeTab === 'done' }" type="button" @click="selectTab('done')">Завершены</button>
      <button :class="{ active: activeTab === 'cancelled' }" type="button" @click="selectTab('cancelled')">Отменены</button>
    </div>

    <form class="filterbar" @submit.prevent="applyFilters">
      <div class="search-control"><i class="bi bi-search"></i>
        <input v-model="search" type="search" aria-label="Поиск заявок" placeholder="Поиск по имени, телефону, email, номеру, товару..." />
      </div>
      <select v-model="statusFilter" aria-label="Статус" @change="applyFilters">
        <option value="">Все статусы</option>
        <option value="new">Новые</option>
        <option value="in_progress">В работе</option>
        <option value="done">Завершены</option>
        <option value="cancelled">Отменены</option>
      </select>
      <input v-model="dateFrom" type="date" aria-label="Дата с" />
      <input v-model="dateTo" type="date" aria-label="Дата по" />
      <button class="light-btn" type="submit">Найти</button>
      <button class="reset-btn" type="button" @click="resetFilters" title="Очистить фильтры"><i class="bi bi-x-circle"></i></button>
    </form>
    <p v-if="searchLoading" class="notice">Поиск выполняется по доступным страницам...</p>
    <p v-if="limitedResults" class="notice">Поиск охватил первые 1 000 заявок. Для полного поиска нужен серверный параметр search.</p>
    <p v-if="errorMessage" class="error-message" role="alert">{{ errorMessage }}</p>
    <p v-if="successMessage" class="success-message" role="status">{{ successMessage }}</p>

    <div class="orders-content" :class="{ 'with-details': detailsOpen }">
      <section class="orders-list">
        <div class="list-heading"><h2>Последние обращения</h2><small>{{ search ? 'Результаты поиска' : `Показано ${visibleOrders.length} из ${total} заявок` }}</small></div>
        <div class="table-container desktop-table">
          <table>
            <thead><tr><th>№ / Дата</th><th>Клиент</th><th>Сумма, ₸</th><th>Статус</th><th></th></tr></thead>
            <tbody>
              <tr v-if="loading"><td colspan="5" class="empty">Загрузка заявок...</td></tr>
              <template v-else>
                <tr v-for="order in visibleOrders" :key="order.id" :class="{ selected: selectedOrder?.id === order.id && detailsOpen }" @click="openDetails(order)">
                  <td><strong>{{ order.number }}</strong><small>{{ formatDate(order.created_at) }}</small></td>
                  <td><strong>{{ order.customer_name }}</strong><small>{{ order.product_name || 'Общая заявка' }}</small></td>
                  <td class="amount">{{ formatMoney(order.total) }}</td>
                  <td><span class="status-badge" :class="order.status">{{ statusLabel(order.status) }}</span></td>
                  <td><button type="button" class="arrow-button" :aria-label="`Открыть заявку ${order.number}`" @click.stop="openDetails(order)"><i class="bi bi-arrow-right"></i></button></td>
                </tr>
                <tr v-if="!visibleOrders.length"><td colspan="5" class="empty">Заявок не найдено</td></tr>
              </template>
            </tbody>
          </table>
        </div>
        <div class="mobile-cards">
          <p v-if="loading">Загрузка заявок...</p>
          <button v-for="order in visibleOrders" :key="order.id" type="button" class="order-card" :class="{ selected: selectedOrder?.id === order.id && detailsOpen }" @click="openDetails(order)">
            <div class="card-top"><b>{{ order.number }}</b><span class="status-badge" :class="order.status">{{ statusLabel(order.status) }}</span></div>
            <strong>{{ order.customer_name }}</strong>
            <small>{{ order.product_name || 'Общая заявка' }}</small>
            <div class="card-bottom"><b>{{ formatMoney(order.total) }}</b><span>Открыть <i class="bi bi-arrow-right"></i></span></div>
            <small>{{ formatDate(order.created_at) }}</small>
          </button>
          <p v-if="!loading && !visibleOrders.length" class="empty">Заявок не найдено</p>
        </div>
        <div v-if="!search.trim()" class="pagination">
          <span>Страница {{ page }} из {{ totalPages }} · {{ rangeStart }}–{{ rangeEnd }} из {{ total }}</span>
          <div class="pagination-buttons"><button type="button" :disabled="page <= 1 || loading" @click="changePage(-1)">Назад</button><button type="button" :disabled="page >= totalPages || loading" @click="changePage(1)">Далее</button></div>
        </div>
      </section>

      <aside v-if="detailsOpen" class="order-detail" aria-label="Карточка заявки">
        <div class="detail-heading"><div><h2>Заявка {{ selectedOrder?.number }}</h2><small>{{ selectedOrder ? formatDate(selectedOrder.created_at) : '' }}</small></div><button type="button" class="close-detail" aria-label="Закрыть" @click="closeDetails"><i class="bi bi-x-lg"></i></button></div>
        <p v-if="detailsLoading" class="detail-loading">Обновление данных...</p>
        <p v-if="detailError" class="error-message" role="alert">{{ detailError }}</p>
        <template v-if="selectedOrder">
          <div class="detail-status"><span class="status-badge" :class="selectedOrder.status">{{ statusLabel(selectedOrder.status) }}</span><span>С сайта · {{ selectedOrder.lang.toUpperCase() }}</span></div>
          <div class="detail-block"><h3>КЛИЕНТ</h3><strong>{{ selectedOrder.customer_name }}</strong><a :href="contactHref(selectedOrder.customer_phone)">{{ selectedOrder.customer_phone }}</a><a v-if="selectedOrder.customer_email" :href="`mailto:${selectedOrder.customer_email}`">{{ selectedOrder.customer_email }}</a></div>
          <div class="detail-block"><h3>СОСТАВ ЗАЯВКИ</h3><div class="item-row"><div><strong>{{ selectedOrder.product_name || 'Общая заявка' }}</strong><small>{{ selectedOrder.quantity }} шт. × {{ formatMoney(selectedOrder.product_price) }}</small></div><strong>{{ formatMoney(selectedOrder.total) }}</strong></div><div class="detail-total"><span>Итого</span><b>{{ formatMoney(selectedOrder.total) }}</b></div></div>
          <div v-if="selectedOrder.comment" class="detail-block"><h3>КОММЕНТАРИЙ</h3><p class="comment">{{ selectedOrder.comment }}</p></div>
          <div class="detail-block"><h3>ОБРАБОТКА</h3><div class="status-actions"><button v-for="next in nextStatuses" :key="next" type="button" :class="next === 'cancelled' ? 'light-btn' : 'accent-btn'" :disabled="actionLoading || detailsLoading" @click="changeStatus(next)">{{ actionLoading ? 'Сохранение...' : `Перевести: ${statusLabel(next)}` }}</button><small v-if="!nextStatuses.length">Заявка закрыта для смены статуса</small></div></div>
          <div class="detail-block"><h3>TELEGRAM</h3><p class="telegram-status">{{ selectedOrder.telegram_sent ? 'Уведомление отправлено' : 'Уведомление не отправлено' }}</p><button type="button" class="light-btn full" :disabled="notifying || detailsLoading" @click="notifyTelegram">{{ notifying ? 'Отправка...' : 'Отправить уведомление повторно' }}</button></div>
          <small class="detail-updated">Обновлено: {{ formatDate(selectedOrder.updated_at) }}</small>
        </template>
      </aside>
    </div>
  </section>
</template>
<style scoped>
.admin-orders {
  color:#252924;
  width:100%
}

button,input,select {
  font:inherit
}

button {
  cursor:pointer
}

button:disabled {
  opacity:.5;
  cursor:not-allowed
}

.section-head,.head-actions,.metric-grid,.tabs,.filterbar,.pagination,.pagination-buttons,.detail-heading,.detail-status,.card-top,.card-bottom,.detail-total,.item-row {
  display:flex;
  align-items:center;
  gap:10px
}

.section-head {
  justify-content:space-between;
  flex-wrap:wrap;
  margin-bottom:22px
}

.eyebrow {
  color:#898a84;
  font-size:12px;
  margin:0
}

.head-actions {
  margin-left:auto
}

.accent-btn,.light-btn {
  border-radius:9px;
  padding:11px 14px;
  font-weight:600;
  font-size:12px
}

.accent-btn {
  border:0;
  background:#bd603b;
  color:white
}

.light-btn {
  border:1px solid #e7e3de;
  background:white;
  color:#252924
}

.metric-grid {
  display:grid;
  grid-template-columns:repeat(4,minmax(0,1fr));
  gap:10px;
  margin-bottom:20px
}

.metric-card {
  border:1px solid #ebe7e2;
  border-radius:10px;
  padding:20px 14px;
  text-align:left;
  background:white;
  display:flex;
  flex-direction:column;
  gap:9px
}

.metric-card strong {
  font-size:27px
}

.metric-card small {
  color:#93938d;
  font-size:11px
}

.tabs {
  border-bottom:1px solid #e7e1da;
  gap:25px;
  overflow-x:auto;
  margin-bottom:14px
}

.tabs button {
  white-space:nowrap;
  padding:13px 0;
  border:0;
  border-bottom:2px solid transparent;
  background:transparent;
  color:#898a86;
  font-size:11px
}

.tabs button.active {
  border-bottom-color:#bd603b;
  color:#262a24;
  font-weight:700
}

.filterbar {
  flex-wrap:wrap;
  margin-bottom:23px
}

.filterbar select,.filterbar input {
  background:white;
  border:1px solid #ebe8e2;
  border-radius:8px;
  padding:11px 10px;
  min-width:0;
  font-size:11px
}

.search-control {
  flex:1 1 230px;
  display:flex;
  align-items:center;
  gap:8px;
  background:white;
  border:1px solid #ebe8e2;
  border-radius:8px;
  padding:0 12px
}

.search-control input {
  width:100%;
  border:0;
  padding:12px 0;
  outline:0
}

.reset-btn {
  background:transparent;
  border:0;
  color:#999
}

.orders-content {
  display:grid;
  grid-template-columns:minmax(0,1fr);
  gap:20px;
  align-items:start
}

.orders-content.with-details {
  grid-template-columns:minmax(0,1.45fr) minmax(290px,.87fr)
}

.orders-list {
  min-width:0
}

.list-heading {
  margin-bottom:16px
}

.list-heading h2 {
  font-size:16px;
  margin:0 0 5px
}

.list-heading small {
  font-size:11px;
  color:#96958e
}

.table-container {
  overflow:auto;
  border-radius:10px;
  background:white;
  border:1px solid #eae7e2
}

table {
  width:100%;
  border-collapse:collapse;
  text-align:left
}

thead {
  background:#f0eeeb
}

th,td {
  padding:15px 11px;
  border-bottom:1px solid #ebe8e3;
  font-size:11px
}

th {
  font-weight:600;
  color:#777
}

.table-container tbody tr {
  cursor:pointer
}

.table-container tbody tr.selected,.table-container tbody tr:hover {
  background:#fcf5ef
}

.table-container tbody tr.selected {
  border-left:3px solid #bd603b
}

td strong,td small {
  display:block
}

td small {
  font-size:10px;
  color:#96958e;
  margin-top:6px
}

.amount {
  white-space:nowrap;
  font-weight:700
}

.arrow-button {
  border:0;
  background:transparent;
  color:#8c8b86
}

.status-badge {
  display:inline-flex;
  padding:7px 12px;
  border-radius:6px;
  font-size:10px;
  white-space:nowrap
}

.status-badge.new {
  background:#f7e9e1;
  color:#bd603b
}

.status-badge.in_progress {
  background:#eeeeeb;
  color:#666
}

.status-badge.done {
  background:#e8f2ea;
  color:#388456
}

.status-badge.cancelled {
  background:#f1eeee;
  color:#999
}

.empty {
  padding:28px;
  color:#92918b;
  text-align:center;
  font-size:12px
}

.pagination {
  justify-content:space-between;
  margin-top:18px;
  flex-wrap:wrap;
  font-size:11px;
  color:#94938d
}

.pagination-buttons button {
  border:1px solid #eae7e1;
  background:white;
  border-radius:7px;
  padding:8px 14px
}

.order-detail {
  min-width:0;
  border:1px solid #eee9e3;
  background:white;
  border-radius:12px;
  padding:19px;
  box-sizing:border-box
}

.detail-heading {
  justify-content:space-between
}

.detail-heading h2 {
  font-size:17px;
  margin:0 0 5px
}

.detail-heading small,.detail-updated {
  font-size:10px;
  color:#999
}

.close-detail {
  background:transparent;
  border:0
}

.detail-status {
  margin-top:16px;
  gap:10px;
  color:#9b9a95;
  font-size:11px
}

.detail-block {
  padding:17px 0;
  border-top:1px solid #eee9e3;
  margin-top:16px;
  display:flex;
  flex-direction:column;
  align-items:flex-start;
  gap:9px;
  font-size:12px
}

.detail-block h3 {
  font-size:10px;
  letter-spacing:.09em;
  color:#98958d;
  margin:0 0 2px
}

.detail-block a {
  color:#a45937;
  text-decoration:none
}

.detail-block strong {
  overflow-wrap:anywhere
}

.item-row {
  width:100%;
  justify-content:space-between;
  align-items:start
}

.item-row small {
  display:block;
  color:#999;
  margin-top:5px
}

.detail-total {
  width:100%;
  justify-content:space-between;
  border-top:1px solid #eee;
  padding-top:12px
}

.detail-total b {
  font-size:17px
}

.status-actions {
  display:flex;
  flex-wrap:wrap;
  gap:8px
}

.full {
  width:100%
}

.comment {
  white-space:pre-wrap;
  overflow-wrap:anywhere
}

.telegram-status {
  color:#617765
}

.detail-updated {
  display:block;
  margin-top:18px
}

.success-message,.error-message,.notice {
  padding:11px;
  border-radius:8px;
  margin:10px 0;
  font-size:11px
}

.success-message {
  background:#e9f6eb;
  color:#34744a
}

.error-message {
  background:#fff0ed;
  color:#ad422e
}

.notice {
  background:#fff8e8;
  color:#986d3b
}

.mobile-cards {
  display:none
}

.order-card {
  width:100%;
  text-align:left;
  background:#fff;
  border:1px solid #ebe7e1;
  border-radius:10px;
  padding:13px;
  display:flex;
  flex-direction:column;
  gap:9px
}

.order-card.selected {
  border-color:#bd603b
}

.order-card small {
  color:#96958e;
  font-size:10px
}

.card-top,.card-bottom {
  justify-content:space-between
}

.card-bottom {
  margin-top:8px;
  padding-top:11px;
  border-top:1px solid #ece7e2
}

.card-bottom b {
  font-size:17px
}

.card-bottom span {
  font-size:10px;
  color:#bd603b
}

@media(max-width:1250px) {
  .orders-content.with-details {
    grid-template-columns:minmax(0,1fr)
  }
  .order-detail {
    max-width:100%
  }
}

@media(max-width:750px) {
  .metric-grid {
    grid-template-columns:repeat(2,minmax(0,1fr))
  }
  .filterbar {
    display:grid;
    grid-template-columns:1fr 1fr
  }
  .filterbar .search-control {
    grid-column:1/-1
  }
  .desktop-table {
    display:none
  }
  .mobile-cards {
    display:flex;
    flex-direction:column;
    gap:10px
  }
  .head-actions {
    margin-left:0
  }
  .section-head {
    gap:10px
  }
  .orders-content.with-details {
    grid-template-columns:minmax(0,1fr)
  }
  .order-detail {
    order:-1
  }
  .tabs {
    gap:18px
  }
  .metric-card {
    padding:15px
  }
  .metric-card strong {
    font-size:23px
  }
}

@media(max-width:440px) {
  .filterbar {
    grid-template-columns:1fr 1fr
  }
  .head-actions {
    width:100%
  }
  .head-actions button {
    flex:1
  }
  .filterbar select {
    max-width:100%
  }
  .pagination {
    gap:12px
  }
}
</style>
