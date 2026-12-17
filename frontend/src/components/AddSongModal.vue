<template>
  <UModal
    open
    title="Add Song to Project"
    :ui="{ content: 'max-w-2xl' }"
    @update:open="!$event && $emit('close')"
  >
    <template #body>
      <!-- Search Songs -->
      <div class="mt-4">
        <label class="block text-sm font-medium text-gray-700 mb-2"> Search Songs </label>
        <UInput
          v-model="searchQuery"
          @input="searchSongs"
          type="text"
          placeholder="Search by title or filename..."
          class="w-full"
        />
      </div>

      <!-- Available Songs -->
      <div class="mt-4">
        <label class="block text-sm font-medium text-gray-700 mb-2"> Available Songs </label>

        <!-- Loading -->
        <div v-if="isLoadingSongs" class="flex justify-center py-4">
          <div class="animate-spin rounded-full h-6 w-6 border-b-2 border-indigo-600"></div>
        </div>

        <!-- Songs List -->
        <div
          v-else-if="availableSongs.length > 0"
          class="max-h-60 overflow-y-auto border border-default rounded-md"
        >
          <div
            v-for="song in availableSongs"
            :key="song.id"
            role="button"
            tabindex="0"
            @keydown.enter="selectSong(song)"
            @keydown.space.prevent="selectSong(song)"
            @click="selectSong(song)"
            :class="[
              'p-3 cursor-pointer hover:bg-muted border-b border-default last:border-b-0',
              selectedSong?.id === song.id ? 'bg-indigo-50 border-indigo-200' : '',
            ]"
          >
            <div class="flex justify-between items-start">
              <div class="flex-1">
                <p class="text-sm font-medium text-highlighted">{{ song.title }}</p>
                <p class="text-sm text-muted">{{ song.filename }}</p>

                <!-- Project Badges -->
                <div
                  v-if="song.projects && song.projects.length > 0"
                  class="flex flex-wrap gap-1 mt-1"
                >
                  <span
                    v-for="project in song.projects"
                    :key="project.id"
                    class="inline-flex items-center px-1.5 py-0.5 text-xs font-medium rounded bg-blue-100 text-blue-800"
                    :title="`In project: ${project.title}`"
                  >
                    {{ project.short_name }}
                  </span>
                </div>

                <p v-if="song.genre" class="text-xs text-gray-400 mt-1">{{ song.genre }}</p>
              </div>
              <div v-if="selectedSong?.id === song.id" class="text-blue-600">
                <UIcon name="i-lucide-check" class="h-5 w-5 shrink-0" />
              </div>
            </div>
          </div>
        </div>

        <!-- No Songs -->
        <div v-else class="text-center py-4 text-muted">No songs found</div>
      </div>

      <!-- Song Configuration -->
      <div v-if="selectedSong" class="mt-6 space-y-4 p-4 bg-muted rounded-md">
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
        <UButton @click="addSongToProject" :disabled="!selectedSong || isAdding">
          <span v-if="isAdding">Adding...</span>
          <span v-else>Add Song</span>
        </UButton>
      </div>
    </template>
  </UModal>
</template>

<script setup lang="ts">
import UIcon from '@nuxt/ui/components/Icon.vue'
import { useToast } from '@nuxt/ui/composables/useToast'
import UButton from '@nuxt/ui/components/Button.vue'
import UInput from '@nuxt/ui/components/Input.vue'
import UModal from '@nuxt/ui/components/Modal.vue'
import USelect from '@nuxt/ui/components/Select.vue'
import UTextarea from '@nuxt/ui/components/Textarea.vue'
import { priorityOptions, difficultyOptions } from '@/components/songOptions'
import { ref, onMounted } from 'vue'
import { songApi, projectSongApi, projectApi } from '@/services/api'
import type { SongResponse, AddSongToProjectRequest } from '@/types/api'

const toast = useToast()

interface Props {
  projectId: number
}

const props = defineProps<Props>()
const emit = defineEmits<{
  close: []
  songAdded: []
}>()

// State
const searchQuery = ref('')
const availableSongs = ref<SongResponse[]>([])
const selectedSong = ref<SongResponse | null>(null)
const isLoadingSongs = ref(false)
const isAdding = ref(false)

const songConfig = ref<AddSongToProjectRequest>({
  difficulty: 'medium',
  priority: 2,
  comment: '',
})

// Methods
const loadSongs = async () => {
  isLoadingSongs.value = true
  try {
    const response = await songApi.list()
    // Songs now include project associations directly from the API
    availableSongs.value = response.songs
  } catch (err) {
    console.error('Failed to load songs:', err)
  } finally {
    isLoadingSongs.value = false
  }
}

const searchSongs = async () => {
  if (!searchQuery.value.trim()) {
    await loadSongs()
    return
  }

  isLoadingSongs.value = true
  try {
    const response = await songApi.search(searchQuery.value)
    // Songs now include project associations directly from the API
    availableSongs.value = response.songs
  } catch (err) {
    console.error('Failed to search songs:', err)
  } finally {
    isLoadingSongs.value = false
  }
}

const selectSong = (song: SongResponse) => {
  selectedSong.value = song
}

const addSongToProject = async () => {
  if (!selectedSong.value) return

  isAdding.value = true
  try {
    await projectSongApi.add(props.projectId, selectedSong.value.id, {
      difficulty: songConfig.value.difficulty,
      priority: songConfig.value.priority,
      comment: songConfig.value.comment || undefined,
    })
    toast.add({ title: 'Song added to project', color: 'success' })
    emit('songAdded')
  } catch (err) {
    toast.add({ title: 'Failed to add song to project', color: 'error' })
    console.error('Failed to add song:', err)
  } finally {
    isAdding.value = false
  }
}

// Lifecycle
onMounted(() => {
  loadSongs()
})
</script>
