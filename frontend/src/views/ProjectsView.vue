<template>
  <div class="space-y-6">
    <!-- Page Header -->
    <div class="flex flex-wrap gap-3 justify-between items-center">
      <div>
        <h1 class="text-3xl font-bold tracking-tight text-highlighted">Projects</h1>
        <p class="mt-2 text-toned">Manage your music projects</p>
      </div>
      <UButton icon="i-lucide-plus" @click="showCreateModal = true"> Create Project </UButton>
    </div>

    <UInput
      v-model="projectFilterText"
      icon="i-lucide-search"
      type="search"
      class="w-full"
      aria-label="Filter projects"
      placeholder="Filter by title or short name"
    />
    <!-- Projects Grid -->
    <div
      v-if="filteredProjects.length"
      class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6"
    >
      <UCard
        v-for="project in filteredProjects"
        :key="project.id"
        class="hover:shadow-md transition-shadow cursor-pointer"
        @click="$router.push(`/projects/${project.id}`)"
      >
        <div>
          <div class="flex flex-wrap gap-2 items-center justify-between mb-4">
            <h3 class="text-lg font-semibold text-highlighted">
              <ULink
                :to="`/projects/${project.id}`"
                @click.stop
                class="text-highlighted break-all"
                >{{ project.title }}</ULink
              >
            </h3>
            <div class="flex gap-4">
              <UButton
                aria-label="Edit"
                icon="i-lucide-pencil"
                color="neutral"
                variant="ghost"
                @click.stop="editProject(project)"
              ></UButton>
              <UButton
                aria-label="Delete"
                icon="i-lucide-trash-2"
                color="error"
                variant="subtle"
                @click.stop="deleteProject(project.id)"
              ></UButton>
            </div>
          </div>
          <p class="text-sm text-toned mb-2">Short name: {{ project.short_name }}</p>
          <div class="flex items-center text-sm text-muted">
            <UIcon name="i-lucide-folder" class="w-4 h-4 mr-1 shrink-0" />
            Project ID: {{ project.id }}
          </div>
        </div>
      </UCard>
    </div>

    <p v-else-if="data?.projects.length" class="text-muted">No projects match this filter.</p>
    <!-- Empty State -->
    <div v-else-if="!isLoading && !error" class="text-center py-12">
      <UIcon name="i-lucide-folder" class="mx-auto h-12 w-12 text-gray-400 block shrink-0" />
      <h3 class="mt-2 text-sm font-medium text-highlighted">No projects</h3>
      <p class="mt-1 text-sm text-muted">Get started by creating a new project.</p>
      <div class="mt-6">
        <UButton icon="i-lucide-plus" @click="showCreateModal = true"> Create Project </UButton>
      </div>
    </div>

    <!-- Loading State -->
    <div v-if="isLoading" class="text-center py-12">
      <div class="inline-block animate-spin rounded-full h-8 w-8 border-b-2 border-blue-600"></div>
      <p class="mt-2 text-toned">Loading projects...</p>
    </div>

    <!-- Error State -->
    <div v-if="error" class="bg-red-50 border border-red-200 rounded-lg p-4">
      <div class="flex">
        <UIcon name="i-lucide-circle-alert" class="w-5 h-5 text-red-400 shrink-0" />
        <div class="ml-3">
          <h3 class="text-sm font-medium text-red-800">Error loading projects</h3>
          <p class="mt-2 text-sm text-red-700">{{ error.message }}</p>
        </div>
      </div>
    </div>

    <!-- Create/Edit Project Modal -->
    <UModal
      :open="showCreateModal || !!editingProject"
      :title="editingProject ? 'Edit Project' : 'Create New Project'"
      @update:open="!$event && cancelEdit()"
    >
      <template #body>
        <form @submit.prevent="submitProject" class="space-y-4">
          <div>
            <label for="title" class="block text-sm font-medium text-gray-700">Title</label>
            <UInput
              id="title"
              v-model="projectForm.title"
              type="text"
              required
              placeholder="My Music Project"
              class="w-full"
            />
          </div>
          <div>
            <label for="short_name" class="block text-sm font-medium text-gray-700"
              >Short Name</label
            >
            <UInput
              id="short_name"
              v-model="projectForm.short_name"
              type="text"
              required
              pattern="[a-zA-Z0-9_\-]+"
              placeholder="my-project"
              class="w-full"
            />
            <p class="mt-1 text-xs text-muted">
              Only letters, numbers, hyphens, and underscores allowed
            </p>
          </div>
          <!-- ABC File Directory (only for editing) -->
          <div v-if="editingProject">
            <label for="abc_file_dir" class="block text-sm font-medium text-gray-700"
              >ABC Files Directory</label
            >
            <div class="mt-1 flex gap-4">
              <UInput
                id="abc_file_dir"
                v-model="projectForm.abc_file_dir_preference"
                type="text"
                placeholder="Full path to ABC files directory (e.g., /home/user/music/abc)"
                class="w-full"
              />
            </div>
            <p class="mt-1 text-xs text-muted">
              Full path to directory containing ABC notation files.
            </p>
            <!-- Directory selection info -->
            <!-- Path validation warning -->
            <div
              v-if="
                projectForm.abc_file_dir_preference &&
                !isValidPath(projectForm.abc_file_dir_preference)
              "
              class="mt-2 p-2 bg-orange-50 border border-orange-200 rounded text-xs"
            >
              <div class="flex">
                <UIcon
                  name="i-lucide-triangle-alert"
                  class="h-4 w-4 text-orange-400 mr-1 shrink-0"
                />
                <p class="text-orange-700">
                  <strong>Path may be incomplete:</strong> Please ensure you enter the complete
                  absolute path (e.g.,
                  <code class="bg-orange-100 px-1 rounded">/home/user/music/abc</code> or
                  <code class="bg-orange-100 px-1 rounded">C:\Users\User\Music\ABC</code>).
                </p>
              </div>
            </div>
          </div>

          <div>
            <UCheckbox v-model="projectForm.default_config" label="Use default configuration" />
          </div>
          <div class="flex flex-wrap justify-end gap-2 pt-4">
            <UButton color="neutral" variant="ghost" type="button" @click="cancelEdit">
              Cancel
            </UButton>
            <UButton type="submit" :disabled="isCreating || isUpdating">
              {{ isCreating || isUpdating ? 'Saving...' : editingProject ? 'Update' : 'Create' }}
            </UButton>
          </div>
        </form>
      </template>
    </UModal>
  </div>
