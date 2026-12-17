<script setup lang="ts">
import { ref } from 'vue'
import { RouterView, useRoute } from 'vue-router'
import UApp from '@nuxt/ui/components/App.vue'
import UContainer from '@nuxt/ui/components/Container.vue'
import AppHeader from './components/Layout/AppHeader.vue'

const route = useRoute()
const stoppedFolder = ref('')
</script>

<template>
  <UApp>
    <main
      v-if="stoppedFolder"
      class="max-w-xl mx-auto p-8 my-16 bg-default rounded-xl border border-default"
      role="status"
    >
      <h1 class="text-xl font-bold text-highlighted">Server gestoppt</h1>
      <p class="my-4 break-all font-mono text-sm">{{ stoppedFolder }}</p>
      <p>
        Du kannst diesen Tab schließen. Zum Neustart wähle im Finder den Ordner und dann
        „Schnellaktionen → Zupfmanager starten“.
      </p>
    </main>
    <template v-else>
      <AppHeader @stopped="stoppedFolder = $event" />
      <UContainer as="main" class="max-w-none py-8 sm:py-10">
        <RouterView :key="route.fullPath" />
      </UContainer>
    </template>
  </UApp>
</template>
