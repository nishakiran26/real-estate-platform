import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory, createRouter } from 'vue-router'
import UserMenu from './UserMenu.vue'
import { useAuthStore } from '@/stores/auth'

vi.mock('@/services/http', () => ({ configureAuth: vi.fn() }))
vi.mock('@/services/api', () => ({ authApi: {}, customerApi: {} }))

const Stub = { template: '<div />' }
const NAMES = ['home', 'client-settings', 'client-dashboard', 'client-profile', 'admin-dashboard',
  'customer-profile', 'customer-dashboard', 'customer-saved']

function setup(roles) {
  setActivePinia(createPinia())
  const router = createRouter({
    history: createMemoryHistory(),
    routes: NAMES.map((name) => ({ path: name === 'home' ? '/' : `/${name}`, name, component: Stub })),
  })
  const auth = useAuthStore()
  auth.accessToken = 'token'
  auth.user = { full_name: 'Asha Patil', email: 'asha@example.com', roles: roles.map((code) => ({ code })) }
  auth.logout = vi.fn(async () => {})
  const wrapper = mount(UserMenu, { attachTo: document.body, global: { plugins: [router] } })
  return { wrapper, router, auth }
}

describe('UserMenu', () => {
  beforeEach(() => {
    document.body.innerHTML = ''
  })

  it('shows the initials and opens a menu with account details and log out', async () => {
    const { wrapper } = setup(['CLIENT'])
    expect(wrapper.find('button.avatar').text()).toBe('AP')
    expect(wrapper.find('.menu').exists()).toBe(false)

    await wrapper.find('button.avatar').trigger('click')
    const text = wrapper.find('.menu').text()
    expect(text).toContain('Asha Patil')
    expect(text).toContain('asha@example.com')
    expect(text).toContain('Account details')
    expect(text).toContain('Log out')
    expect(wrapper.find('a[href="/client-settings"]').exists()).toBe(true)
  })

  it('sends a buyer to My profile for account details', async () => {
    const { wrapper } = setup(['CUSTOMER'])
    await wrapper.find('button.avatar').trigger('click')
    expect(wrapper.find('a[href="/customer-profile"]').text()).toContain('Account details')
    // Buyers have no inquiries page.
    expect(wrapper.find('.menu').text()).not.toContain('My inquiries')
  })

  it('logs out and goes home', async () => {
    const { wrapper, router, auth } = setup(['CUSTOMER'])
    await router.push('/customer-dashboard')
    await wrapper.find('button.avatar').trigger('click')
    await wrapper.find('.logout').trigger('click')
    await flushPromises()
    expect(auth.logout).toHaveBeenCalled()
    expect(router.currentRoute.value.name).toBe('home')
  })

  it('closes when clicking elsewhere', async () => {
    const { wrapper } = setup(['ADMIN'])
    await wrapper.find('button.avatar').trigger('click')
    expect(wrapper.find('.menu').exists()).toBe(true)
    document.body.click()
    await wrapper.vm.$nextTick()
    expect(wrapper.find('.menu').exists()).toBe(false)
  })
})
