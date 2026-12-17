<template>
  <UModal
    open
    :title="`Preview PDFs - ${song.title}`"
    :ui="{ content: 'max-w-2xl' }"
    @update:open="!$event && $emit('close')"
  >
    <template #body>
      <!-- Content -->
      <div class="mt-4">
        <!-- Find PDFs Section -->
        <div class="mb-6">
          <h4 class="text-md font-medium text-highlighted mb-3">Find Existing PDFs</h4>
          <div class="space-y-3">
            <div>
              <label for="abc_file_dir" class="block text-sm font-medium text-gray-700"
                >ABC File Directory</label
              >
              <UInput
                id="abc_file_dir"
                v-model="abcFileDir"
                type="text"
                required
                placeholder="/path/to/abc/files"
                class="w-full"
              />
              <p class="mt-1 text-xs text-muted">
                Enter the directory containing the ABC file and PDFs
              </p>
            </div>
            <UButton
              icon="i-lucide-search"
              block
              @click="findPDFs"
              :disabled="isSearching || !abcFileDir.trim()"
            >
              {{ isSearching ? 'Searching...' : 'Find PDFs' }}
            </UButton>
          </div>
        </div>

        <!-- PDF List Section -->
        <div>
          <div class="flex flex-wrap gap-2 items-center justify-between mb-3">
            <h4 class="text-md font-medium text-highlighted">Available PDFs</h4>
            <div class="flex gap-4">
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
            <p class="text-xs text-gray-400">Enter the ABC directory to search for existing PDFs</p>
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
import { useMutation, useQuery, useQueryClient } from '@tanstack/vue-query'
import { songApi } from '@/services/api'
import type { SongResponse } from '@/types/api'

interface Props {
  song: SongResponse
  project?: { abc_file_dir_preference?: string } | null
}

const props = defineProps<Props>()
const emit = defineEmits<{
  close: []
}>()

const queryClient = useQueryClient()

// State
const abcFileDir = ref('')
const error = ref('')
const pdfs = ref<Array<{ filename: string; size: number; created_at: string }>>([])
const isLoadingPDFs = ref(false)

// Initialize abc_file_dir with project preference
onMounted(() => {
  if (props.project?.abc_file_dir_preference) {
    abcFileDir.value = props.project.abc_file_dir_preference
    // Auto-search for PDFs if we have a default directory
    findPDFs()
  }
})

// Mutations
const { mutate: findPDFsMutation, isPending: isSearching } = useMutation({
  mutationFn: (data: { abc_file_dir: string }) => songApi.generatePreview(props.song.id, data),
  onSuccess: (response) => {
    error.value = ''
    // Convert filenames to PDF objects with mock data since we don't have file stats
    pdfs.value = response.pdf_files.map((filename) => ({
      filename,
      size: 0, // We don't have size info when just finding files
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
const findPDFs = () => {
  if (!abcFileDir.value.trim()) return

  findPDFsMutation({
    abc_file_dir: abcFileDir.value.trim(),
  })
}

const refreshPDFs = async () => {
  if (!abcFileDir.value.trim()) return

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
  if (!abcFileDir.value.trim()) {
    error.value = 'ABC file directory is required to open PDF'
    return
  }

  const url = songApi.getPreviewPDFUrl(props.song.id, filename, abcFileDir.value.trim())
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

// No automatic loading on mount since we need the ABC directory first
</script>
