<template>
  <UModal
    open
    title="Edit Song Settings"
    :ui="{ content: 'max-w-2xl' }"
    @update:open="!$event && $emit('close')"
  >
    <template #body>
      <!-- Song Info -->
      <div class="mt-4 p-4 bg-muted rounded-md">
        <h4 class="text-sm font-medium text-highlighted">{{ projectSong.song?.title }}</h4>
        <p class="text-sm text-muted">{{ projectSong.song?.filename }}</p>
        <p v-if="projectSong.song?.genre" class="text-xs text-gray-400 mt-1">
          {{ projectSong.song?.genre }}
        </p>
      </div>

      <fieldset class="mt-4 grid sm:grid-cols-2 gap-3 text-sm">
        <legend class="font-medium mb-2">Song metadata · all projects</legend>
        <label>Genre<UInput v-model="metadata.genre" class="w-full" list="song-genres" /></label>
        <label>Copyright<UInput v-model="metadata.copyright" class="w-full" /></label>
        <label class="sm:col-span-2"
          >Table of contents info<UInput v-model="metadata.tocinfo" class="w-full"
        /></label>
      </fieldset>

      <div class="mt-6 space-y-4">
        <!-- Difficulty -->
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1"> Difficulty </label>
          <USelect
            v-model="formData.difficulty"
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
            v-model="formData.priority"
            class="w-full"
            aria-label="Priority"
            :items="priorityOptions"
          />
        </div>

        <!-- Comment -->
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1"> Comment (optional) </label>
          <UTextarea
            v-model="formData.comment"
            :rows="3"
            placeholder="Add a comment about this song in the project..."
            class="w-full"
          />
        </div>
      </div>

      <!-- Actions -->
      <div class="mt-6 flex flex-wrap justify-end gap-2">
        <UButton color="neutral" variant="outline" @click="$emit('close')"> Cancel </UButton>
        <UButton @click="updateProjectSong" :disabled="isUpdating">
          <span v-if="isUpdating">Updating...</span>
          <span v-else>Update Song</span>
        </UButton>
      </div>
    </template>
  </UModal>
</template>

<script setup lang="ts">
import UInput from '@nuxt/ui/components/Input.vue'
import { useQueryClient } from '@tanstack/vue-query'
import { useToast } from '@nuxt/ui/composables/useToast'
import UButton from '@nuxt/ui/components/Button.vue'
import UModal from '@nuxt/ui/components/Modal.vue'
import USelect from '@nuxt/ui/components/Select.vue'
import UTextarea from '@nuxt/ui/components/Textarea.vue'
import { priorityOptions, difficultyOptions } from '@/components/songOptions'
import { ref } from 'vue'
import { projectSongApi, songApi } from '@/services/api'
import type { ProjectSongResponse, UpdateProjectSongRequest } from '@/types/api'

const toast = useToast()

interface Props {
  projectSong: ProjectSongResponse
}

const props = defineProps<Props>()
const emit = defineEmits<{
  close: []
  songUpdated: []
}>()

// State
const client = useQueryClient()
const metadata = ref({
  genre: props.projectSong.song?.genre || '',
  copyright: props.projectSong.song?.copyright || '',
  tocinfo: props.projectSong.song?.tocinfo || '',
})
const isUpdating = ref(false)
const formData = ref<UpdateProjectSongRequest>({
  difficulty: props.projectSong.difficulty,
  priority: props.projectSong.priority,
  comment: props.projectSong.comment || '',
})

// Methods
const updateProjectSong = async () => {
  isUpdating.value = true
  try {
    await projectSongApi.update(props.projectSong.project_id, props.projectSong.song_id, {
      difficulty: formData.value.difficulty,
      priority: formData.value.priority,
      comment: formData.value.comment || undefined,
    })
    const changes = Object.fromEntries(
      (Object.keys(metadata.value) as Array<keyof typeof metadata.value>)
        .filter((k) => metadata.value[k] !== (props.projectSong.song?.[k] || ''))
        .map((k) => [k, metadata.value[k]]),
    )
    if (Object.keys(changes).length) {
      await songApi.update(props.projectSong.song_id, changes)
      client.invalidateQueries({ queryKey: ['songs'] })
    }
    toast.add({ title: 'Song updated', color: 'success' })
    emit('songUpdated')
  } catch (err) {
    toast.add({ title: 'Failed to update song settings', color: 'error' })
    console.error('Failed to update song:', err)
  } finally {
    isUpdating.value = false
  }
}
</script>
