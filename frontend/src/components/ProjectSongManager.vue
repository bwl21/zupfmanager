<template>
  <div class="space-y-4">
    <!-- Header with Add Song Button -->
    <div class="flex justify-between items-center">
      <h3 class="text-lg font-medium text-gray-900">Songs in Project</h3>
      <button
        @click="showAddSongModal = true"
        class="inline-flex items-center px-4 py-2 border border-transparent text-sm font-medium rounded-md shadow-sm text-white bg-indigo-600 hover:bg-indigo-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-indigo-500"
      >
        <svg class="-ml-1 mr-2 h-5 w-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 6v6m0 0v6m0-6h6m-6 0H6" />
        </svg>
        Add Song
      </button>
    </div>

    <!-- Loading State -->
    <div v-if="isLoading" class="flex justify-center py-8">
      <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-indigo-600"></div>
    </div>

    <!-- Error State -->
    <div v-else-if="error" class="bg-red-50 border border-red-200 rounded-md p-4">
      <div class="flex">
        <svg class="h-5 w-5 text-red-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 8v4m0 4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
        </svg>
        <div class="ml-3">
          <h3 class="text-sm font-medium text-red-800">Error loading project songs</h3>
          <p class="mt-1 text-sm text-red-700">{{ error }}</p>
        </div>
      </div>
    </div>

    <!-- Songs Table -->
    <template v-else-if="projectSongs.length > 0">
      <!-- Sort/Filter toolbar -->
      <div class="flex flex-wrap gap-3 items-center bg-white rounded-lg shadow px-4 py-3">
        <div class="relative flex-1 min-w-[180px]">
          <div class="absolute inset-y-0 left-0 pl-2 flex items-center pointer-events-none">
            <svg class="h-4 w-4 text-gray-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M21 21l-6-6m2-5a7 7 0 11-14 0 7 7 0 0114 0z" />
            </svg>
          </div>
          <input
            v-model="filterText"
            type="text"
            placeholder="Songs filtern..."
            class="block w-full pl-8 pr-3 py-1.5 text-sm border border-gray-300 rounded-md focus:ring-indigo-500 focus:border-indigo-500"
          />
        </div>
        <select
          v-model="sortBy"
          class="text-sm border border-gray-300 rounded-md px-2 py-1.5 focus:ring-indigo-500 focus:border-indigo-500"
        >
          <option value="title">Titel</option>
          <option value="difficulty">Schwierigkeit</option>
          <option value="priority">Priorität</option>
          <option value="genre">Genre</option>
        </select>
        <button
          @click="toggleSortDir"
          class="inline-flex items-center px-2 py-1.5 border border-gray-300 rounded-md text-sm text-gray-600 hover:bg-gray-50 focus:outline-none focus:ring-1 focus:ring-indigo-500"
          :title="sortDir === 'asc' ? 'Aufsteigend' : 'Absteigend'"
        >
          {{ sortDir === 'asc' ? '↑' : '↓' }}
        </button>
        <select
          v-model="priorityFilter"
          class="text-sm border border-gray-300 rounded-md px-2 py-1.5 focus:ring-indigo-500 focus:border-indigo-500"
        >
          <option value="">Alle Prioritäten</option>
          <option value="1">Priorität 1</option>
          <option value="2">Priorität 2</option>
          <option value="3">Priorität 3</option>
          <option value="4">Priorität 4</option>
        </select>
        <select
          v-model="genreFilter"
          class="text-sm border border-gray-300 rounded-md px-2 py-1.5 focus:ring-indigo-500 focus:border-indigo-500"
        >
          <option value="">Alle Genres</option>
          <option v-for="genre in uniqueGenres" :key="genre" :value="genre">
            {{ genre }}
          </option>
        </select>
        <select
          v-model="difficultyFilter"
          class="text-sm border border-gray-300 rounded-md px-2 py-1.5 focus:ring-indigo-500 focus:border-indigo-500"
        >
          <option value="">Alle Schwierigkeiten</option>
          <option value="easy">easy</option>
          <option value="medium">medium</option>
          <option value="hard">hard</option>
          <option value="expert">expert</option>
        </select>
      </div>

      <!-- Count -->
      <div class="text-sm text-gray-500">
        {{ filteredAndSortedSongs.length }} von {{ projectSongs.length }} Songs
        <template v-if="filterText || priorityFilter || genreFilter || difficultyFilter"> (gefiltert)</template>
      </div>

      <!-- Table -->
      <div class="bg-white shadow overflow-x-auto sm:rounded-md">
        <table class="min-w-full divide-y divide-gray-200">
          <thead class="bg-gray-50">
            <tr>
              <th @click="setSortBy('title')" class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider cursor-pointer hover:text-gray-700 select-none">
                Song {{ sortBy === 'title' ? (sortDir === 'asc' ? '↑' : '↓') : '' }}
              </th>
              <th @click="setSortBy('genre')" class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider hidden sm:table-cell cursor-pointer hover:text-gray-700 select-none">
                Genre {{ sortBy === 'genre' ? (sortDir === 'asc' ? '↑' : '↓') : '' }}
              </th>
              <th @click="setSortBy('difficulty')" class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider cursor-pointer hover:text-gray-700 select-none">
                Schwierigkeit {{ sortBy === 'difficulty' ? (sortDir === 'asc' ? '↑' : '↓') : '' }}
              </th>
              <th @click="setSortBy('priority')" class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider cursor-pointer hover:text-gray-700 select-none">
                Priorität {{ sortBy === 'priority' ? (sortDir === 'asc' ? '↑' : '↓') : '' }}
              </th>
              <th class="px-4 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">Aktionen</th>
            </tr>
          </thead>
          <tbody class="bg-white divide-y divide-gray-200">
            <tr v-for="ps in filteredAndSortedSongs" :key="ps.id" class="hover:bg-gray-50">
              <!-- Song: title, filename, project badges -->
              <td class="px-4 py-3">
                <div class="font-medium text-gray-900">{{ ps.song?.title || 'Unknown Song' }}</div>
                <div class="text-sm text-gray-500">{{ ps.song?.filename }}</div>
                <!-- Genre on mobile -->
                <div class="sm:hidden mt-1 text-sm text-gray-500">
                  <span class="text-gray-400">Genre:</span> {{ ps.song?.genre || '–' }}
                </div>
                <div v-if="getOtherProjects(ps.song?.projects).length > 0" class="flex flex-wrap gap-1 mt-1">
                  <button
                    v-for="proj in getOtherProjects(ps.song?.projects)"
                    :key="proj.id"
                    @click="navigateToProject(proj.id)"
                    class="inline-flex items-center px-2 py-0.5 text-xs font-medium rounded-full bg-blue-100 text-blue-800 hover:bg-blue-200 transition-colors cursor-pointer"
                    :title="`Go to project: ${proj.title}`"
                  >
                    {{ proj.short_name }}
                  </button>
                </div>
                <p v-if="ps.comment" class="mt-1 text-sm text-gray-500 italic">{{ ps.comment }}</p>
              </td>

              <!-- Genre (inline editable) -->
              <td class="px-4 py-3 hidden sm:table-cell">
                <template v-if="editingGenreId === ps.song_id">
                  <input
                    ref="genreInputRef"
                    v-model="editingGenreValue"
                    list="psm-genre-suggestions"
                    class="w-full px-2 py-1 text-sm border border-blue-400 rounded focus:outline-none focus:ring-1 focus:ring-blue-500"
                    @blur="saveGenre(ps)"
                    @keydown.enter="($event.target as HTMLInputElement).blur()"
                    @keydown.escape="cancelEditGenre"
                  />
                </template>
                <template v-else>
                  <span
                    @click="startEditGenre(ps)"
                    class="inline-flex items-center gap-1 cursor-pointer px-2 py-1 rounded hover:bg-gray-100 transition-colors"
                    title="Klicken zum Bearbeiten"
                  >
                    <span :class="ps.song?.genre ? 'text-gray-900' : 'text-gray-400 italic'">
                      {{ ps.song?.genre || 'Kein Genre' }}
                    </span>
                    <svg class="w-3 h-3 text-gray-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                      <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15.232 5.232l3.536 3.536m-2.036-5.036a2.5 2.5 0 113.536 3.536L6.5 21.036H3v-3.572L16.732 3.732z" />
                    </svg>
                  </span>
                </template>
              </td>

              <!-- Difficulty -->
              <td class="px-4 py-3">
                <select
                  :value="ps.difficulty"
                  @change="updateDifficulty(ps, ($event.target as HTMLSelectElement).value)"
                  :class="getDifficultyColor(ps.difficulty)"
                  class="appearance-none px-2.5 py-0.5 rounded-full text-xs font-medium border-0 cursor-pointer hover:opacity-80 focus:ring-2 focus:ring-offset-1 focus:ring-blue-500 focus:outline-none"
                >
                  <option value="easy">easy</option>
                  <option value="medium">medium</option>
                  <option value="hard">hard</option>
                  <option value="expert">expert</option>
                </select>
              </td>

              <!-- Priority -->
              <td class="px-4 py-3">
                <select
                  :value="ps.priority"
                  @change="updatePriority(ps, parseInt(($event.target as HTMLSelectElement).value))"
                  class="appearance-none px-2.5 py-0.5 rounded-full text-xs font-medium bg-blue-100 text-blue-800 border-0 cursor-pointer hover:bg-blue-200 focus:ring-2 focus:ring-offset-1 focus:ring-blue-500 focus:outline-none"
                >
                  <option value="1">1</option>
                  <option value="2">2</option>
                  <option value="3">3</option>
                  <option value="4">4</option>
                </select>
              </td>

              <!-- Actions -->
              <td class="px-4 py-3 text-right">
                <div class="flex justify-end gap-2">
                  <button
                    @click="previewSong(ps)"
                    class="inline-flex items-center px-2 py-1 border border-transparent text-xs font-medium rounded text-white bg-green-600 hover:bg-green-700 focus:outline-none focus:ring-1 focus:ring-offset-1 focus:ring-green-500"
                    title="Preview"
                  >
                    <svg class="w-3 h-3 sm:mr-1" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                      <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 12a3 3 0 11-6 0 3 3 0 016 0z" />
                      <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M2.458 12C3.732 7.943 7.523 5 12 5c4.478 0 8.268 2.943 9.542 7-1.274 4.057-5.064 7-9.542 7-4.477 0-8.268-2.943-9.542-7z" />
                    </svg>
                    <span class="hidden sm:inline">Preview</span>
                  </button>
                  <button
                    @click="editProjectSong(ps)"
                    class="inline-flex items-center px-2 py-1 border border-transparent text-xs font-medium rounded text-white bg-blue-600 hover:bg-blue-700 focus:outline-none focus:ring-1 focus:ring-offset-1 focus:ring-blue-500"
                    title="Edit"
                  >
                    <svg class="w-3 h-3 sm:mr-1" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                      <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M11 5H6a2 2 0 00-2 2v11a2 2 0 002 2h11a2 2 0 002-2v-5m-1.414-9.414a2 2 0 112.828 2.828L11.828 15H9v-2.828l8.586-8.586z" />
                    </svg>
                    <span class="hidden sm:inline">Edit</span>
                  </button>
                  <button
                    @click="removeProjectSong(ps)"
                    class="inline-flex items-center px-2 py-1 border border-transparent text-xs font-medium rounded text-white bg-red-600 hover:bg-red-700 focus:outline-none focus:ring-1 focus:ring-offset-1 focus:ring-red-500"
                    title="Remove"
                  >
                    <svg class="w-3 h-3 sm:mr-1" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                      <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16" />
                    </svg>
                    <span class="hidden sm:inline">Remove</span>
                  </button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>

        <!-- Datalist for genre suggestions -->
        <datalist id="psm-genre-suggestions">
          <option v-for="genre in uniqueGenres" :key="genre" :value="genre" />
        </datalist>
      </div>
    </template>

    <!-- Empty State -->
    <div v-else class="text-center py-12">
      <svg class="mx-auto h-12 w-12 text-gray-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 19V6l12-3v13M9 19c0 1.105-.895 2-2 2s-2-.895-2-2 .895-2 2-2 2 .895 2 2zm12-3c0 1.105-.895 2-2 2s-2-.895-2-2 .895-2 2-2 2 .895 2 2z" />
      </svg>
      <h3 class="mt-2 text-sm font-medium text-gray-900">No songs in project</h3>
      <p class="mt-1 text-sm text-gray-500">Get started by adding a song to this project.</p>
      <div class="mt-6">
        <button
          @click="showAddSongModal = true"
          class="inline-flex items-center px-4 py-2 border border-transparent shadow-sm text-sm font-medium rounded-md text-white bg-indigo-600 hover:bg-indigo-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-indigo-500"
        >
          <svg class="-ml-1 mr-2 h-5 w-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 6v6m0 0v6m0-6h6m-6 0H6" />
          </svg>
          Add Song
        </button>
      </div>
    </div>

    <!-- Add Song Modal -->
    <AddSongModal
      v-if="showAddSongModal"
      :project-id="projectId"
      @close="showAddSongModal = false"
      @song-added="handleSongAdded"
    />

    <!-- Edit Song Modal -->
    <EditProjectSongModal
      v-if="showEditModal && editingProjectSong"
      :project-song="editingProjectSong"
      @close="showEditModal = false"
      @song-updated="handleSongUpdated"
    />

    <!-- Song Preview Modal -->
    <PreviewModal
      v-if="showPreviewModal && previewingSong && previewingSong.song"
      :song="previewingSong.song"
      :project="project"
      @close="handlePreviewClose"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, computed, nextTick } from 'vue'
