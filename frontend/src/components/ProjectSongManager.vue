<template>
  <div class="space-y-4">
    <!-- Header with Add Song Button -->
     <div class="flex justify-between items-center">
       <h3 class="text-lg font-medium text-gray-900">Songs in Project</h3>
       <div class="flex gap-2">
         <button
           @click="exportPDF"
           class="inline-flex items-center px-4 py-2 border border-gray-300 text-sm font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-indigo-500"
           title="Export as PDF"
         >
           <svg class="-ml-1 mr-2 h-5 w-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
             <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M7 21h10a2 2 0 002-2V9.414a1 1 0 00-.293-.707l-5.414-5.414A1 1 0 0012.586 3H7a2 2 0 00-2 2v14a2 2 0 002 2z" />
           </svg>
           PDF
         </button>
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
      <div class="flex flex-col gap-3 bg-white rounded-lg shadow px-4 py-3">
        <!-- Search & Sort Row -->
        <div class="flex flex-wrap gap-3 items-center">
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
            <option value="copyright">Copyright</option>
          </select>
          <button
            @click="toggleSortDir"
            class="inline-flex items-center px-2 py-1.5 border border-gray-300 rounded-md text-sm text-gray-600 hover:bg-gray-50 focus:outline-none focus:ring-1 focus:ring-indigo-500"
            :title="sortDir === 'asc' ? 'Aufsteigend' : 'Absteigend'"
          >
            {{ sortDir === 'asc' ? '↑' : '↓' }}
          </button>
        </div>

        <!-- Priority Filter (Multi-select) -->
        <div class="flex flex-wrap gap-2 items-center">
          <span class="text-xs font-medium text-gray-700">Priorität:</span>
          <div class="flex flex-wrap gap-2">
            <label v-for="p in [1, 2, 3, 4]" :key="p" class="flex items-center gap-2">
              <input
                type="checkbox"
                :value="p.toString()"
                :checked="priorityFilters.includes(p.toString())"
                @change="togglePriorityFilter(p.toString())"
                class="rounded border-gray-300"
              />
              <span class="text-sm text-gray-600">{{ p }}</span>
            </label>
          </div>
        </div>

        <!-- Genre Filter (Multi-select) -->
        <div class="flex flex-wrap gap-2 items-center">
          <span class="text-xs font-medium text-gray-700">Genre:</span>
          <div class="flex flex-wrap gap-2">
            <label v-for="genre in uniqueGenres" :key="genre" class="flex items-center gap-2">
              <input
                type="checkbox"
                :value="genre"
                :checked="genreFilters.includes(genre)"
                @change="toggleGenreFilter(genre)"
                class="rounded border-gray-300"
              />
              <span class="text-xs px-2 py-0.5 rounded-full" :class="getGenreColor(genre)">
                {{ genre }}
              </span>
            </label>
          </div>
        </div>

        <!-- Difficulty Filter (Multi-select) -->
        <div class="flex flex-wrap gap-2 items-center">
          <span class="text-xs font-medium text-gray-700">Schwierigkeit:</span>
          <div class="flex flex-wrap gap-2">
            <label v-for="diff in ['easy', 'medium', 'hard', 'expert']" :key="diff" class="flex items-center gap-2">
              <input
                type="checkbox"
                :value="diff"
                :checked="difficultyFilters.includes(diff)"
                @change="toggleDifficultyFilter(diff)"
                class="rounded border-gray-300"
              />
              <span class="text-xs px-2 py-0.5 rounded-full" :class="getDifficultyColor(diff)">
                {{ diff }}
              </span>
            </label>
          </div>
        </div>

        <!-- Copyright Filter -->
        <div class="flex flex-wrap gap-2 items-center">
          <span class="text-xs font-medium text-gray-700">Copyright:</span>
          <input
            v-model="copyrightFilter"
            type="text"
            placeholder="Filtern..."
            class="flex-1 min-w-[180px] text-sm border border-gray-300 rounded-md px-2 py-1.5 focus:ring-indigo-500 focus:border-indigo-500"
          />
        </div>
      </div>

      <!-- Count -->
      <div class="text-sm text-gray-500">
        {{ filteredAndSortedSongs.length }} von {{ projectSongs.length }} Songs
        <template v-if="filterText || priorityFilters.length || genreFilters.length || difficultyFilters.length || copyrightFilter"> (gefiltert)</template>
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
              <th @click="setSortBy('copyright')" class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider hidden md:table-cell cursor-pointer hover:text-gray-700 select-none">
                Copyright {{ sortBy === 'copyright' ? (sortDir === 'asc' ? '↑' : '↓') : '' }}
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

              <!-- Genre (inline editable, colored chips) -->
              <td class="px-4 py-3 hidden sm:table-cell">
                <template v-if="editingGenreId === ps.song_id">
                  <div class="relative">
                    <button
                      @click="toggleGenreDropdown"
                      class="w-full px-2 py-1 text-sm border border-blue-400 rounded focus:outline-none focus:ring-1 focus:ring-blue-500 text-left bg-white flex items-center justify-between"
                    >
                      <span :class="editingGenreValue ? getGenreColor(editingGenreValue) + ' px-2 py-0.5 rounded-full text-xs font-medium' : 'text-gray-500'">
                        {{ editingGenreValue || '– keine –' }}
                      </span>
                      <svg class="w-4 h-4 text-gray-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 14l-7 7m0 0l-7-7m7 7V3" />
                      </svg>
                    </button>
                    <div
                      v-if="showGenreDropdown"
                      class="absolute top-full left-0 right-0 mt-1 bg-white border border-gray-300 rounded shadow-lg z-10 p-2 flex flex-wrap gap-2"
                    >
                      <button
                        class="px-3 py-1 text-xs border border-gray-300 rounded-full hover:bg-gray-100 transition-colors"
                        @click="selectGenre('')"
                      >
                        – keine –
                      </button>
                      <button
                        v-for="genre in uniqueGenres"
                        :key="genre"
                        :class="getGenreColor(genre) + ' px-3 py-1 text-xs font-medium rounded-full transition-opacity hover:opacity-80'"
                        @click="selectGenre(genre)"
                      >
                        {{ genre }}
                      </button>
                    </div>
                  </div>
                </template>
                <template v-else>
                  <span
                    @click="startEditGenre(ps)"
                    class="inline-flex items-center gap-1 cursor-pointer px-3 py-1 rounded-full text-xs font-medium transition-colors"
                    :class="getGenreColor(ps.song?.genre)"
                    title="Klicken zum Bearbeiten"
                  >
                    {{ ps.song?.genre || '–' }}
                    <svg class="w-3 h-3" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                      <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15.232 5.232l3.536 3.536m-2.036-5.036a2.5 2.5 0 113.536 3.536L6.5 21.036H3v-3.572L16.732 3.732z" />
                    </svg>
                  </span>
                </template>
              </td>

              <!-- Copyright -->
              <td class="px-4 py-3 hidden md:table-cell text-sm text-gray-600">
                {{ ps.song?.copyright || '–' }}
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
import { jsPDF } from 'jspdf'
import autoTable from 'jspdf-autotable'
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
const sortBy = ref<'title' | 'difficulty' | 'priority' | 'genre' | 'copyright'>('title')
const sortDir = ref<'asc' | 'desc'>('asc')
const priorityFilters = ref<string[]>([])
const genreFilters = ref<string[]>([])
const difficultyFilters = ref<string[]>([])
const copyrightFilter = ref('')

