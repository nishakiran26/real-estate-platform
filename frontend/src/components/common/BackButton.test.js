import { describe, expect, it } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createMemoryHistory, createRouter } from 'vue-router'
import BackButton from './BackButton.vue'

const Stub = { template: '<div />' }

function makeRouter() {
  return createRouter({
    history: createMemoryHistory(),
    routes: ['home', 'properties', 'detail', 'compare'].map((name) => ({
      path: name === 'home' ? '/' : `/${name}`,
      name,
      component: Stub,
    })),
  })
}

describe('BackButton', () => {
  it('goes to the fallback when there is no earlier page on the site', async () => {
    const router = makeRouter()
    router.push('/compare')
    await router.isReady()
    const wrapper = mount(BackButton, {
      props: { fallback: { name: 'properties' } },
      global: { plugins: [router] },
    })
    expect(wrapper.text()).toContain('Back')

    await wrapper.find('button').trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.name).toBe('properties')
  })

  it('returns to the previous page when there is one', async () => {
    const router = makeRouter()
    router.push('/properties')
    await router.isReady()
    await router.push('/detail')
    window.history.replaceState({ ...window.history.state, back: '/properties' }, '')
    const back = []
    router.back = () => back.push(true)

    const wrapper = mount(BackButton, { global: { plugins: [router] } })
    await wrapper.find('button').trigger('click')
    expect(back).toHaveLength(1)
  })
})
