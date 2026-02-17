import { ref, type Ref } from 'vue'

export interface Toast {
  id: number
  message: string
  variant: 'success' | 'error' | 'warning' | 'info'
}

export interface ConfirmDialogOptions {
  title: string
  message: string
  confirmText?: string
  cancelText?: string
  variant?: 'danger' | 'info'
}

// Shared state (singleton pattern without Pinia for simplicity)
const toasts: Ref<Toast[]> = ref([])
let nextId = 0

const dialog: Ref<ConfirmDialogOptions | null> = ref(null)
let dialogResolve: ((value: boolean) => void) | null = null

export function useToast() {
  function addToast(message: string, variant: Toast['variant'] = 'info', duration = 4000) {
    const id = nextId++
    toasts.value.push({ id, message, variant })
    if (duration > 0) {
      setTimeout(() => removeToast(id), duration)
    }
  }

  function removeToast(id: number) {
    toasts.value = toasts.value.filter((t) => t.id !== id)
  }

  return {
    toasts,
    addToast,
    removeToast,
    success: (message: string) => addToast(message, 'success'),
    error: (message: string) => addToast(message, 'error', 6000),
    warning: (message: string) => addToast(message, 'warning'),
    info: (message: string) => addToast(message, 'info')
  }
}

export function useConfirm() {
  function confirm(options: ConfirmDialogOptions): Promise<boolean> {
    return new Promise((resolve) => {
      dialog.value = options
      dialogResolve = resolve
    })
  }

  function resolve(value: boolean) {
    dialog.value = null
    dialogResolve?.(value)
    dialogResolve = null
  }

  return {
    dialog,
    confirm,
    resolve
  }
}
