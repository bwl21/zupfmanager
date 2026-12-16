<template>
  <UModal
    open
    title="Edit Project"
    :ui="{ content: 'max-w-md' }"
    @update:open="!$event && $emit('close')"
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
          <label for="short_name" class="block text-sm font-medium text-gray-700">Short Name</label>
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
        <!-- ABC File Directory -->
        <div>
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
          <!-- Path validation warning -->
          <div
            v-if="
              projectForm.abc_file_dir_preference &&
              !isValidPath(projectForm.abc_file_dir_preference)
            "
            class="mt-2 p-2 bg-orange-50 border border-orange-200 rounded text-xs"
          >
            <div class="flex">
              <UIcon name="i-lucide-triangle-alert" class="h-4 w-4 text-orange-400 mr-1 shrink-0" />
              <p class="text-orange-700">
                <strong>Path may be incomplete:</strong> Please ensure you enter the complete
                absolute path
              </p>
            </div>
          </div>
        </div>
        <div class="flex flex-wrap justify-end gap-2 pt-4">
          <UButton color="neutral" variant="outline" type="button" @click="$emit('close')">
            Cancel
          </UButton>
          <UButton type="submit" :disabled="isUpdating">
            {{ isUpdating ? 'Updating...' : 'Update Project' }}
          </UButton>
        </div>
      </form>
    </template>
  </UModal>
</template>

<script setup lang="ts">
import UIcon from '@nuxt/ui/components/Icon.vue'
import UButton from '@nuxt/ui/components/Button.vue'
import UInput from '@nuxt/ui/components/Input.vue'
import UModal from '@nuxt/ui/components/Modal.vue'
import { reactive, onMounted, ref } from 'vue'
import { useMutation, useQueryClient } from '@tanstack/vue-query'
import { projectApi } from '@/services/api'
import type { ProjectResponse, UpdateProjectRequest } from '@/types/api'

interface Props {
  project: ProjectResponse
}

const props = defineProps<Props>()

const emit = defineEmits<{
  close: []
  updated: [project: ProjectResponse]
}>()

const queryClient = useQueryClient()

// Form state
const projectForm = reactive({
  title: '',
  short_name: '',
  abc_file_dir_preference: '',
})

// Update project mutation
const { mutate: updateProject, isPending: isUpdating } = useMutation({
  mutationFn: ({ id, data }: { id: number; data: UpdateProjectRequest }) =>
    projectApi.update(id, data),
  onSuccess: (updatedProject) => {
    queryClient.invalidateQueries({ queryKey: ['projects'] })
    queryClient.invalidateQueries({ queryKey: ['projects', props.project.id] })
    emit('updated', updatedProject)
    emit('close')
  },
})

// Initialize form
onMounted(() => {
  projectForm.title = props.project.title
  projectForm.short_name = props.project.short_name
  projectForm.abc_file_dir_preference = props.project.abc_file_dir_preference || ''
})

// Path validation
const isValidPath = (path: string) => {
  return path.startsWith('/') || path.match(/^[A-Za-z]:\\/)
}

async function submitProject() {
  const updateData: UpdateProjectRequest = {
    title: projectForm.title,
    short_name: projectForm.short_name,
  }

  // Include abc_file_dir_preference if it's provided and valid
  if (projectForm.abc_file_dir_preference && isValidPath(projectForm.abc_file_dir_preference)) {
    updateData.abc_file_dir_preference = projectForm.abc_file_dir_preference
  }

  updateProject({
    id: props.project.id,
    data: updateData,
  })
}
</script>
