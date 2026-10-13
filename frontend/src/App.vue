
<script setup lang="ts">
import Header from './components/Header.vue'
import Hero from './components/Hero.vue'
</script>

<template>
  <Header/>
  <main>
    <Hero/>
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