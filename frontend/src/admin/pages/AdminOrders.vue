
<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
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

interface ErrorResponse {
  error?: {
    code?: string
    message?: string
    fields?: Record<string, string>
  }
}

const emit = defineEmits<{
  newCountChange: [count: number]
}>()

const orders = ref<Order[]>([])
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
})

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
    total.value = result.total
    page.value = result.page
    pageSize.value = result.page_size
    newCount.value = result.new_count

    emit('newCountChange', result.new_count)
  } catch (error) {
    console.error('Ошибка получения заявок:', error)
    errorMessage.value =
      'Не удалось загрузить заявки: ' + getErrorMessage(error)
  } finally {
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

async function openDetails(order: Order) {
  detailsOpen.value = true
  detailsLoading.value = true
  detailError.value = ''
  selectedOrder.value = order

  try {
    const data = await adminRequest<Order>(
      `/orders/${encodeURIComponent(order.id)}`
    )

    selectedOrder.value = data
  } catch (error) {
    detailError.value =
      'Не удалось обновить данные заявки: ' +
      getErrorMessage(error)
  } finally {
    detailsLoading.value = false
  }
}

function closeDetails() {
  if (actionLoading.value || notifying.value) return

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
    <div class="summary">
      <div class="summary-item">
        <span>Всего по фильтру</span>
        <strong>{{ total }}</strong>
      </div>

      <div class="summary-item">
        <span>Новые заявки во всей базе</span>
        <strong class="orange">{{ newCount }}</strong>
      </div>

      <button
        type="button"
        class="refresh-button"
        :disabled="loading"
        @click="loadOrders"
      >
        <i class="bi bi-arrow-clockwise"></i>
        Обновить
      </button>
    </div>

    <form class="filters" @submit.prevent="applyFilters">
      <label>
        Статус
        <select v-model="statusFilter">
          <option value="">Все статусы</option>
          <option value="new">Новые</option>
          <option value="in_progress">В работе</option>
          <option value="done">Завершённые</option>
          <option value="cancelled">Отменённые</option>
        </select>
      </label>

      <label>
        Дата с
        <input v-model="dateFrom" type="date" />
      </label>

      <label>
        Дата по
        <input v-model="dateTo" type="date" />
      </label>

      <div class="filter-actions">
        <button type="submit" class="primary-btn">
          Применить
        </button>
        <button type="button" class="secondary-btn" @click="resetFilters">
          Сбросить
        </button>
      </div>
    </form>

    <p v-if="errorMessage" class="error-message" role="alert">
      {{ errorMessage }}
    </p>

    <p v-if="successMessage" class="success-message" role="status">
      <i class="bi bi-check-circle"></i>
      {{ successMessage }}
    </p>

    <div class="table-container">
      <table>
        <thead>
          <tr>
            <th>Номер / дата</th>
            <th>Клиент</th>
            <th>Товар</th>
            <th>Сумма</th>
            <th>Статус</th>
            <th>Telegram</th>
            <th></th>
          </tr>
        </thead>

        <tbody>
          <tr v-if="loading">
            <td colspan="7" class="empty">Загружаем заявки...</td>
          </tr>

          <template v-else>
            <tr v-for="order in orders" :key="order.id">
              <td>
                <strong>{{ order.number }}</strong>
                <small>{{ formatDate(order.created_at) }}</small>
              </td>

              <td>
                <strong>{{ order.customer_name }}</strong>
                <a :href="contactHref(order.customer_phone)">
                  {{ order.customer_phone }}
                </a>
              </td>

              <td>{{ order.product_name || 'Общая заявка' }}</td>

              <td class="amount">
                {{ formatMoney(order.total) }}
              </td>

              <td>
                <span class="status-badge" :class="order.status">
                  {{ statusLabel(order.status) }}
                </span>
              </td>

              <td>
                <span :class="order.telegram_sent ? 'sent' : 'not-sent'">
                  {{ order.telegram_sent ? 'Отправлено' : 'Не отправлено' }}
                </span>
              </td>

              <td>
                <button
                  type="button"
                  class="details-button"
                  @click="openDetails(order)"
                >
                  Открыть
                </button>
              </td>
            </tr>

            <tr v-if="orders.length === 0">
              <td colspan="7" class="empty">
                Заявок по выбранным фильтрам нет
              </td>
            </tr>
          </template>
        </tbody>
      </table>
    </div>

    <div class="pagination">
      <span>
        {{ rangeStart }}–{{ rangeEnd }} из {{ total }}
      </span>

      <div class="pagination-buttons">
        <button
          type="button"
          :disabled="page <= 1 || loading"
          @click="changePage(-1)"
        >
          Назад
        </button>

        <span>{{ page }} / {{ totalPages }}</span>

        <button
          type="button"
          :disabled="page >= totalPages || loading"
          @click="changePage(1)"
        >
          Далее
        </button>
      </div>
    </div>

    <!-- Карточка заявки -->
    <div
      v-if="detailsOpen"
      class="modal-backdrop"
      @click.self="closeDetails"
    >
      <div
        class="order-modal"
        role="dialog"
        aria-modal="true"
        aria-labelledby="order-title"
      >
        <div class="modal-heading">
          <div>
            <h2 id="order-title">
              Заявка {{ selectedOrder?.number ?? '' }}
            </h2>
            <p v-if="selectedOrder">
              Создана {{ formatDate(selectedOrder.created_at) }}
            </p>
          </div>

          <button
            type="button"
            class="close-button"
            aria-label="Закрыть карточку"
            @click="closeDetails"
          >
            <i class="bi bi-x-lg"></i>
          </button>
        </div>

        <div v-if="detailsLoading" class="modal-loading">
          Загрузка карточки...
        </div>

        <div v-if="selectedOrder" class="modal-content">
          <p v-if="detailError" class="error-message" role="alert">
            {{ detailError }}
          </p>

          <div class="status-header">
            <span>Текущий статус</span>
            <span class="status-badge" :class="selectedOrder.status">
              {{ statusLabel(selectedOrder.status) }}
            </span>
          </div>

          <h3>Клиент</h3>

          <div class="detail-grid">
            <div>
              <span>Имя</span>
              <strong>{{ selectedOrder.customer_name }}</strong>
            </div>

            <div>
              <span>Телефон</span>
              <a :href="contactHref(selectedOrder.customer_phone)">
                {{ selectedOrder.customer_phone }}
              </a>
            </div>

            <div>
              <span>Email</span>
              <a
                v-if="selectedOrder.customer_email"
                :href="`mailto:${selectedOrder.customer_email}`"
              >
                {{ selectedOrder.customer_email }}
              </a>
              <strong v-else>—</strong>
            </div>

            <div>
              <span>Язык заявки</span>
              <strong>{{ selectedOrder.lang.toUpperCase() }}</strong>
            </div>
          </div>

          <h3>Товар и сумма</h3>

          <div class="detail-grid">
            <div>
              <span>Товар</span>
              <strong>
                {{ selectedOrder.product_name || 'Общая заявка' }}
              </strong>
            </div>

            <div>
              <span>Цена за единицу</span>
              <strong>{{ formatMoney(selectedOrder.product_price) }}</strong>
            </div>

            <div>
              <span>Количество</span>
              <strong>{{ selectedOrder.quantity }}</strong>
            </div>

            <div>
              <span>Общая сумма</span>
              <strong>{{ formatMoney(selectedOrder.total) }}</strong>
            </div>
          </div>

          <h3>Комментарий</h3>
          <p class="comment">
            {{ selectedOrder.comment || 'Комментарий не указан' }}
          </p>

          <h3>Управление заявкой</h3>

          <p class="hint">
            Статусы можно изменять только по правилам бэкенда.
            Завершённую или отменённую заявку повторно открыть нельзя.
          </p>

          <div class="status-actions">
            <button
              v-for="nextStatus in nextStatuses"
              :key="nextStatus"
              type="button"
              :disabled="actionLoading || detailsLoading"
              :class="nextStatus === 'cancelled' ? 'danger-btn' : 'primary-btn'"
              @click="changeStatus(nextStatus)"
            >
              {{
                actionLoading
                  ? 'Сохранение...'
                  : `Перевести: ${statusLabel(nextStatus)}`
              }}
            </button>

            <span v-if="nextStatuses.length === 0" class="final-status">
              Статус окончательный — изменение недоступно
            </span>
          </div>

          <h3>Уведомление Telegram</h3>

          <div class="telegram-row">
            <span :class="selectedOrder.telegram_sent ? 'sent' : 'not-sent'">
              {{
                selectedOrder.telegram_sent
                  ? 'Уведомление отправлено'
                  : 'Уведомление не отправлено'
              }}
            </span>

            <button
              type="button"
              class="secondary-btn"
              :disabled="notifying || detailsLoading"
              @click="notifyTelegram"
            >
              <i class="bi bi-send"></i>
              {{ notifying ? 'Отправляем...' : 'Отправить повторно' }}
            </button>
          </div>

          <div class="updated-at">
            Последнее изменение:
            {{ formatDate(selectedOrder.updated_at) }}
          </div>
        </div>
      </div>
    </div>
  </section>
</template>

<style scoped>
.admin-orders {
  width: 100%;
}

button, input, select {
  font: inherit;
}

button {
  cursor: pointer;
}

button:disabled {
  opacity: .5;
  cursor: not-allowed;
}

.summary {
  display: flex;
  gap: 16px;
  align-items: stretch;
  margin-bottom: 20px;
}

.summary-item {
  display: flex;
  flex-direction: column;
  gap: 10px;
  min-width: 180px;
  padding: 19px;
  background: #fff;
  border: 1px solid #ebe8e2;
  border-radius: 12px;
}

.summary-item span {
  color: #888;
  font-size: 12px;
}

.summary-item strong {
  font-size: 26px;
  color: #222922;
}

.summary-item strong.orange {
  color: #bd603b;
}

.refresh-button {
  margin-left: auto;
  align-self: center;
  display: flex;
  align-items: center;
  gap: 8px;
  border: 0;
  background: transparent;
  color: #bd603b;
  font-size: 12px;
}

.filters {
  display: flex;
  flex-wrap: wrap;
  align-items: end;
  gap: 12px;
  margin-bottom: 20px;
  padding: 18px;
  background: white;
  border: 1px solid #ebe8e2;
  border-radius: 12px;
}

.filters label {
  display: flex;
  flex-direction: column;
  gap: 7px;
  color: #777;
  font-size: 12px;
}

.filters select,
.filters input {
  padding: 11px;
  border: 1px solid #e6e2dc;
  border-radius: 8px;
  background: #fff;
  color: #222;
}

.filter-actions {
  display: flex;
  gap: 9px;
}

.primary-btn,
.secondary-btn,
.danger-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  padding: 11px 15px;
  border-radius: 8px;
  font-size: 12px;
  font-weight: 600;
}

.primary-btn {
  border: 0;
  color: #fff;
  background: #bd603b;
}

.secondary-btn {
  border: 1px solid #e6e2dc;
  color: #343b34;
  background: #fff;
}

.danger-btn {
  border: 1px solid #efcfc9;
  color: #b6473d;
  background: #fff3f1;
}

.success-message,
.error-message {
  padding: 13px;
  border-radius: 8px;
  font-size: 12px;
}

.success-message {
  background: #e7f5eb;
  color: #287e4b;
}

.error-message {
  background: #fff0ed;
  color: #b54237;
}

.table-container {
  width: 100%;
  overflow-x: auto;
  background: white;
  border: 1px solid #ebe8e2;
  border-radius: 12px;
}

table {
  width: 100%;
  min-width: 880px;
  border-collapse: collapse;
  text-align: left;
}

th, td {
  padding: 16px;
  border-bottom: 1px solid #f0eeea;
  font-size: 12px;
}

th {
  background: #faf9f7;
  color: #888;
  font-weight: 500;
}

td strong,
td small,
td a {
  display: block;
}

td small {
  margin-top: 7px;
  color: #999;
  font-size: 11px;
}

td a,
.detail-grid a {
  color: #bd603b;
  text-decoration: none;
  margin-top: 6px;
}

.amount {
  font-weight: 700;
}

.status-badge {
  display: inline-flex;
  align-items: center;
  padding: 7px 10px;
  border-radius: 20px;
  white-space: nowrap;
  font-size: 11px;
  font-weight: 600;
}

.status-badge.new {
  color: #a75b32;
  background: #fff1e4;
}

.status-badge.in_progress {
  color: #3e72a5;
  background: #eaf3ff;
}

.status-badge.done {
  color: #318452;
  background: #e5f5ea;
}

.status-badge.cancelled {
  color: #858585;
  background: #f1f0ee;
}

.sent {
  color: #318452;
  font-size: 11px;
}

.not-sent {
  color: #b95b42;
  font-size: 11px;
}

.details-button {
  padding: 9px 13px;
  border: 1px solid #e8ded8;
  border-radius: 7px;
  background: #fff;
  color: #bd603b;
}

.details-button:hover {
  background: #fff7f2;
}

.empty {
  padding: 36px;
  text-align: center;
  color: #999;
}

.pagination,
.pagination-buttons {
  display: flex;
  align-items: center;
  gap: 12px;
}

.pagination {
  justify-content: space-between;
  padding-top: 18px;
  color: #888;
  font-size: 12px;
}

.pagination-buttons button {
  padding: 9px 13px;
  border: 1px solid #e6e2dc;
  border-radius: 7px;
  background: white;
}

.modal-backdrop {
  position: fixed;
  inset: 0;
  z-index: 1000;
  display: grid;
  place-items: center;
  padding: 15px;
  background: rgba(20, 25, 22, .55);
}

.order-modal {
  width: 100%;
  max-width: 720px;
  max-height: 92vh;
  overflow-y: auto;
  background: white;
  border-radius: 14px;
  box-shadow: 0 20px 60px rgba(0,0,0,.18);
}

.modal-heading {
  position: sticky;
  top: 0;
  z-index: 1;
  display: flex;
  justify-content: space-between;
  align-items: start;
  gap: 16px;
  padding: 23px 25px;
  border-bottom: 1px solid #eee;
  background: white;
}

.modal-heading h2 {
  margin: 0;
  font-size: 21px;
}

.modal-heading p {
  margin: 7px 0 0;
  color: #999;
  font-size: 12px;
}

.close-button {
  padding: 5px;
  border: 0;
  background: transparent;
}

.modal-content {
  padding: 24px 25px 30px;
}

.modal-loading {
  padding: 16px 25px;
  color: #888;
  font-size: 12px;
}

.status-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 14px;
  background: #faf9f7;
  border-radius: 9px;
  font-size: 12px;
}

