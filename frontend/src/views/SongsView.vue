<template>
  <div class="space-y-6">
    <!-- Page Header -->
    <div>
      <h1 class="text-3xl font-bold tracking-tight text-highlighted">Songs</h1>
      <p class="mt-2 text-toned">Browse and search your ABC notation files</p>
    </div>

    <!-- Search Bar -->
    <UCard>
      <div class="flex flex-col gap-3 md:flex-row">
        <UInput
          id="search"
          v-model="searchQuery"
          type="search"
          aria-label="Search songs"
          icon="i-lucide-search"
          placeholder="Search songs by title, filename, or genre..."
          class="flex-1"
        />
        <div class="flex flex-wrap gap-2">
          <UButton
            v-for="field in fields"
            :key="field"
            :aria-pressed="searchOptions[field]"
            :variant="searchOptions[field] ? 'soft' : 'outline'"
            :color="searchOptions[field] ? 'primary' : 'neutral'"
            class="capitalize"
            @click="searchOptions[field] = !searchOptions[field]"
            >{{ field }}</UButton
          >
        </div>
      </div>
      <div v-if="searchQuery" class="mt-4 flex flex-wrap gap-2 items-center justify-between">
        <p class="text-sm text-toned">
          {{ isSearching ? 'Searching...' : `Found ${searchResults?.count || 0} songs` }}
        </p>
        <UButton color="neutral" variant="ghost" @click="clearSearch"> Clear search </UButton>
      </div>
    </UCard>

    <!-- Songs List -->
    <UCard :ui="{ body: 'p-0 sm:p-0' }">
      <div class="px-6 py-4 border-b border-default">
        <h2 class="text-lg font-medium text-highlighted">
          {{ searchQuery ? 'Search Results' : 'All Songs' }}
          <span class="text-sm font-normal text-muted ml-2">
            ({{ displayedSongs?.count || 0 }} songs)
          </span>
        </h2>
      </div>

      <!-- Songs Grid -->
      <div v-if="displayedSongs?.songs.length" class="p-6">
        <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
          <div
            v-for="song in displayedSongs.songs"
            :key="song.id"
            class="border border-default rounded-lg p-4 hover:shadow-md transition-shadow cursor-pointer"
            @click="$router.push(`/songs/${song.id}`)"
          >
            <div class="flex items-start justify-between mb-2">
              <h3 class="font-semibold text-highlighted truncate">
                <ULink :to="`/songs/${song.id}`" @click.stop class="text-highlighted">{{
                  song.title
                }}</ULink>
              </h3>
              <UIcon
                name="i-lucide-music-2"
                class="w-5 h-5 text-gray-400 flex-shrink-0 ml-2 shrink-0"
              />
            </div>
            <p class="text-sm text-toned mb-1 break-all">{{ song.filename }}</p>

            <!-- Project Badges -->
            <div v-if="song.projects && song.projects.length > 0" class="flex flex-wrap gap-1 mb-2">
              <UButton
                variant="soft"
                size="xs"
                v-for="project in song.projects"
                :key="project.id"
                @click.stop="$router.push(`/projects/${project.id}`)"
                :title="`Go to project: ${project.title}`"
              >
                {{ project.short_name }}
              </UButton>
            </div>

            <div class="flex flex-wrap gap-2 items-center justify-between text-xs text-muted">
              <span v-if="song.genre" class="bg-gray-100 px-2 py-1 rounded">{{ song.genre }}</span>
              <span v-else class="bg-gray-100 px-2 py-1 rounded">No genre</span>
              <span>ID: {{ song.id }}</span>
            </div>
            <div v-if="song.copyright || song.tocinfo" class="mt-2 text-xs text-muted">
              <p v-if="song.copyright" class="truncate">© {{ song.copyright }}</p>
              <p v-if="song.tocinfo" class="truncate">{{ song.tocinfo }}</p>
            </div>

            <!-- Action Buttons -->
            <div class="mt-3 flex justify-end gap-2">
              <UButton
                icon="i-lucide-trash-2"
                color="error"
                variant="subtle"
                @click.stop="deleteSong(song)"
                :disabled="(song.projects && song.projects.length > 0) || isDeleting"
                :title="
                  song.projects && song.projects.length > 0
                    ? 'Cannot delete: song is used in projects'
                    : 'Delete song'
                "
                >Delete</UButton
              >
            </div>
          </div>
        </div>
      </div>

      <!-- Empty State -->
      <div v-else-if="!isLoading && !isSearching" class="text-center py-12">
        <UIcon name="i-lucide-music-2" class="mx-auto h-12 w-12 text-gray-400 block shrink-0" />
        <h3 class="mt-2 text-sm font-medium text-highlighted">
          {{ searchQuery ? 'No songs found' : 'No songs available' }}
        </h3>
        <p class="mt-1 text-sm text-muted">
          {{
            searchQuery
              ? 'Try adjusting your search terms or filters.'
              : 'Import some ABC files to get started.'
          }}
        </p>
        <div v-if="!searchQuery" class="mt-6">
          <UButton to="/import" icon="i-lucide-import">Import Songs</UButton>
        </div>
      </div>

      <!-- Loading State -->
      <div v-if="isLoading || isSearching" class="text-center py-12">
        <div
          class="inline-block animate-spin rounded-full h-8 w-8 border-b-2 border-blue-600"
        ></div>
        <p class="mt-2 text-toned">{{ isSearching ? 'Searching songs...' : 'Loading songs...' }}</p>
      </div>

      <!-- Error State -->
      <div v-if="error || searchError" class="p-6">
        <div class="bg-red-50 border border-red-200 rounded-lg p-4">
          <div class="flex">
            <UIcon name="i-lucide-circle-alert" class="w-5 h-5 text-red-400 shrink-0" />
            <div class="ml-3">
              <h3 class="text-sm font-medium text-red-800">Error loading songs</h3>
              <p class="mt-2 text-sm text-red-700">{{ (error || searchError)?.message }}</p>
            </div>
          </div>
        </div>
      </div>
    </UCard>
  </div>
