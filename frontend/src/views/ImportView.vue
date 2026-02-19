<template>
  <div class="space-y-6">
    <!-- Page Header -->
    <div>
      <h1 class="text-3xl font-bold text-gray-900">Import ABC Files</h1>
      <p class="mt-2 text-gray-600">Import ABC notation files into your song database</p>
    </div>

    <!-- Import Options -->
    <div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
      <!-- Single File Import -->
      <div class="bg-white rounded-lg shadow">
        <div class="px-6 py-4 border-b border-gray-200">
          <h2 class="text-lg font-medium text-gray-900">Import Single File</h2>
          <p class="mt-1 text-sm text-gray-600">Import a single ABC notation file</p>
        </div>
        <div class="p-6">
          <form @submit.prevent="importSingleFile" class="space-y-4">
            <div>
              <label for="file_path" class="block text-sm font-medium text-gray-700">File Path</label>
              <input
                id="file_path"
                v-model="singleFileForm.file_path"
                type="text"
                required
                class="mt-1 block w-full border border-gray-300 rounded-md px-3 py-2 focus:outline-none focus:ring-blue-500 focus:border-blue-500"
                placeholder="/path/to/song.abc"
              />
              <p class="mt-1 text-xs text-gray-500">Enter the full path to the ABC file</p>
            </div>
            <button
              type="submit"
              :disabled="isImportingSingle"
              class="w-full bg-blue-600 hover:bg-blue-700 text-white px-4 py-2 rounded-lg font-medium transition-colors disabled:opacity-50"
            >
              {{ isImportingSingle ? 'Importing...' : 'Import File' }}
            </button>
          </form>
        </div>
      </div>

      <!-- Directory Import -->
      <div class="bg-white rounded-lg shadow">
        <div class="px-6 py-4 border-b border-gray-200">
          <h2 class="text-lg font-medium text-gray-900">Import Directory</h2>
          <p class="mt-1 text-sm text-gray-600">Import all ABC files from a directory</p>
        </div>
        <div class="p-6">
          <form @submit.prevent="importDirectory" class="space-y-4">
            <div>
              <label for="directory_path" class="block text-sm font-medium text-gray-700">Directory Path</label>
              <input
                id="directory_path"
                v-model="directoryForm.directory_path"
                type="text"
                required
                class="mt-1 block w-full border border-gray-300 rounded-md px-3 py-2 focus:outline-none focus:ring-blue-500 focus:border-blue-500"
                placeholder="/path/to/songs/"
              />
              <p class="mt-1 text-xs text-gray-500">
                Enter the full path to the directory containing ABC files
                <span v-if="lastImportPathData?.path" class="block mt-1">
                  Last used: {{ lastImportPathData.path }}
                  <button
                    @click="useLastPath"
                    type="button"
                    class="ml-2 text-blue-600 hover:text-blue-800 text-xs underline"
                  >
                    Use this path
                  </button>
                </span>
              </p>
            </div>
            <button
              type="submit"
              :disabled="isImportingDirectory"
              class="w-full bg-green-600 hover:bg-green-700 text-white px-4 py-2 rounded-lg font-medium transition-colors disabled:opacity-50"
            >
              {{ isImportingDirectory ? 'Importing...' : 'Import Directory' }}
            </button>
          </form>
        </div>
      </div>
    </div>

    <!-- Quick Import Suggestions -->
    <div v-if="lastImportPathData?.path" class="bg-blue-50 border border-blue-200 rounded-lg p-6">
      <div class="flex">
        <svg class="w-5 h-5 text-blue-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13 16h-1v-4h-1m1-4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
        </svg>
        <div class="ml-3">
          <h3 class="text-sm font-medium text-blue-800">Quick Import</h3>
          <p class="mt-1 text-sm text-blue-700">
            Re-import from your last used directory: <code class="bg-blue-100 px-1 rounded">{{ lastImportPathData.path }}</code>
          </p>
          <div class="mt-3">
            <button
              @click="importLastPath"
              :disabled="isImportingDirectory"
              class="bg-blue-600 hover:bg-blue-700 text-white px-3 py-1 rounded text-sm font-medium transition-colors disabled:opacity-50"
            >
              Re-import from Last Path
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Import Results -->
    <div v-if="lastImportResult" class="bg-white rounded-lg shadow">
      <div class="px-6 py-4 border-b border-gray-200">
        <h2 class="text-lg font-medium text-gray-900">Import Results</h2>
      </div>
      <div class="p-6">
        <!-- Summary -->
        <div class="mb-6">
          <div class="grid grid-cols-2 md:grid-cols-6 gap-4">
           <div class="text-center">
             <div class="text-2xl font-bold text-gray-900">{{ lastImportResult.summary.total }}</div>
             <div class="text-sm text-gray-500">Total</div>
           </div>
           <div class="text-center">
             <div class="text-2xl font-bold text-green-600">{{ lastImportResult.summary.created }}</div>
             <div class="text-sm text-gray-500">Created</div>
           </div>
           <div class="text-center">
             <div class="text-2xl font-bold text-blue-600">{{ lastImportResult.summary.updated }}</div>
             <div class="text-sm text-gray-500">Updated</div>
           </div>
           <div class="text-center">
             <div class="text-2xl font-bold text-gray-600">{{ lastImportResult.summary.unchanged }}</div>
             <div class="text-sm text-gray-500">Unchanged</div>
           </div>
           <div class="text-center">
             <div class="text-2xl font-bold text-orange-600">{{ lastImportResult.summary.missing || 0 }}</div>
             <div class="text-sm text-gray-500">Datei fehlt</div>
           </div>
           <div class="text-center">
             <div class="text-2xl font-bold text-red-600">{{ lastImportResult.summary.errors }}</div>
             <div class="text-sm text-gray-500">Errors</div>
           </div>
          </div>
        </div>

        <!-- Detailed Results -->
        <div v-if="lastImportResult.results.length > 0">
          <div class="flex items-center justify-between mb-4">
            <h3 class="text-sm font-medium text-gray-900">Detailed Results</h3>
            <div class="flex gap-2 flex-wrap">
              <button
                @click="selectedResultFilter = null"
                :class="[
                  'px-3 py-1 rounded-full text-xs font-medium transition-colors',
                  selectedResultFilter === null
                    ? 'bg-gray-900 text-white'
                    : 'bg-gray-100 text-gray-700 hover:bg-gray-200'
                ]"
              >
                All ({{ lastImportResult.results.length }})
              </button>
              <button
                @click="selectedResultFilter = 'created'"
                :class="[
                  'px-3 py-1 rounded-full text-xs font-medium transition-colors',
                  selectedResultFilter === 'created'
                    ? 'bg-green-600 text-white'
                    : 'bg-green-100 text-green-700 hover:bg-green-200'
                ]"
              >
                Created ({{ lastImportResult.summary.created }})
              </button>
              <button
                @click="selectedResultFilter = 'updated'"
                :class="[
                  'px-3 py-1 rounded-full text-xs font-medium transition-colors',
                  selectedResultFilter === 'updated'
                    ? 'bg-blue-600 text-white'
                    : 'bg-blue-100 text-blue-700 hover:bg-blue-200'
                ]"
              >
                Updated ({{ lastImportResult.summary.updated }})
              </button>
              <button
                @click="selectedResultFilter = 'unchanged'"
                :class="[
                  'px-3 py-1 rounded-full text-xs font-medium transition-colors',
                  selectedResultFilter === 'unchanged'
                    ? 'bg-gray-600 text-white'
                    : 'bg-gray-100 text-gray-700 hover:bg-gray-200'
                ]"
              >
                Unchanged ({{ lastImportResult.summary.unchanged }})
              </button>
              <button
                @click="selectedResultFilter = 'missing'"
                :class="[
                  'px-3 py-1 rounded-full text-xs font-medium transition-colors',
                  selectedResultFilter === 'missing'
                    ? 'bg-orange-600 text-white'
                    : 'bg-orange-100 text-orange-700 hover:bg-orange-200'
                ]"
              >
                Missing ({{ lastImportResult.summary.missing || 0 }})
              </button>
              <button
                @click="selectedResultFilter = 'error'"
                :class="[
                  'px-3 py-1 rounded-full text-xs font-medium transition-colors',
                  selectedResultFilter === 'error'
                    ? 'bg-red-600 text-white'
                    : 'bg-red-100 text-red-700 hover:bg-red-200'
                ]"
              >
                Errors ({{ lastImportResult.results.filter(r => r.error).length }})
              </button>
            </div>
          </div>
          <div class="space-y-2 max-h-96 overflow-y-auto">
            <!-- Error View: Simple list of errors only -->
            <template v-if="selectedResultFilter === 'error'">
              <div
                v-for="result in filteredImportResults"
                :key="result.filename"
                class="p-4 bg-red-50 border border-red-200 rounded-lg"
              >
                <div class="flex items-start">
                  <div class="flex-shrink-0">
                    <svg class="h-5 w-5 text-red-400" fill="currentColor" viewBox="0 0 20 20">
                      <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zM8.707 7.293a1 1 0 00-1.414 1.414L8.586 10l-1.293 1.293a1 1 0 101.414 1.414L10 11.414l1.293 1.293a1 1 0 001.414-1.414L11.414 10l1.293-1.293a1 1 0 00-1.414-1.414L10 8.586 8.707 7.293z" clip-rule="evenodd" />
                    </svg>
                  </div>
                  <div class="ml-3 flex-1">
                    <h4 class="font-medium text-red-800">{{ result.filename }}</h4>
                    <p class="mt-1 text-sm text-red-700">{{ result.error }}</p>
                    <p v-if="result.title" class="mt-1 text-xs text-red-600">Title: {{ result.title }}</p>
                  </div>
                </div>
              </div>
            </template>

            <!-- Regular View: All other actions -->
            <template v-else>
              <div
                v-for="result in filteredImportResults"
                :key="result.filename"
                class="flex items-center justify-between p-3 border border-gray-200 rounded-lg"
              >
                <div class="flex-1">
                  <div class="flex items-center">
                    <span class="font-medium text-gray-900" :class="{ 'line-through text-gray-500': result.action === 'missing' }">{{ result.title || result.filename }}</span>
                    <span
                      :class="[
                        'ml-2 px-2 py-1 rounded-full text-xs font-medium',
                        result.action === 'created' ? 'bg-green-100 text-green-800' :
                        result.action === 'updated' ? 'bg-blue-100 text-blue-800' :
                        result.action === 'unchanged' ? 'bg-gray-100 text-gray-800' :
                        result.action === 'missing' ? 'bg-orange-100 text-orange-800' :
                        'bg-red-100 text-red-800'
                      ]"
                    >
                      {{ actionLabel[result.action] || result.action }}
                    </span>
                  </div>
                  <div class="text-sm text-gray-500">{{ result.filename }}</div>
                  <div v-if="result.changes && result.changes.length > 0" class="text-xs text-gray-400">
                    Changes: {{ result.changes.join(', ') }}
                  </div>
                  <div v-if="result.error" class="text-xs text-red-600">
                    Error: {{ result.error }}
                  </div>
                  <div v-if="result.action === 'missing' && result.projects && result.projects.length > 0" class="mt-1 flex flex-wrap gap-1">
                    <span class="text-xs text-gray-500 mr-1">Verwendet in:</span>
                    <RouterLink
                      v-for="proj in result.projects"
                      :key="proj.id"
                      :to="`/projects/${proj.id}`"
                      class="inline-flex items-center px-2 py-0.5 text-xs font-medium rounded-full bg-blue-100 text-blue-800 hover:bg-blue-200 transition-colors"
                    >
                      {{ proj.short_name }}
                    </RouterLink>
                  </div>
                </div>
              </div>
            </template>
          </div>
        </div>

        <!-- Success Actions -->
        <div v-if="lastImportResult.success && lastImportResult.summary.created > 0" class="mt-6 flex gap-3">
          <RouterLink
            to="/songs"
            class="bg-blue-600 hover:bg-blue-700 text-white px-4 py-2 rounded-lg font-medium transition-colors"
          >
            View Imported Songs
          </RouterLink>
          <button
            @click="clearResults"
            class="bg-gray-100 hover:bg-gray-200 text-gray-700 px-4 py-2 rounded-lg font-medium transition-colors"
          >
            Clear Results
          </button>
        </div>
      </div>
    </div>

    <!-- Error Display -->
    <div v-if="importError" class="bg-red-50 border border-red-200 rounded-lg p-4">
      <div class="flex">
        <svg class="w-5 h-5 text-red-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 8v4m0 4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
        </svg>
        <div class="ml-3">
          <h3 class="text-sm font-medium text-red-800">Import Error</h3>
          <p class="mt-2 text-sm text-red-700">{{ importError.message }}</p>
        </div>
      </div>
    </div>

    <!-- Help Section -->
    <div class="bg-gray-50 rounded-lg p-6">
      <h2 class="text-lg font-medium text-gray-900 mb-4">Import Help</h2>
      <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
        <div>
          <h3 class="text-sm font-medium text-gray-900 mb-2">Supported Formats</h3>
          <ul class="text-sm text-gray-600 space-y-1">
            <li>• ABC notation files (.abc)</li>
            <li>• Files must contain valid ABC headers (T: for title)</li>
            <li>• UTF-8 encoding recommended</li>
          </ul>
        </div>
        <div>
          <h3 class="text-sm font-medium text-gray-900 mb-2">Import Behavior</h3>
          <ul class="text-sm text-gray-600 space-y-1">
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
import { ref, reactive, onMounted, computed } from 'vue'
import { useMutation, useQueryClient } from '@tanstack/vue-query'
import { RouterLink } from 'vue-router'
import { importApi } from '@/services/api'
import type { ImportResponse } from '@/types/api'

