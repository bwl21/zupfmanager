<template>
  <div class="space-y-6">
    <!-- Header with Build Button -->
    <div class="flex flex-wrap gap-2 justify-between items-center">
      <h3 class="text-lg font-medium text-highlighted">Project Build</h3>
      <UButton icon="i-lucide-play" @click="showBuildModal = true" :disabled="isBuilding"
        ><span v-if="isBuilding">Building...</span> <span v-else>Start Build</span></UButton
      >
    </div>

    <!-- Current Build Status -->
    <div
      v-if="
        currentBuild && (currentBuild.status === 'pending' || currentBuild.status === 'running')
      "
      class="bg-blue-50 border border-blue-200 rounded-lg p-4"
    >
      <div class="flex items-center">
        <div class="flex-shrink-0">
          <div class="animate-spin rounded-full h-5 w-5 border-b-2 border-blue-600"></div>
        </div>
        <div class="ml-3 flex-1">
          <h4 class="text-sm font-medium text-blue-800">Build in Progress</h4>
          <p class="text-sm text-blue-700">
            {{ currentBuildStatus?.message || 'Building project...' }}
          </p>

          <!-- Progress Bar -->
          <div class="mt-2">
            <UProgress
              aria-label="Build progress"
              :model-value="currentBuildStatus?.progress || 0"
            />
            <p class="text-xs text-blue-600 mt-1">
              {{ currentBuildStatus?.progress || 0 }}% complete
            </p>
          </div>
        </div>
        <UButton
          aria-label="Refresh"
          icon="i-lucide-refresh-cw"
          color="neutral"
          variant="ghost"
          @click="refreshBuildStatus"
        ></UButton>
      </div>
    </div>

    <!-- Build History -->
    <div>
      <div class="flex flex-wrap gap-2 justify-between items-center mb-4">
        <h4 class="text-md font-medium text-highlighted">Build History</h4>
        <div class="flex flex-wrap gap-2">
          <UButton
            icon="i-lucide-trash-2"
            color="error"
            variant="subtle"
            @click="clearBuildHistory"
            :disabled="isClearingHistory || builds.length === 0"
            >{{ isClearingHistory ? 'Clearing...' : 'Clear History' }}</UButton
          >
          <UButton color="neutral" variant="ghost" @click="loadBuilds">Refresh</UButton>
        </div>
      </div>

      <!-- Loading State -->
      <div v-if="isLoadingBuilds" class="flex justify-center py-8">
        <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-gray-600"></div>
      </div>

      <!-- Error State -->
      <div v-else-if="buildsError" class="bg-red-50 border border-red-200 rounded-md p-4">
        <div class="flex">
          <UIcon name="i-lucide-circle-alert" class="h-5 w-5 text-red-400 shrink-0" />
          <div class="ml-3">
            <h3 class="text-sm font-medium text-red-800">Error loading builds</h3>
            <p class="mt-1 text-sm text-red-700">{{ buildsError }}</p>
          </div>
        </div>
      </div>

      <!-- Builds List -->
      <div v-else-if="builds.length > 0" class="bg-white shadow overflow-hidden sm:rounded-md">
        <ul class="divide-y divide-gray-200">
          <li v-for="build in builds" :key="build.build_id" class="px-6 py-4">
            <div class="flex flex-wrap gap-2 items-center justify-between">
              <div class="flex-1 min-w-0">
                <div class="flex items-center space-x-3">
                  <!-- Status Icon -->
                  <div class="flex-shrink-0">
                    <div
                      v-if="build.status === 'completed'"
                      class="h-3 w-3 bg-green-400 rounded-full"
                    ></div>
                    <div
                      v-else-if="build.status === 'failed'"
                      class="h-3 w-3 bg-red-400 rounded-full"
                    ></div>
                    <div
                      v-else-if="build.status === 'running'"
                      class="h-3 w-3 bg-blue-400 rounded-full animate-pulse"
                    ></div>
                    <div v-else class="h-3 w-3 bg-gray-400 rounded-full"></div>
                  </div>

                  <div class="flex-1">
                    <div class="flex items-center space-x-2">
                      <p class="text-sm font-medium text-highlighted">
                        Build {{ build.build_id.substring(0, 8) }}
                      </p>
                      <UBadge :color="getStatusColor(build.status)" variant="subtle">{{
                        build.status
                      }}</UBadge>
                    </div>

                    <div class="mt-1 flex flex-wrap gap-3 text-sm text-muted break-all">
                      <span>{{ formatDate(build.started_at) }}</span>
                      <span v-if="build.completed_at">
                        Duration: {{ calculateDuration(build.started_at, build.completed_at) }}
                      </span>
                      <span>Output: {{ build.output_dir }}</span>
                    </div>

                    <!-- Generated Files -->
                    <div
                      v-if="build.generated_files && build.generated_files.length > 0"
                      class="mt-2"
                    >
                      <p class="text-xs text-muted">Generated files:</p>
                      <div class="flex flex-wrap gap-1 mt-1">
                        <span
                          v-for="file in build.generated_files"
                          :key="file"
                          class="inline-flex items-center px-2 py-1 rounded text-xs bg-gray-100 text-gray-700"
                        >
                          {{ file }}
                        </span>
                      </div>
                    </div>

                    <!-- Error Message -->
                    <div
                      v-if="build.error"
                      class="max-h-48 overflow-auto wrap-anywhere mt-2 p-2 bg-red-50 rounded text-xs text-red-700"
                    >
                      {{ build.error }}
                    </div>
                  </div>
                </div>
              </div>

              <!-- Actions -->
              <div class="flex items-center space-x-2">
                <UButton
                  color="neutral"
                  variant="ghost"
                  v-if="build.status === 'running' || build.status === 'pending'"
                  @click="viewBuildStatus(build)"
                >
                  View Status
                </UButton>
                <UButton
                  color="neutral"
                  variant="ghost"
                  v-if="build.status === 'completed'"
                  disabled
                >
                  Download (Coming Soon)
                </UButton>
              </div>
            </div>
          </li>
        </ul>
      </div>

      <!-- Empty State -->
      <div v-else class="text-center py-12">
        <UIcon name="i-lucide-hammer" class="mx-auto h-12 w-12 text-gray-400 block shrink-0" />
        <h3 class="mt-2 text-sm font-medium text-highlighted">No builds yet</h3>
        <p class="mt-1 text-sm text-muted">
          Start your first project build to generate output files.
        </p>
        <div class="mt-6">
          <UButton icon="i-lucide-play" @click="showBuildModal = true">Start Build</UButton>
        </div>
      </div>
    </div>

    <!-- Build Configuration Modal -->
    <BuildConfigModal
      v-if="showBuildModal"
      :project-id="projectId"
      @close="showBuildModal = false"
      @build-started="handleBuildStarted"
    />

    <!-- Build Status Modal -->
    <BuildStatusModal
      v-if="showStatusModal && selectedBuild"
      :build="selectedBuild"
      :project-id="projectId"
      @close="showStatusModal = false"
    />
  </div>