</template>

<script setup lang="ts">
import UIcon from '@nuxt/ui/components/Icon.vue'
import ULink from '@nuxt/ui/components/Link.vue'
import { useToast } from '@nuxt/ui/composables/useToast'
import { useConfirm } from '@/components/useConfirm'
import UButton from '@nuxt/ui/components/Button.vue'
import UCard from '@nuxt/ui/components/Card.vue'
import UInput from '@nuxt/ui/components/Input.vue'
import { ref, reactive, computed } from 'vue'
import { useQuery, useMutation, useQueryClient } from '@tanstack/vue-query'

import { songApi } from '@/services/api'

import type { SongResponse } from '@/types/api'

const toast = useToast()
const confirmAction = useConfirm()

const queryClient = useQueryClient()

// Search state
const searchQuery = ref('')
const searchOptions = reactive({
  title: true,
  filename: false,
  genre: false,
})

// Fetch all songs
const {
  data: allSongs,
  isLoading,
  error,
} = useQuery({
  queryKey: ['songs'],
  queryFn: songApi.list,
})

// Search songs
const {
  data: searchResults,
  isLoading: isSearching,
  error: searchError,
} = useQuery({
  queryKey: ['songs', 'search', searchQuery, searchOptions],
  queryFn: () => songApi.search(searchQuery.value, searchOptions),
  enabled: computed(() => searchQuery.value.length > 0),
})

// Display songs directly from API responses (now include project info)
const displayedSongs = computed(() => {
  return searchQuery.value ? searchResults.value : allSongs.value
})

const fields = ['title', 'filename', 'genre'] as const

function clearSearch() {
  searchQuery.value = ''
}

// Delete song mutation
const { mutate: deleteSongMutation, isPending: isDeleting } = useMutation({
  mutationFn: songApi.delete,
  onSuccess: (_, songId) => {
    // Invalidate all songs-related queries to refresh the list
    queryClient.invalidateQueries({ queryKey: ['songs'] })
    queryClient.invalidateQueries({ predicate: (query) => query.queryKey[0] === 'songs' })

    // Show success message
    console.log(`Song ${songId} deleted successfully`)
  },
  onError: (error: any) => {
    let errorMessage = 'Failed to delete song'

    if (error.response?.status === 409) {
      errorMessage = error.response.data.message || 'Song is used in projects and cannot be deleted'
    } else if (error.response?.status === 404) {
      errorMessage = 'Song not found'
    } else if (error.response?.data?.message) {
      errorMessage = error.response.data.message
    } else if (error.message) {
      errorMessage = error.message
    }

    toast.add({ title: `Error: ${errorMessage}`, color: 'error' })
  },
})

// Delete song function with confirmation
async function deleteSong(song: SongResponse) {
  // Double-check project associations
  if (song.projects && song.projects.length > 0) {
    const projectNames = song.projects.map((p) => p.title).join(', ')
    toast.add({
      title: `Cannot delete song "${song.title}": it is used in the following project(s):\n\n${projectNames}\n\nRemove the song from all projects first.`,
      color: 'error',
    })
    return
  }

  // Confirmation dialog
  const message = `Are you sure you want to delete the song "${song.title}"?\n\nFilename: ${song.filename}\nID: ${song.id}\n\nThis action cannot be undone.`
  const confirmed = await confirmAction(message, 'Delete song')

  if (confirmed) {
    deleteSongMutation(song.id)
  }
}
</script>
