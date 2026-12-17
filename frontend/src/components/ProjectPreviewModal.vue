<template>
  <UModal
    open
    :title="`Preview PDFs - ${project.title}`"
    :ui="{ content: 'max-w-2xl' }"
    @update:open="!$event && $emit('close')"
  >
    <template #body>
      <!-- Content -->
      <div class="mt-4">
        <!-- Song Selection -->
        <div class="mb-6">
          <h4 class="text-md font-medium text-highlighted mb-3">Select Song</h4>
          <div v-if="isLoadingSongs" class="text-center py-4">
            <div class="animate-spin rounded-full h-6 w-6 border-b-2 border-blue-600 mx-auto"></div>
            <p class="mt-2 text-sm text-muted">Loading songs...</p>
          </div>
          <div v-else-if="projectSongs.length === 0" class="text-center py-4">
            <p class="text-sm text-muted">No songs in this project</p>
          </div>
          <div v-else class="space-y-2 max-h-32 overflow-y-auto">
            <div
              v-for="projectSong in projectSongs"
              :key="projectSong.id"
              class="flex items-center p-2 border border-default rounded-lg hover:bg-muted cursor-pointer transition-colors"
              :class="{ 'bg-blue-50 border-blue-300': selectedSong?.id === projectSong.song?.id }"
              role="button"
              tabindex="0"
              @keydown.enter="selectSong(projectSong.song!)"
              @keydown.space.prevent="selectSong(projectSong.song!)"
              @click="selectSong(projectSong.song!)"
            >
              <div class="flex-1">
                <div class="font-medium text-highlighted">{{ projectSong.song?.title }}</div>
                <div class="text-sm text-muted">{{ projectSong.song?.filename }}</div>
              </div>
              <div class="text-xs text-gray-400">Priority: {{ projectSong.priority }}</div>
            </div>
          </div>
        </div>

        <!-- ABC Directory -->
        <div class="mb-6">
          <h4 class="text-md font-medium text-highlighted mb-3">ABC File Directory</h4>
          <div class="space-y-3">
            <div>
              <UInput
                v-model="abcFileDir"
                type="text"
                placeholder="/path/to/abc/files"
                class="w-full"
              />
              <p class="mt-1 text-xs text-muted">
                Directory containing ABC files and PDFs
                <span v-if="project.abc_file_dir_preference" class="text-blue-600">
                  (Default: {{ project.abc_file_dir_preference }})
                </span>
              </p>
            </div>
            <UButton
              icon="i-lucide-search"
              block
              @click="findPDFs"
              :disabled="isSearching || !selectedSong || !abcFileDir.trim()"
            >
              {{ isSearching ? 'Searching...' : 'Find PDFs for Selected Song' }}
            </UButton>
          </div>
        </div>

        <!-- PDF List Section -->
        <div v-if="selectedSong">
          <div class="flex flex-wrap gap-2 items-center justify-between mb-3">
            <h4 class="text-md font-medium text-highlighted">
              PDFs for "{{ selectedSong.title }}"
            </h4>
            <UButton
              icon="i-lucide-refresh-cw"
              color="neutral"
              variant="ghost"
              @click="refreshPDFs"
              :disabled="isRefreshing || !abcFileDir.trim()"
            >
              {{ isRefreshing ? 'Refreshing...' : 'Refresh' }}
            </UButton>
          </div>

          <!-- Loading State -->
          <div v-if="isLoadingPDFs" class="text-center py-8">
            <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-blue-600 mx-auto"></div>
            <p class="mt-2 text-sm text-muted">Loading PDFs...</p>
          </div>

          <!-- Empty State -->
          <div v-else-if="!pdfs.length" class="text-center py-8">
            <UIcon
              name="i-lucide-file-text"
              class="mx-auto h-12 w-12 text-gray-400 block shrink-0"
            />
            <p class="mt-2 text-sm text-muted">No PDFs found</p>
            <p class="text-xs text-gray-400">
              Select a song and search for PDFs in the ABC directory
            </p>
          </div>

          <!-- PDF List -->
          <div v-else class="space-y-2 max-h-64 overflow-y-auto">
            <div
              v-for="pdf in pdfs"
              :key="pdf.filename"
              class="flex flex-wrap gap-2 items-center justify-between p-3 border border-default rounded-lg hover:bg-muted transition-colors"
            >
              <div class="flex-1">
                <div class="flex items-center">
                  <UIcon name="i-lucide-file-text" class="w-5 h-5 text-red-500 mr-2 shrink-0" />
                  <span class="font-medium text-highlighted">{{ pdf.filename }}</span>
                </div>
                <div class="text-sm text-muted mt-1">
                  {{ formatFileSize(pdf.size) }} • {{ formatDate(pdf.created_at) }}
                </div>
              </div>
              <UButton icon="i-lucide-file-text" @click="openPDF(pdf.filename)"> Open </UButton>
            </div>
          </div>
        </div>

        <!-- Error Display -->
        <div v-if="error" class="mt-4 bg-red-50 border border-red-200 rounded-lg p-4">
          <div class="flex">
            <UIcon name="i-lucide-circle-alert" class="w-5 h-5 text-red-400 shrink-0" />
            <div class="ml-3">
              <h3 class="text-sm font-medium text-red-800">Error</h3>
              <p class="mt-2 text-sm text-red-700">{{ error }}</p>
            </div>
          </div>
        </div>
      </div>
    </template>
  </UModal>
