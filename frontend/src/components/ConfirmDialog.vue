<script setup lang="ts">
import UButton from '@nuxt/ui/components/Button.vue'
import UModal from '@nuxt/ui/components/Modal.vue'

defineProps<{ message: string; action: string }>()
const emit = defineEmits<{ close: [confirmed: boolean] }>()
</script>

<template>
  <UModal
    :title="action"
    :description="message"
    :ui="{ description: 'whitespace-pre-line break-words' }"
  >
    <template #footer>
      <div class="flex justify-end gap-2 w-full">
        <UButton color="neutral" variant="outline" @click="emit('close', false)">Cancel</UButton>
        <UButton color="error" @click="emit('close', true)">{{ action }}</UButton>
      </div>
    </template>
  </UModal>
</template>
