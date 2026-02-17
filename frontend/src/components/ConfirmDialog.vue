<template>
  <Teleport to="body">
    <div
      v-if="dialog"
      class="fixed inset-0 bg-gray-600/50 flex items-center justify-center z-50"
      @click.self="cancel"
      @keydown.escape="cancel"
      role="dialog"
      aria-modal="true"
    >
      <div ref="dialogRef" class="bg-white rounded-lg shadow-xl max-w-md w-full mx-4" tabindex="-1">
        <div class="p-6">
          <div class="flex items-start gap-4">
            <!-- Icon -->
            <div
              :class="[
                'flex-shrink-0 w-10 h-10 rounded-full flex items-center justify-center',
                dialog.variant === 'danger' ? 'bg-red-100' : 'bg-blue-100'
              ]"
            >
              <svg
                v-if="dialog.variant === 'danger'"
                class="w-6 h-6 text-red-600" fill="none" stroke="currentColor" viewBox="0 0 24 24"
              >
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-2.5L13.732 4c-.77-.833-1.964-.833-2.732 0L3.732 16.5c-.77.833.192 2.5 1.732 2.5z" />
              </svg>
              <svg
                v-else
                class="w-6 h-6 text-blue-600" fill="none" stroke="currentColor" viewBox="0 0 24 24"
              >
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M8.228 9c.549-1.165 2.03-2 3.772-2 2.21 0 4 1.343 4 3 0 1.4-1.278 2.575-3.006 2.907-.542.104-.994.54-.994 1.093m0 3h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
              </svg>
            </div>

            <div class="flex-1">
              <h3 class="text-lg font-medium text-gray-900">{{ dialog.title }}</h3>
              <p class="mt-2 text-sm text-gray-600 whitespace-pre-line">{{ dialog.message }}</p>
            </div>
          </div>
        </div>

        <div class="px-6 py-4 bg-gray-50 rounded-b-lg flex justify-end gap-3">
          <button
            @click="cancel"
            class="px-4 py-2 text-sm font-medium text-gray-700 bg-white border border-gray-300 rounded-md hover:bg-gray-50 transition-colors"
          >
            {{ dialog.cancelText || 'Abbrechen' }}
          </button>
          <button
            @click="confirmAction"
            :class="[
              'px-4 py-2 text-sm font-medium text-white rounded-md transition-colors',
              dialog.variant === 'danger'
                ? 'bg-red-600 hover:bg-red-700'
                : 'bg-blue-600 hover:bg-blue-700'
            ]"
          >
            {{ dialog.confirmText || 'Bestätigen' }}
          </button>
        </div>
      </div>
    </div>
  </Teleport>
</template>

<script setup lang="ts">
import { ref, watch, nextTick } from 'vue'
import { useConfirm } from '@/stores/toast'

const { dialog, resolve } = useConfirm()
const dialogRef = ref<HTMLElement | null>(null)

watch(dialog, async (val) => {
  if (val) {
    await nextTick()
    dialogRef.value?.focus()
  }
})

function confirmAction() {
  resolve(true)
}

function cancel() {
  resolve(false)
}
</script>
