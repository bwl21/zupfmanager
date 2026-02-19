<template>
  <div class="space-y-6">
    <!-- Page Header -->
    <div>
      <h1 class="text-3xl font-bold text-gray-900">Songs</h1>
      <p class="mt-2 text-gray-600">Browse and search your ABC notation files</p>
    </div>

    <!-- Search + Genre Filter Row -->
    <div class="bg-white rounded-lg shadow p-6">
      <div class="flex flex-col md:flex-row gap-4">
        <!-- Search Input -->
        <div class="flex-1">
          <label for="search" class="sr-only">Songs suchen</label>
          <div class="relative">
            <div class="absolute inset-y-0 left-0 pl-3 flex items-center pointer-events-none">
              <svg class="h-5 w-5 text-gray-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M21 21l-6-6m2-5a7 7 0 11-14 0 7 7 0 0114 0z" />
              </svg>
            </div>
            <input
              id="search"
              v-model="searchQuery"
              type="text"
              placeholder="Songs suchen nach Titel, Dateiname oder Genre..."
              class="block w-full pl-10 pr-3 py-2 border border-gray-300 rounded-md leading-5 bg-white placeholder-gray-500 focus:outline-none focus:placeholder-gray-400 focus:ring-1 focus:ring-blue-500 focus:border-blue-500"
              @input="debouncedSearch"
            />
          </div>
        </div>

        <!-- Search Field Toggles -->
        <div class="flex gap-2">
          <button
            @click="searchOptions.title = !searchOptions.title"
            :class="[
              'px-3 py-2 rounded-md text-sm font-medium transition-colors',
              searchOptions.title
                ? 'bg-blue-100 text-blue-800 border border-blue-200'
                : 'bg-gray-100 text-gray-700 border border-gray-200 hover:bg-gray-200'
            ]"
          >
            Titel
          </button>
          <button
            @click="searchOptions.filename = !searchOptions.filename"
            :class="[
              'px-3 py-2 rounded-md text-sm font-medium transition-colors',
              searchOptions.filename
                ? 'bg-blue-100 text-blue-800 border border-blue-200'
                : 'bg-gray-100 text-gray-700 border border-gray-200 hover:bg-gray-200'
            ]"
          >
            Dateiname
          </button>
          <button
            @click="searchOptions.genre = !searchOptions.genre"
            :class="[
              'px-3 py-2 rounded-md text-sm font-medium transition-colors',
              searchOptions.genre
                ? 'bg-blue-100 text-blue-800 border border-blue-200'
                : 'bg-gray-100 text-gray-700 border border-gray-200 hover:bg-gray-200'
            ]"
          >
            Genre
          </button>
        </div>

        <!-- Genre Filter Dropdown -->
        <div>
          <select
            v-model="genreFilter"
            class="block w-full py-2 px-3 border border-gray-300 bg-white rounded-md shadow-sm focus:outline-none focus:ring-1 focus:ring-blue-500 focus:border-blue-500 text-sm"
          >
            <option value="">Alle Genres</option>
            <option v-for="genre in uniqueGenres" :key="genre" :value="genre">{{ genre }}</option>
          </select>
        </div>
      </div>

      <div v-if="searchQuery" class="mt-4 flex items-center justify-between">
        <p class="text-sm text-gray-600">
          {{ isSearching ? 'Suche...' : `${searchResults?.count || 0} Songs gefunden` }}
        </p>
        <button
          @click="clearSearch"
          class="text-sm text-blue-600 hover:text-blue-500 font-medium"
        >
          Suche zurücksetzen
        </button>
      </div>
    </div>

    <!-- Songs Table -->
    <div class="bg-white rounded-lg shadow overflow-hidden">
      <div class="px-6 py-4 border-b border-gray-200 flex flex-wrap items-center justify-between gap-2">
        <h2 class="text-lg font-medium text-gray-900">
          {{ searchQuery ? 'Suchergebnisse' : 'Alle Songs' }}
          <span class="text-sm font-normal text-gray-500 ml-2">
            ({{ sortedAndFilteredSongs.length }}<template v-if="!searchQuery && totalSongs > sortedAndFilteredSongs.length"> von {{ totalSongs }}</template> Songs)
          </span>
        </h2>
        <div v-if="!searchQuery" class="flex items-center gap-2 text-sm">
          <label class="text-gray-500">Pro Seite:</label>
          <select
            :value="pageSize"
            @change="changePageSize(Number(($event.target as HTMLSelectElement).value))"
            class="border border-gray-300 rounded px-2 py-1 text-sm focus:ring-blue-500 focus:border-blue-500"
          >
            <option v-for="size in pageSizeOptions" :key="size" :value="size">{{ size }}</option>
          </select>
        </div>
      </div>

      <div v-if="sortedAndFilteredSongs.length" class="overflow-x-auto">
        <table class="min-w-full divide-y divide-gray-200">
          <thead class="bg-gray-50">
            <tr>
              <th
                @click="toggleSort('title')"
                class="cursor-pointer px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider hover:bg-gray-100 select-none"
              >
                <span class="inline-flex items-center gap-1">
                  Titel
                  <span v-if="sortColumn === 'title'" class="text-blue-600">{{ sortDirection === 'asc' ? '↑' : '↓' }}</span>
                </span>
              </th>
              <th
                @click="toggleSort('filename')"
                class="cursor-pointer px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider hover:bg-gray-100 select-none"
              >
                <span class="inline-flex items-center gap-1">
                  Dateiname
                  <span v-if="sortColumn === 'filename'" class="text-blue-600">{{ sortDirection === 'asc' ? '↑' : '↓' }}</span>
                </span>
              </th>
              <th
                @click="toggleSort('genre')"
                class="cursor-pointer px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider hover:bg-gray-100 select-none"
              >
                <span class="inline-flex items-center gap-1">
                  Genre
                  <span v-if="sortColumn === 'genre'" class="text-blue-600">{{ sortDirection === 'asc' ? '↑' : '↓' }}</span>
                </span>
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                Projekte
              </th>
              <th class="px-6 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">
                Aktionen
              </th>
            </tr>
          </thead>
          <tbody class="bg-white divide-y divide-gray-200">
            <tr
              v-for="song in sortedAndFilteredSongs"
              :key="song.id"
              class="hover:bg-gray-50 transition-colors"
            >
              <!-- Title -->
              <td class="px-6 py-4 whitespace-nowrap">
                <RouterLink
                  :to="`/songs/${song.id}`"
                  class="text-sm font-medium text-blue-600 hover:text-blue-800 hover:underline"
                >
                  {{ song.title }}
                </RouterLink>
              </td>

              <!-- Filename -->
              <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-600">
                {{ song.filename }}
              </td>

              <!-- Genre (inline-editable) -->
              <td class="px-6 py-4 whitespace-nowrap text-sm" @click.stop>
                <template v-if="editingGenreId === song.id">
                  <input
                    ref="genreInputRef"
                    v-model="editingGenreValue"
                    list="genre-suggestions"
                    class="w-full px-2 py-1 text-sm border border-blue-400 rounded focus:outline-none focus:ring-1 focus:ring-blue-500"
                    @blur="saveGenre(song.id)"
                    @keydown.enter="($event.target as HTMLInputElement).blur()"
                    @keydown.escape="cancelEditGenre"
                  />
                </template>
                <template v-else>
                  <span
                    @click="startEditGenre(song)"
                    class="inline-flex items-center gap-1 cursor-pointer px-2 py-1 rounded hover:bg-gray-100 transition-colors"
                    :title="'Klicken zum Bearbeiten'"
                  >
                    <span :class="song.genre ? 'text-gray-900' : 'text-gray-400 italic'">
                      {{ song.genre || 'Kein Genre' }}
                    </span>
                    <svg class="w-3 h-3 text-gray-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                      <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15.232 5.232l3.536 3.536m-2.036-5.036a2.5 2.5 0 113.536 3.536L6.5 21.036H3v-3.572L16.732 3.732z" />
                    </svg>
                  </span>
                </template>
              </td>

              <!-- Projekte -->
              <td class="px-6 py-4 whitespace-nowrap">
                <div v-if="song.projects && song.projects.length > 0" class="flex flex-wrap gap-1">
                  <RouterLink
                    v-for="project in song.projects"
                    :key="project.id"
                    :to="`/projects/${project.id}`"
                    class="inline-flex items-center px-2 py-1 text-xs font-medium rounded-full bg-blue-100 text-blue-800 hover:bg-blue-200 transition-colors"
                    :title="`Zum Projekt: ${project.title}`"
                  >
                    {{ project.short_name }}
                  </RouterLink>
                </div>
                <span v-else class="text-xs text-gray-400">—</span>
              </td>

              <!-- Aktionen -->
              <td class="px-6 py-4 whitespace-nowrap text-right">
                <button
                  @click="deleteSong(song)"
                  :disabled="(song.projects && song.projects.length > 0) || isDeleting"
                  class="inline-flex items-center px-2 py-1 text-xs font-medium rounded text-red-600 hover:text-red-800 hover:bg-red-50 transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
                  :title="song.projects && song.projects.length > 0 ? 'Löschen nicht möglich: Song wird in Projekten verwendet' : 'Song löschen'"
                >
                  <svg class="w-3 h-3 mr-1" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16" />
                  </svg>
                  Löschen
                </button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <!-- Datalist for genre suggestions -->
      <datalist id="genre-suggestions">
        <option v-for="genre in uniqueGenres" :key="genre" :value="genre" />
      </datalist>

      <!-- Pagination -->
      <div v-if="!searchQuery && totalPages > 1" class="px-6 py-3 border-t border-gray-200 flex items-center justify-between">
        <div class="text-sm text-gray-500">
          Seite {{ currentPage }} von {{ totalPages }} ({{ totalSongs }} Songs gesamt)
        </div>
        <div class="flex items-center gap-1">
          <button
            @click="goToPage(1)"
            :disabled="currentPage <= 1"
            class="px-2 py-1 text-sm border border-gray-300 rounded hover:bg-gray-50 disabled:opacity-50 disabled:cursor-not-allowed"
          >«</button>
          <button
            @click="goToPage(currentPage - 1)"
            :disabled="currentPage <= 1"
            class="px-2 py-1 text-sm border border-gray-300 rounded hover:bg-gray-50 disabled:opacity-50 disabled:cursor-not-allowed"
          >‹</button>
          <template v-for="p in totalPages" :key="p">
            <button
              v-if="p === 1 || p === totalPages || (p >= currentPage - 2 && p <= currentPage + 2)"
              @click="goToPage(p)"
              :class="[
                'px-3 py-1 text-sm border rounded',
                p === currentPage
                  ? 'bg-blue-600 text-white border-blue-600'
                  : 'border-gray-300 hover:bg-gray-50'
              ]"
            >{{ p }}</button>
            <span v-else-if="p === currentPage - 3 || p === currentPage + 3" class="px-1 text-gray-400">…</span>
          </template>
          <button
            @click="goToPage(currentPage + 1)"
            :disabled="currentPage >= totalPages"
            class="px-2 py-1 text-sm border border-gray-300 rounded hover:bg-gray-50 disabled:opacity-50 disabled:cursor-not-allowed"
          >›</button>
          <button
            @click="goToPage(totalPages)"
            :disabled="currentPage >= totalPages"
            class="px-2 py-1 text-sm border border-gray-300 rounded hover:bg-gray-50 disabled:opacity-50 disabled:cursor-not-allowed"
          >»</button>
        </div>
      </div>

      <!-- Empty State -->
      <div v-if="!sortedAndFilteredSongs.length && !isLoading && !isSearching" class="text-center py-12">
        <svg class="mx-auto h-12 w-12 text-gray-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 19V6l12-3v13M9 19c0 1.105-1.343 2-3 2s-3-.895-3-2 1.343-2 3-2 3 .895 3 2zm12-3c0 1.105-1.343 2-3 2s-3-.895-3-2 1.343-2 3-2 3 .895 3 2zM9 10l12-3" />
        </svg>
        <h3 class="mt-2 text-sm font-medium text-gray-900">
          {{ searchQuery ? 'Keine Songs gefunden' : 'Keine Songs vorhanden' }}
        </h3>
        <p class="mt-1 text-sm text-gray-500">
          {{ searchQuery ? 'Versuche andere Suchbegriffe oder Filter.' : 'Importiere ABC-Dateien um zu starten.' }}
        </p>
        <div v-if="!searchQuery && !genreFilter" class="mt-6">
          <RouterLink
            to="/import"
            class="bg-blue-600 hover:bg-blue-700 text-white px-4 py-2 rounded-lg font-medium transition-colors"
          >
            Songs importieren
          </RouterLink>
        </div>
      </div>

      <!-- Loading State -->
      <div v-if="isLoading || isSearching" class="text-center py-12">
        <div class="inline-block animate-spin rounded-full h-8 w-8 border-b-2 border-blue-600"></div>
        <p class="mt-2 text-gray-600">{{ isSearching ? 'Songs werden gesucht...' : 'Songs werden geladen...' }}</p>
      </div>

      <!-- Error State -->
      <div v-if="error || searchError" class="p-6">
        <div class="bg-red-50 border border-red-200 rounded-lg p-4">
          <div class="flex">
            <svg class="w-5 h-5 text-red-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 8v4m0 4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
            </svg>
            <div class="ml-3">
              <h3 class="text-sm font-medium text-red-800">Fehler beim Laden der Songs</h3>
              <p class="mt-2 text-sm text-red-700">{{ (error || searchError)?.message }}</p>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, nextTick } from 'vue'
