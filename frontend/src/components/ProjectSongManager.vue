<template>
  <div class="space-y-6">
    <!-- Header with Add Song Button -->
    <div class="flex flex-wrap gap-2 justify-between items-center">
      <h3 class="text-lg font-medium text-highlighted">Songs in Project</h3>
      <div class="flex flex-wrap gap-2">
        <UButton
          icon="i-lucide-file-text"
          color="neutral"
          variant="outline"
          :disabled="!sortedProjectSongs.length"
          @click="exportPDF"
          >Export PDF</UButton
        >
        <UButton icon="i-lucide-plus" @click="showAddSongModal = true">Add Song</UButton>
      </div>
    </div>

    <!-- Loading State -->
    <div v-if="isLoading" class="flex justify-center py-8">
      <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-indigo-600"></div>
    </div>

    <!-- Error State -->
    <div v-else-if="error" class="bg-red-50 border border-red-200 rounded-md p-4">
      <div class="flex">
        <UIcon name="i-lucide-circle-alert" class="h-5 w-5 text-red-400 shrink-0" />
        <div class="ml-3">
          <h3 class="text-sm font-medium text-red-800">Error loading project songs</h3>
          <p class="mt-1 text-sm text-red-700">{{ error }}</p>
        </div>
      </div>
    </div>

    <!-- Songs List -->
    <div v-else-if="projectSongs.length" class="border border-default rounded-lg overflow-hidden">
      <div class="flex flex-wrap gap-3 p-3 items-center">
        <UInput
          v-model="filterText"
          placeholder="Filter by title or filename"
          aria-label="Filter project songs"
          icon="i-lucide-search"
          class="flex-1 min-w-44"
        />
        <UInput
          v-model="copyrightFilter"
          type="search"
          aria-label="Filter copyright"
          placeholder="Copyright"
          class="min-w-32 flex-1"
        />
        <USelect
          v-model="priorityFilters"
          multiple
          aria-label="Filter priority"
          placeholder="All priorities"
          :items="[1, 2, 3, 4]"
          class="w-36"
        />
        <USelect
          v-model="genreFilters"
          multiple
          aria-label="Filter genre"
          placeholder="All genres"
          :items="genres"
          class="w-36"
        />
        <USelect
          v-model="difficultyFilters"
          multiple
          aria-label="Filter difficulty"
          placeholder="All difficulties"
          :items="levels"
          class="w-40"
        />
        <UButton
          v-if="
            priorityFilters.length ||
            genreFilters.length ||
            difficultyFilters.length ||
            filterText ||
            copyrightFilter
          "
          variant="ghost"
          color="neutral"
          @click="clearFilters"
          >Clear filters</UButton
        >
        <span class="text-muted text-sm"
          >{{ sortedProjectSongs.length }} of {{ projectSongs.length }} songs</span
        >
      </div>
      <datalist id="song-genres">
        <option v-for="genre in genres" :key="genre" :value="genre" />
      </datalist>
      <div class="overflow-x-auto">
        <table class="w-full text-sm text-left">
          <thead class="bg-muted">
            <tr>
              <th
                v-for="column in columns"
                :key="column"
                :aria-sort="
                  sortBy !== column ? 'none' : direction === 1 ? 'ascending' : 'descending'
                "
                class="p-3"
              >
                <UButton
                  size="sm"
                  color="neutral"
                  variant="ghost"
                  class="capitalize"
                  :trailing-icon="
                    sortBy !== column
                      ? 'i-lucide-arrow-up-down'
                      : direction === 1
                        ? 'i-lucide-arrow-up'
                        : 'i-lucide-arrow-down'
                  "
                  @click="sort(column)"
                  >{{ column }}</UButton
                >
              </th>
              <th class="text-right p-3">Actions</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-default">
            <tr
              v-for="projectSong in sortedProjectSongs"
              :key="projectSong.id"
              class="hover:bg-muted"
            >
              <td class="p-3 min-w-48">
                <RouterLink
                  :to="'/songs/' + projectSong.song_id"
                  class="font-medium text-highlighted"
                  >{{ projectSong.song?.title || 'Unknown song' }}</RouterLink
                >
                <p class="text-muted break-all">{{ projectSong.song?.filename }}</p>
                <p v-if="projectSong.comment" class="text-xs text-toned">
                  {{ projectSong.comment }}
                </p>
                <!-- Project Badges (excluding current project) -->
                <div
                  v-if="getOtherProjects(projectSong.song?.projects).length > 0"
                  class="flex flex-wrap gap-1 mt-1"
                >
                  <UButton
                    variant="soft"
                    size="xs"
                    v-for="project in getOtherProjects(projectSong.song?.projects)"
                    :key="project.id"
                    @click="navigateToProject(project.id)"
                    :title="`Go to project: ${project.title}`"
                  >
                    {{ project.short_name }}
                  </UButton>
                </div>
              </td>
              <td class="p-3">
                <GenreEditor
                  v-if="projectSong.song"
                  :song="projectSong.song"
                  @saved="projectSong.song.genre = $event"
                />
              </td>
              <td class="p-3">
                {{ projectSong.song?.copyright || '–' }}
              </td>
              <td class="p-3">
                <USelect
                  aria-label="Difficulty"
                  size="sm"
                  :model-value="projectSong.difficulty"
                  :class="getDifficultyColor(projectSong.difficulty)"
                  :items="['easy', 'medium', 'hard', 'expert']"
                  @update:model-value="updateDifficulty(projectSong, $event)"
                />
              </td>
              <td class="p-3">
                <USelect
                  aria-label="Priority"
                  size="sm"
                  :model-value="projectSong.priority"
                  :items="[1, 2, 3, 4]"
                  @update:model-value="updatePriority(projectSong, $event)"
                />
              </td>
              <td class="p-3">
                <div class="flex justify-end gap-2">
                  <UButton
                    size="sm"
                    variant="outline"
                    icon="i-lucide-eye"
                    @click="previewSong(projectSong)"
                    >Preview</UButton
                  >
                  <UButton
                    size="sm"
                    variant="outline"
                    color="neutral"
                    icon="i-lucide-pencil"
                    @click="editProjectSong(projectSong)"
                    >Edit</UButton
                  >
                  <UButton
                    size="sm"
                    icon="i-lucide-trash-2"
                    color="error"
                    variant="subtle"
                    @click="removeProjectSong(projectSong)"
                    >Remove</UButton
                  >
                </div>
              </td>
            </tr>
          </tbody>
        </table>
        <p class="p-4 text-muted" v-if="!sortedProjectSongs.length">
          No songs match these filters.
        </p>
      </div>
    </div>
    <!-- Empty State -->
    <div v-else class="text-center py-12">
      <UIcon name="i-lucide-music-2" class="mx-auto h-12 w-12 text-gray-400 block shrink-0" />
      <h3 class="mt-2 text-sm font-medium text-highlighted">No songs in project</h3>
      <p class="mt-1 text-sm text-muted">Get started by adding a song to this project.</p>
      <div class="mt-6">
        <UButton icon="i-lucide-plus" @click="showAddSongModal = true">Add Song</UButton>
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
import GenreEditor from '@/components/GenreEditor.vue'
import { genreOptions } from '@/components/songOptions'
import UInput from '@nuxt/ui/components/Input.vue'
import UIcon from '@nuxt/ui/components/Icon.vue'
import { useToast } from '@nuxt/ui/composables/useToast'
import { useConfirm } from '@/components/useConfirm'
import UButton from '@nuxt/ui/components/Button.vue'
import USelect from '@nuxt/ui/components/Select.vue'
import { ref, onMounted, computed, watch } from 'vue'
import { useRouter, RouterLink } from 'vue-router'
import { projectSongApi, projectApi } from '@/services/api'
import type { ProjectSongResponse, ProjectResponse, SongResponse } from '@/types/api'
import AddSongModal from './AddSongModal.vue'
import EditProjectSongModal from './EditProjectSongModal.vue'
import PreviewModal from './PreviewModal.vue'

