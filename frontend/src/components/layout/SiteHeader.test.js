import { describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory, createRouter } from 'vue-router'
import SiteHeader from './SiteHeader.vue'

const trackEvent = vi.fn(() => Promise.resolve())
vi.mock('@/services/http', () => ({ configureAuth: vi.fn() }))
vi.mock('@/services/api', () => ({
  authApi: {},
  customerApi: {},
  publicApi: {
    settings: () => Promise.resolve({ data: { contact_phone: '98765 43210', whatsapp_number: '91234 56789' } }),
    trackEvent: (...args) => trackEvent(...args),
  },
}))

const Stub = { template: '<div />' }
const NAMES = ['home', 'properties', 'rent', 'sell', 'broker', 'projects', 'careers', 'contact',
  'login', 'register', 'customer-saved', 'client-settings', 'customer-profile']

describe('SiteHeader', () => {
  it('has a WhatsApp button that opens a chat with the central number', async () => {
    setActivePinia(createPinia())
    const router = createRouter({
      history: createMemoryHistory(),
      routes: [
        ...NAMES.map((name) => ({ path: name === 'home' ? '/' : `/${name}`, name, component: Stub })),
        { path: '/page/:slug', name: 'static-page', component: Stub },
      ],
    })
    const wrapper = mount(SiteHeader, { global: { plugins: [router] } })
    await flushPromises()

    const link = wrapper.find('a.wa-link')
    expect(link.exists()).toBe(true)
    expect(link.attributes('href')).toMatch(/^https:\/\/wa\.me\/919123456789\?text=/)
    expect(link.attributes('target')).toBe('_blank')

    await link.trigger('click')
    expect(trackEvent).toHaveBeenCalledWith(expect.objectContaining({ event_type: 'WHATSAPP_CLICK' }))
  })
})
