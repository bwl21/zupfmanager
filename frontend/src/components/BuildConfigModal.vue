<template>
  <UModal
    open
    title="Configure Project Build"
    :ui="{ content: 'max-w-2xl' }"
    @update:open="!$event && $emit('close')"
  >
    <template #body>
      <!-- Build Configuration Form -->
      <div class="mt-6 space-y-4">
        <!-- Output Directory -->
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1"> Output Directory </label>
          <UInput
            v-model="buildConfig.output_dir"
            type="text"
            placeholder="Leave empty to use project short name"
            class="w-full"
          />
          <p class="mt-1 text-xs text-muted">Directory where build outputs will be generated</p>
        </div>

        <!-- ABC File Directory -->
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1"> ABC File Directory </label>
          <div class="space-y-2">
            <!-- Directory Input -->
            <div class="flex gap-4">
              <div class="flex-1 relative">
                <UInput
                  v-model="buildConfig.abc_file_dir"
                  type="text"
                  :placeholder="
                    isLoadingDefaults
                      ? 'Loading defaults...'
                      : 'Full path to ABC files directory (e.g., /home/user/music/abc)'
                  "
                  :disabled="isLoadingDefaults"
                  class="w-full"
                />
                <div
                  v-if="isLoadingDefaults"
                  class="absolute right-3 top-1/2 transform -translate-y-1/2"
                >
                  <div class="animate-spin rounded-full h-4 w-4 border-b-2 border-indigo-600"></div>
                </div>
              </div>
            </div>
          </div>
          <p class="mt-1 text-xs text-muted">
            Full path to directory containing ABC notation files.
          </p>
        </div>

        <!-- Priority Threshold -->
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1"> Priority Threshold </label>
          <USelect
            v-model="buildConfig.priority_threshold"
            class="w-full"
            aria-label="Priority threshold"
            :items="buildPriorityOptions"
          />
          <p class="mt-1 text-xs text-muted">
            Only include songs with priority equal to or higher than this threshold
          </p>
        </div>

        <div>
          <label for="build-format" class="block text-sm font-medium mb-1">Print format</label>
          <USelect
            id="build-format"
            v-model="buildConfig.format"
            class="w-full"
            :items="formatOptions"
          />
          <p class="mt-1 text-xs text-muted">
            Applies to songs and the ABC table of contents. A4 splits each sheet across pages.
          </p>
        </div>

        <!-- Sample ID -->
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1"> Sample ID (optional) </label>
          <UInput
            v-model="buildConfig.sample_id"
            type="text"
            placeholder="e.g., demo, preview, final"
            class="w-full"
          />
          <p class="mt-1 text-xs text-muted">Identifier for this build variant</p>
        </div>
      </div>

      <!-- Build Preview -->
      <div class="mt-6 p-4 bg-muted rounded-md">
        <h4 class="text-sm font-medium text-highlighted mb-2">Build Summary</h4>
        <div class="text-sm text-toned space-y-1">
          <p>
            <strong>Output Directory:</strong> {{ buildConfig.output_dir || 'Project default' }}
          </p>
          <p>
            <strong>Priority Filter:</strong>
            {{ getPriorityDescription(buildConfig.priority_threshold) }}
          </p>
          <p><strong>Print format:</strong> {{ buildConfig.format?.replace('-', ' + ') }}</p>
          <p v-if="buildConfig.abc_file_dir">
            <strong>ABC Files:</strong> {{ buildConfig.abc_file_dir }}
          </p>
          <p v-if="buildConfig.sample_id">
            <strong>Sample ID:</strong> {{ buildConfig.sample_id }}
          </p>
        </div>
      </div>

      <!-- Path Warning -->
      <div
        v-if="buildConfig.abc_file_dir && !isValidPath(buildConfig.abc_file_dir)"
        class="mt-4 p-3 bg-orange-50 border border-orange-200 rounded-md"
      >
        <div class="flex">
          <UIcon name="i-lucide-triangle-alert" class="h-5 w-5 text-orange-400 shrink-0" />
          <div class="ml-3">
            <p class="text-sm text-orange-700">
              <strong>Path may be incomplete:</strong> Please ensure you enter the complete absolute
              path to the ABC files directory (e.g.,
              <code class="bg-orange-100 px-1 rounded">/home/user/music/abc</code> or
              <code class="bg-orange-100 px-1 rounded">C:\Users\User\Music\ABC</code>).
            </p>
          </div>
        </div>
      </div>

      <!-- General Warning -->
      <div class="mt-4 p-3 bg-yellow-50 border border-yellow-200 rounded-md">
        <div class="flex">
          <UIcon name="i-lucide-triangle-alert" class="h-5 w-5 text-yellow-400 shrink-0" />
          <div class="ml-3">
            <p class="text-sm text-yellow-700">
              Use a separate output directory. Each build deletes its existing abc, pdf, log,
              druckdateien and referenz subfolders. Keep your original ABC files elsewhere.
            </p>
          </div>
        </div>
      </div>

      <!-- Actions -->
      <div class="mt-6 flex flex-wrap justify-end gap-2">
        <UButton color="neutral" variant="outline" @click="$emit('close')"> Cancel </UButton>
        <UButton @click="startBuild" :disabled="isStarting">
          <span v-if="isStarting">Starting Build...</span>
          <span v-else>Start Build</span>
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
import { buildPriorityOptions } from '@/components/songOptions'
import { ref, onMounted } from 'vue'
import { projectBuildApi, projectApi } from '@/services/api'
import type { BuildFormat, BuildProjectRequest, BuildResultResponse } from '@/types/api'

