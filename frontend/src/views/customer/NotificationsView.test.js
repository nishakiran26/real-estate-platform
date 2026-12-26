import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory, createRouter } from 'vue-router'
import NotificationsView from './NotificationsView.vue'

const api = vi.hoisted(() => ({
  notifications: vi.fn(),
  markNotificationRead: vi.fn(() => Promise.resolve()),
  markAllNotificationsRead: vi.fn(() => Promise.resolve()),
}))
vi.mock('@/services/http', () => ({ configureAuth: vi.fn() }))
vi.mock('@/services/api', () => ({ authApi: {}, publicApi: {}, customerApi: api }))

const Stub = { template: '<div />' }

async function open() {
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/', name: 'home', component: Stub },
      { path: '/notifications', name: 'customer-notifications', component: NotificationsView },
      { path: '/visits', name: 'customer-visits', component: Stub },
    ],
  })
  router.push('/notifications')
  await router.isReady()
  const wrapper = mount(NotificationsView, { global: { plugins: [router] } })
  await flushPromises()
  return { wrapper, router }
}

describe('NotificationsView', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    vi.clearAllMocks()
    api.notifications.mockResolvedValue({
      data: [
        { id: 1, title: 'Visit confirmed', message: 'Saturday 11 am', link: '/visits', created_at: '2026-12-20T10:00:00Z' },
        { id: 2, title: 'Price drop', message: '', link: '', read_at: '2026-12-19T10:00:00Z', created_at: '2026-12-19T09:00:00Z' },
      ],
      meta: { total: 2, page: 1, per_page: 20, total_pages: 1 },
    })
  })

  it('lists notifications and opens one, marking it read', async () => {
    const { wrapper, router } = await open()
    expect(wrapper.text()).toContain('Visit confirmed')
    expect(wrapper.text()).toContain('Price drop')
    expect(wrapper.findAll('.item.unread')).toHaveLength(1)

    await wrapper.find('.item.unread').trigger('click')
    await flushPromises()
    expect(api.markNotificationRead).toHaveBeenCalledWith(1)
    expect(router.currentRoute.value.name).toBe('customer-visits')
  })

  it('marks everything read', async () => {
    const { wrapper } = await open()
    await wrapper.findAll('button').find((b) => b.text() === 'Mark all as read').trigger('click')
    await flushPromises()
    expect(api.markAllNotificationsRead).toHaveBeenCalled()
    expect(wrapper.findAll('.item.unread')).toHaveLength(0)
  })
})
