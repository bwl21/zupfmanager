<script setup lang="ts">
import { ref } from 'vue'
import { useQueryClient } from '@tanstack/vue-query'
import { useToast } from '@nuxt/ui/composables/useToast'
import UButton from '@nuxt/ui/components/Button.vue'
import UInput from '@nuxt/ui/components/Input.vue'
import { songApi } from '@/services/api'
import type { SongResponse } from '@/types/api'

const props = defineProps<{ song: SongResponse }>()
const emit = defineEmits<{ saved: [genre: string] }>()
const editing = ref(false)
const saving = ref(false)
const genre = ref('')
const toast = useToast()
const client = useQueryClient()

const getGenreColor = (genre?: string) => {
  const colors: Record<string, string> = {
    altchr: 'bg-purple-100 text-purple-800',
    neuchr: 'bg-blue-100 text-blue-800',
    saek: 'bg-green-100 text-green-800',
    klass: 'bg-yellow-100 text-yellow-800',
    trad: 'bg-red-100 text-red-800',
  }
  return colors[genre?.toLowerCase() || ''] || 'bg-gray-100 text-gray-800'
}

function edit() {
  genre.value = props.song.genre || ''
  editing.value = true
}

async function save() {
  const value = genre.value.trim()
  if (value === (props.song.genre || '')) {
    editing.value = false
    return
  }
  saving.value = true
  try {
    await songApi.update(props.song.id, { genre: value })
    emit('saved', value)
    editing.value = false
    client.invalidateQueries({ queryKey: ['songs'] })
    toast.add({ title: 'Genre updated', color: 'success' })
  } catch {
    toast.add({ title: 'Could not save genre', color: 'error' })
  } finally {
    saving.value = false
  }
}
</script>
<template>
  <form
    v-if="editing"
    class="flex gap-1 items-center"
    @submit.prevent="save"
    @keydown.esc="editing = false"
  >
    <UInput
      v-model="genre"
      autofocus
      list="song-genres"
      aria-label="Genre"
      class="w-32"
      :disabled="saving"
    />
    <UButton
      type="submit"
      icon="i-lucide-check"
      aria-label="Save genre"
      :loading="saving"
      size="xs"
    />
    <UButton
      type="button"
      icon="i-lucide-x"
      aria-label="Cancel"
      color="neutral"
      variant="ghost"
      size="xs"
      :disabled="saving"
      @click="editing = false"
    />
  </form>
  <UButton
    v-else
    :class="getGenreColor(song.genre)"
    variant="soft"
    color="neutral"
    size="xs"
    trailing-icon="i-lucide-pencil"
    :aria-label="'Edit genre for ' + song.title"
    @click="edit"
    >{{ song.genre || 'No genre' }}</UButton
  >
</template>
