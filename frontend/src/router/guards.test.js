import { beforeEach, describe, expect, it, vi } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import { createRouter, createMemoryHistory } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { ROLES } from '@/utils/constants'
import { afterLoginTarget, consoleRedirect, dashboardRedirect } from './access'

vi.mock('@/services/api', () => ({
  authApi: { me: vi.fn(), refresh: vi.fn(), logout: vi.fn() },
}))
vi.mock('@/services/http', () => ({ configureAuth: vi.fn() }))

const blank = { template: '<div />' }

/**
 * The guard logic under test is the same one in src/router/index.js, mounted on
 * stub components so the test exercises access control rather than views.
 */
function buildRouter() {
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/', name: 'home', component: blank },
      { path: '/login', name: 'login', component: blank, meta: { guestOnly: true } },
      {
        path: '/account',
        name: 'customer-dashboard',
        component: blank,
        meta: { requiresAuth: true, roles: [ROLES.CUSTOMER, ROLES.ADMIN] },
      },
      {
        path: '/client',
        name: 'client-dashboard',
        component: blank,
        meta: { requiresAuth: true, roles: [ROLES.OWNER, ROLES.BROKER, ROLES.BUILDER, ROLES.CLIENT, ROLES.ADMIN] },
      },
      {
        path: '/admin',
        component: blank,
        meta: { requiresAuth: true, roles: [ROLES.ADMIN, ROLES.EMPLOYEE] },
        children: [
          { path: '', name: 'admin-dashboard', component: blank, meta: { module: 'dashboard' } },
          { path: 'crm', name: 'admin-crm', component: blank, meta: { module: 'crm' } },
          { path: 'users', name: 'admin-users', component: blank, meta: { module: 'users' } },
          { path: 'employees', name: 'admin-employees', component: blank, meta: { adminOnly: true } },
          { path: 'account', name: 'admin-account', component: blank },
        ],
      },
    ],
  })

  router.beforeEach(async (to) => {
    const auth = useAuthStore()
    auth.install()

    if (auth.accessToken && !auth.user) {
      await auth.loadProfile()
    }

    const requiresAuth = to.matched.some((record) => record.meta.requiresAuth)
    if (requiresAuth && !auth.isAuthenticated) {
      return { name: 'login', query: { redirect: to.fullPath } }
    }

    const allowed = to.matched.reduce(
      (acc, record) => (record.meta.roles ? record.meta.roles : acc),
      null,
    )
    if (allowed && !allowed.some((role) => auth.roles.includes(role))) {
      return auth.homeRoute
    }
    const redirect = consoleRedirect(to, auth) || dashboardRedirect(to, auth)
    if (redirect) return redirect

    if (to.meta.guestOnly && auth.isAuthenticated) {
      return auth.homeRoute
    }
    return true
  })

  return router
}

function signIn(roles, extra = {}) {
  const auth = useAuthStore()
  auth.persist(
    { access_token: 'token', refresh_token: 'refresh', expires_in: 900 },
    {
      id: 1,
      full_name: 'Test User',
      email: 'test@example.com',
      email_verified: true,
      mobile_verified: true,
      roles: roles.map((code, index) => ({ id: index + 1, code, name: code })),
      ...extra,
    },
  )
  return auth
}

