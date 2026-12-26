import { beforeEach, describe, expect, it, vi } from 'vitest'
import { defineComponent, h } from 'vue'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory, createRouter } from 'vue-router'
import { hasAccountOnDevice, rememberAccountOnDevice, usePostProperty } from './usePostProperty'
import PostPropertyStart from '@/views/client/PostPropertyStart.vue'
import { useAuthStore } from '@/stores/auth'

vi.mock('@/services/http', () => ({ configureAuth: vi.fn() }))
vi.mock('@/services/api', () => ({ authApi: {}, customerApi: {} }))

const Stub = { template: '<div />' }
function makeRouter() {
  return createRouter({
    history: createMemoryHistory(),
    routes: ['home', 'login', 'register', 'post-property', 'client-property-new'].map((name) => ({
      path: name === 'home' ? '/' : `/${name}`, name, component: name === 'post-property' ? PostPropertyStart : Stub,
    })),
  })
}

async function clickPost(router) {
  let start
  const Probe = defineComponent({
    setup() {
      start = usePostProperty().startPosting
      return () => h('div')
    },
  })
  mount(Probe, { global: { plugins: [router] } })
  start()
  await flushPromises()
  return router.currentRoute.value
}

describe('+ Post Property FREE', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    localStorage.clear()
  })

  it('sends a new visitor to Create Account, then to the form', async () => {
    const to = await clickPost(makeRouter())
    expect(to.name).toBe('register')
    expect(to.query.redirect).toBe('/post-property')
  })

  it('sends a returning visitor to Log in, then to the form', async () => {
    rememberAccountOnDevice()
    expect(hasAccountOnDevice()).toBe(true)
    const to = await clickPost(makeRouter())
    expect(to.name).toBe('login')
    expect(to.query.redirect).toBe('/post-property')
  })

  it('opens the form for an owner, broker or builder who is signed in', async () => {
    const auth = useAuthStore()
    auth.accessToken = 't'
    auth.user = { full_name: 'A', roles: [{ code: 'CLIENT' }] }
    const router = makeRouter()
    await router.push('/post-property')
    mount(PostPropertyStart, { global: { plugins: [router] } })
    await flushPromises()
    expect(router.currentRoute.value.name).toBe('client-property-new')
  })

  it('sets a buyer up for posting, free, then opens the form', async () => {
    const auth = useAuthStore()
    auth.accessToken = 't'
    auth.user = { full_name: 'B', roles: [{ code: 'CUSTOMER' }] }
    auth.becomeLister = vi.fn(async () => {})
    const router = makeRouter()
    await router.push('/post-property?purpose=RENT')
    mount(PostPropertyStart, { global: { plugins: [router] } })
    await flushPromises()
    expect(auth.becomeLister).toHaveBeenCalledWith('OWNER')
    expect(router.currentRoute.value.name).toBe('client-property-new')
    expect(router.currentRoute.value.query.purpose).toBe('RENT')
  })
})