const toast = useToast()
const confirmAction = useConfirm()

interface Props {
  projectId: number
}

const props = defineProps<Props>()
const router = useRouter()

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

const columns = ['title', 'genre', 'copyright', 'difficulty', 'priority'] as const
const levels = ['easy', 'medium', 'hard', 'expert']
const difficultyFilters = ref<string[]>([])
const genreFilters = ref<string[]>([])
const priorityFilters = ref<number[]>([])
const copyrightFilter = ref('')
function clearFilters() {
  priorityFilters.value = []
  difficultyFilters.value = []
  genreFilters.value = []
  copyrightFilter.value = ''
  filterText.value = ''
}
const filterText = ref('')
const genres = computed(() => genreOptions(projectSongs.value.map((p) => p.song)))
const sortedProjectSongs = computed(() => {
  const q = filterText.value.trim().toLowerCase()
  return projectSongs.value
    .filter(
      (p) =>
        (!difficultyFilters.value.length || difficultyFilters.value.includes(p.difficulty)) &&
        (!priorityFilters.value.length || priorityFilters.value.includes(p.priority)) &&
        (!genreFilters.value.length || genreFilters.value.includes(p.song?.genre || '')) &&
        (p.song?.copyright || '')
          .toLowerCase()
          .includes(copyrightFilter.value.trim().toLowerCase()) &&
        [p.song?.title, p.song?.filename].some((v) => (v || '').toLowerCase().includes(q)),
    )
    .sort((a, b) => {
      const key = sortBy.value
      if (key === 'priority') return direction.value * (a.priority - b.priority)
      if (key === 'difficulty')
        return direction.value * (levels.indexOf(a.difficulty) - levels.indexOf(b.difficulty))
      return (
        direction.value *
        (a.song?.[key] || '').localeCompare(b.song?.[key] || '', 'de', { sensitivity: 'base' })
      )
    })
})
async function exportPDF() {
  const tab = window.open('about:blank', '_pdf')
  if (!tab) {
    toast.add({ title: 'Allow pop-ups to open the PDF', color: 'warning' })
    return
  }
  const filters = [
    filterText.value,
    copyrightFilter.value && 'Copyright: ' + copyrightFilter.value,
    priorityFilters.value.length && 'Priority: ' + priorityFilters.value.join(', '),
    genreFilters.value.length && 'Genre: ' + genreFilters.value.join(', '),
    difficultyFilters.value.length && 'Difficulty: ' + difficultyFilters.value.join(', '),
  ]
    .filter(Boolean)
    .join(' | ')
  const rows = sortedProjectSongs.value
  try {
    const { songListPdf } = await import('./songListPdf')
    const url = URL.createObjectURL(songListPdf(project.value?.title || 'Project', filters, rows))
    tab.location.href = url
    window.setTimeout(() => URL.revokeObjectURL(url), 60000)
  } catch {
    tab.close()
    toast.add({ title: 'Could not export the song list', color: 'error' })
  }
}
// Helper functions
const getOtherProjects = (projects?: Array<{ id: number; title: string; short_name: string }>) => {
  if (!projects) return []
  return projects.filter((project) => project.id !== props.projectId)
}

