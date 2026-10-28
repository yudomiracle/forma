
<template>
  <section id="our-products" class="products">
    <div class="products-container">
      <h2>{{ tr('Наши товары') }}</h2>

      <div class="products-filters">
        <button
          v-for="filter in filters"
          :key="filter"
          :class="{ active: activeFilter === filter }"
          @click="activeFilter = filter"
        >
          {{ tr(filter) }}
        </button>
      </div>

      <p v-if="productSearch.trim()" class="search-results">
        {{ tr('Результаты поиска') }}: «{{ productSearch }}»
        — {{ filteredProducts.length }} {{ tr('товаров') }}
      </p>

      <p
        v-if="!isLoading && !loadError && filteredProducts.length === 0"
        class="empty-products"
      ></p>

      <div class="products-grid">
        <div
          v-for="product in filteredProducts"
          :key="product.id"
          class="product-card"
        >
          <img
            :src="product.image"
            :alt="product.name"
            loading="lazy"
            @error="handleImageError"
          />

          <div class="product-info">
            <h3>{{ product.name }}</h3>
            <p>{{ product.description }}</p>

            <div class="product-bottom">
              <span class="product-price">
                {{ product.price.toLocaleString('ru-RU') }} ₸
              </span>

              <button
                class="order-button"
                @click="requestProduct(product)"
              >
                {{ tr('Заказать') }}
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { ref, computed, inject, watch, onMounted, type Ref } from 'vue'
import { useTranslate } from '../i18n/useTranslate'

const { tr, language } = useTranslate()

interface ApiProduct {
  id: string
  name: string
  description: string
  price: number
  image_url: string | null
}

interface Product {
  id: string
  name: string
  description: string
  price: number
  category: string
  image: string
}

const filters = [
  'Все',
  'Столы',
  'Кресла',
  'Переговорные',
  'Мягкая мебель',
  'Системы хранения'
]

const activeFilter = ref('Все')
const products = ref<Product[]>([])
const isLoading = ref(false)
const loadError = ref('')

const productSearch = inject<Ref<string>>(
  'productSearch',
  ref('')
)

const openRequest = inject<
  (productName?: string, productId?: string) => void
>('openRequest')

function detectCategory(name: string): string {
  const value = name.toLowerCase()

  if (/кресл|chair|椅|орындық/.test(value)) {
    return 'Кресла'
  }

  if (/переговор|meeting|会议|келіссөз/.test(value)) {
    return 'Переговорные'
  }

  if (/диван|sofa|沙发|мягк|жұмсақ/.test(value)) {
    return 'Мягкая мебель'
  }

  if (/шкаф|cabinet|storage|储物|сақтау/.test(value)) {
    return 'Системы хранения'
  }

  if (/стол|desk|table|桌|үстел/.test(value)) {
    return 'Столы'
  }

  return 'Все'
}

let requestVersion = 0

async function loadProducts() {
  const currentRequest = ++requestVersion

  isLoading.value = true
  loadError.value = ''

  try {
    const response = await fetch(
      `/api/products?lang=${encodeURIComponent(language.value)}`
    )

    if (!response.ok) {
      throw new Error(`HTTP ${response.status}`)
    }

    const data: unknown = await response.json()

    if (!Array.isArray(data)) {
      throw new Error('Invalid products response')
    }

    const loadedProducts: Product[] = (data as ApiProduct[]).map(
      product => ({
        id: product.id,
        name: product.name,
        description: product.description,
        price: product.price,
        category: detectCategory(product.name),
        image: product.image_url || '/images/chairs.png'
      })
    )

    if (currentRequest === requestVersion) {
      products.value = loadedProducts
    }
  } catch (error) {
    console.error('Failed to load products:', error)

    if (currentRequest === requestVersion) {
      products.value = []
      loadError.value = 'Не удалось загрузить товары.'
    }
  } finally {
    if (currentRequest === requestVersion) {
      isLoading.value = false
    }
  }
}