import { useQuery, useMutation, useQueryClient } from '@tanstack/vue-query'
import { RouterLink } from 'vue-router'
import { songApi } from '@/services/api'
import { useToast, useConfirm } from '@/stores/toast'
import { useDebounceFn } from '@vueuse/core'
import type { SongResponse } from '@/types/api'

const queryClient = useQueryClient()
const toast = useToast()
const { confirm } = useConfirm()

// Search state
const searchQuery = ref('')
const searchOptions = reactive({
  title: true,
  filename: false,
  genre: false
})

// Sort state
const sortColumn = ref<string>('title')
const sortDirection = ref<'asc' | 'desc'>('asc')

// Genre filter
const genreFilter = ref<string>('')

// Pagination state
const currentPage = ref(1)
const pageSize = ref(50)
const pageSizeOptions = [25, 50, 100]

// Inline genre editing
const editingGenreId = ref<number | null>(null)
const editingGenreValue = ref('')
const genreInputRef = ref<HTMLInputElement[] | null>(null)

// Fetch songs with pagination
const { data: allSongs, isLoading, error } = useQuery({
  queryKey: computed(() => ['songs', currentPage.value, pageSize.value]),
  queryFn: () => songApi.list({ page: currentPage.value, limit: pageSize.value })
})

// Total count and page calculations
const totalSongs = computed(() => allSongs.value?.count || 0)
const totalPages = computed(() => Math.ceil(totalSongs.value / pageSize.value) || 1)

