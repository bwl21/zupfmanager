import { mount } from '@vue/test-utils'
import { nextTick } from 'vue'
import { createMemoryHistory, createRouter } from 'vue-router'
import { afterEach, describe, expect, it, vi } from 'vitest'
import ConnectedTabs from '../Layout/ConnectedTabs.vue'

class TestSocket {
  static OPEN = 1
  static sockets: TestSocket[] = []
  readyState = TestSocket.OPEN
  send = vi.fn()
  close = vi.fn()
  onmessage?: (event: { data: string }) => void
  onclose?: () => void
  constructor() {
    TestSocket.sockets.push(this)
  }
  receive(message: object) {
    this.onmessage?.({ data: JSON.stringify(message) })
  }
}

async function setup() {
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [{ path: '/', name: 'dashboard', component: { template: '<div/>' } }],
  })
  await router.push('/')
  vi.stubGlobal('WebSocket', TestSocket)
  return mount(ConnectedTabs, {
    props: { instance: 'workspace' },
    global: {
      plugins: [router],
      stubs: {
        UPopover: { template: '<div><slot/><slot name="content"/></div>' },
        UButton: { template: '<button><slot/></button>' },
        UInput: true,
      },
    },
  })
}

afterEach(() => {
  vi.unstubAllGlobals()
  vi.useRealTimers()
  TestSocket.sockets = []
})

describe('ConnectedTabs', () => {
  it('distinguishes the current tab and updates the shutdown warning on disconnect', async () => {
    const wrapper = await setup()
    const socket = TestSocket.sockets[0]!
    const me = { id: 1, name: 'Probe', browser: 'Safari', view: 'dashboard', visible: true }
    const other = { id: 2, name: 'Druck', browser: 'Firefox', view: 'projects', visible: false }
    socket.receive({ self: 1, tabs: [me, other] })
    await nextTick()
    expect(wrapper.text()).toContain('Firefox · Projects · im Hintergrund')
    expect(wrapper.vm.warning).toContain('Druck')
    expect(wrapper.vm.warning).not.toContain('Probe')
    socket.receive({ self: 1, tabs: [me] })
    expect(wrapper.vm.warning).toBe('Nur dieser Tab ist verbunden.')
    wrapper.unmount()
    expect(socket.close).toHaveBeenCalledOnce()
  })

  it('reconnects after connection loss but stops when a port has been reused', async () => {
    vi.useFakeTimers()
    const wrapper = await setup()
    TestSocket.sockets[0]!.onclose?.()
    vi.advanceTimersByTime(1000)
    expect(TestSocket.sockets).toHaveLength(2)
    TestSocket.sockets[1]!.receive({ changed: true })
    TestSocket.sockets[1]!.onclose?.()
    window.dispatchEvent(new Event('pageshow'))
    vi.advanceTimersByTime(60000)
    await nextTick()
    expect(TestSocket.sockets).toHaveLength(2)
    expect(wrapper.text()).toContain('anderer Server')
    wrapper.unmount()
  })
})