const filteredProducts = computed(() => {
  const query = productSearch.value.trim().toLocaleLowerCase()

  return products.value.filter(product => {
    const matchesCategory =
      activeFilter.value === 'Все' ||
      product.category === activeFilter.value

    const searchableText = [
      product.name,
      product.description,
      product.category,
      tr(product.category)
    ].join(' ').toLocaleLowerCase()

    const matchesSearch =
      !query || searchableText.includes(query)

    return matchesCategory && matchesSearch
  })
})

function requestProduct(product: Product) {
  openRequest?.(product.name, product.id)
}

function handleImageError(event: Event) {
  const image = event.target as HTMLImageElement
  const fallback = '/images/chairs.png'

  if (!image.src.endsWith(fallback)) {
    image.src = fallback
  }
}

onMounted(loadProducts)

watch(language, () => {
  activeFilter.value = 'Все'
  loadProducts()
})
</script>


<style scoped>
.products {
  padding: 90px 3%;
  background: #fff;
}

.products-container {
  max-width: 1500px;
  margin: 0 auto;
}

.products h2 {
  font-size: 38px;
  font-weight: 700;
  color: #191919;
  margin: 0 0 30px;
}

.products-filters {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
  margin-bottom: 35px;
}

.products-filters button {
  padding: 12px 24px;
  border: 1px solid #e5e5e5;
  border-radius: 25px;
  background: white;
  color: #333;
  font-family: inherit;
  font-size: 14px;
  cursor: pointer;

  transition:
    background-color 0.5s ease-in-out,
    color 0.5s ease-in-out,
    border-color 0.5s ease-in-out,
    transform 0.4s ease;
}

.products-filters button:hover {
  border-color: #3158d8;
  color: #3158d8;
  transform: translateY(-2px);
}

.products-filters button.active {
  background-color: #3158d8;
  border-color: #3158d8;
  color: white;
}

.products-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 25px;
}

.product-card {
  border: 1px solid #e8e8e8;
  border-radius: 14px;
  overflow: hidden;
  background: white;
  transition: transform 0.3s ease, box-shadow 0.3s ease;
}

.product-card:hover {
  transform: translateY(-5px);
  box-shadow: 0 10px 25px rgba(0, 0, 0, 0.08);
}

.product-card img {
  display: block;
  width: 100%;
  height: 280px;
  object-fit: cover;
}

.product-info {
  padding: 22px;
}

.product-info h3 {
  font-size: 18px;
  margin: 0 0 12px;
  color: #191919;
}

.product-info p {
  font-size: 14px;
  color: #777;
  line-height: 1.6;
  min-height: 45px;
  margin: 0 0 25px;
}

.product-bottom {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 10px;
}

.product-price {
  font-size: 18px;
  font-weight: 700;
  color: #191919;
}

.order-button {
  border: 1px solid #3158d8;
  border-radius: 25px;
  background: white;
  color: #3158d8;
  padding: 10px 20px;
  cursor: pointer;
  transition: 0.3s ease;
}

.order-button:hover {
  background: #3158d8;
  color: white;
}

@media (max-width: 900px) {
  .products-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .product-card img {
    height: 240px;
  }
}

@media (max-width: 600px) {
  .products {
    padding: 55px 15px;
  }

  .products h2 {
    font-size: 28px;
  }

  .products-grid {
    grid-template-columns: 1fr;
  }

  .product-card img {
    height: 260px;
  }

  .product-filters {
    gap: 8px;
  }

  .product-filters button {
    padding: 9px 15px;
    font-size: 12px;
  }
}

.search-results {
  margin: 0 0 20px;
  color: #555;
  font-size: 14px;
}

.empty-products {
  padding: 35px 20px;
  border-radius: 14px;
  background: #f6f8fc;
  color: #777;
  text-align: center;
  font-size: 15px;
}

</style>