</template>

<script setup lang="ts">
import { useToast } from '@nuxt/ui/composables/useToast'
import UBadge from '@nuxt/ui/components/Badge.vue'
import UIcon from '@nuxt/ui/components/Icon.vue'
import UProgress from '@nuxt/ui/components/Progress.vue'
import { useConfirm } from '@/components/useConfirm'
import UButton from '@nuxt/ui/components/Button.vue'
import { ref, onMounted, computed } from 'vue'
import { projectBuildApi } from '@/services/api'
import type { BuildResultResponse, BuildStatusResponse } from '@/types/api'
import BuildConfigModal from './BuildConfigModal.vue'
import BuildStatusModal from './BuildStatusModal.vue'

const toast = useToast()
const confirmAction = useConfirm()

interface Props {
  projectId: number
}

const props = defineProps<Props>()

// State
const builds = ref<BuildResultResponse[]>([])
const isLoadingBuilds = ref(false)
const buildsError = ref<string | null>(null)
const isClearingHistory = ref(false)
const showBuildModal = ref(false)
const showStatusModal = ref(false)
const selectedBuild = ref<BuildResultResponse | null>(null)
const currentBuildStatus = ref<BuildStatusResponse | null>(null)

// Computed
const currentBuild = computed(() => {
  return builds.value.find((build) => build.status === 'pending' || build.status === 'running')
})

