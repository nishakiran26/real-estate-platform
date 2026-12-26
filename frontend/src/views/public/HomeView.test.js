import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory, createRouter } from 'vue-router'
import HomeView from './HomeView.vue'

vi.mock('@/services/http', () => ({ configureAuth: vi.fn() }))
vi.mock('@/services/api', () => {
  const empty = () => Promise.resolve({ data: [] })
  return {
    authApi: {}, customerApi: {},
    publicApi: {
      properties: empty, recentlyViewed: empty, homepage: () => Promise.resolve({ data: {} }),
      cities: empty, localities: empty, amenities: empty, propertyTypes: empty, reference: () => Promise.resolve({ data: {} }),
    },
  }
})
vi.mock('@/stores/property', () => ({
  usePropertyStore: () => ({ cities: [], localities: [], loadReference: () => Promise.resolve() }),
}))
vi.mock('@/composables/useSeo', () => ({ useSeo: () => ({ setMeta: () => {} }) }))

const Stub = { template: '<div />' }
const NAMES = ['home', 'properties', 'rent', 'projects', 'city', 'static-page', 'login', 'register', 'post-property', 'broker', 'sell', 'contact']

async function mountHome() {
  setActivePinia(createPinia())
  localStorage.clear()
  const router = createRouter({
    history: createMemoryHistory(),
    routes: NAMES.map((name) => ({ path: name === 'home' ? '/' : name === 'city' ? '/city/:citySlug' : name === 'static-page' ? '/page/:slug' : `/${name}`, name, component: name === 'home' ? HomeView : Stub })),
  })
  await router.push('/')
  const wrapper = mount(HomeView, {
    global: {
      plugins: [router],
      stubs: { HeroSearch: true, PropertyGrid: true, EnquiryPopup: true },
    },
  })
  await flushPromises()
  return { wrapper, router }
}

describe('Homepage action cards', () => {
  beforeEach(() => vi.clearAllMocks())

  it('shows the four cards in the order asked for', async () => {
    const { wrapper } = await mountHome()
    const titles = wrapper.findAll('.action-card .action-title').map((n) => n.text())
    expect(titles).toEqual([
      'Find a Property on Buy',
      'Find a Property on Rent',
      'List Your Property on Rent',
      'List Your Property on Sale',
    ])
    expect(wrapper.find('.post-free-big').text()).toContain('+ POST PROPERTY FREE')
    expect(wrapper.find('.post-free-big').text()).toContain('100% FREE')
  })

  it('opens search results from the first two cards', async () => {
    const { wrapper } = await mountHome()
    const cards = wrapper.findAll('.action-card')
    expect(cards[0].attributes('href')).toBe('/properties')
    expect(cards[1].attributes('href')).toBe('/rent')
  })

  it('opens the rental and sale listing forms from the last two cards', async () => {
    const { wrapper, router } = await mountHome()
    await wrapper.findAll('.action-card')[2].trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.query.redirect).toBe('/post-property?purpose=RENT')

    await router.push('/')
    await wrapper.findAll('.action-card')[3].trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.query.redirect).toBe('/post-property?purpose=BUY')
  })
})
