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

    <div class="search-box">
      <i class="bi bi-search"></i>
      <input v-model="search" type="search" placeholder="Поиск" class="search" />
    </div>

  <div class="header-right">
    <a href="tel:+77270000000" class="phone">
      <i class="bi bi-telephone"></i>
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
  </div>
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
  display: inline-flex;
  align-items: center;
  gap: 8px;
  color: #333;
  font-size: 17px;
  text-decoration: none;
  white-space: nowrap;
  padding: 12px 0;
}

.search-box {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 0 12px;
  border: 1px solid #e5e5e5;
  border-radius: 10px;
}

.search-box i {
  color: #888;
  font-size: 16px;
}

.search {
  width: 200px;
  height: 42px;
  border: none;
  outline: none;
  padding: 0;
  background: transparent;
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

.header-right {
  display: flex;
  align-items: center;
  gap: 40px;
}

</style>
