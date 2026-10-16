
<script setup lang="ts">
import Header from './components/Header.vue'
import Hero from './components/Hero.vue'
import Categories from './components/Categories.vue'
import About from './components/About.vue'  
import Benefits from './components/Benefits.vue'
import Products from './components/Products.vue'

</script>

<template>
  <Header/>
  <main>
    <Hero/>
    <Categories/>
    <About/>
    <Benefits/>
    <Products/>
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

html {
  scroll-behavior: smooth;
}
</style>