const toast = useToast()

interface Props {
  projectId: number
}

const props = defineProps<Props>()
const emit = defineEmits<{
  close: []
  buildStarted: [build: BuildResultResponse]
}>()

// State
const isStarting = ref(false)
const isLoadingDefaults = ref(false)
const formatOptions = [
  { label: 'A3', value: 'A3' },
  { label: 'A4', value: 'A4' },
  { label: 'A3 + A4', value: 'A3-A4' },
] satisfies { label: string; value: BuildFormat }[]

const buildConfig = ref<BuildProjectRequest>({
  format: 'A3',
  output_dir: '',
  abc_file_dir: '',
  priority_threshold: 4,
  sample_id: '',
})

// Methods
const startBuild = async () => {
  isStarting.value = true
  try {
    // Clean up empty values
    const config: BuildProjectRequest = { format: buildConfig.value.format }
    if (buildConfig.value.output_dir?.trim()) {
      config.output_dir = buildConfig.value.output_dir.trim()
    }
    if (buildConfig.value.abc_file_dir?.trim()) {
      config.abc_file_dir = buildConfig.value.abc_file_dir.trim()

      // Save the abc_file_dir as preference if it's a valid path (not a placeholder)
      if (!config.abc_file_dir.startsWith('[Enter full path to:')) {
        await saveAbcFileDirPreference(config.abc_file_dir)
      }
    }
    if (buildConfig.value.priority_threshold && buildConfig.value.priority_threshold !== 4) {
      config.priority_threshold = buildConfig.value.priority_threshold
    }
    if (buildConfig.value.sample_id?.trim()) {
      config.sample_id = buildConfig.value.sample_id.trim()
    }

    const result = await projectBuildApi.build(props.projectId, config)
    emit('buildStarted', result)
  } catch (err) {
    toast.add({ title: 'Failed to start build', color: 'error' })
    console.error('Failed to start build:', err)
  } finally {
    isStarting.value = false
  }
}

const loadDefaults = async () => {
  isLoadingDefaults.value = true
  try {
    const defaults = await projectBuildApi.getDefaults(props.projectId)
    buildConfig.value = {
      format: defaults.format || 'A3',
      output_dir: defaults.output_dir || '',
      abc_file_dir: defaults.abc_file_dir || '',
      priority_threshold: defaults.priority_threshold || 4,
      sample_id: defaults.sample_id || '',
    }
  } catch (err) {
    console.error('Failed to load build defaults:', err)
    // Keep the default values if loading fails
  } finally {
    isLoadingDefaults.value = false
  }
}

const saveAbcFileDirPreference = async (directoryPath: string) => {
  try {
    await projectApi.updateAbcFileDir(props.projectId, directoryPath)
    console.log(`Saved ABC file directory preference: ${directoryPath}`)
  } catch (err) {
    console.error('Failed to save ABC file directory preference:', err)
    // Don't show error to user as this is not critical for the build process
  }
}

const isValidPath = (path: string) => {
  if (!path || path.trim() === '') return true // Empty is valid (uses defaults)
  if (path.startsWith('[Enter full path to:')) return false // Placeholder text

  // Check for common path patterns
  const hasAbsolutePath =
    path.startsWith('/') || // Unix/Linux/Mac
    /^[A-Za-z]:\\/.test(path) || // Windows (C:\)
    path.startsWith('\\\\') // UNC path (\\server\share)

  return hasAbsolutePath && path.length > 3 // Must be more than just root
}

const getPriorityDescription = (threshold: number | undefined) => {
  const descriptions = {
    1: 'Only highest priority songs (Priority 1)',
    2: 'High priority and above (Priority 1-2)',
    3: 'Medium priority and above (Priority 1-3)',
    4: 'All songs (Priority 1-4)',
  }
  return descriptions[threshold as keyof typeof descriptions] || 'All songs'
}

// Lifecycle
onMounted(() => {
  loadDefaults()
})
</script>