describe('router guards', () => {
  let router

  beforeEach(() => {
    setActivePinia(createPinia())
    localStorage.clear()
    router = buildRouter()
  })

  it('sends an anonymous visitor to login and remembers where they were going', async () => {
    await router.push('/account')
    expect(router.currentRoute.value.name).toBe('login')
    expect(router.currentRoute.value.query.redirect).toBe('/account')
  })

  it('lets a customer into their own account area', async () => {
    signIn([ROLES.CUSTOMER])
    await router.push('/account')
    expect(router.currentRoute.value.name).toBe('customer-dashboard')
  })

  it('keeps a customer out of the admin console', async () => {
    signIn([ROLES.CUSTOMER])
    await router.push('/admin')
    expect(router.currentRoute.value.name).toBe('customer-dashboard')
  })

  it('keeps a customer out of the builder portal', async () => {
    signIn([ROLES.CUSTOMER])
    await router.push('/client')
    expect(router.currentRoute.value.name).toBe('customer-dashboard')
  })

  it('lets owners, brokers and builders into the posting area, but not the console', async () => {
    for (const role of [ROLES.OWNER, ROLES.BROKER, ROLES.BUILDER]) {
      setActivePinia(createPinia())
      localStorage.clear()
      router = buildRouter()
      signIn([role])
      await router.push('/client')
      expect(router.currentRoute.value.name).toBe('client-dashboard')
      await router.push('/admin')
      expect(router.currentRoute.value.name).toBe('client-dashboard')
    }
  })

  it('keeps a builder out of the admin console', async () => {
    signIn([ROLES.CLIENT])
    await router.push('/admin')
    expect(router.currentRoute.value.name).toBe('client-dashboard')
  })

  it('always shows an administrator the admin dashboard, never a customer or lister one', async () => {
    signIn([ROLES.ADMIN])

    await router.push('/admin')
    expect(router.currentRoute.value.name).toBe('admin-dashboard')

    await router.push('/client')
    expect(router.currentRoute.value.name).toBe('admin-dashboard')

    await router.push('/account')
    expect(router.currentRoute.value.name).toBe('admin-dashboard')
  })

  it('keeps an account that both buys and lists on both of its dashboards', async () => {
    signIn([ROLES.CUSTOMER, ROLES.OWNER])
    await router.push('/account')
    expect(router.currentRoute.value.name).toBe('customer-dashboard')
    await router.push('/client')
    expect(router.currentRoute.value.name).toBe('client-dashboard')
  })

  describe('after signing in', () => {
    // A customer whose session ran out on their dashboard leaves
    // ?redirect=/account behind; the next person to sign in must still get
    // their own dashboard.
    it('sends an administrator to the admin dashboard, not a redirect to the customer one', () => {
      const auth = signIn([ROLES.ADMIN])
      expect(afterLoginTarget('/account', auth, router)).toEqual({ name: 'admin-dashboard' })
      expect(afterLoginTarget('/client', auth, router)).toEqual({ name: 'admin-dashboard' })
      expect(afterLoginTarget('/admin/crm', auth, router)).toBe('/admin/crm')
    })

    it('sends a customer to the customer dashboard, not an admin page', () => {
      const auth = signIn([ROLES.CUSTOMER])
      expect(afterLoginTarget('/admin', auth, router)).toEqual({ name: 'customer-dashboard' })
      expect(afterLoginTarget('/client', auth, router)).toEqual({ name: 'customer-dashboard' })
      expect(afterLoginTarget('/account', auth, router)).toBe('/account')
    })

    it('sends a lister to the lister dashboard', () => {
      const auth = signIn([ROLES.BROKER])
      expect(afterLoginTarget('/account', auth, router)).toEqual({ name: 'client-dashboard' })
      expect(afterLoginTarget(undefined, auth, router)).toEqual({ name: 'client-dashboard' })
    })

    it('returns anyone to the public page they were on', () => {
      const auth = signIn([ROLES.ADMIN])
      expect(afterLoginTarget('/', auth, router)).toBe('/')
      expect(afterLoginTarget('//evil.example', auth, router)).toEqual({ name: 'admin-dashboard' })
    })
  })

  it('lets an employee into the assigned modules only', async () => {
    signIn([ROLES.EMPLOYEE], { account_type: 'EMPLOYEE', modules: ['crm'] })

    await router.push('/admin/crm')
    expect(router.currentRoute.value.name).toBe('admin-crm')

    // Not given: sent to the first module they do have.
    await router.push('/admin/users')
    expect(router.currentRoute.value.name).toBe('admin-crm')
    await router.push('/admin')
    expect(router.currentRoute.value.name).toBe('admin-crm')

    // Only administrators manage employees.
    await router.push('/admin/employees')
    expect(router.currentRoute.value.name).toBe('admin-crm')

    // Employees are not buyers or listers.
    await router.push('/client')
    expect(router.currentRoute.value.name).toBe('admin-crm')
  })

  it('gives an employee with no modules only their account details', async () => {
    signIn([ROLES.EMPLOYEE], { account_type: 'EMPLOYEE', modules: [] })
    await router.push('/admin')
    expect(router.currentRoute.value.name).toBe('admin-account')
  })

  it('lets an administrator manage employees', async () => {
    signIn([ROLES.ADMIN])
    await router.push('/admin/employees')
    expect(router.currentRoute.value.name).toBe('admin-employees')
  })

  it('redirects a signed-in user away from the login page', async () => {
    signIn([ROLES.CLIENT])
    await router.push('/login')
    expect(router.currentRoute.value.name).toBe('client-dashboard')
  })

  it('allows anonymous access to public routes', async () => {
    await router.push('/')
    expect(router.currentRoute.value.name).toBe('home')
  })
})
