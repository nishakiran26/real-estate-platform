import { beforeEach, describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import CompareTray from './CompareTray.vue'
import { useAuthStore } from '@/stores/auth'
import { usePropertyStore } from '@/stores/property'

vi.mock('@/services/http', () => ({ configureAuth: vi.fn() }))
vi.mock('@/services/api', () => ({ authApi: {}, publicApi: {}, customerApi: {} }))

const RouterLink = { props: ['to'], template: '<a class="go"><slot /></a>' }

function render() {
  return mount(CompareTray, { global: { stubs: { RouterLink, Transition: false } } })
}

describe('CompareTray', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    localStorage.clear()
  })

  it('shows the picked properties and a Compare button to a signed-in user', async () => {
    const auth = useAuthStore()
    auth.accessToken = 'token'
    auth.user = { full_name: 'Buyer', roles: [{ code: 'CUSTOMER' }] }
    const store = usePropertyStore()
    store.toggleCompare({ id: 1, name: 'Green Valley', slug: 'green-valley' })
    store.toggleCompare({ id: 2, name: 'Blue Hills', slug: 'blue-hills' })

    const wrapper = render()
    expect(wrapper.text()).toContain('Green Valley')
    expect(wrapper.text()).toContain('Blue Hills')
    expect(wrapper.find('a.go').text()).toBe('Compare 2')
  })

  it('stays hidden for a visitor who is not signed in', () => {
    usePropertyStore().toggleCompare({ id: 1, name: 'Green Valley', slug: 'green-valley' })
    expect(render().find('.compare-tray').exists()).toBe(false)
  })
})
