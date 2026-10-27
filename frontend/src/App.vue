

<script setup lang="ts">
import Header from './components/Header.vue'
import Hero from './components/Hero.vue'
import Categories from './components/Categories.vue'
import About from './components/About.vue'  
import Benefits from './components/Benefits.vue'
import Products from './components/Products.vue'
import Partners from './components/Partners.vue'
import Contacts from './components/Contacts.vue' 
import Footer from './components/Footer.vue'
import { ref, provide } from 'vue'
import RequestModal from './components/RequestModal.vue'

const requestOpen = ref(false)

function openRequest() {
  requestOpen.value = true
}

provide('openRequest', openRequest)

</script>

<template>
  <Header/>
  <main>
    <Hero/>
    <Categories/>
    <About/>
    <Benefits/>
    <Products/>
    <Partners/>
    <Contacts/>  
    <Footer/>
    <RequestModal
  :open="requestOpen"
  @close="requestOpen = false"
/>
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
  scroll-padding-top: 80px;
}
@media (prefers-reduced-motion: reduce) {
  html {
    scroll-behavior: auto;
  }
}
</style>