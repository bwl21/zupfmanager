import { createMemoryHistory, createRouter } from 'vue-router'
import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import ConfirmDialog from '../ConfirmDialog.vue'

describe('ConfirmDialog', () => {
  it.each([
    ['Cancel', false],
    ['Delete project', true],
  ] as const)('returns the choice for %s', async (label, confirmed) => {
    const wrapper = mount(ConfirmDialog, {
      props: { action: 'Delete project', message: 'Remove this project?' },
      global: {
        plugins: [
          createRouter({
            history: createMemoryHistory(),
            routes: [{ path: '/', component: { template: '<div />' } }],
          }),
        ],
        stubs: { UModal: { template: '<div><slot name="footer" /></div>' } },
      },
    })
    const button = wrapper.findAll('button').find((item) => item.text() === label)
    expect(wrapper.emitted('close')).toBeUndefined()
    await button!.trigger('click')
    expect(wrapper.emitted('close')).toEqual([[confirmed]])
    wrapper.unmount()
  })
})