import { useRouter } from 'vue-router'
import { projectSongApi, projectApi, songApi } from '@/services/api'
import { useMutation } from '@tanstack/vue-query'
import type { ProjectSongResponse, ProjectResponse } from '@/types/api'
import { useToast, useConfirm } from '@/stores/toast'
import AddSongModal from './AddSongModal.vue'
import EditProjectSongModal from './EditProjectSongModal.vue'
import PreviewModal from './PreviewModal.vue'

interface Props {
  projectId: number
}

const props = defineProps<Props>()
const router = useRouter()
const toast = useToast()
const { confirm } = useConfirm()

// State
const projectSongs = ref<ProjectSongResponse[]>([])
const project = ref<ProjectResponse | null>(null)
const isLoading = ref(false)
const error = ref<string | null>(null)
const showAddSongModal = ref(false)
const showEditModal = ref(false)
const showPreviewModal = ref(false)
const editingProjectSong = ref<ProjectSongResponse | null>(null)
const previewingSong = ref<ProjectSongResponse | null>(null)

// Sort & Filter state
const filterText = ref('')
const sortBy = ref<'title' | 'difficulty' | 'priority' | 'genre'>('title')
const sortDir = ref<'asc' | 'desc'>('asc')
const priorityFilter = ref('')
const genreFilter = ref('')
const difficultyFilter = ref('')

