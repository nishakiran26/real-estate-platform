import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory, createRouter } from 'vue-router'
import CompareView from './CompareView.vue'
import { usePropertyStore } from '@/stores/property'

const compare = vi.fn()
vi.mock('@/services/http', () => ({ configureAuth: vi.fn() }))
vi.mock('@/services/api', () => ({ authApi: {}, customerApi: {}, publicApi: { compare: (...a) => compare(...a) } }))
vi.mock('@/composables/useSeo', () => ({ useSeo: () => ({ setMeta: vi.fn() }) }))

const Stub = { template: '<div />' }
const listing = (id, name) => ({ id, name, slug: name.toLowerCase(), amenities: [], configurations: [] })

async function open(path) {
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/properties/compare', name: 'compare', component: CompareView },
      { path: '/properties', name: 'properties', component: Stub },
      { path: '/property/:slug', name: 'property-detail', component: Stub },
    ],
  })
  router.push(path)
  await router.isReady()
  const wrapper = mount(CompareView, { global: { plugins: [router] } })
  await flushPromises()
  return { wrapper, router }
}

describe('CompareView', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    localStorage.clear()
    compare.mockReset()
    compare.mockResolvedValue({ data: [listing(3, 'Green Valley'), listing(6, 'Blue Hills')] })
  })

  it('Clear selection empties the table, the saved selection and the address', async () => {
    const store = usePropertyStore()
    store.toggleCompare(listing(3, 'Green Valley'))
    store.toggleCompare(listing(6, 'Blue Hills'))
    const { wrapper, router } = await open('/properties/compare?ids=3,6')
    expect(wrapper.text()).toContain('Green Valley')

    await wrapper.findAll('button').find((b) => b.text() === 'Clear selection').trigger('click')
    await flushPromises()

    expect(wrapper.text()).toContain('Nothing to compare yet')
    expect(store.compareCount).toBe(0)
    expect(router.currentRoute.value.query.ids).toBeUndefined()
    expect(compare).toHaveBeenCalledTimes(1)
  })

  it('Back goes to the property list when the page was opened from a link', async () => {
    const { wrapper, router } = await open('/properties/compare?ids=3,6')
    await wrapper.find('button.back-btn').trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.name).toBe('properties')
  })

  it('Remove takes a property out of the address without adding it to the selection', async () => {
    const store = usePropertyStore()
    const { wrapper, router } = await open('/properties/compare?ids=3,6')

    await wrapper.findAll('button').find((b) => b.text() === 'Remove').trigger('click')
    await flushPromises()

    expect(router.currentRoute.value.query.ids).toBe('6')
    expect(store.compareCount).toBe(0)
    expect(wrapper.text()).not.toContain('Green Valley')
    expect(wrapper.text()).toContain('Blue Hills')
    // One property left is not sent to the server, which compares two or more.
    expect(compare).toHaveBeenCalledTimes(1)
  })
})
