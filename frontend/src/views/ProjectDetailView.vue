<template>
  <div class="space-y-6">
    <BreadcrumbNav section="Projects" :title="data?.title" />
    <!-- Project Details -->
    <UCard v-if="data" :ui="{ body: 'p-0 sm:p-0' }">
      <div class="px-6 py-4 border-b border-default">
        <div class="flex flex-wrap gap-2 items-center justify-between">
          <h1 class="text-2xl font-bold text-highlighted break-all">{{ data.title }}</h1>
          <div class="flex items-center space-x-2">
            <UBadge variant="subtle">
              {{ data.short_name }}
            </UBadge>
          </div>
        </div>
      </div>

      <div class="p-6 space-y-6">
        <!-- Basic Information -->
        <div>
          <h3 class="text-lg font-medium text-highlighted mb-4">Project Information</h3>
          <dl class="grid grid-cols-1 md:grid-cols-2 gap-4">
            <div>
              <dt class="text-sm font-medium text-muted">Project ID</dt>
              <dd class="mt-1 text-sm text-highlighted">{{ data.id }}</dd>
            </div>
            <div>
              <dt class="text-sm font-medium text-muted">Short Name</dt>
              <dd class="mt-1 text-sm text-highlighted font-mono">{{ data.short_name }}</dd>
            </div>
            <div>
              <dt class="text-sm font-medium text-muted">Title</dt>
              <dd class="mt-1 text-sm text-highlighted">{{ data.title }}</dd>
            </div>
            <div>
              <dt class="text-sm font-medium text-muted">Configuration</dt>
              <dd class="mt-1 text-sm text-highlighted">
                {{ data.config ? 'Custom configuration' : 'Default configuration' }}
              </dd>
            </div>
          </dl>
        </div>

        <!-- Configuration Section -->
        <div>
          <div class="flex flex-wrap gap-2 items-center justify-between mb-4">
            <h3 class="text-lg font-medium text-highlighted">Configuration</h3>
            <UButton
              icon="i-lucide-settings"
              color="neutral"
              variant="outline"
              @click="showConfigModal = true"
              >{{ data.config ? 'Edit Configuration' : 'Add Configuration' }}</UButton
            >
          </div>
          <p class="text-sm text-toned">
            {{
              data.config
                ? 'Custom Zupfnoter configuration is active.'
                : 'Using default Zupfnoter configuration.'
            }}
            Click the button above to view or modify the configuration.
          </p>
        </div>

        <!-- Project Songs Management -->
        <div>
          <ProjectSongManager :project-id="projectId" />
        </div>

        <!-- Project Build Management -->
        <div>
          <ProjectBuildManager :project-id="projectId" />
        </div>

        <!-- Actions -->
        <div>
          <h3 class="text-lg font-medium text-highlighted mb-4">Actions</h3>
          <div class="flex flex-wrap gap-3">
            <UButton icon="i-lucide-pencil" @click="openEditModal" type="button"
              >Edit Project</UButton
            >
            <UButton icon="i-lucide-trash-2" color="error" variant="subtle" @click="confirmDelete"
              >Remove Project</UButton
            >
          </div>
        </div>
      </div>
    </UCard>

    <!-- Loading State -->
    <div v-if="isLoading" class="text-center py-12">
      <div class="inline-block animate-spin rounded-full h-8 w-8 border-b-2 border-blue-600"></div>
      <p class="mt-2 text-toned">Loading project details...</p>
    </div>

    <!-- Error State -->
    <div v-if="error" class="bg-red-50 border border-red-200 rounded-lg p-4">
      <div class="flex">
        <UIcon name="i-lucide-circle-alert" class="w-5 h-5 text-red-400 shrink-0" />
        <div class="ml-3">
          <h3 class="text-sm font-medium text-red-800">Error loading project</h3>
          <p class="mt-2 text-sm text-red-700">{{ error.message }}</p>
        </div>
      </div>
    </div>

    <!-- Configuration Modal -->
    <ProjectConfigModal
      v-if="showConfigModal && data"
      :project="data"
      @close="showConfigModal = false"
      @updated="handleConfigUpdated"
    />

    <!-- Edit Project Modal -->
    <EditProjectModal
      v-if="showEditModal && data"
      :project="data"
      @close="showEditModal = false"
      @updated="handleProjectUpdated"
    />
  </div>
</template>

<script setup lang="ts">
import { useToast } from '@nuxt/ui/composables/useToast'
import BreadcrumbNav from '@/components/Layout/BreadcrumbNav.vue'
import UBadge from '@nuxt/ui/components/Badge.vue'
import UIcon from '@nuxt/ui/components/Icon.vue'
import { useConfirm } from '@/components/useConfirm'
import UButton from '@nuxt/ui/components/Button.vue'
import UCard from '@nuxt/ui/components/Card.vue'
import { ref } from 'vue'
import { useQuery, useQueryClient } from '@tanstack/vue-query'
import { useRoute, useRouter, RouterLink } from 'vue-router'
import { projectApi } from '@/services/api'
import type { ProjectResponse } from '@/types/api'
import ProjectSongManager from '@/components/ProjectSongManager.vue'
import ProjectBuildManager from '@/components/ProjectBuildManager.vue'
import ProjectConfigModal from '@/components/ProjectConfigModal.vue'
import EditProjectModal from '@/components/EditProjectModal.vue'

const toast = useToast()
const confirmAction = useConfirm()

const route = useRoute()
const router = useRouter()
const client = useQueryClient()
const projectId = parseInt(route.params.id as string)

// State
const showConfigModal = ref(false)
const showEditModal = ref(false)

// Fetch project details
const { data, isLoading, error, refetch } = useQuery({
  queryKey: ['projects', projectId],
  queryFn: () => projectApi.get(projectId),
  enabled: !!projectId,
})

// Methods
const confirmDelete = async () => {
  if (
    await confirmAction(
      'Are you sure you want to delete this project? This action cannot be undone.',
      'Delete project',
    )
  ) {
    try {
      await projectApi.delete(projectId)
      await router.push('/projects')
      client.invalidateQueries({ queryKey: ['projects'] })
      client.invalidateQueries({ queryKey: ['songs'] })
      toast.add({ title: 'Project deleted', color: 'success' })
    } catch {
      toast.add({ title: 'Could not delete project', color: 'error' })
    }
  }
}

const handleConfigUpdated = (updatedProject: ProjectResponse) => {
  // Update the data directly and also refetch to ensure consistency
  if (data.value) {
    data.value.config = updatedProject.config
  }
  refetch()
}

const openEditModal = () => {
  console.log('Opening edit modal')
  showEditModal.value = true
}

const handleProjectUpdated = (updatedProject: ProjectResponse) => {
  // Refetch the project data to update the UI
  refetch()
}
</script>
