<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import UButton from '@nuxt/ui/components/Button.vue'
import UInput from '@nuxt/ui/components/Input.vue'
import UPopover from '@nuxt/ui/components/Popover.vue'

const props = defineProps<{ instance: string }>()
const emit = defineEmits<{ stopped: [] }>()
const route = useRoute()
const views: Record<string, string> = {
  dashboard: 'Dashboard',
  projects: 'Projects',
  'project-detail': 'Projekt',
  songs: 'Songs',
  'song-detail': 'Stück',
  import: 'Import',
  handbuch: 'Handbuch',
}
interface Tab {
  id: number
  name: string
  browser: string
  view: string
  visible: boolean
}
interface Snapshot {
  self: number
  tabs: Tab[]
}

const current = ref<Snapshot>()
const name = ref('')
const draft = ref('')
const changed = ref(false)
const count = computed(() => current.value?.tabs.length)
const warning = computed(() => {
  const snapshot = current.value
  if (!snapshot) return 'Die Anzahl verbundener Tabs ist unbekannt.'
  const others = snapshot.tabs.filter((tab) => tab.id !== snapshot.self)
  if (!others.length) return 'Nur dieser Tab ist verbunden.'
  const labels = others.map((tab) => tab.name || tab.browser + ' · Tab ' + tab.id)
  return (
    (others.length === 1
      ? '1 weiterer Tab verliert die Verbindung.'
      : others.length + ' weitere Tabs verlieren die Verbindung.') +
    '\n' +
    labels.join(', ')
  )
})
defineExpose({ warning })

let socket: WebSocket | undefined
let retry: number | undefined
let delay = 1000
function send() {
  if (socket?.readyState !== WebSocket.OPEN) return
  socket.send(
    JSON.stringify({
      instance: props.instance,
      name: name.value,
      view: String(route.name ?? ''),
      visible: !document.hidden,
    }),
  )
}
function connect() {
  if (socket || changed.value) return
  const url = new URL('/api/tabs', location.href)
  url.protocol = location.protocol === 'https:' ? 'wss:' : 'ws:'
  const ws = new WebSocket(url)
  socket = ws
  ws.onopen = send
  ws.onmessage = (event) => {
    if (socket !== ws) return
    const message = JSON.parse(event.data)
    if (message.stopped || message.changed) {
      disconnect()
      if (message.stopped) emit('stopped')
      else changed.value = true
      return
    }
    current.value = message
    delay = 1000
  }
  ws.onclose = () => {
    if (socket !== ws) return
    socket = undefined
    current.value = undefined
    retry = window.setTimeout(connect, delay)
    delay = Math.min(delay * 2, 30000)
  }
}
function disconnect() {
  window.clearTimeout(retry)
  const ws = socket
  socket = undefined
  ws?.close()
  current.value = undefined
}
function saveName() {
  name.value = draft.value.trim().replace(/\s+/g, ' ')
  draft.value = name.value
  send()
}

watch(() => route.name, send)
onMounted(() => {
  connect()
  window.addEventListener('pagehide', disconnect)
  window.addEventListener('pageshow', connect)
  document.addEventListener('visibilitychange', send)
})
onUnmounted(() => {
  disconnect()
  window.removeEventListener('pagehide', disconnect)
  window.removeEventListener('pageshow', connect)
  document.removeEventListener('visibilitychange', send)
})
</script>

<template>
  <UPopover :content="{ align: 'end' }" @update:open="draft = name">
    <UButton
      :aria-label="count ? 'Verbundene Tabs (' + count + ')' : 'Verbundene Tabs unbekannt'"
      :title="count ? 'Verbundene Tabs' : 'Verbindung prüfen'"
      :icon="count ? 'i-lucide-users' : 'i-lucide-wifi-off'"
      :color="count ? (count > 1 ? 'primary' : 'neutral') : 'warning'"
      :variant="count && count > 1 ? 'soft' : 'ghost'"
      class="tabular-nums"
      >{{ count ?? '–' }}</UButton
    >
    <template #content>
      <section lang="de" aria-label="Verbundene Tabs" class="w-80 max-w-[calc(100vw-2rem)] text-sm">
        <h2 class="px-4 pt-4 pb-2 font-semibold text-highlighted">Verbundene Tabs</h2>
        <template v-if="current">
          <ul class="px-4 divide-y divide-default max-h-[42vh] overflow-y-auto">
            <li v-for="tab in current.tabs" :key="tab.id" class="flex items-start gap-2.5 py-3">
              <span
                class="size-2 mt-1.5 shrink-0 rounded-full"
                :class="tab.visible ? 'bg-green-600' : 'bg-neutral-400'"
              />
              <div class="min-w-0">
                <p class="font-medium break-words">
                  {{ tab.name || 'Tab ' + tab.id }}
                  <span v-if="tab.id === current.self" class="text-xs text-primary">
                    · Dieser Tab</span
                  >
                </p>
                <p class="text-xs text-muted mt-0.5">
                  {{ tab.browser }} · {{ views[tab.view] || 'Zupfmanager' }} ·
                  {{ tab.visible ? 'sichtbar' : 'im Hintergrund' }}
                </p>
              </div>
            </li>
          </ul>
          <form class="border-t border-default p-4 bg-muted/40" @submit.prevent="saveName">
            <label for="tab-name" class="block mb-2 font-medium">Name für diesen Tab</label>
            <div class="flex gap-2">
              <UInput
                id="tab-name"
                v-model="draft"
                placeholder="z. B. Bernhard"
                maxlength="32"
                class="min-w-0 flex-1"
              />
              <UButton type="submit" :disabled="draft === name">Speichern</UButton>
            </div>
            <p class="mt-2 text-xs text-muted">
              Frei gewählt und für alle Tabs dieses Servers sichtbar. Leer speichern entfernt den
              Namen.
            </p>
          </form>
        </template>
        <p v-else class="p-4 pt-1 text-toned">
          {{
            changed
              ? 'Hier läuft inzwischen ein anderer Server. Bitte lade die Seite neu.'
              : 'Die Verbindung wird hergestellt …'
          }}
        </p>
      </section>
    </template>
  </UPopover>
</template>