</template>

<script setup lang="ts">
import { useToast } from '@nuxt/ui/composables/useToast'
import UIcon from '@nuxt/ui/components/Icon.vue'
import UCard from '@nuxt/ui/components/Card.vue'
import ULink from '@nuxt/ui/components/Link.vue'
import { useConfirm } from '@/components/useConfirm'
import UButton from '@nuxt/ui/components/Button.vue'
import UCheckbox from '@nuxt/ui/components/Checkbox.vue'
import UInput from '@nuxt/ui/components/Input.vue'
import UModal from '@nuxt/ui/components/Modal.vue'
import { useRoute, useRouter } from 'vue-router'
import { ref, reactive, computed } from 'vue'
import { useQuery, useMutation, useQueryClient } from '@tanstack/vue-query'
import { projectApi } from '@/services/api'
import type { ProjectResponse, CreateProjectRequest, UpdateProjectRequest } from '@/types/api'

const toast = useToast()
const confirmAction = useConfirm()

const queryClient = useQueryClient()

// Fetch projects
const { data, isLoading, error } = useQuery({
  queryKey: ['projects'],
  queryFn: projectApi.list,
})

const projectFilterText = ref('')
const filteredProjects = computed(() => {
  const q = projectFilterText.value.trim().toLowerCase()
  return (data.value?.projects || []).filter((p) =>
    [p.title, p.short_name].some((value) => value.toLowerCase().includes(q)),
  )
})

// Modal state
const route = useRoute()
const router = useRouter()
const showCreateModal = ref(route.query.create === '1')
function closeCreateModal() {
  showCreateModal.value = false
  if (route.query.create) router.replace('/projects')
}
const editingProject = ref<ProjectResponse | null>(null)

// Form state
const projectForm = reactive({
  title: '',
  short_name: '',
  default_config: true,
  abc_file_dir_preference: '',
})

// Directory picker state

// Create project mutation
const { mutate: createProject, isPending: isCreating } = useMutation({
  mutationFn: (data: CreateProjectRequest) => projectApi.create(data),
  onSuccess: () => {
    queryClient.invalidateQueries({ queryKey: ['projects'] })
    closeCreateModal()
    resetForm()
  },
})

// Update project mutation
const { mutate: updateProject, isPending: isUpdating } = useMutation({
  mutationFn: ({ id, data }: { id: number; data: UpdateProjectRequest }) =>
    projectApi.update(id, data),
  onSuccess: () => {
    queryClient.invalidateQueries({ queryKey: ['projects'] })
    editingProject.value = null
    resetForm()
  },
})

// Delete project mutation
const { mutate: deleteProjectMutation } = useMutation({
  mutationFn: (id: number) => projectApi.delete(id),
  onError: () => toast.add({ title: 'Could not delete project', color: 'error' }),
  onSuccess: () => {
    toast.add({ title: 'Project deleted', color: 'success' })
    queryClient.invalidateQueries({ queryKey: ['songs'] })
    queryClient.invalidateQueries({ queryKey: ['projects'] })
  },
})

function resetForm() {
  projectForm.title = ''
  projectForm.short_name = ''
  projectForm.default_config = true
  projectForm.abc_file_dir_preference = ''
}

function editProject(project: ProjectResponse) {
  editingProject.value = project
  projectForm.title = project.title
  projectForm.short_name = project.short_name
  projectForm.default_config = false
  projectForm.abc_file_dir_preference = project.abc_file_dir_preference || ''
}

function cancelEdit() {
  closeCreateModal()
  editingProject.value = null
  resetForm()
}

async function submitProject() {
  if (editingProject.value) {
    // Update project basic info
    updateProject({
      id: editingProject.value.id,
      data: {
        title: projectForm.title,
        short_name: projectForm.short_name,
        default_config: projectForm.default_config,
      },
    })

    // Update abc_file_dir_preference separately if it's a valid path
    if (
      projectForm.abc_file_dir_preference &&
      !projectForm.abc_file_dir_preference.startsWith('[Enter full path to:') &&
      isValidPath(projectForm.abc_file_dir_preference)
    ) {
      try {
        await projectApi.updateAbcFileDir(
          editingProject.value.id,
          projectForm.abc_file_dir_preference,
        )
      } catch (err) {
        console.error('Failed to update ABC file directory preference:', err)
      }
    }
  } else {
    createProject({
      title: projectForm.title,
      short_name: projectForm.short_name,
      default_config: projectForm.default_config,
    })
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

async function deleteProject(id: number) {
  if (await confirmAction('Are you sure you want to delete this project?', 'Delete project')) {
    deleteProjectMutation(id)
  }
}
</script>
