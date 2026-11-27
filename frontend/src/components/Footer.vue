<script setup lang="ts">
import { usePageContent, safeContentLink } from '../siteContent'
const content = usePageContent()

import { useTranslate } from '../i18n/useTranslate'

const { tr, language } = useTranslate()
const adminLabel = { ru: 'Вход в админку', kk: 'Әкімші панеліне кіру', en: 'Admin sign in', zh: '管理员登录' }
import { languagePath } from '../i18n/siteRoutes'
</script>

<template>
  <footer class="footer">
    <div class="footer-container">
      <div class="footer-grid">

        <!-- Логотип и описание -->
        <div class="footer-brand">
          <a href="#" class="footer-logo">
            <span class="logo-icon">
              <i class="bi bi-box"></i>
            </span>
            <span>forma.</span>
          </a>

          <p>
            {{ content('contacts', 'footer', tr('Современная офисная мебель для корпоративных пространств Казахстана.')) }}
          </p>

          <div class="footer-socials">
            <a v-if="safeContentLink(content('contacts', 'instagram'))" :href="safeContentLink(content('contacts', 'instagram'))" aria-label="Instagram">
              <i class="bi bi-instagram"></i>
            </a>
            <a v-if="safeContentLink(content('contacts', 'telegram'))" :href="safeContentLink(content('contacts', 'telegram'))" aria-label="Telegram">
              <i class="bi bi-telegram"></i>
            </a>
          </div>
        </div>

        <!-- Навигация -->
        <div class="footer-column">
          <h3>{{ tr('НАВИГАЦИЯ') }}</h3>
          <a href="#about">{{ tr('О компании') }}</a>
          <a href="#products">{{ tr('Товары') }}</a>
          <a href="#partners">{{ tr('Партнёры') }}</a>
          <a href="#contacts">{{ tr('Контакты') }}</a>
        </div>

        <!-- Контакты -->
        <div class="footer-column">
          <h3>{{ tr('КОНТАКТЫ') }}</h3>

          <p>
            {{ content('contacts', 'address', tr('г. Астана, ул. Конаева, 10')) }}
          </p>

          <a :href="'tel:' + content('contacts', 'phone', '+7 727 000 00 00').replace(/[^+0-9]/g, '')">
            {{ content('contacts', 'phone', '+7 727 000 00 00') }}
          </a>

          <a :href="'mailto:' + content('contacts', 'email', 'info@forma.kz')">
            {{ content('contacts', 'email', 'info@forma.kz') }}
          </a>

          <p>
            {{ content('contacts', 'hours', tr('Пн–Пт: 09:00–18:00, Сб: 10:00–16:00')) }}
          </p>
        </div>

        <!-- Юридическая информация -->
        <div class="footer-column">
          <h3>LEGAL</h3>

          <a :href="languagePath(language, true)">
            {{ tr('Политика конфиденциальности') }}
          </a>
        </div>

      </div>

      <div class="footer-bottom">
        <p>
          © 2026 Forma. {{ tr('Все права защищены.') }}
        </p>
        <a class="footer-admin" href="/admin">{{ adminLabel[language] }}</a>
      </div>
    </div>
  </footer>
</template>


<style scoped>
.footer {
  background: #1b1b1b;
  color: #a5a5a5;
  padding: 65px 3% 30px;
}

.footer-container {
  max-width: 1500px;
  margin: 0 auto;
}

.footer-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 45px;
  padding-bottom: 55px;
}

.footer-logo {
  display: inline-flex;
  align-items: center;
  gap: 10px;
  color: #fff;
  text-decoration: none;
  font-size: 25px;
  font-weight: 700;
}

.logo-icon {
  width: 36px;
  height: 36px;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 10px;
  background: #303030;
  font-size: 20px;
}

.footer-brand p {
  font-size: 14px;
  line-height: 1.8;
  max-width: 260px;
  margin: 20px 0;
}

.footer-socials {
  display: flex;
  gap: 10px;
}

.footer-socials a {
  width: 36px;
  height: 36px;
  border-radius: 10px;
  background: #303030;
  display: flex;
  align-items: center;
  justify-content: center;
  color: #aaa;
  text-decoration: none;
  transition: all 0.3s ease;
}

.footer-socials a:hover {
  background: #3158d8;
  color: white;
  transform: translateY(-3px);
}

.footer-column {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 15px;
}

.footer-column h3 {
  font-size: 12px;
  font-weight: 600;
  color: #777;
  margin: 5px 0 8px;
}

.footer-column a,
.footer-column p {
  font-size: 14px;
  color: #aaa;
  text-decoration: none;
  line-height: 1.6;
  margin: 0;
}

.footer-column a {
  transition: color 0.3s ease;
}

.footer-column a:hover {
  color: white;
}

.footer-bottom {
  display: flex;
  flex-wrap: wrap;
  justify-content: space-between;
  gap: 12px;
  border-top: 1px solid #333;
  padding-top: 25px;
}

.footer-admin {
  color: #bcbcbc;
  font-size: 13px;
  text-decoration: underline;
  text-underline-offset: 3px;
}

.footer-admin:hover {
  color: white;
}

.footer-bottom p {
  font-size: 13px;
  color: #777;
  margin: 0;
}

@media (max-width: 900px) {
  .footer-grid {
    grid-template-columns: repeat(2, 1fr);
    gap: 40px;
  }
}

@media (max-width: 550px) {
  .footer {
    padding: 50px 20px 25px;
  }

  .footer-grid {
    grid-template-columns: 1fr;
    gap: 35px;
    padding-bottom: 40px;
  }
}
</style>
