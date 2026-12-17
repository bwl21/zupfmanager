<script setup lang="ts">
import UBreadcrumb from '@nuxt/ui/components/Breadcrumb.vue'
defineProps<{ section: 'Projects' | 'Songs'; title?: string }>()
</script>
<template>
  <UBreadcrumb
    :items="[
      { label: 'Dashboard', to: '/' },
      { label: section, to: '/' + section.toLowerCase() },
      { label: title || 'Details' },
    ]"
  />
</template>
