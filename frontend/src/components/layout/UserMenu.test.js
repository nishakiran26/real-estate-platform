import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory, createRouter } from 'vue-router'
import UserMenu from './UserMenu.vue'
import { useAuthStore } from '@/stores/auth'

vi.mock('@/services/http', () => ({ configureAuth: vi.fn() }))
vi.mock('@/services/api', () => ({ authApi: {}, customerApi: {} }))

const Stub = { template: '<div />' }
const NAMES = ['home', 'client-settings', 'client-dashboard', 'client-profile', 'client-properties',
  'client-property-new', 'client-leads', 'admin-dashboard', 'admin-account', 'admin-employees', 'admin-users',
  'admin-crm', 'customer-profile', 'customer-dashboard', 'customer-saved', 'customer-preferences']

function setup(roles, extra = {}) {
  setActivePinia(createPinia())
  const router = createRouter({
    history: createMemoryHistory(),
    routes: NAMES.map((name) => ({ path: name === 'home' ? '/' : `/${name}`, name, component: Stub })),
  })
  const auth = useAuthStore()
  auth.accessToken = 'token'
  auth.user = { full_name: 'Asha Patil', email: 'asha@example.com', roles: roles.map((code) => ({ code })), ...extra }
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

  // Each of the six account types shows its own label, its own ID and its own menu.
  const TYPES = [
    { roles: ['CUSTOMER'], type: 'CLIENT', label: 'Client Account', id: 'NS-CLI-000001', link: 'My shortlisted properties', account: '/customer-profile' },
    { roles: ['BROKER'], type: 'BROKER', label: 'Broker Account', id: 'NS-BRK-000001', link: 'Business profile', account: '/client-settings' },
    { roles: ['OWNER'], type: 'OWNER', label: 'Owner Account', id: 'NS-OWN-000001', link: 'My listings', account: '/client-settings' },
    { roles: ['BUILDER'], type: 'BUILDER', label: 'Builder Account', id: 'NS-BLD-000001', link: 'My projects', account: '/client-settings' },
    { roles: ['ADMIN'], type: 'ADMIN', label: 'Admin Account', id: 'NS-ADM-000001', link: 'Employees', account: '/admin-account' },
    { roles: ['EMPLOYEE'], type: 'EMPLOYEE', label: 'Employee Account', id: 'NS-EMP-000001', link: 'My work area', account: '/admin-account', modules: ['crm'] },
  ]
  for (const c of TYPES) {
    it(`shows a ${c.label} with its ID and menu`, async () => {
      const { wrapper } = setup(c.roles, {
        account_type: c.type, account_label: c.label, nestspace_id: c.id, modules: c.modules,
        account_types: [{ type: c.type, label: c.label, nestspace_id: c.id }],
      })
      await wrapper.find('button.avatar').trigger('click')
      expect(wrapper.find('[data-test="account-label"]').text()).toBe(c.label)
      expect(wrapper.find('[data-test="nestspace-id"]').text()).toBe(c.id)
      expect(wrapper.find('[data-test="copy-id"]').exists()).toBe(true)
      expect(wrapper.find('.menu').text()).toContain(c.link)
      expect(wrapper.find(`a[href="${c.account}"]`).text()).toContain('Account details')
    })
  }

  it('lists the other IDs of an account that holds two types', async () => {
    const { wrapper } = setup(['CUSTOMER', 'CLIENT'], {
      account_type: 'OWNER', account_label: 'Owner Account', nestspace_id: 'NS-OWN-000003',
      account_types: [
        { type: 'OWNER', label: 'Owner Account', nestspace_id: 'NS-OWN-000003' },
        { type: 'CLIENT', label: 'Client Account', nestspace_id: 'NS-CLI-000009' },
      ],
    })
    await wrapper.find('button.avatar').trigger('click')
    expect(wrapper.find('.menu').text()).toContain('NS-CLI-000009')
    // A lister who also shops keeps the shortlist.
    expect(wrapper.find('.menu').text()).toContain('My shortlisted properties')
  })

  it('copies the ID', async () => {
    const writeText = vi.fn(async () => {})
    Object.defineProperty(navigator, 'clipboard', { value: { writeText }, configurable: true })
    const { wrapper } = setup(['CUSTOMER'], { account_type: 'CLIENT', nestspace_id: 'NS-CLI-000042' })
    await wrapper.find('button.avatar').trigger('click')
    await wrapper.find('[data-test="copy-id"]').trigger('click')
    await flushPromises()
    expect(writeText).toHaveBeenCalledWith('NS-CLI-000042')
    expect(wrapper.find('[data-test="copy-id"]').text()).toContain('Copied')
    // Copying does not close the menu.
    expect(wrapper.find('.menu').exists()).toBe(true)
  })

  it('tells owner, broker and builder roles apart even without a stored account type', async () => {
    for (const [role, label] of [['OWNER', 'Owner Account'], ['BROKER', 'Broker Account'], ['BUILDER', 'Builder Account']]) {
      const { wrapper } = setup([role])
      await wrapper.find('button.avatar').trigger('click')
      expect(wrapper.find('[data-test="account-label"]').text()).toBe(label)
      expect(wrapper.find('a[href="/client-settings"]').exists()).toBe(true)
      wrapper.unmount()
    }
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
