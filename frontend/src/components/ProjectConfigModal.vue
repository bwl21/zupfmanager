<template>
  <UModal
    open
    title="Project Configuration"
    :ui="{ content: 'max-w-5xl' }"
    @update:open="!$event && $emit('close')"
  >
    <template #body>
      <!-- Content -->
      <div class="flex flex-col">
        <div class="mb-4 flex-shrink-0">
          <p class="text-sm text-toned">
            This configuration is used by Zupfnoter for rendering ABC notation. Modify with caution
            as incorrect values may cause rendering issues.
          </p>
        </div>

        <!-- Configuration Editor -->
        <div class="flex flex-col space-y-4">
          <div class="flex-1 flex flex-col">
            <label class="block text-sm font-medium text-gray-700 mb-2 flex-shrink-0">
              Configuration JSON
            </label>
            <UTextarea
              :rows="14"
              :ui="{ base: 'font-mono' }"
              v-model="configText"
              placeholder="Enter JSON configuration..."
              class="w-full"
            />
          </div>

          <!-- Validation Error -->
          <div
            v-if="validationError"
            class="bg-red-50 border border-red-200 rounded-md p-3 flex-shrink-0"
          >
            <div class="flex">
              <UIcon
                name="i-lucide-circle-alert"
                class="w-5 h-5 text-red-400 flex-shrink-0 shrink-0"
              />
              <div class="ml-3">
                <h3 class="text-sm font-medium text-red-800">Invalid JSON</h3>
                <p class="mt-1 text-sm text-red-700">{{ validationError }}</p>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Footer -->
      <div
        class="flex flex-wrap items-center justify-end gap-2 pt-4 mt-4 border-t border-default flex-shrink-0"
      >
        <UButton
          icon="i-lucide-rotate-ccw"
          color="neutral"
          variant="outline"
          @click="resetToDefault"
        >
          Reset to Default
        </UButton>
        <UButton color="neutral" variant="outline" @click="$emit('close')"> Cancel </UButton>
        <UButton @click="saveConfiguration" :disabled="!!validationError || isSaving">
          {{ isSaving ? 'Saving...' : 'Save Configuration' }}
        </UButton>
      </div>
    </template>
  </UModal>
</template>

<script setup lang="ts">
import UIcon from '@nuxt/ui/components/Icon.vue'
import UButton from '@nuxt/ui/components/Button.vue'
import UModal from '@nuxt/ui/components/Modal.vue'
import UTextarea from '@nuxt/ui/components/Textarea.vue'
import { ref, computed, watch, onMounted } from 'vue'
import { projectApi } from '@/services/api'
import type { ProjectResponse } from '@/types/api'

interface Props {
  project: ProjectResponse
}

const props = defineProps<Props>()

const emit = defineEmits<{
  close: []
  updated: [project: ProjectResponse]
}>()

// State
const configText = ref('')
const validationError = ref('')
const isSaving = ref(false)

// Initialize configuration text
onMounted(async () => {
  if (props.project.config) {
    configText.value = JSON.stringify(props.project.config, null, 2)
  } else {
    // Load default configuration when project has no config
    try {
      const defaultConfig = await projectApi.getDefaultConfig()
      configText.value = JSON.stringify(defaultConfig, null, 2)
    } catch (error) {
      console.error('Failed to load default configuration:', error)
      // Fallback to empty config
      configText.value = JSON.stringify({}, null, 2)
    }
  }
})

// Validate JSON on change
watch(configText, (newValue) => {
  try {
    JSON.parse(newValue)
    validationError.value = ''
  } catch (error) {
    validationError.value = error instanceof Error ? error.message : 'Invalid JSON format'
  }
})

// Methods
const resetToDefault = async () => {
  try {
    // Load default configuration from API
    const defaultConfig = await projectApi.getDefaultConfig()
    configText.value = JSON.stringify(defaultConfig, null, 2)
  } catch (error) {
    console.error('Failed to load default configuration:', error)
    // Fallback to empty config
    configText.value = JSON.stringify({}, null, 2)
  }
}

const saveConfiguration = async () => {
  if (validationError.value) return

  isSaving.value = true
  try {
    const config = JSON.parse(configText.value)

    // Update project with new configuration
    const updatedProject = await projectApi.update(props.project.id, {
      title: props.project.title,
      short_name: props.project.short_name,
      config: config,
    })

    emit('updated', updatedProject)
    emit('close')
  } catch (error) {
    console.error('Failed to save configuration:', error)
    validationError.value = 'Failed to save configuration. Please try again.'
  } finally {
    isSaving.value = false
  }
}
</script>
