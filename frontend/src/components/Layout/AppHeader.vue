<script setup lang="ts">
import UBadge from '@nuxt/ui/components/Badge.vue'
import UButton from '@nuxt/ui/components/Button.vue'
import UContainer from '@nuxt/ui/components/Container.vue'
import UIcon from '@nuxt/ui/components/Icon.vue'
import ULink from '@nuxt/ui/components/Link.vue'
import UTooltip from '@nuxt/ui/components/Tooltip.vue'
import { useQuery } from '@tanstack/vue-query'
import { useRoute } from 'vue-router'
import { ref } from 'vue'
import { useToast } from '@nuxt/ui/composables/useToast'

const route = useRoute()
const toast = useToast()
const links = [
  { to: '/', label: 'Dashboard', icon: 'i-lucide-layout-dashboard' },
  { to: '/projects', label: 'Projects', icon: 'i-lucide-folders' },
  { to: '/songs', label: 'Songs', icon: 'i-lucide-music-2' },
  { to: '/import', label: 'Import', icon: 'i-lucide-import' },
]
const { data } = useQuery({
  queryKey: ['version'],
  queryFn: async (): Promise<{ working_dir: string; version: string; git_commit?: string }> => {
    const response = await fetch('/api/version')
    if (!response.ok) throw new Error(response.statusText)
    return response.json()
  },
})
const isOpening = ref(false)
async function openInFileExplorer() {
  isOpening.value = true
  try {
    const response = await fetch('/api/open-directory', { method: 'POST' })
    if (!response.ok) throw new Error(response.statusText)
  } catch {
    toast.add({ title: 'Unable to open working directory', color: 'error' })
  } finally {
    isOpening.value = false
  }
}
</script>

<template>
  <header class="sticky top-0 z-30 bg-default border-b border-default">
    <UContainer class="max-w-none flex flex-wrap items-center gap-x-8 gap-y-3 py-4">
      <ULink
        to="/"
        class="flex items-center gap-2.5 text-xl tracking-tight font-bold text-highlighted"
      >
        <span class="grid place-items-center size-9 rounded-xl bg-primary text-white">
          <UIcon name="i-lucide-music" class="size-5" />
        </span>
        Zupfmanager
      </ULink>
      <nav
        aria-label="Main"
        class="order-last w-full flex justify-between gap-1 lg:order-none lg:w-auto"
      >
        <UButton
          v-for="link in links"
          :key="link.to"
          :to="link.to"
          :icon="link.icon"
          :active="route.path === link.to || route.path.startsWith(link.to + '/')"
          variant="ghost"
          color="neutral"
          active-color="primary"
          active-variant="soft"
          class="flex-col sm:flex-row text-xs sm:text-sm px-2 sm:px-3"
        >
          {{ link.label }}
        </UButton>
      </nav>
      <div v-if="data" class="ml-auto flex items-center gap-2 min-w-0">
        <UTooltip v-if="data.working_dir" :text="data.working_dir">
          <UButton
            color="neutral"
            variant="ghost"
            icon="i-lucide-folder-open"
            aria-label="Open working directory"
            :loading="isOpening"
            @click="openInFileExplorer"
          >
            <span class="hidden xl:block truncate max-w-48 text-xs font-mono">{{
              data.working_dir
            }}</span>
          </UButton>
        </UTooltip>
        <UBadge color="neutral" variant="subtle" size="sm"
          >{{ data.version }} {{ data.git_commit?.slice(0, 7) }}</UBadge
        >
      </div>
    </UContainer>
  </header>
</template>