const navigateToProject = async (projectId: number) => {
  console.log('Navigating to project:', projectId)
  try {
    // Use replace instead of push to force navigation
    await router.replace(`/projects/${projectId}`)
    console.log('Navigation completed')
  } catch (error) {
    console.error('Navigation failed:', error)
    // Fallback to window.location
    window.location.href = `/projects/${projectId}`
  }
}

// Methods
const loadProjectSongs = async () => {
  isLoading.value = true
  error.value = null

  try {
    const response = await projectSongApi.list(props.projectId)
    // The backend now includes project associations directly in the response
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
  if (
    !(await confirmAction(`Remove "${projectSong.song?.title}" from this project?`, 'Remove song'))
  ) {
    return
  }

  try {
    await projectSongApi.remove(props.projectId, projectSong.song_id)
    toast.add({ title: 'Song removed from project', color: 'success' })
    await loadProjectSongs() // Reload the list
  } catch (err) {
    toast.add({ title: 'Failed to remove song from project', color: 'error' })
  }
}

const handleSongAdded = () => {
  showAddSongModal.value = false
  loadProjectSongs() // Reload the list
}

const handleSongUpdated = () => {
  showEditModal.value = false
  editingProjectSong.value = null
  loadProjectSongs() // Reload the list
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
      comment: projectSong.comment,
    })
    // Update local state
    projectSong.difficulty = newDifficulty
  } catch (err) {
    console.error('Failed to update difficulty:', err)
    // Optionally show error message to user
  }
}

const updatePriority = async (projectSong: ProjectSongResponse, newPriority: number) => {
  if (isNaN(newPriority) || newPriority < 1 || newPriority > 4) {
    return // Invalid input, don't update
  }

  try {
    await projectSongApi.update(props.projectId, projectSong.song_id, {
      difficulty: projectSong.difficulty,
      priority: newPriority,
      comment: projectSong.comment,
    })
    // Update local state
    projectSong.priority = newPriority
  } catch (err) {
    console.error('Failed to update priority:', err)
    // Optionally show error message to user
  }
}

const getDifficultyColor = (difficulty: string) => {
  const colors = {
    easy: 'bg-green-100 text-green-800',
    medium: 'bg-yellow-100 text-yellow-800',
    hard: 'bg-orange-100 text-orange-800',
    expert: 'bg-red-100 text-red-800',
  }
  return colors[difficulty as keyof typeof colors] || 'bg-gray-100 text-gray-800'
}

// Lifecycle
onMounted(() => {
  loadProjectSongs()
  loadProject()
})
const sortBy = ref<(typeof columns)[number]>('title')
const direction = ref(1)
function sort(column: typeof sortBy.value) {
  direction.value = sortBy.value === column ? -direction.value : 1
  sortBy.value = column
}
</script>
