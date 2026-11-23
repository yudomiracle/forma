
<script setup lang="ts">
import { usePageContent } from '../siteContent'
const content = usePageContent()

import { computed } from 'vue'
import { useTranslate } from '../i18n/useTranslate'

const { tr } = useTranslate()

const icons = [
  'bi bi-award',
  'bi bi-truck',
  'bi bi-wrench',
  'bi bi-shield-check',
  'bi bi-building',
  'bi bi-headset'
]

const benefits = [
  {
    id: 1,
    title: 'Высокое качество',
    description: 'Проверенные производители и надёжные материалы для долгосрочной эксплуатации.'
  },
  {
    id: 2,
    title: 'Доставка',
    description: 'Доставка мебели по всему Казахстану в оговорённые сроки.'
  },
  {
    id: 3,
    title: 'Профессиональная сборка',
    description: 'Монтаж и сборка мебели опытными специалистами на объекте.'
  },
  {
    id: 4,
    title: 'Гарантия',
    description: 'Официальная гарантия на всю поставляемую продукцию.'
  },
  {
    id: 5,
    title: 'Комплексное оснащение',
    description: 'Мебель для всего офиса в единой концепции и стиле.'
  },
  {
    id: 6,
    title: 'Поддержка',
    description: 'Консультация менеджера и сопровождение проекта на всех этапах.'
  }
]

const benefitsWithIcons = computed(() =>
  benefits.map((benefit, index) => ({
    ...benefit,
    icon: icons[index] ?? 'bi bi-check-circle'
  }))
)
</script>




<template>
  <section class="benefits">
    <div class="benefits-container">
      <h2>{{ content('benefits', 'title', tr('Почему выбирают нас')) }}</h2>

      <div class="benefits-grid">
        <div
          v-for="benefit in benefitsWithIcons"
          :key="benefit.id"
          class="benefit-card"
        >
          <div class="benefit-icon">
            <i :class="benefit.icon" aria-hidden="true"></i>
          </div>

          <h3>{{ content('benefits', 'title' + (benefit.id - 1), tr(benefit.title)) }}</h3>
          <p>{{ content('benefits', 'description' + (benefit.id - 1), tr(benefit.description)) }}</p>
        </div>
      </div>
    </div>
  </section>
</template>



<style scoped>
/* Основная секция */
.benefits {
  padding: 110px 3%;
  background: #fafaf9;
  text-align: left;
}

.benefits-container {
  max-width: 1500px;
  margin: 0 auto;
}

/* Заголовок */
.benefits h2 {
  text-align: center;
  font-size: 38px;
  font-weight: 700;
  color: #191919;
  margin: 0 0 55px;
}

/* Сетка карточек */
.benefits-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 30px;
}

/* Карточка */
.benefit-card {
  background: #ffffff;
  padding: 35px;
  border: 1px solid #e0e0e0;
  border-radius: 14px;
  box-sizing: border-box;
  text-align: left;
  box-shadow: 0 4px 6px rgba(0, 0, 0, 0.1);
  transition:
    transform 0.3s ease,
    box-shadow 0.3s ease;
  min-height: 220px;
}

.benefit-card:hover {
  transform: translateY(-5px);
  box-shadow: 0 8px 24px rgba(0, 0, 0, 0.07);
}

/* Иконка */
.benefit-icon {
  width: 55px;
  height: 55px;
  background: #edf2ff;
  color: #3158d8;
  border-radius: 14px;
  display: flex;
  align-items: center;
  justify-content: center;
  margin-bottom: 24px;
}

.benefit-icon i {
  font-size: 25px;
}

/* Название преимущества */
.benefit-card h3 {
  font-size: 19px;
  font-weight: 700;
  color: #191919;
  margin: 0 0 14px;
}

/* Описание */
.benefit-card p {
  font-size: 15px;
  line-height: 1.7;
  color: #777777;
  margin: 0;
}

/* Планшеты */
@media (max-width: 900px) {
  .benefits {
    padding: 70px 4%;
  }

  .benefits-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 20px;
  }

  .benefit-card {
    padding: 25px;
    min-height: 200px;
  }
}

/* Телефоны */
@media (max-width: 600px) {
  .benefits {
    padding: 55px 15px;
  }

  .benefits h2 {
    font-size: 27px;
    margin-bottom: 35px;
  }

  .benefits-grid {
    grid-template-columns: 1fr;
    gap: 16px;
  }

  .benefit-card {
    min-height: auto;
    padding: 25px;
  }

  .benefit-card h3 {
    font-size: 18px;
  }

  .benefit-card p {
    font-size: 14px;
  }
}

/* Уменьшение анимаций */
@media (prefers-reduced-motion: reduce) {
  .benefit-card {
    transition: none;
  }

  .benefit-card:hover {
    transform: none;
  }
}
</style>