// Inline genre editing state
const editingGenreId = ref<number | null>(null)
const editingGenreValue = ref('')
const genreInputRef = ref<HTMLInputElement[] | null>(null)

const toggleSortDir = () => {
  sortDir.value = sortDir.value === 'asc' ? 'desc' : 'asc'
}

const setSortBy = (column: typeof sortBy.value) => {
  if (sortBy.value === column) {
    toggleSortDir()
  } else {
    sortBy.value = column
    sortDir.value = 'asc'
  }
}

// Difficulty order for sorting
const difficultyOrder: Record<string, number> = { easy: 0, medium: 1, hard: 2, expert: 3 }

// Predefined genre options
const predefinedGenres = ['altchr', 'neuchr', 'saek', 'klass']

// Computed: unique genres for datalist (predefined + existing)
const uniqueGenres = computed(() => {
  const genres = projectSongs.value
    .map(ps => ps.song?.genre)
    .filter((g): g is string => !!g)
  return [...new Set([...predefinedGenres, ...genres])].sort()
})

// Computed: filtered and sorted songs
const filteredAndSortedSongs = computed(() => {
  let songs = [...projectSongs.value]

  // Text filter (title + filename)
  if (filterText.value) {
    const q = filterText.value.toLowerCase()
    songs = songs.filter(ps => {
      const title = (ps.song?.title || '').toLowerCase()
      const filename = (ps.song?.filename || '').toLowerCase()
      return title.includes(q) || filename.includes(q)
    })
  }

  // Priority filter
  if (priorityFilter.value) {
    const priority = parseInt(priorityFilter.value)
    songs = songs.filter(ps => ps.priority === priority)
  }

  // Genre filter
  if (genreFilter.value) {
    songs = songs.filter(ps => ps.song?.genre === genreFilter.value)
  }

  // Difficulty filter
  if (difficultyFilter.value) {
    songs = songs.filter(ps => ps.difficulty === difficultyFilter.value)
  }

  // Sort
  songs.sort((a, b) => {
    let cmp = 0
    switch (sortBy.value) {
      case 'title': {
        const tA = a.song?.title || ''
        const tB = b.song?.title || ''
        cmp = tA.localeCompare(tB, 'de', { sensitivity: 'base' })
        break
      }
      case 'genre': {
        const gA = a.song?.genre || ''
        const gB = b.song?.genre || ''
        cmp = gA.localeCompare(gB, 'de', { sensitivity: 'base' })
        break
      }
      case 'difficulty':
        cmp = (difficultyOrder[a.difficulty] ?? 99) - (difficultyOrder[b.difficulty] ?? 99)
        break
      case 'priority':
        cmp = (a.priority ?? 0) - (b.priority ?? 0)
        break
    }
    return sortDir.value === 'asc' ? cmp : -cmp
  })

  return songs
})

