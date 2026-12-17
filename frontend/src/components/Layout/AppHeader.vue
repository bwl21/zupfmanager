<script setup lang="ts">
import UBadge from '@nuxt/ui/components/Badge.vue'
import UButton from '@nuxt/ui/components/Button.vue'
import UContainer from '@nuxt/ui/components/Container.vue'
import UIcon from '@nuxt/ui/components/Icon.vue'
import ULink from '@nuxt/ui/components/Link.vue'
import UTooltip from '@nuxt/ui/components/Tooltip.vue'
import { useQuery } from '@tanstack/vue-query'
import { useRoute } from 'vue-router'
import { defineAsyncComponent, ref } from 'vue'
import { useToast } from '@nuxt/ui/composables/useToast'

import UModal from '@nuxt/ui/components/Modal.vue'

const ConnectedTabs = defineAsyncComponent(() => import('./ConnectedTabs.vue'))
const emit = defineEmits<{ stopped: [folder: string] }>()
const tabs = ref<InstanceType<typeof ConnectedTabs>>()
const confirmStop = ref(false)
const stopping = ref(false)
const route = useRoute()
const toast = useToast()
const links = [
  { to: '/', label: 'Dashboard', icon: 'i-lucide-layout-dashboard' },
  { to: '/projects', label: 'Projects', icon: 'i-lucide-folders' },
  { to: '/songs', label: 'Songs', icon: 'i-lucide-music-2' },
  { to: '/import', label: 'Import', icon: 'i-lucide-import' },
  { to: '/handbuch', label: 'Handbuch', icon: 'i-lucide-book-open' },
]
const { data } = useQuery({
  queryKey: ['version'],
  staleTime: Infinity, // Never adopt a new instance in an old tab.
  queryFn: async (): Promise<{
    working_dir: string
    version: string
    git_commit?: string
    instance_id?: string
  }> => {
    const response = await fetch('/api/version')
    if (!response.ok) throw new Error(response.statusText)
    return response.json()
  },
})
async function stopServer() {
  const instance = data.value
  if (!instance?.instance_id || stopping.value) return
  confirmStop.value = false
  stopping.value = true
  try {
    const response = await fetch('/api/shutdown', {
      method: 'POST',
      headers: { 'X-Zupfmanager-Instance': instance.instance_id },
    })
    if (response.status === 202) emit('stopped', instance.working_dir)
    else if (response.status === 409)
      toast.add({ title: 'Ein Build läuft. Warte, bis er abgeschlossen ist.', color: 'warning' })
    else
      toast.add({
        title: 'Server nicht gestoppt. Lade die Seite neu und prüfe den Arbeitsordner.',
        color: 'error',
      })
  } catch {
    toast.add({ title: 'Der Server ist nicht erreichbar.', color: 'error' })
  } finally {
    stopping.value = false
  }
}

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
    <UContainer class="max-w-none flex flex-wrap items-center gap-x-4 gap-y-3 py-4 print:hidden">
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
        class="order-last w-full flex justify-between gap-1 xl:order-none xl:w-auto"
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
          class="flex-col sm:flex-row text-[11px] sm:text-sm px-1 sm:px-2"
        >
          {{ link.label }}
        </UButton>
      </nav>
      <div v-if="data" class="ml-auto flex items-center gap-0 sm:gap-1 min-w-0">
        <UTooltip v-if="data.working_dir" :text="data.working_dir">
          <UButton
            color="neutral"
            variant="ghost"
            icon="i-lucide-folder-open"
            aria-label="Open working directory"
            :loading="isOpening"
            @click="openInFileExplorer"
          >
            <span class="hidden lg:block truncate max-w-24 2xl:max-w-48 text-xs font-mono">{{
              data.working_dir.split('/').pop() || data.working_dir
            }}</span>
          </UButton>
        </UTooltip>
        <UBadge color="neutral" variant="subtle" size="sm" class="hidden sm:inline-flex"
          >{{ data.version }} {{ data.git_commit?.slice(0, 7) }}</UBadge
        >
        <ConnectedTabs
          v-if="data.instance_id"
          ref="tabs"
          :instance="data.instance_id"
          @stopped="emit('stopped', data.working_dir)"
        />
        <UTooltip v-if="data.instance_id" text="Server stoppen">
          <UButton
            aria-label="Server stoppen"
            icon="i-lucide-power"
            color="error"
            variant="ghost"
            :loading="stopping"
            @click="confirmStop = true"
          >
            <span class="hidden lg:inline">Server stoppen</span>
          </UButton>
        </UTooltip>
        <UModal
          v-model:open="confirmStop"
          title="Server stoppen"
          description="Zupfmanager für diesen Arbeitsordner beenden?"
        >
          <template #body>
            <p class="font-mono break-all text-sm">{{ data.working_dir }}</p>
            <p role="status" class="mt-4 whitespace-pre-line break-words font-medium">
              {{ tabs?.warning ?? 'Die Anzahl verbundener Tabs ist unbekannt.' }}
            </p>
            <p class="mt-2 text-sm text-muted">Andere Arbeitsordner bleiben geöffnet.</p>
          </template>
          <template #footer>
            <div class="flex justify-end gap-2 w-full">
              <UButton color="neutral" variant="outline" @click="confirmStop = false"
                >Abbrechen</UButton
              >
              <UButton color="error" @click="stopServer">Server stoppen</UButton>
            </div>
          </template>
        </UModal>
      </div>
    </UContainer>
  </header>
</template>
