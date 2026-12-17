<template>
  <UModal
    open
    title="Add Song to Project"
    :ui="{ content: 'max-w-2xl' }"
    @update:open="!$event && $emit('close')"
  >
    <template #body>
      <!-- Song Info -->
      <div class="mt-4 p-4 bg-muted rounded-md">
        <h4 class="text-sm font-medium text-highlighted">{{ song.title }}</h4>
        <p class="text-sm text-muted">{{ song.filename }}</p>
        <p v-if="song.genre" class="text-xs text-gray-400 mt-1">{{ song.genre }}</p>
      </div>

      <!-- Select Project -->
      <div class="mt-4">
        <label class="block text-sm font-medium text-gray-700 mb-2"> Select Project </label>

        <!-- Loading -->
        <div v-if="isLoadingProjects" class="flex justify-center py-4">
          <div class="animate-spin rounded-full h-6 w-6 border-b-2 border-indigo-600"></div>
        </div>

        <!-- Projects List -->
        <div
          v-else-if="availableProjects.length > 0"
          class="max-h-60 overflow-y-auto border border-default rounded-md"
        >
          <div
            v-for="project in availableProjects"
            :key="project.id"
            role="button"
            tabindex="0"
            @keydown.enter="selectProject(project)"
            @keydown.space.prevent="selectProject(project)"
            @click="selectProject(project)"
            :class="[
              'p-3 cursor-pointer hover:bg-muted border-b border-default last:border-b-0',
              selectedProject?.id === project.id ? 'bg-indigo-50 border-indigo-200' : '',
            ]"
          >
            <div class="flex justify-between items-start">
              <div>
                <p class="text-sm font-medium text-highlighted">{{ project.title }}</p>
                <p class="text-sm text-muted">{{ project.short_name }}</p>
              </div>
              <div v-if="selectedProject?.id === project.id" class="text-blue-600">
                <UIcon name="i-lucide-check" class="h-5 w-5 shrink-0" />
              </div>
            </div>
          </div>
        </div>

        <!-- No Projects -->
        <div v-else class="text-center py-4 text-muted">No projects found</div>
      </div>

      <!-- Song Configuration -->
      <div v-if="selectedProject" class="mt-6 space-y-4 p-4 bg-muted rounded-md">
        <h4 class="text-sm font-medium text-highlighted">Song Configuration</h4>

        <!-- Difficulty -->
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1"> Difficulty </label>
          <USelect
            v-model="songConfig.difficulty"
            class="w-full"
            aria-label="Difficulty"
            :items="difficultyOptions"
          />
        </div>

        <!-- Priority -->
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">
            Priority (1 = highest)
          </label>
          <USelect
            v-model="songConfig.priority"
            class="w-full"
            aria-label="Priority"
            :items="priorityOptions"
          />
        </div>

        <!-- Comment -->
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1"> Comment (optional) </label>
          <UTextarea
            v-model="songConfig.comment"
            :rows="2"
            placeholder="Add a comment about this song in the project..."
            class="w-full"
          />
        </div>
      </div>

      <!-- Actions -->
      <div class="mt-6 flex flex-wrap justify-end gap-2">
        <UButton color="neutral" variant="outline" @click="$emit('close')"> Cancel </UButton>
        <UButton @click="addSongToProject" :disabled="!selectedProject || isAdding">
          <span v-if="isAdding">Adding...</span>
          <span v-else>Add to Project</span>
        </UButton>
      </div>
    </template>
  </UModal>
</template>

<script setup lang="ts">
import UIcon from '@nuxt/ui/components/Icon.vue'
import { useToast } from '@nuxt/ui/composables/useToast'
import UButton from '@nuxt/ui/components/Button.vue'
import UModal from '@nuxt/ui/components/Modal.vue'
import USelect from '@nuxt/ui/components/Select.vue'
import UTextarea from '@nuxt/ui/components/Textarea.vue'
import { priorityOptions, difficultyOptions } from '@/components/songOptions'
import { ref, onMounted } from 'vue'
import { projectApi, projectSongApi } from '@/services/api'
import type { SongResponse, ProjectResponse, AddSongToProjectRequest } from '@/types/api'

const toast = useToast()

interface Props {
  song: SongResponse
}

const props = defineProps<Props>()
const emit = defineEmits<{
  close: []
  added: []
}>()

// State
const availableProjects = ref<ProjectResponse[]>([])
const selectedProject = ref<ProjectResponse | null>(null)
const isLoadingProjects = ref(false)
const isAdding = ref(false)

const songConfig = ref<AddSongToProjectRequest>({
  difficulty: 'medium',
  priority: 2,
  comment: '',
})

// Methods
const loadProjects = async () => {
  isLoadingProjects.value = true
  try {
    const response = await projectApi.list()
    availableProjects.value = response.projects
  } catch (err) {
    console.error('Failed to load projects:', err)
  } finally {
    isLoadingProjects.value = false
  }
}

const selectProject = (project: ProjectResponse) => {
  selectedProject.value = project
}

const addSongToProject = async () => {
  if (!selectedProject.value) return

  isAdding.value = true
  try {
    await projectSongApi.add(selectedProject.value.id, props.song.id, {
      difficulty: songConfig.value.difficulty,
      priority: songConfig.value.priority,
      comment: songConfig.value.comment || undefined,
    })
    toast.add({ title: 'Song added to project', color: 'success' })
    emit('added')
  } catch (err) {
    toast.add({ title: 'Failed to add song to project', color: 'error' })
    console.error('Failed to add song:', err)
  } finally {
    isAdding.value = false
  }
}

// Lifecycle
onMounted(() => {
  loadProjects()
})
</script>