// Helper functions
const getOtherProjects = (projects?: Array<{id: number, title: string, short_name: string}>) => {
  if (!projects) return []
  return projects.filter(project => project.id !== props.projectId)
}

const navigateToProject = async (projectId: number) => {
  try {
    await router.replace(`/projects/${projectId}`)
  } catch (err) {
    window.location.href = `/projects/${projectId}`
  }
}

// Inline genre editing
function startEditGenre(ps: ProjectSongResponse) {
  if (!ps.song) return
  editingGenreId.value = ps.song_id
  editingGenreValue.value = ps.song.genre || ''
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
  onSuccess: (_data, variables) => {
    // Update local state so we don't need to reload
    const ps = projectSongs.value.find(p => p.song_id === variables.id)
    if (ps?.song) {
      ps.song.genre = variables.genre
    }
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

function saveGenre(ps: ProjectSongResponse) {
  if (editingGenreId.value !== ps.song_id) return
  const newGenre = editingGenreValue.value.trim()

  // Skip if unchanged
  if ((ps.song?.genre || '') === newGenre) {
    cancelEditGenre()
    return
  }

  updateGenreMutation({ id: ps.song_id, genre: newGenre })
}

// Methods
const loadProjectSongs = async () => {
  isLoading.value = true
  error.value = null

  try {
    const response = await projectSongApi.list(props.projectId)
    projectSongs.value = response.project_songs
  } catch (err) {
    error.value = err instanceof Error ? err.message : 'Failed to load project songs'
  } finally {
    isLoading.value = false
  }
}

const loadProject = async () => {
  try {
    project.value = await projectApi.get(props.projectId)
  } catch (err) {
    console.error('Failed to load project:', err)
  }
}

const previewSong = (projectSong: ProjectSongResponse) => {
  previewingSong.value = projectSong
  showPreviewModal.value = true
}

const editProjectSong = (projectSong: ProjectSongResponse) => {
  editingProjectSong.value = projectSong
  showEditModal.value = true
}

const removeProjectSong = async (projectSong: ProjectSongResponse) => {
  const confirmed = await confirm({
    title: 'Song entfernen',
    message: `"${projectSong.song?.title}" aus dem Projekt entfernen?`,
    confirmText: 'Entfernen',
    cancelText: 'Abbrechen',
    variant: 'danger'
  })
  if (!confirmed) {
    return
  }

  try {
    await projectSongApi.remove(props.projectId, projectSong.song_id)
    await loadProjectSongs()
    toast.success(`"${projectSong.song?.title}" wurde entfernt.`)
  } catch (err) {
    toast.error('Song konnte nicht entfernt werden.')
  }
}

const handleSongAdded = () => {
  showAddSongModal.value = false
  loadProjectSongs()
}

const handleSongUpdated = () => {
  showEditModal.value = false
  editingProjectSong.value = null
  loadProjectSongs()
}

const handlePreviewClose = () => {
  showPreviewModal.value = false
  previewingSong.value = null
}

const updateDifficulty = async (projectSong: ProjectSongResponse, newDifficulty: string) => {
  try {
    await projectSongApi.update(props.projectId, projectSong.song_id, {
      difficulty: newDifficulty,
      priority: projectSong.priority,
      comment: projectSong.comment
    })
    projectSong.difficulty = newDifficulty
  } catch (err) {
    console.error('Failed to update difficulty:', err)
    toast.error('Schwierigkeit konnte nicht aktualisiert werden.')
  }
}

const updatePriority = async (projectSong: ProjectSongResponse, newPriority: number) => {
  if (isNaN(newPriority) || newPriority < 1 || newPriority > 4) {
    return
  }

  try {
    await projectSongApi.update(props.projectId, projectSong.song_id, {
      difficulty: projectSong.difficulty,
      priority: newPriority,
      comment: projectSong.comment
    })
    projectSong.priority = newPriority
  } catch (err) {
    console.error('Failed to update priority:', err)
    toast.error('Priorität konnte nicht aktualisiert werden.')
  }
}

const getDifficultyColor = (difficulty: string) => {
  const colors = {
    easy: 'bg-green-100 text-green-800',
    medium: 'bg-yellow-100 text-yellow-800',
    hard: 'bg-orange-100 text-orange-800',
    expert: 'bg-red-100 text-red-800'
  }
  return colors[difficulty as keyof typeof colors] || 'bg-gray-100 text-gray-800'
}

// Lifecycle
onMounted(() => {
  loadProjectSongs()
  loadProject()
})
</script>
