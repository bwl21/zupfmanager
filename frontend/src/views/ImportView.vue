<template>
  <div class="space-y-6">
    <!-- Page Header -->
    <div>
      <h1 class="text-3xl font-bold tracking-tight text-highlighted">Import ABC Files</h1>
      <p class="mt-2 text-toned">Import ABC notation files into your song database</p>
    </div>

    <!-- Import Options -->
    <div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
      <!-- Single File Import -->
      <UCard :ui="{ body: 'p-0 sm:p-0' }">
        <div class="px-6 py-4 border-b border-default">
          <h2 class="text-lg font-medium text-highlighted">Import Single File</h2>
          <p class="mt-1 text-sm text-toned">Import a single ABC notation file</p>
        </div>
        <div class="p-6">
          <form @submit.prevent="importSingleFile" class="space-y-4">
            <div>
              <label for="file_path" class="block text-sm font-medium text-gray-700"
                >File Path</label
              >
              <UInput
                id="file_path"
                v-model="singleFileForm.file_path"
                type="text"
                required
                placeholder="/path/to/song.abc"
                class="w-full"
              />
              <p class="mt-1 text-xs text-muted">Enter the full path to the ABC file</p>
            </div>
            <UButton block type="submit" :disabled="isImportingSingle">
              {{ isImportingSingle ? 'Importing...' : 'Import File' }}
            </UButton>
          </form>
        </div>
      </UCard>

      <!-- Directory Import -->
      <UCard :ui="{ body: 'p-0 sm:p-0' }">
        <div class="px-6 py-4 border-b border-default">
          <h2 class="text-lg font-medium text-highlighted">Import Directory</h2>
          <p class="mt-1 text-sm text-toned">Import all ABC files from a directory</p>
        </div>
        <div class="p-6">
          <form @submit.prevent="importDirectory" class="space-y-4">
            <div>
              <label for="directory_path" class="block text-sm font-medium text-gray-700"
                >Directory Path</label
              >
              <UInput
                id="directory_path"
                v-model="directoryForm.directory_path"
                type="text"
                required
                placeholder="/path/to/songs/"
                class="w-full"
              />
              <p class="mt-1 text-xs text-muted">
                Enter the full path to the directory containing ABC files
                <span v-if="lastImportPathData?.path" class="block mt-1">
                  Last used: {{ lastImportPathData.path }}
                  <UButton color="neutral" variant="ghost" @click="useLastPath" type="button">
                    Use this path
                  </UButton>
                </span>
              </p>
            </div>
            <UButton block type="submit" :disabled="isImportingDirectory">
              {{ isImportingDirectory ? 'Importing...' : 'Import Directory' }}
            </UButton>
          </form>
        </div>
      </UCard>
    </div>

    <!-- Quick Import Suggestions -->
    <div v-if="lastImportPathData?.path" class="bg-blue-50 border border-blue-200 rounded-lg p-6">
      <div class="flex">
        <UIcon name="i-lucide-info" class="w-5 h-5 text-blue-400 shrink-0" />
        <div class="ml-3">
          <h3 class="text-sm font-medium text-blue-800">Quick Import</h3>
          <p class="mt-1 text-sm text-blue-700">
            Re-import from your last used directory:
            <code class="bg-blue-100 px-1 rounded">{{ lastImportPathData.path }}</code>
          </p>
          <div class="mt-3">
            <UButton
              icon="i-lucide-import"
              @click="importLastPath"
              :disabled="isImportingDirectory"
            >
              Re-import from Last Path
            </UButton>
          </div>
        </div>
      </div>
    </div>

    <!-- Import Results -->
    <UCard v-if="lastImportResult" :ui="{ body: 'p-0 sm:p-0' }">
      <div class="px-6 py-4 border-b border-default">
        <h2 class="text-lg font-medium text-highlighted">Import Results</h2>
      </div>
      <div class="p-6">
        <!-- Summary -->
        <div class="mb-6">
          <div class="grid grid-cols-2 md:grid-cols-5 gap-4">
            <div class="text-center">
              <div class="text-2xl font-bold text-highlighted break-all">
                {{ lastImportResult.summary.total }}
              </div>
              <div class="text-sm text-muted">Total</div>
            </div>
            <div class="text-center">
              <div class="text-2xl font-bold text-green-600">
                {{ lastImportResult.summary.created }}
              </div>
              <div class="text-sm text-muted">Created</div>
            </div>
            <div class="text-center">
              <div class="text-2xl font-bold text-blue-600">
                {{ lastImportResult.summary.updated }}
              </div>
              <div class="text-sm text-muted">Updated</div>
            </div>
            <div class="text-center">
              <div class="text-2xl font-bold text-toned">
                {{ lastImportResult.summary.unchanged }}
              </div>
              <div class="text-sm text-muted">Unchanged</div>
            </div>
            <div class="text-center">
              <div class="text-2xl font-bold text-red-600">
                {{ lastImportResult.summary.errors }}
              </div>
              <div class="text-sm text-muted">Errors</div>
            </div>
          </div>
        </div>

        <!-- Detailed Results -->
        <div v-if="lastImportResult.results.length > 0">
          <h3 class="text-sm font-medium text-highlighted mb-3">Detailed Results</h3>
          <div class="space-y-2 max-h-64 overflow-y-auto">
            <div
              v-for="result in lastImportResult.results"
              :key="result.filename"
              class="flex flex-wrap gap-2 items-center justify-between p-3 border border-default rounded-lg"
            >
              <div class="flex-1">
                <div class="flex items-center">
                  <span class="font-medium text-highlighted">{{
                    result.title || result.filename
                  }}</span>
                  <span
                    :class="[
                      'ml-2 px-2 py-1 rounded-full text-xs font-medium',
                      result.action === 'created'
                        ? 'bg-green-100 text-green-800'
                        : result.action === 'updated'
                          ? 'bg-blue-100 text-blue-800'
                          : result.action === 'unchanged'
                            ? 'bg-gray-100 text-gray-800'
                            : 'bg-red-100 text-red-800',
                    ]"
                  >
                    {{ result.action }}
                  </span>
                </div>
                <div class="text-sm text-muted">{{ result.filename }}</div>
                <div
                  v-if="result.changes && result.changes.length > 0"
                  class="text-xs text-gray-400"
                >
                  Changes: {{ result.changes.join(', ') }}
                </div>
                <div v-if="result.error" class="text-xs text-red-600">
                  Error: {{ result.error }}
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- Success Actions -->
        <div
          v-if="lastImportResult.success && lastImportResult.summary.created > 0"
          class="mt-6 flex flex-wrap gap-3"
        >
          <UButton to="/songs" icon="i-lucide-music-2">View Imported Songs</UButton>
          <UButton icon="i-lucide-x" color="neutral" variant="ghost" @click="clearResults">
            Clear Results
          </UButton>
        </div>
      </div>
    </UCard>

    <!-- Error Display -->
    <div v-if="importError" class="bg-red-50 border border-red-200 rounded-lg p-4">
      <div class="flex">
        <UIcon name="i-lucide-circle-alert" class="w-5 h-5 text-red-400 shrink-0" />
        <div class="ml-3">
          <h3 class="text-sm font-medium text-red-800">Import Error</h3>
          <p class="mt-2 text-sm text-red-700">{{ importError.message }}</p>
        </div>
      </div>
    </div>

    <!-- Help Section -->
    <div class="bg-muted rounded-lg p-6">
      <h2 class="text-lg font-medium text-highlighted mb-4">Import Help</h2>
      <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
        <div>
          <h3 class="text-sm font-medium text-highlighted mb-2">Supported Formats</h3>
          <ul class="text-sm text-toned space-y-1">
            <li>• ABC notation files (.abc)</li>
            <li>• Files must contain valid ABC headers (T: for title)</li>
            <li>• UTF-8 encoding recommended</li>
          </ul>
        </div>
        <div>
          <h3 class="text-sm font-medium text-highlighted mb-2">Import Behavior</h3>
          <ul class="text-sm text-toned space-y-1">
            <li>• Existing songs are updated if filename matches</li>
            <li>• New songs are created with unique filenames</li>
            <li>• Invalid files are skipped with error messages</li>
          </ul>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import UIcon from '@nuxt/ui/components/Icon.vue'
