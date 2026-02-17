<template>
  <nav class="flex items-center space-x-2 text-sm text-gray-500 mb-4">
    <RouterLink to="/" class="hover:text-gray-700">Dashboard</RouterLink>
    <template v-for="(crumb, index) in breadcrumbs" :key="crumb.path">
      <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 5l7 7-7 7" />
      </svg>
      <RouterLink v-if="index < breadcrumbs.length - 1" :to="crumb.path" class="hover:text-gray-700">{{ crumb.label }}</RouterLink>
      <span v-else class="text-gray-700 font-medium">{{ crumb.label }}</span>
    </template>
  </nav>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRoute, RouterLink } from 'vue-router'

const route = useRoute()

const segmentLabels: Record<string, string> = {
  projects: 'Projekte',
  songs: 'Songs',
  import: 'Import',
}

const breadcrumbs = computed(() => {
  const segments = route.path.split('/').filter(Boolean)
  const crumbs: { path: string; label: string }[] = []

  let currentPath = ''
  for (const segment of segments) {
    currentPath += `/${segment}`
    const label = segmentLabels[segment]

    if (label) {
      crumbs.push({ path: currentPath, label })
    } else {
      const parentSegment = segments[segments.indexOf(segment) - 1]
      if (parentSegment === 'projects') {
        crumbs.push({ path: currentPath, label: `Projekt #${segment}` })
      } else if (parentSegment === 'songs') {
        crumbs.push({ path: currentPath, label: `Song #${segment}` })
      } else {
        crumbs.push({ path: currentPath, label: segment })
      }
    }
  }

  return crumbs
})
</script>