// Search songs
const { data: searchResults, isLoading: isSearching, error: searchError } = useQuery({
  queryKey: ['songs', 'search', searchQuery, searchOptions],
  queryFn: () => songApi.search(searchQuery.value, searchOptions),
  enabled: computed(() => searchQuery.value.length > 0)
})

// Display songs directly from API responses
const displayedSongs = computed(() => {
  return searchQuery.value ? searchResults.value : allSongs.value
})

// Predefined genre options
const predefinedGenres = ['altchr', 'neuchr', 'saek', 'klass']

// Unique genres from displayed songs + predefined
const uniqueGenres = computed(() => {
  const songs = displayedSongs.value?.songs || []
  const genres = songs
    .map(s => s.genre)
    .filter((g): g is string => !!g)
  return [...new Set([...predefinedGenres, ...genres])].sort()
})

// Sorted and filtered songs
const sortedAndFilteredSongs = computed(() => {
  let songs = displayedSongs.value?.songs || []

  // Filter by genre
  if (genreFilter.value) {
    songs = songs.filter(s => s.genre === genreFilter.value)
  }

  // Sort
  const col = sortColumn.value
  const dir = sortDirection.value === 'asc' ? 1 : -1

  return [...songs].sort((a, b) => {
    const aVal = (a[col as keyof SongResponse] as string || '').toString().toLowerCase()
    const bVal = (b[col as keyof SongResponse] as string || '').toString().toLowerCase()
    return aVal.localeCompare(bVal) * dir
  })
})

