
<script setup lang="ts">
import Header from './components/Header.vue'
import Hero from './components/Hero.vue'
import Categories from './components/Categories.vue'  

</script>

<template>
  <Header/>
  <main>
    <Hero/>
    <Categories/>
  </main>
</template>
<style>
body {
  margin: 0;
  font-family: 'Inter', sans-serif;
}

#app {
  width: 100%;
  min-height: 100vh;
  margin: 0;
  padding: 0;
}
</style>