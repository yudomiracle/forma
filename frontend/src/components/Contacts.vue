
<script setup lang="ts">
import { usePageContent, safeContentLink } from '../siteContent'
const content = usePageContent()

import { inject } from 'vue'
import { useTranslate } from '../i18n/useTranslate'

const { tr } = useTranslate()

const openRequest = inject<(productName?: string) => void>('openRequest')
</script>


<template>
  <section id="contacts" class="contacts">
    <div class="contacts-container">

      <div class="contacts-info">
        <h2>{{ content('contacts', 'title', tr('Свяжитесь с нами')) }}</h2>

        <div class="contacts-item">
          <div class="contacts-icon">
            <i class="bi bi-geo-alt"></i>
          </div>
          <span>
            {{ content('contacts', 'address', tr('г. Астана, ул. Динмухамеда Конаева, 10')) }}
          </span>
        </div>

        <div class="contacts-item">
          <div class="contacts-icon">
            <i class="bi bi-telephone"></i>
          </div>
          <a :href="'tel:' + content('contacts', 'phone', '+7 727 000 00 00').replace(/[^+0-9]/g, '')">
            {{ content('contacts', 'phone', '+7 727 000 00 00') }}
          </a>
        </div>

        <div class="contacts-item">
          <div class="contacts-icon">
            <i class="bi bi-envelope"></i>
          </div>
          <a :href="'mailto:' + content('contacts', 'email', 'info@forma.kz')">
            {{ content('contacts', 'email', 'info@forma.kz') }}
          </a>
        </div>

        <div class="contacts-item">
          <div class="contacts-icon">
            <i class="bi bi-clock"></i>
          </div>
          <span>
            {{ content('contacts', 'hours', tr('Пн–Пт: 09:00–18:00, Сб: 10:00–16:00')) }}
          </span>
        </div>

        <div class="contacts-socials">
          <a v-if="safeContentLink(content('contacts', 'instagram'))" :href="safeContentLink(content('contacts', 'instagram'))" aria-label="Instagram">
            <i class="bi bi-instagram"></i>
          </a>

          <a v-if="safeContentLink(content('contacts', 'telegram'))" :href="safeContentLink(content('contacts', 'telegram'))" aria-label="Telegram">
            <i class="bi bi-telegram"></i>
          </a>
        </div>

        <button
          type="button"
          class="contacts-button"
          @click="openRequest?.()"
        >
          {{ tr('Оставить заявку') }}
          <i class="bi bi-arrow-right"></i>
        </button>
      </div>

      <div class="contacts-map">
        <iframe
          src="/map.html"
          :title="tr('Интерактивная карта 2ГИС')"
          loading="lazy"
        ></iframe>
      </div>

    </div>
  </section>
</template>


<style scoped>
.contacts {
  padding: 100px 3%;
  background: #fff;
}

.contacts-container {
  max-width: 1500px;
  margin: 0 auto;
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 60px;
  align-items: center;
}

.contacts-info h2 {
  font-size: 38px;
  font-weight: 700;
  color: #191919;
  margin: 0 0 40px;
}

.contacts-item {
  display: flex;
  align-items: center;
  gap: 18px;
  margin-bottom: 22px;
  font-size: 16px;
  color: #444;
}

.contacts-icon {
  width: 42px;
  height: 42px;
  border-radius: 50%;
  background: #edf2ff;
  color: #3158d8;
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
  font-size: 19px;
}

.contacts-item a {
  color: inherit;
  text-decoration: none;
  transition: color 0.3s ease;
}

.contacts-item a:hover {
  color: #3158d8;
}

.contacts-socials {
  display: flex;
  gap: 12px;
  margin: 30px 0;
}

.contacts-socials a {
  width: 42px;
  height: 42px;
  border: 1px solid #e5e5e5;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  color: #555;
  font-size: 18px;
  text-decoration: none;
  transition: all 0.3s ease;
}

.contacts-socials a:hover {
  background: #3158d8;
  border-color: #3158d8;
  color: #fff;
  transform: translateY(-3px);
}

.contacts-button {
  display: inline-flex;
  align-items: center;
  gap: 15px;
  padding: 16px 26px;
  background: #3158d8;
  color: #fff;
  border: none;
  border-radius: 12px;
  font-size: 15px;
  font-weight: 600;
  cursor: pointer;
  transition: background 0.3s ease, transform 0.3s ease;
}

.contacts-button:hover {
  background: #2445b5;
  transform: translateY(-3px);
}

.contacts-map {
  width: 100%;
  min-width: 0;
  height: 450px;
  border-radius: 18px;
  overflow: hidden;
  border: 1px solid #e8eaf0;
}

.contacts-map iframe {
  display: block;
  width: 100%;
  height: 100%;
  border: none;
}

/* Планшеты */
@media (max-width: 900px) {
  .contacts-container {
    grid-template-columns: 1fr;
    gap: 40px;
  }

  .contacts {
    padding: 70px 4%;
  }

  .contacts-map {
    height: 380px;
  }
}

/* Телефоны */
@media (max-width: 600px) {
  .contacts {
    padding: 55px 15px;
  }

  .contacts-info h2 {
    font-size: 28px;
    margin-bottom: 30px;
  }

  .contacts-item {
    font-size: 14px;
    gap: 12px;
  }

  .contacts-map {
    height: 300px;
    border-radius: 14px;
  }
}
</style>