function toggleSort(column: string) {
  if (sortColumn.value === column) {
    sortDirection.value = sortDirection.value === 'asc' ? 'desc' : 'asc'
  } else {
    sortColumn.value = column
    sortDirection.value = 'asc'
  }
}

// Debounced search function
const debouncedSearch = useDebounceFn(() => {
  // The query will automatically refetch due to reactive dependencies
}, 300)

function clearSearch() {
  searchQuery.value = ''
}

// Pagination functions
function goToPage(page: number) {
  if (page >= 1 && page <= totalPages.value) {
    currentPage.value = page
  }
}

function changePageSize(size: number) {
  pageSize.value = size
  currentPage.value = 1
}

// Inline genre editing
function startEditGenre(song: SongResponse) {
  editingGenreId.value = song.id
  editingGenreValue.value = song.genre || ''
  nextTick(() => {
    if (genreInputRef.value && genreInputRef.value.length > 0) {
      genreInputRef.value[0].focus()
    }
  })
}

function cancelEditGenre() {
  editingGenreId.value = null
  editingGenreValue.value = ''
}

// Genre update mutation
const { mutate: updateGenreMutation } = useMutation({
  mutationFn: ({ id, genre }: { id: number; genre: string }) =>
    songApi.update(id, { genre }),
  onSuccess: () => {
    queryClient.invalidateQueries({ queryKey: ['songs'] })
    toast.success('Genre wurde aktualisiert.')
  },
  onError: (error: any) => {
    toast.error(error.response?.data?.message || error.message || 'Fehler beim Aktualisieren des Genres')
  },
  onSettled: () => {
    editingGenreId.value = null
    editingGenreValue.value = ''
  }
})

