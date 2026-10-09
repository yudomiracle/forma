<script setup lang="ts">
import { ref } from 'vue'
const search = ref('')
</script>

<template>
  <header class="header">
    <a href="#" class="logo">forma<span>.</span></a>

    <nav class="navigation">
      <a href="#about">О компании</a>
      <a href="#products">Товары</a>
      <a href="#partners">Партнёры</a>
      <a href="#contacts">Контакты</a>
    </nav>

    <input v-model="search" type="search" placeholder="Поиск" class="search"/>

    <a href="tel:+77270000000" class="phone">
      +7 727 000 00 00
    </a>

    <select class="language" aria-label="Язык">
      <option>RU</option>
      <option>KZ</option>
      <option>EN</option>
      <option>CN</option>
    </select>

    <a href="#contacts" class="request-btn">
      Оставить заявку
    </a>
  </header>
</template>

<style scoped>
.header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 20px;
  padding: 15px 3.3%;
  background: #fff;
}

.logo {
  font-size: 25px;
  font-weight: 800;
  color: #191919;
  text-decoration: none;
}

.logo span {
  color: #345bd6;
}

.navigation {
  display: flex;
  gap: 32px;
}

.navigation a,
.phone {
  color: #333;
  font-size: 14px;
  text-decoration: none;
  white-space: nowrap;
}

.search {
  width: 200px;
  padding: 12px;
  border: 1px solid #e5e5e5;
  border-radius: 10px;
}

.language {
  padding: 12px;
  border: 1px solid #e5e5e5;
  border-radius: 12px;
  background: white;
}

.request-btn {
  padding: 13px 20px;
  border-radius: 12px;
  background: #345bd6;
  color: white;
  text-decoration: none;
  white-space: nowrap;
  font-size: 14px;
  font-weight: 600;
}
</style>
