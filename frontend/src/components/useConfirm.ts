import { useOverlay } from '@nuxt/ui/composables/useOverlay'
import ConfirmDialog from './ConfirmDialog.vue'

export function useConfirm() {
  const overlay = useOverlay()
  return (message: string, action: string) => {
    const dialog = overlay.create(ConfirmDialog, { destroyOnClose: true })
    return dialog.open({ message, action }).result
  }
}