import UButton from '@nuxt/ui/components/Button.vue'
import UCard from '@nuxt/ui/components/Card.vue'
import UInput from '@nuxt/ui/components/Input.vue'
import { ref, reactive, onMounted } from 'vue'
import { useMutation, useQueryClient } from '@tanstack/vue-query'

import { importApi } from '@/services/api'
import type { ImportResponse } from '@/types/api'

const queryClient = useQueryClient()

// Form state
const singleFileForm = reactive({
  file_path: '',
})

const directoryForm = reactive({
  directory_path: '',
})

// Store last import path data for display
const lastImportPathData = ref<{ path: string } | null>(null)

// Load last import path data for display purposes
const loadLastImportPath = async () => {
  try {
    const result = await importApi.getLastImportPath()
    lastImportPathData.value = result
    return result
  } catch (err) {
    console.error('Failed to load last import path for display:', err)
    return null
  }
}

onMounted(async () => {
  const result = await loadLastImportPath()
  if (result?.path?.trim() && !directoryForm.directory_path) {
    directoryForm.directory_path = result.path
  }
})

// Results state
const lastImportResult = ref<ImportResponse | null>(null)
const importError = ref<any>(null)

// Single file import mutation
const { mutate: importFileMutation, isPending: isImportingSingle } = useMutation({
  mutationFn: importApi.file,
  onSuccess: (data) => {
    lastImportResult.value = data
    importError.value = null
    singleFileForm.file_path = ''
    // Invalidate all songs-related queries to refresh the list
    queryClient.invalidateQueries({ queryKey: ['songs'] })
    queryClient.invalidateQueries({ predicate: (query) => query.queryKey[0] === 'songs' })
  },
  onError: (error) => {
    importError.value = error
    lastImportResult.value = null
  },
})

// Directory import mutation
const { mutate: importDirectoryMutation, isPending: isImportingDirectory } = useMutation({
  mutationFn: importApi.directory,
  onSuccess: async (data) => {
    lastImportResult.value = data
    importError.value = null
    // Invalidate all songs-related queries to refresh the list
    queryClient.invalidateQueries({ queryKey: ['songs'] })
    queryClient.invalidateQueries({ predicate: (query) => query.queryKey[0] === 'songs' })
    // Reload last import path data for display
    await loadLastImportPath()
    // Don't clear the directory path - keep it for convenience
    // directoryForm.directory_path = ''
  },
  onError: (error) => {
    importError.value = error
    lastImportResult.value = null
  },
})

function importSingleFile() {
  importFileMutation({ file_path: singleFileForm.file_path })
}

function importDirectory() {
  importDirectoryMutation({ directory_path: directoryForm.directory_path })
}

async function importLastPath() {
  const result = await loadLastImportPath()
  if (result?.path && result.path.trim() !== '') {
    directoryForm.directory_path = result.path
    importDirectory()
  }
}

async function useLastPath() {
  const result = await loadLastImportPath()
  if (result?.path && result.path.trim() !== '') {
    directoryForm.directory_path = result.path
  }
}

function clearResults() {
  lastImportResult.value = null
  importError.value = null
}
</script>