const isBuilding = computed(() => {
  return !!currentBuild.value
})

// Methods
const loadBuilds = async () => {
  isLoadingBuilds.value = true
  buildsError.value = null

  try {
    const response = await projectBuildApi.listBuilds(props.projectId)
    builds.value = response.builds.sort(
      (a, b) => new Date(b.started_at).getTime() - new Date(a.started_at).getTime(),
    )
  } catch (err) {
    buildsError.value = err instanceof Error ? err.message : 'Failed to load builds'
  } finally {
    isLoadingBuilds.value = false
  }
}

const refreshBuildStatus = async () => {
  if (!currentBuild.value) return

  try {
    const status = await projectBuildApi.getStatus(props.projectId, currentBuild.value.build_id)
    currentBuildStatus.value = status

    // If build is completed or failed, refresh the builds list
    if (status.status === 'completed' || status.status === 'failed') {
      await loadBuilds()
    }
  } catch (err) {
    console.error('Failed to refresh build status:', err)
  }
}

const viewBuildStatus = (build: BuildResultResponse) => {
  selectedBuild.value = build
  showStatusModal.value = true
}

const clearBuildHistory = async () => {
  if (
    !(await confirmAction(
      'Are you sure you want to clear all build history? This action cannot be undone.',
      'Clear history',
    ))
  ) {
    return
  }

  isClearingHistory.value = true

  try {
    await projectBuildApi.clearHistory(props.projectId)
    builds.value = []
    toast.add({ title: 'Build history cleared', color: 'success' })
    buildsError.value = null
  } catch (err) {
    buildsError.value = err instanceof Error ? err.message : 'Failed to clear build history'
    toast.add({ title: buildsError.value, color: 'error' })
  } finally {
    isClearingHistory.value = false
  }
}

const handleBuildStarted = (build: BuildResultResponse) => {
  showBuildModal.value = false
  builds.value.unshift(build) // Add to beginning of list

  // Start polling for status updates
  if (build.status === 'pending' || build.status === 'running') {
    setTimeout(refreshBuildStatus, 2000)
  }
}

const getStatusColor = (status: BuildResultResponse['status']) => {
  const colors = {
    pending: 'warning',
    running: 'info',
    completed: 'success',
    failed: 'error',
  } as const
  return colors[status as keyof typeof colors] ?? 'neutral'
}

const formatDate = (dateString: string) => {
  return new Date(dateString).toLocaleString()
}

const calculateDuration = (start: string, end: string) => {
  const startTime = new Date(start).getTime()
  const endTime = new Date(end).getTime()
  const duration = Math.round((endTime - startTime) / 1000)

  if (duration < 60) {
    return `${duration}s`
  } else if (duration < 3600) {
    return `${Math.round(duration / 60)}m`
  } else {
    return `${Math.round(duration / 3600)}h`
  }
}

// Lifecycle
onMounted(() => {
  loadBuilds()

  // Set up periodic refresh for active builds
  const interval = setInterval(() => {
    if (currentBuild.value) {
      refreshBuildStatus()
    }
  }, 5000) // Check every 5 seconds

  // Cleanup interval on unmount
  return () => clearInterval(interval)
})
</script>