// Inline genre editing state
const editingGenreId = ref<number | null>(null)
const editingGenreValue = ref('')
const genreInputRef = ref<HTMLInputElement[] | null>(null)
const showGenreDropdown = ref(false)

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

 const togglePriorityFilter = (priority: string) => {
   const idx = priorityFilters.value.indexOf(priority)
   if (idx > -1) {
     priorityFilters.value.splice(idx, 1)
   } else {
     priorityFilters.value.push(priority)
   }
 }

 const toggleGenreFilter = (genre: string) => {
   const idx = genreFilters.value.indexOf(genre)
   if (idx > -1) {
     genreFilters.value.splice(idx, 1)
   } else {
     genreFilters.value.push(genre)
   }
 }

 const toggleDifficultyFilter = (difficulty: string) => {
   const idx = difficultyFilters.value.indexOf(difficulty)
   if (idx > -1) {
     difficultyFilters.value.splice(idx, 1)
   } else {
     difficultyFilters.value.push(difficulty)
   }
 }

// Difficulty order for sorting
const difficultyOrder: Record<string, number> = { easy: 0, medium: 1, hard: 2, expert: 3 }

// Predefined genre options
const predefinedGenres = ['altchr', 'neuchr', 'saek', 'klass', 'trad']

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

  // Priority filter (OR logic within filter)
  if (priorityFilters.value.length > 0) {
    const priorities = priorityFilters.value.map(p => parseInt(p))
    songs = songs.filter(ps => priorities.includes(ps.priority))
  }

  // Genre filter (OR logic within filter)
  if (genreFilters.value.length > 0) {
    songs = songs.filter(ps => genreFilters.value.includes(ps.song?.genre || ''))
  }

  // Difficulty filter (OR logic within filter)
  if (difficultyFilters.value.length > 0) {
    songs = songs.filter(ps => difficultyFilters.value.includes(ps.difficulty))
  }

   // Copyright filter
   if (copyrightFilter.value) {
     const q = copyrightFilter.value.toLowerCase()
     songs = songs.filter(ps => {
       const copyright = (ps.song?.copyright || '').toLowerCase()
       return copyright.includes(q)
     })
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
       case 'copyright': {
         const cA = a.song?.copyright || ''
         const cB = b.song?.copyright || ''
         cmp = cA.localeCompare(cB, 'de', { sensitivity: 'base' })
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
   showGenreDropdown.value = false
 }

 function cancelEditGenre() {
   editingGenreId.value = null
   editingGenreValue.value = ''
   showGenreDropdown.value = false
 }

 function toggleGenreDropdown() {
   showGenreDropdown.value = !showGenreDropdown.value
 }

 function selectGenre(genre: string) {
   editingGenreValue.value = genre
   showGenreDropdown.value = false
   // Save immediately
   setTimeout(() => {
     const ps = projectSongs.value.find(p => p.song_id === editingGenreId.value)
     if (ps) saveGenre(ps)
   }, 0)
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

 const getGenreColor = (genre?: string) => {
 const colors: Record<string, string> = {
   altchr: 'bg-purple-100 text-purple-800',
   neuchr: 'bg-blue-100 text-blue-800',
   saek: 'bg-green-100 text-green-800',
   klass: 'bg-yellow-100 text-yellow-800',
   trad: 'bg-red-100 text-red-800'
 }
 return colors[genre?.toLowerCase() || ''] || 'bg-gray-100 text-gray-800'
 }

 // PDF Export
 const exportPDF = () => {
 const doc = new jsPDF({
  orientation: 'landscape',
  unit: 'mm',
  format: 'a4'
 })

 const pageWidth = doc.internal.pageSize.getWidth()
 let yPos = 8

 // Title & Info
 doc.setFont('helvetica', 'bold')
 doc.setFontSize(13)
 doc.text(`${project.value?.title || 'Project'}`, 5, yPos)
 yPos += 4

 // Subtitle with C-Zeile and Filename
 doc.setFont('helvetica', 'normal')
 doc.setFontSize(10)
 const cZeile = '–'
 doc.text(`C-Zeile: ${cZeile} | Dateiname: ${filteredAndSortedSongs.value[0]?.song?.filename || '–'}`, 5, yPos)
 yPos += 3

 // Timestamp & Filter info
 doc.setFontSize(9)
 const date = new Date().toLocaleDateString('de-DE')
 doc.text(`Generiert: ${date}`, 5, yPos)
 yPos += 2

 // Filter summary (compact)
 const filterParts: string[] = []
 if (filterText.value) filterParts.push(`S:${filterText.value}`)
 if (priorityFilters.value.length > 0) filterParts.push(`Pr:${priorityFilters.value.join(',')}`)
 if (genreFilters.value.length > 0) filterParts.push(`G:${genreFilters.value.join(',')}`)
 if (difficultyFilters.value.length > 0) filterParts.push(`D:${difficultyFilters.value.join(',')}`)
 if (copyrightFilter.value) filterParts.push(`C:${copyrightFilter.value}`)

 if (filterParts.length > 0) {
  doc.setTextColor(100, 100, 100)
  doc.setFontSize(7.5)
  doc.text(`Filter: ${filterParts.join(' | ')}`, 5, yPos)
  yPos += 1.5
 }
 doc.setTextColor(0)

 // Table data
 const tableBody = filteredAndSortedSongs.value.map(ps => [
 ps.song?.title || '–',
 ps.song?.filename || '–',
 ps.song?.genre || '–',
 ps.song?.copyright || '–',
 ps.difficulty || '–',
 String(ps.priority || '–'),
 ps.comment || ''
 ])

 // Add table with autoTable
 autoTable(doc, {
  head: [['Title', 'Filename', 'Genre', 'Copyright', 'Diff', 'Prio', 'Comment']],
  body: tableBody,
  startY: yPos,
  margin: { top: 8, right: 2, bottom: 10, left: 2 },
  pageBreak: 'auto',
  didDrawPage: (data) => {
   // Footer
   const pageCount = (doc as any).internal.pages.length - 1
   const pageSize = doc.internal.pageSize
   const pageHeight = pageSize.getHeight()
   const pageWidth = pageSize.getWidth()
   doc.setFontSize(8)
   doc.setTextColor(150)
   doc.text(
    `Page ${data.pageNumber} of ${pageCount} | Total: ${filteredAndSortedSongs.value.length} songs`,
    pageWidth / 2,
    pageHeight - 7,
    { align: 'center' }
   )
  },
  headStyles: {
   fillColor: [220, 220, 220],
   textColor: [0, 0, 0],
   fontStyle: 'bold',
   font: 'helvetica',
   fontSize: 12,
   cellPadding: 0.8,
   lineColor: [180, 180, 180],
   lineWidth: 0.5
  },
  bodyStyles: {
   font: 'helvetica',
   fontSize: 11,
   cellPadding: 0.6,
   lineColor: [220, 220, 220],
   lineWidth: 0.3,
   textColor: [50, 50, 50]
  },
  alternateRowStyles: {
   fillColor: [250, 250, 250]
  },
  columnStyles: {
   0: { cellWidth: 55 }, // Title
   1: { cellWidth: 75 }, // Filename (wider)
   2: { cellWidth: 30 }, // Genre
   3: { cellWidth: 28 }, // Copyright (narrower)
   4: { cellWidth: 25 }, // Difficulty
   5: { cellWidth: 20 }, // Priority
   6: { cellWidth: 38 } // Comment (smaller)
  },
  didDrawCell: (data) => {
   // Repeat header on new pages
   if (data.row.section === 'head') {
    data.cell.styles.fillColor = [220, 220, 220]
   }
  }
 })

 // Open in reusable tab for download
 const pdfBlob = doc.output('blob')
 const pdfUrl = URL.createObjectURL(pdfBlob)
 window.open(pdfUrl, '_pdf')
 }

 // Lifecycle
 onMounted(() => {
 loadProjectSongs()
 loadProject()
 })
</script>