const queryClient = useQueryClient()

const actionLabel: Record<string, string> = {
  created: 'Erstellt',
  updated: 'Aktualisiert',
  unchanged: 'Unverändert',
  missing: 'Datei fehlt',
}

// Filter state for import results
const selectedResultFilter = ref<string | null>(null)

// Form state
const singleFileForm = reactive({
  file_path: ''
})

const directoryForm = reactive({
  directory_path: ''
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

// Load on mount
onMounted(async () => {
  await loadLastImportPath()
  try {
    const result = await importApi.getLastImportPath()
    if (result?.path && result.path.trim() !== '' && !directoryForm.directory_path) {
      directoryForm.directory_path = result.path
    }
  } catch (err) {
    // silently ignore - loadLastImportPath already handles display
  }
})

// Results state
const lastImportResult = ref<ImportResponse | null>(null)
const importError = ref<any>(null)

// Filtered import results based on selected filter
const filteredImportResults = computed(() => {
  if (!lastImportResult.value) return []
  if (!selectedResultFilter.value) return lastImportResult.value.results

  if (selectedResultFilter.value === 'error') {
    return lastImportResult.value.results.filter(r => r.error)
  }

  return lastImportResult.value.results.filter(r => r.action === selectedResultFilter.value)
})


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
  }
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
  }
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
