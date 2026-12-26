import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory, createRouter } from 'vue-router'
import HeroSearch from './HeroSearch.vue'
import { usePropertyStore } from '@/stores/property'

vi.mock('@/services/http', () => ({ configureAuth: vi.fn() }))
vi.mock('@/services/api', () => ({ authApi: {}, customerApi: {}, publicApi: { meta: () => new Promise(() => {}) } }))

const Stub = { template: '<div />' }

describe('HeroSearch', () => {
  beforeEach(() => setActivePinia(createPinia()))

  it('has City, Locality, Configuration and Budget, and searches by configuration', async () => {
    const store = usePropertyStore()
    store.reference = {
      cities: [{ id: 1, name: 'Pune', slug: 'pune', is_live: true }],
      localities: [],
      budget_ranges: [],
      configurations: [
        { value: '2.5-bhk', label: '2.5 BHK', group: 'APARTMENTS & BHK', bedrooms: 2 },
        { value: 'villa', label: 'Villa', group: 'INDEPENDENT PROPERTIES', bedrooms: 0 },
      ],
      configuration_groups: ['APARTMENTS & BHK', 'INDEPENDENT PROPERTIES', 'PLOTS & LAND'],
    }
    const router = createRouter({
      history: createMemoryHistory(),
      routes: [
        { path: '/', name: 'home', component: Stub },
        { path: '/properties', name: 'properties', component: Stub },
        { path: '/rent', name: 'rent', component: Stub },
      ],
    })
    const wrapper = mount(HeroSearch, { global: { plugins: [router] } })
    await flushPromises()

    expect(wrapper.findAll('.cell-label').map((l) => l.text())).toEqual(['City', 'Locality', 'Configuration', 'Budget'])
    expect(wrapper.text()).not.toContain('Bedrooms')

    const config = wrapper.findAll('select').find((s) => s.text().includes('Any Configuration'))
    await config.setValue('villa')
    await wrapper.find('form').trigger('submit')
    await flushPromises()
    expect(router.currentRoute.value.name).toBe('properties')
    expect(router.currentRoute.value.query.configuration).toBe('villa')
    expect(router.currentRoute.value.query.bhk).toBeUndefined()
  })
})
