<template>
  <div class="space-y-7">
    <div class="flex flex-wrap items-center justify-between gap-4">
      <div>
        <h1 class="text-3xl font-bold tracking-tight text-highlighted">Dashboard</h1>
        <p class="mt-1 text-muted">Your music projects and ABC notation files</p>
      </div>
      <div class="flex flex-wrap gap-2">
        <UButton to="/import" color="neutral" variant="outline" icon="i-lucide-import"
          >Import songs</UButton
        >
        <UButton to="/projects?create=1" icon="i-lucide-plus">New project</UButton>
      </div>
    </div>

    <UAlert
      v-if="projectsError || songsError || healthError"
      color="error"
      variant="soft"
      icon="i-lucide-circle-alert"
      title="Error loading dashboard data"
      :description="
        [projectsError, songsError, healthError]
          .filter(Boolean)
          .map((e) => e?.message)
          .join(' · ')
      "
    />

    <div class="grid gap-6 md:grid-cols-2">
      <UCard v-for="group in groups" :key="group.to" :ui="{ body: 'p-0 sm:p-0' }">
        <template #header>
          <div class="flex items-center gap-6">
            <UIcon :name="group.icon" class="size-5 text-primary" />
            <h2 class="text-lg font-semibold text-highlighted">{{ group.label }}</h2>
            <UBadge color="neutral" variant="subtle">{{ group.count ?? '–' }}</UBadge>
            <UButton
              :to="group.to"
              color="neutral"
              size="sm"
              variant="ghost"
              trailing-icon="i-lucide-arrow-right"
              class="ml-auto"
              >View all</UButton
            >
          </div>
        </template>
        <div v-if="group.loading" class="p-6 space-y-4">
          <USkeleton v-for="n in 3" :key="n" class="h-10" />
        </div>
        <ul v-else-if="group.items?.length" class="divide-y divide-default">
          <li v-for="item in group.items" :key="item.id">
            <ULink
              :to="group.to + '/' + item.id"
              class="flex items-center gap-6 px-6 py-3 hover:bg-muted"
            >
              <UIcon :name="group.icon" class="shrink-0 size-5 text-muted" />
              <span class="min-w-0">
                <span class="block truncate text-highlighted font-medium">{{ item.title }}</span>
                <span class="block truncate text-muted text-xs">{{
                  'filename' in item ? item.filename : item.short_name
                }}</span>
              </span>
              <UIcon name="i-lucide-chevron-right" class="ml-auto shrink-0 size-4" />
            </ULink>
          </li>
        </ul>
        <div v-else class="flex flex-col items-center text-center px-5 py-10">
          <div
            class="flex items-center justify-center size-16 rounded-2xl bg-primary/10 text-primary"
          >
            <UIcon :name="group.emptyIcon" class="size-8" />
          </div>
          <h3 class="mt-4 font-semibold text-highlighted">
            {{ group.error ? group.label + ' unavailable' : group.empty }}
          </h3>
          <p class="mt-1 text-sm text-muted">{{ group.error?.message || group.hint }}</p>
          <UButton
            v-if="!group.error"
            :to="group.actionTo"
            :icon="group.actionIcon"
            class="mt-5"
            variant="outline"
            >{{ group.action }}</UButton
          >
        </div>
      </UCard>
    </div>

    <div class="flex flex-wrap items-center gap-6 text-sm text-muted">
      <UBadge
        :color="isLoadingHealth ? 'neutral' : online ? 'success' : 'error'"
        variant="subtle"
        icon="i-lucide-activity"
      >
        API {{ isLoadingHealth ? 'Connecting' : online ? 'Online' : 'Offline' }}
      </UBadge>
      <span v-if="healthData?.version">Version {{ healthData.version }}</span>
      <UButton to="/songs" color="neutral" variant="ghost" icon="i-lucide-search" class="ml-auto"
        >Search songs</UButton
      >
      <UButton
        to="/swagger/index.html"
        external
        target="_blank"
        variant="link"
        color="neutral"
        trailing-icon="i-lucide-external-link"
        >API docs</UButton
      >
    </div>
  </div>
</template>
<script setup lang="ts">
import UAlert from '@nuxt/ui/components/Alert.vue'
import UBadge from '@nuxt/ui/components/Badge.vue'
import UButton from '@nuxt/ui/components/Button.vue'
import UCard from '@nuxt/ui/components/Card.vue'
import UIcon from '@nuxt/ui/components/Icon.vue'
import ULink from '@nuxt/ui/components/Link.vue'
import USkeleton from '@nuxt/ui/components/Skeleton.vue'
import { computed } from 'vue'
import { useQuery } from '@tanstack/vue-query'
import { projectApi, songApi, healthApi } from '@/services/api'

// Fetch dashboard data
const {
  data: projectsData,
  isLoading: isLoadingProjects,
  error: projectsError,
} = useQuery({
  queryKey: ['projects'],
  queryFn: () => projectApi.list(),
})

const {
  data: songsData,
  isLoading: isLoadingSongs,
  error: songsError,
} = useQuery({
  queryKey: ['songs'],
  queryFn: () => songApi.list(),
})

const {
  data: healthData,
  isLoading: isLoadingHealth,
  error: healthError,
} = useQuery({
  queryKey: ['health'],
  queryFn: () => healthApi.check(),
  refetchInterval: 30000, // Refetch every 30 seconds
})

const online = computed(() => !healthError.value && healthData.value?.status === 'ok')
const groups = computed(() => [
  {
    label: 'Projects',
    to: '/projects',
    icon: 'i-lucide-folders',
    emptyIcon: 'i-lucide-folder-plus',
    items: projectsData.value?.projects.slice(0, 5),
    count: projectsData.value?.count,
    loading: isLoadingProjects.value,
    error: projectsError.value,
    empty: 'No projects yet',
    hint: 'Create a project to arrange songs for printing.',
    action: 'Create project',
    actionIcon: 'i-lucide-plus',
    actionTo: '/projects?create=1',
  },
  {
    label: 'Songs',
    to: '/songs',
    icon: 'i-lucide-music-2',
    emptyIcon: 'i-lucide-file-music',
    items: songsData.value?.songs.slice(0, 5),
    count: songsData.value?.count,
    loading: isLoadingSongs.value,
    error: songsError.value,
    empty: 'No songs yet',
    hint: 'Import an ABC file or a folder of songs.',
    action: 'Import songs',
    actionIcon: 'i-lucide-import',
    actionTo: '/import',
  },
])
</script>