.modal-content h3 {
  margin: 28px 0 14px;
  font-size: 14px;
}

.detail-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 19px;
}

.detail-grid > div {
  display: flex;
  flex-direction: column;
  gap: 7px;
  min-width: 0;
  overflow-wrap: anywhere;
}

.detail-grid span {
  color: #999;
  font-size: 11px;
}

.detail-grid strong,
.detail-grid a {
  font-size: 13px;
}

.comment {
  white-space: pre-wrap;
  overflow-wrap: anywhere;
  background: #f9f8f5;
  padding: 15px;
  border-radius: 8px;
  font-size: 13px;
}

.hint,
.final-status {
  color: #888;
  font-size: 12px;
  line-height: 1.6;
}

.status-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
}

.telegram-row {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 12px;
}

.updated-at {
  margin-top: 28px;
  padding-top: 16px;
  border-top: 1px solid #eee;
  color: #999;
  font-size: 11px;
}

@media (max-width: 650px) {
  .summary {
    flex-wrap: wrap;
  }

  .summary-item {
    flex: 1;
    min-width: 120px;
  }

  .refresh-button {
    margin-left: 0;
  }

  .filters {
    flex-direction: column;
    align-items: stretch;
  }

  .filter-actions {
    flex-wrap: wrap;
  }

  .detail-grid {
    grid-template-columns: 1fr;
  }

  .telegram-row {
    align-items: flex-start;
    flex-direction: column;
  }

  .modal-heading,
  .modal-content {
    padding-left: 17px;
    padding-right: 17px;
  }
}
</style>
