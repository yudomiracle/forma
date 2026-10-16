<script setup lang="ts">
interface Category {
  id: number
  name: string
  image: string
}

const categories: Category[] = [
  { id: 1, name: 'Кабинет руководителей', image: '/images/executive.png' },
  { id: 2, name: 'Рабочие места', image: '/images/workstations.png' },
  { id: 3, name: 'Офисные кресла', image: '/images/chairs.png' },
  { id: 4, name: 'Переговорные', image: '/images/meeting.png' },
  { id: 5, name: 'Мягкая мебель', image: '/images/sofas.png' },
  { id: 6, name: 'Системы хранения', image: '/images/storage.png' } ]

</script>


<template>
  <section id="products" class="categories">
    <h2>Категории товаров</h2>

    <div class="categories-grid">

      <a
        v-for="category in categories"
        :key="category.id"
        href="#contacts"
        class="category-card"
      >
        <img :src="category.image" :alt="category.name">

        <div class="category-info">
          <h3>{{ category.name }}</h3>
          <p>Оставить заявку →</p>
        </div>
      </a>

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
  transition: transform 0.3s ease, box-shadow 0.3s ease;
  position: relative;
  aspect-ratio: 3 / 2;
  border-radius: 12px;
  overflow: hidden;
  text-decoration: none;
}

.category-card img {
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
  background: linear-gradient(transparent 40%, rgba(0,0,0,0.65));
}

.category-card:hover {
  transform: translateY(-6px);
  box-shadow: 0 10px 25px rgba(0, 0, 0, 0.12);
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
  margin-bottom: 8px;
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

