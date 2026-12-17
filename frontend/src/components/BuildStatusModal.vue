<template>
  <UModal
    open
    :title="`Build Status - ${build.build_id.substring(0, 8)}`"
    :ui="{ content: 'max-w-2xl' }"
    @update:open="!$event && $emit('close')"
  >
    <template #body>
      <!-- Build Info -->
      <div class="mt-4 space-y-4">
        <!-- Status -->
        <div class="flex items-center space-x-3">
          <div class="flex-shrink-0">
            <div
              v-if="build.status === 'completed'"
              class="h-4 w-4 bg-green-400 rounded-full"
            ></div>
            <div
              v-else-if="build.status === 'failed'"
              class="h-4 w-4 bg-red-400 rounded-full"
            ></div>
            <div
              v-else-if="build.status === 'running'"
              class="h-4 w-4 bg-blue-400 rounded-full animate-pulse"
            ></div>
            <div v-else class="h-4 w-4 bg-gray-400 rounded-full"></div>
          </div>
          <div>
            <p class="text-sm font-medium text-highlighted">Status</p>
            <p :class="getStatusTextColor(build.status)" class="text-sm font-medium capitalize">
              {{ build.status }}
            </p>
          </div>
        </div>

        <!-- Progress (for running builds) -->
        <div
          v-if="buildStatus && (build.status === 'running' || build.status === 'pending')"
          class="space-y-2"
        >
          <div class="flex flex-wrap gap-2 justify-between items-center">
            <p class="text-sm font-medium text-highlighted">Progress</p>
            <p class="text-sm text-toned">{{ buildStatus.progress }}%</p>
          </div>
          <UProgress aria-label="Build progress" :model-value="buildStatus.progress" />
          <p v-if="buildStatus.message" class="text-sm text-toned">{{ buildStatus.message }}</p>
        </div>

        <!-- Timing -->
        <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
          <div>
            <p class="text-sm font-medium text-highlighted">Started</p>
            <p class="text-sm text-toned">{{ formatDate(build.started_at) }}</p>
          </div>
          <div v-if="build.completed_at">
            <p class="text-sm font-medium text-highlighted">Completed</p>
            <p class="text-sm text-toned">{{ formatDate(build.completed_at) }}</p>
          </div>
        </div>

        <!-- Duration -->
        <div v-if="build.completed_at">
          <p class="text-sm font-medium text-highlighted">Duration</p>
          <p class="text-sm text-toned">
            {{ calculateDuration(build.started_at, build.completed_at) }}
          </p>
        </div>

        <!-- Output Directory -->
        <div>
          <p class="text-sm font-medium text-highlighted">Output Directory</p>
          <p class="text-sm text-toned font-mono">{{ build.output_dir }}</p>
        </div>

        <!-- Generated Files -->
        <div v-if="build.generated_files && build.generated_files.length > 0">
          <p class="text-sm font-medium text-highlighted mb-2">Generated Files</p>
          <div class="bg-muted rounded-md p-3">
            <ul class="space-y-1">
              <li
                v-for="file in build.generated_files"
                :key="file"
                class="text-sm text-gray-700 font-mono flex items-center"
              >
                <UIcon name="i-lucide-file-text" class="h-4 w-4 text-gray-400 mr-2 shrink-0" />
                {{ file }}
              </li>
            </ul>
          </div>
        </div>

        <!-- Error Message -->
        <div
          v-if="build.error || buildStatus?.error"
          class="bg-red-50 border border-red-200 rounded-md p-4"
        >
          <div class="flex">
            <UIcon name="i-lucide-circle-alert" class="h-5 w-5 text-red-400 shrink-0" />
            <div class="ml-3">
              <h4 class="text-sm font-medium text-red-800">Build Error</h4>
              <p class="max-h-48 overflow-auto wrap-anywhere mt-1 text-sm text-red-700">{{ build.error || buildStatus?.error }}</p>
            </div>
          </div>
        </div>
      </div>

      <!-- Actions -->
      <div class="mt-6 flex justify-between">
        <div>
          <UButton
            color="neutral"
            variant="outline"
            v-if="build.status === 'running' || build.status === 'pending'"
            @click="refreshStatus"
            :disabled="isRefreshing"
            >{{ isRefreshing ? 'Refreshing...' : 'Refresh Status' }}</UButton
          >
        </div>

        <div class="flex gap-4">
          <UButton v-if="build.status === 'completed'" disabled>
            Download Files (Coming Soon)
          </UButton>
          <UButton color="neutral" variant="outline" @click="$emit('close')"> Close </UButton>
        </div>
      </div>
    </template>
  </UModal>
</template>

<script setup lang="ts">
import UIcon from '@nuxt/ui/components/Icon.vue'
import UProgress from '@nuxt/ui/components/Progress.vue'
import UButton from '@nuxt/ui/components/Button.vue'
import UModal from '@nuxt/ui/components/Modal.vue'
import { ref, onMounted, onUnmounted } from 'vue'
import { projectBuildApi } from '@/services/api'
import type { BuildResultResponse, BuildStatusResponse } from '@/types/api'

interface Props {
  build: BuildResultResponse
  projectId: number
}

const props = defineProps<Props>()
const emit = defineEmits<{
  close: []
}>()

// State
const buildStatus = ref<BuildStatusResponse | null>(null)
const isRefreshing = ref(false)
let statusInterval: number | null = null

// Methods
const refreshStatus = async () => {
  if (props.build.status === 'completed' || props.build.status === 'failed') {
    return
  }

  isRefreshing.value = true
  try {
    const status = await projectBuildApi.getStatus(props.projectId, props.build.build_id)
    buildStatus.value = status
  } catch (err) {
    console.error('Failed to refresh build status:', err)
  } finally {
    isRefreshing.value = false
  }
}

const getStatusTextColor = (status: string) => {
  const colors = {
    pending: 'text-yellow-600',
    running: 'text-blue-600',
    completed: 'text-green-600',
    failed: 'text-red-600',
  }
  return colors[status as keyof typeof colors] || 'text-gray-600'
}

const formatDate = (dateString: string) => {
  return new Date(dateString).toLocaleString()
}

const calculateDuration = (start: string, end: string) => {
  const startTime = new Date(start).getTime()
  const endTime = new Date(end).getTime()
  const duration = Math.round((endTime - startTime) / 1000)

  if (duration < 60) {
    return `${duration} seconds`
  } else if (duration < 3600) {
    const minutes = Math.round(duration / 60)
    return `${minutes} minute${minutes !== 1 ? 's' : ''}`
  } else {
    const hours = Math.round(duration / 3600)
    return `${hours} hour${hours !== 1 ? 's' : ''}`
  }
}

// Lifecycle
onMounted(() => {
  // Initial status fetch
  refreshStatus()

  // Set up periodic refresh for active builds
  if (props.build.status === 'running' || props.build.status === 'pending') {
    statusInterval = window.setInterval(refreshStatus, 3000) // Check every 3 seconds
  }
})

onUnmounted(() => {
  if (statusInterval) {
    clearInterval(statusInterval)
  }
})
</script>
