<template>
  <div class="space-y-6">
    <!-- Header with Add Song Button -->
    <div class="flex flex-wrap gap-2 justify-between items-center">
      <h3 class="text-lg font-medium text-highlighted">Songs in Project</h3>
      <UButton icon="i-lucide-plus" @click="showAddSongModal = true">Add Song</UButton>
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
    <div v-else-if="projectSongs.length > 0" class="bg-white shadow overflow-hidden sm:rounded-md">
      <ul class="divide-y divide-gray-200">
        <li v-for="projectSong in sortedProjectSongs" :key="projectSong.id" class="px-6 py-4">
          <div class="flex flex-wrap gap-2 items-center justify-between">
            <div class="flex-1 min-w-0">
              <div class="flex flex-wrap items-center gap-2">
                <div class="min-w-0 basis-full lg:flex-1 break-all">
                  <p class="text-sm font-medium text-highlighted truncate">
                    {{ projectSong.song?.title || 'Unknown Song' }}
                  </p>
                  <p class="text-sm text-muted">
                    {{ projectSong.song?.filename }}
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
                </div>

                <!-- Difficulty Badge/Select -->
                <div class="relative">
                  <USelect
                    aria-label="Difficulty"
                    size="sm"
                    :model-value="projectSong.difficulty"
                    :class="getDifficultyColor(projectSong.difficulty)"
                    :items="['easy', 'medium', 'hard', 'expert']"
                    @update:model-value="updateDifficulty(projectSong, $event)"
                  />
                </div>

                <!-- Priority Badge/Select -->
                <div class="relative">
                  <USelect
                    aria-label="Priority"
                    size="sm"
                    :model-value="projectSong.priority"
                    :items="[1, 2, 3, 4]"
                    @update:model-value="updatePriority(projectSong, $event)"
                  />
                </div>

                <!-- Action Buttons -->
                <div class="flex flex-wrap gap-2">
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
              </div>

              <!-- Comment -->
              <p v-if="projectSong.comment" class="mt-2 text-sm text-toned">
                {{ projectSong.comment }}
              </p>
            </div>
          </div>
        </li>
      </ul>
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

// Computed property for sorted songs
const sortedProjectSongs = computed(() => {
  return [...projectSongs.value].sort((a, b) => {
    const titleA = a.song?.title || 'Unknown Song'
    const titleB = b.song?.title || 'Unknown Song'
    return titleA.localeCompare(titleB, 'de', { sensitivity: 'base' })
  })
})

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
</script>
