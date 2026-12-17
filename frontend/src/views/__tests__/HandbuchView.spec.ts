import { mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import { createMemoryHistory, createRouter } from 'vue-router'
import HandbuchView from '../HandbuchView.vue'

describe('Handbuch', () => {
  it('links every chapter and opens the print dialog', async () => {
    const router = createRouter({
      history: createMemoryHistory(),
      routes: [{ path: '/:pathMatch(.*)*', component: HandbuchView }],
    })
    await router.push('/handbuch')
    const wrapper = mount(HandbuchView, {
      global: { plugins: [router], stubs: { UButton: { template: '<button><slot /></button>' } } },
    })
    const links = wrapper.findAll('nav a').map((link) => link.attributes('href'))
    expect(links.length).toBeGreaterThan(0)
    expect(links).toEqual(
      wrapper.findAll('article section').map((section) => '/handbuch#' + section.attributes('id')),
    )
    const print = vi.spyOn(window, 'print').mockImplementation(() => {})
    try {
      await wrapper.get('button').trigger('click')
      expect(print).toHaveBeenCalledOnce()
    } finally {
      print.mockRestore()
      wrapper.unmount()
    }
  })
})