function saveGenre(songId: number) {
  if (editingGenreId.value !== songId) return
  const song = displayedSongs.value?.songs.find(s => s.id === songId)
  const newGenre = editingGenreValue.value.trim()

  // Skip if unchanged
  if (song && (song.genre || '') === newGenre) {
    cancelEditGenre()
    return
  }

  updateGenreMutation({ id: songId, genre: newGenre })
}

// Delete song mutation
const { mutate: deleteSongMutation, isPending: isDeleting } = useMutation({
  mutationFn: songApi.delete,
  onSuccess: () => {
    queryClient.invalidateQueries({ queryKey: ['songs'] })
    toast.success('Song wurde gelöscht.')
  },
  onError: (error: any) => {
    let errorMessage = 'Fehler beim Löschen des Songs'

    if (error.response?.status === 409) {
      errorMessage = error.response.data.message || 'Song wird in Projekten verwendet und kann nicht gelöscht werden'
    } else if (error.response?.status === 404) {
      errorMessage = 'Song nicht gefunden'
    } else if (error.response?.data?.message) {
      errorMessage = error.response.data.message
    } else if (error.message) {
      errorMessage = error.message
    }

    toast.error(errorMessage)
  }
})

// Delete song function with confirmation
async function deleteSong(song: SongResponse) {
  if (song.projects && song.projects.length > 0) {
    const projectNames = song.projects.map(p => p.title).join(', ')
    toast.warning(`Song "${song.title}" kann nicht gelöscht werden, da es in folgenden Projekten verwendet wird: ${projectNames}. Entferne den Song zuerst aus allen Projekten.`)
    return
  }

  const confirmed = await confirm({
    title: 'Song löschen',
    message: `Möchtest du den Song "${song.title}" wirklich löschen?\n\nDateiname: ${song.filename}\nID: ${song.id}\n\nDiese Aktion kann nicht rückgängig gemacht werden.`,
    confirmText: 'Löschen',
    cancelText: 'Abbrechen',
    variant: 'danger'
  })

  if (confirmed) {
    deleteSongMutation(song.id)
  }
}
</script>
