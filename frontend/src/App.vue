<script setup lang="ts">
import { RouterView, useRoute } from 'vue-router'
import UApp from '@nuxt/ui/components/App.vue'
import UContainer from '@nuxt/ui/components/Container.vue'
import AppHeader from './components/Layout/AppHeader.vue'

const route = useRoute()
</script>

<template>
  <UApp>
    <AppHeader />
    <UContainer as="main" class="max-w-none py-8 sm:py-10">
      <RouterView :key="route.fullPath" />
    </UContainer>
  </UApp>
</template>