</template>

<script setup lang="ts">
import UIcon from '@nuxt/ui/components/Icon.vue'
import UButton from '@nuxt/ui/components/Button.vue'
import UInput from '@nuxt/ui/components/Input.vue'
import UModal from '@nuxt/ui/components/Modal.vue'
import { ref, computed, onMounted } from 'vue'
import { useMutation, useQuery } from '@tanstack/vue-query'
import { songApi, projectSongApi } from '@/services/api'
import type { ProjectResponse, SongResponse } from '@/types/api'

interface Props {
  project: ProjectResponse
}

const props = defineProps<Props>()
const emit = defineEmits<{
  close: []
}>()

// State
const abcFileDir = ref(props.project.abc_file_dir_preference || '')
const selectedSong = ref<SongResponse | null>(null)
const error = ref('')
const pdfs = ref<Array<{ filename: string; size: number; created_at: string }>>([])
const isLoadingPDFs = ref(false)

// Queries
const { data: projectSongsData, isLoading: isLoadingSongs } = useQuery({
  queryKey: ['project-songs', props.project.id],
  queryFn: () => projectSongApi.list(props.project.id),
  refetchOnWindowFocus: false,
})

const projectSongs = computed(() => projectSongsData.value?.project_songs || [])

// Mutations
const { mutate: findPDFsMutation, isPending: isSearching } = useMutation({
  mutationFn: (data: { songId: number; abc_file_dir: string }) =>
    songApi.generatePreview(data.songId, { abc_file_dir: data.abc_file_dir }),
  onSuccess: (response) => {
    error.value = ''
    pdfs.value = response.pdf_files.map((filename) => ({
      filename,
      size: 0,
      created_at: new Date().toISOString(),
    }))
  },
  onError: (err: any) => {
    error.value = err.message || 'Failed to find PDFs'
    pdfs.value = []
  },
})

// State for refresh button
const isRefreshing = ref(false)

// Methods
const selectSong = (song: SongResponse) => {
  selectedSong.value = song
  pdfs.value = [] // Clear previous PDFs
  error.value = ''
}

const findPDFs = () => {
  if (!selectedSong.value || !abcFileDir.value.trim()) return

  findPDFsMutation({
    songId: selectedSong.value.id,
    abc_file_dir: abcFileDir.value.trim(),
  })
}

const refreshPDFs = async () => {
  if (!selectedSong.value || !abcFileDir.value.trim()) return

  isRefreshing.value = true
  try {
    await findPDFs()
    error.value = ''
  } catch (err: any) {
    error.value = err.message || 'Failed to refresh PDFs'
  } finally {
    isRefreshing.value = false
  }
}

const openPDF = (filename: string) => {
  if (!selectedSong.value || !abcFileDir.value.trim()) {
    error.value = 'Song and ABC file directory are required to open PDF'
    return
  }

  const url = songApi.getPreviewPDFUrl(selectedSong.value.id, filename, abcFileDir.value.trim())
  window.open(url, '_blank')
}

const formatFileSize = (bytes: number) => {
  if (bytes === 0) return 'Unknown size'
  const k = 1024
  const sizes = ['Bytes', 'KB', 'MB', 'GB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i]
}

const formatDate = (dateString: string) => {
  return new Date(dateString).toLocaleString()
}
</script>
