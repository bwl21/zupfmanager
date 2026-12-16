<template>
  <div class="space-y-6">
    <!-- Back Button -->
    <div>
      <UButton icon="i-lucide-arrow-left" color="neutral" variant="ghost" @click="$router.back()"
        >Back to Songs</UButton
      >
    </div>

    <!-- Song Details -->
    <UCard v-if="data" :ui="{ body: 'p-0 sm:p-0' }">
      <div class="px-6 py-4 border-b border-default">
        <div class="flex flex-wrap gap-2 items-center justify-between">
          <h1 class="text-2xl font-bold text-highlighted break-all">{{ data.title }}</h1>
          <div class="flex items-center space-x-2">
            <UBadge variant="subtle"> ID: {{ data.id }} </UBadge>
          </div>
        </div>
      </div>

      <div class="p-6 space-y-6">
        <!-- Basic Information -->
        <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
          <div>
            <h3 class="text-lg font-medium text-highlighted mb-4">Basic Information</h3>
            <dl class="space-y-3">
              <div>
                <dt class="text-sm font-medium text-muted">Filename</dt>
                <dd class="mt-1 text-sm text-highlighted font-mono bg-muted px-2 py-1 rounded">
                  {{ data.filename }}
                </dd>
              </div>
              <div v-if="data.genre">
                <dt class="text-sm font-medium text-muted">Genre</dt>
                <dd class="mt-1">
                  <span
                    class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-green-100 text-green-800"
                  >
                    {{ data.genre }}
                  </span>
                </dd>
              </div>
              <div v-if="data.copyright">
                <dt class="text-sm font-medium text-muted">Copyright</dt>
                <dd class="mt-1 text-sm text-highlighted">{{ data.copyright }}</dd>
              </div>
              <div v-if="data.tocinfo">
                <dt class="text-sm font-medium text-muted">Table of Contents Info</dt>
                <dd class="mt-1 text-sm text-highlighted">{{ data.tocinfo }}</dd>
              </div>
            </dl>
          </div>

          <!-- Actions -->
          <div>
            <h3 class="text-lg font-medium text-highlighted mb-4">Actions</h3>
            <div class="space-y-3">
              <UButton color="neutral" variant="outline" block disabled
                >Preview (Use Project View)</UButton
              >
              <UButton color="neutral" variant="outline" block disabled
                >Download ABC (Coming Soon)</UButton
              >
              <UButton
                icon="i-lucide-plus"
                color="neutral"
                variant="outline"
                block
                @click="showAddToProjectModal = true"
                >Add to Project</UButton
              >
            </div>
          </div>
        </div>

        <!-- Metadata -->
        <div>
          <h3 class="text-lg font-medium text-highlighted mb-4">Metadata</h3>
          <div class="bg-muted rounded-lg p-4">
            <div class="grid grid-cols-2 md:grid-cols-4 gap-4 text-sm">
              <div>
                <span class="font-medium text-muted">Song ID:</span>
                <span class="ml-2 text-highlighted">{{ data.id }}</span>
              </div>
              <div>
                <span class="font-medium text-muted">File Type:</span>
                <span class="ml-2 text-highlighted">ABC Notation</span>
              </div>
              <div>
                <span class="font-medium text-muted">Status:</span>
                <span class="ml-2 text-green-600">Available</span>
              </div>
              <div>
                <span class="font-medium text-muted">Format:</span>
                <span class="ml-2 text-highlighted">.abc</span>
              </div>
            </div>
          </div>
        </div>

        <!-- Related Information -->
        <div>
          <h3 class="text-lg font-medium text-highlighted mb-4">Related</h3>
          <div class="bg-blue-50 border border-blue-200 rounded-lg p-4">
            <div class="flex">
              <UIcon name="i-lucide-info" class="w-5 h-5 text-blue-400 shrink-0" />
              <div class="ml-3">
                <h4 class="text-sm font-medium text-blue-800">ABC Notation</h4>
                <p class="mt-1 text-sm text-blue-700">
                  This song is stored in ABC notation format, a text-based music notation system.
                  You can use it with Zupfnoter to generate sheet music for zither instruments.
                </p>
              </div>
            </div>
          </div>
        </div>
      </div>
    </UCard>

    <!-- Loading State -->
    <div v-if="isLoading" class="text-center py-12">
      <div class="inline-block animate-spin rounded-full h-8 w-8 border-b-2 border-blue-600"></div>
      <p class="mt-2 text-toned">Loading song details...</p>
    </div>

    <!-- Error State -->
    <div v-if="error" class="bg-red-50 border border-red-200 rounded-lg p-4">
      <div class="flex">
        <UIcon name="i-lucide-circle-alert" class="w-5 h-5 text-red-400 shrink-0" />
        <div class="ml-3">
          <h3 class="text-sm font-medium text-red-800">Error loading song</h3>
          <p class="mt-2 text-sm text-red-700">{{ error.message }}</p>
        </div>
      </div>
    </div>

    <!-- Add to Project Modal -->
    <AddToProjectModal
      v-if="showAddToProjectModal && data"
      :song="data"
      @close="showAddToProjectModal = false"
      @added="handleAddedToProject"
    />
  </div>
</template>

<script setup lang="ts">
import UBadge from '@nuxt/ui/components/Badge.vue'
import UIcon from '@nuxt/ui/components/Icon.vue'
import UButton from '@nuxt/ui/components/Button.vue'
import UCard from '@nuxt/ui/components/Card.vue'
import { ref } from 'vue'
import { useQuery } from '@tanstack/vue-query'
import { useRoute } from 'vue-router'
import { songApi } from '@/services/api'
import AddToProjectModal from '@/components/AddToProjectModal.vue'

const route = useRoute()
const songId = parseInt(route.params.id as string)

// State
const showAddToProjectModal = ref(false)

// Fetch song details
const { data, isLoading, error } = useQuery({
  queryKey: ['songs', songId],
  queryFn: () => songApi.get(songId),
  enabled: !!songId,
})

// Methods
const handleAddedToProject = () => {
  showAddToProjectModal.value = false
  // Could show a success message here
}
</script>
