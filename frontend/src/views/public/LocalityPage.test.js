import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory, createRouter } from 'vue-router'
import PropertyListView from './PropertyListView.vue'
import { usePropertyStore } from '@/stores/property'

const LISTINGS = {
  kharadi: [{ id: 1, title: 'Kharadi Heights', locality: 'Kharadi' }],
  hinjawadi: [{ id: 2, title: 'Hinjawadi Greens', locality: 'Hinjawadi' }],
}

vi.mock('@/services/http', () => ({ configureAuth: vi.fn() }))
vi.mock('@/services/api', () => ({
  authApi: {},
  customerApi: {},
  publicApi: {
    meta: vi.fn(async () => ({
      data: {
        cities: [
          { id: 1, name: 'Pune', slug: 'pune', is_live: true },
          { id: 2, name: 'Mumbai', slug: 'mumbai', is_live: false },
        ],
        // Deliberately out of order: the store puts Kharadi, then Hinjawadi, first.
        localities: [
          { id: 10, city_id: 1, name: 'Baner', slug: 'baner', is_popular: true, display_order: 3 },
          { id: 11, city_id: 1, name: 'Hinjawadi', slug: 'hinjawadi', is_popular: true, display_order: 2 },
          { id: 12, city_id: 1, name: 'Kharadi', slug: 'kharadi', is_popular: true, display_order: 1 },
          { id: 13, city_id: 1, name: 'Aundh', slug: 'aundh', is_popular: false, display_order: 100 },
          { id: 14, city_id: 1, name: 'Viman Nagar', slug: 'viman-nagar', is_popular: true, display_order: 5 },
          { id: 20, city_id: 2, name: 'Powai', slug: 'powai', is_popular: true, display_order: 1 },
        ],
        property_types: [], sort_options: [], configurations: [], configuration_groups: [],
      },
    })),
    properties: vi.fn(async (params) => {
      const list = LISTINGS[params.locality] || []
      return { data: list, meta: { total: list.length, page: 1, per_page: 12 } }
    }),
    rentGuide: vi.fn(async () => ({ data: null })),
  },
}))
vi.mock('@/composables/useSeo', () => ({ useSeo: () => ({ setMeta: () => {} }) }))

const Stub = { template: '<div />' }
const Grid = { props: ['properties'], template: '<div class="grid-stub">{{ properties.length }} cards</div>' }

async function open(path) {
  setActivePinia(createPinia())
  localStorage.clear()
  const List = PropertyListView
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/', name: 'home', component: Stub },
      { path: '/properties', name: 'properties', component: List },
      { path: '/city/:citySlug', name: 'city', component: List },
      { path: '/city/:citySlug/:localitySlug', name: 'locality', component: List },
      { path: '/rent', name: 'rent', component: List, meta: { purpose: 'RENT' } },
      { path: '/rent/:citySlug', name: 'rent-city', component: List, meta: { purpose: 'RENT' } },
      { path: '/rent/:citySlug/:localitySlug', name: 'rent-locality', component: List, meta: { purpose: 'RENT' } },
      { path: '/projects', name: 'projects', component: List, meta: { project: true } },
      { path: '/login', name: 'login', component: Stub },
      { path: '/contact', name: 'contact', component: Stub },
    ],
  })
  await router.push(path)
  const wrapper = mount({ template: '<RouterView />' }, {
    global: {
      plugins: [router],
      stubs: { FilterPanel: true, PropertyGrid: Grid, PaginationBar: true },
    },
  })
  await flushPromises()
  await flushPromises()
  return { wrapper, router }
}

describe('Locality pages', () => {
  beforeEach(() => vi.clearAllMocks())

  it('opens Kharadi listings directly, titled with the place', async () => {
    const { wrapper } = await open('/city/pune/kharadi')
    expect(wrapper.find('[data-test="listing-heading"]').text()).toBe('Properties in Kharadi, Pune')
    expect(wrapper.find('.grid-stub').text()).toBe('1 cards')
    const { publicApi } = await import('@/services/api')
    const params = publicApi.properties.mock.calls.at(-1)[0]
    expect(params).toMatchObject({ city: 'pune', locality: 'kharadi', purpose: 'BUY' })
  })

  it('switches to rent in the same locality without choosing it again', async () => {
    const { wrapper, router } = await open('/city/pune/hinjawadi?configuration=2-bhk')
    const rent = wrapper.find('[data-test="switch-rent"]')
    expect(rent.attributes('href')).toBe('/rent/pune/hinjawadi?configuration=2-bhk')
    await rent.trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.name).toBe('rent-locality')
    expect(router.currentRoute.value.params.localitySlug).toBe('hinjawadi')
  })

  it('says plainly when a locality has nothing and offers other Pune locations', async () => {
    const { wrapper } = await open('/city/pune/baner')
    const empty = wrapper.find('[data-test="empty-locality"]')
    expect(empty.exists()).toBe(true)
    expect(empty.text()).toContain('No properties currently available in this location')
    const links = empty.findAll('.place-chip').map((a) => a.text())
    expect(links[0]).toBe('Kharadi')
    expect(links[1]).toBe('Hinjawadi')
    expect(links).not.toContain('Baner')
    expect(links).not.toContain('Powai')
  })

  it('opens the right page for the other spelling of Hinjawadi', async () => {
    const { router, wrapper } = await open('/city/pune/hinjewadi')
    await flushPromises()
    expect(router.currentRoute.value.params.localitySlug).toBe('hinjawadi')
    expect(wrapper.find('[data-test="listing-heading"]').text()).toBe('Properties in Hinjawadi, Pune')
  })

  it('puts Kharadi first, then Hinjawadi, then the rest', async () => {
    await open('/city/pune/kharadi')
    const store = usePropertyStore()
    expect(store.localitiesForCity('pune').map((l) => l.slug)).toEqual([
      'kharadi', 'hinjawadi', 'baner', 'viman-nagar', 'aundh',
    ])
  })
})
