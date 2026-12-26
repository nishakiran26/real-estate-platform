import { defineStore } from 'pinia'
import { authApi, customerApi } from '@/services/api'
import { configureAuth } from '@/services/http'
import { ACCOUNT_LABELS, ADMIN_MODULE_HOME, LISTER_ROLES } from '@/utils/constants'
import { rememberAccountOnDevice } from '@/composables/usePostProperty'

const ACCESS_KEY = 'rera_access_token'
const REFRESH_KEY = 'rera_refresh_token'
const USER_KEY = 'rera_user'

function readUser() {
  try {
    const raw = localStorage.getItem(USER_KEY)
    return raw ? JSON.parse(raw) : null
  } catch {
    return null
  }
}

/**
 * Owns the session: tokens, the current user and the derived role flags the
 * router guards and navigation read.
 */
export const useAuthStore = defineStore('auth', {
  state: () => ({
    accessToken: localStorage.getItem(ACCESS_KEY) || '',
    refreshToken: localStorage.getItem(REFRESH_KEY) || '',
    user: readUser(),
    loading: false,
    initialised: false,
  }),

  getters: {
    isAuthenticated: (state) => Boolean(state.accessToken && state.user),
    roles: (state) => (state.user?.roles || []).map((role) => role.code),
    isAdmin() {
      return this.roles.includes('ADMIN')
    },
    isClient() {
      // Any account that posts property: owner, broker or builder.
      return this.roles.some((r) => LISTER_ROLES.includes(r))
    },
    isCustomer() {
      return this.roles.includes('CUSTOMER')
    },
    isEmployee() {
      return this.roles.includes('EMPLOYEE') && !this.roles.includes('ADMIN')
    },
    // Admin and employee accounts use the admin console.
    isTeam() {
      return this.isAdmin || this.isEmployee
    },
    // The main account type: CLIENT, BROKER, OWNER, BUILDER, ADMIN or EMPLOYEE.
    accountType(state) {
      if (state.user?.account_type) return state.user.account_type
      if (this.isAdmin) return 'ADMIN'
      if (this.roles.includes('EMPLOYEE')) return 'EMPLOYEE'
      const lister = ['BUILDER', 'BROKER', 'OWNER'].find((r) => this.roles.includes(r))
      if (lister) return lister
      if (this.isClient) return 'OWNER'
      return this.isAuthenticated ? 'CLIENT' : ''
    },
    accountLabel(state) {
      return state.user?.account_label || ACCOUNT_LABELS[this.accountType] || ''
    },
    // The permanent NestSpace ID for the main account type.
    nestspaceId: (state) => state.user?.nestspace_id || '',
    // Every type the account holds, with its own ID, main one first.
    accountTypes: (state) => state.user?.account_types || [],
    modules: (state) => state.user?.modules || [],
    // can('crm'): may this account use that admin module?
    can() {
      return (module) => this.isAdmin || (this.isEmployee && this.modules.includes(module))
    },
    clientId: (state) => state.user?.client_id || null,
    displayName: (state) => state.user?.full_name || '',
    initials: (state) =>
      (state.user?.full_name || '?')
        .split(' ')
        .filter(Boolean)
        .slice(0, 2)
        .map((part) => part[0].toUpperCase())
        .join(''),
    // The email is how an account is verified while mobile OTP is switched off.
    needsVerification: (state) =>
      Boolean(state.user) && Boolean(state.user.email) && !state.user.email_verified &&
      !(state.user.roles || []).some((r) => r.code === 'ADMIN'),
    // Where a role lands after signing in.
    homeRoute() {
      if (this.isAdmin) return { name: 'admin-dashboard' }
      if (this.isEmployee) {
        const first = ADMIN_MODULE_HOME.find(([mod]) => this.modules.includes(mod))
        return { name: first ? first[1] : 'admin-account' }
      }
      if (this.isClient) return { name: 'client-dashboard' }
      return { name: 'customer-dashboard' }
    },
  },

  actions: {
    /** Wires the axios interceptors to this store exactly once. */
    install() {
      if (this.initialised) return
      configureAuth({
        getAccessToken: () => this.accessToken,
        refresh: () => this.refreshSession(),
        onUnauthorized: () => this.clear(),
      })
      this.initialised = true
    },

    persist(tokens, user) {
      if (tokens) {
        rememberAccountOnDevice()
        this.accessToken = tokens.access_token
        this.refreshToken = tokens.refresh_token
        localStorage.setItem(ACCESS_KEY, tokens.access_token)
        localStorage.setItem(REFRESH_KEY, tokens.refresh_token)
      }
      if (user) {
        this.user = user
        localStorage.setItem(USER_KEY, JSON.stringify(user))
      }
    },

    clear() {
      this.accessToken = ''
      this.refreshToken = ''
      this.user = null
      localStorage.removeItem(ACCESS_KEY)
      localStorage.removeItem(REFRESH_KEY)
      localStorage.removeItem(USER_KEY)
    },

    /**
     * Creates the account and signs the person in. When an email was given a
     * code has been sent to it (res.verification); verifying is optional.
     */
    async register(payload) {
      this.loading = true
      try {
        const res = await authApi.register(payload)
        const session = res.data.session || (res.data.tokens ? res.data : null)
        if (session?.tokens) this.persist(session.tokens, session.user || res.data.user)
        return res.data
      } finally {
        this.loading = false
      }
    },

    /** Signs in with an email address or mobile number and a password. */
    async login(payload) {
      this.loading = true
      try {
        const res = await authApi.login(payload)
        this.persist(res.data.tokens, res.data.user)
        return res.data
      } finally {
        this.loading = false
      }
    },

    /** Checks a verification code and refreshes the profile. */
    async verifyOtp(payload) {
      const res = await authApi.verifyOtp(payload)
      const session = res.data?.session
      if (session?.tokens) this.persist(session.tokens, session.user)
      else if (this.accessToken) await this.loadProfile()
      return res.data
    },

    async loginWithOtp(payload) {
      this.loading = true
      try {
        const res = await authApi.loginWithOtp(payload)
        this.persist(res.data.tokens, res.data.user)
        return res.data
      } finally {
        this.loading = false
      }
    },

    /**
     * Exchanges the refresh token for a new pair. Returns false rather than
     * throwing so the axios interceptor can decide what to do.
     */
    async refreshSession() {
      if (!this.refreshToken) return false
      try {
        const res = await authApi.refresh(this.refreshToken)
        this.persist(res.data)
        return true
      } catch {
        this.clear()
        return false
      }
    },

    /**
     * Lets a signed-in buyer post properties too, on the same account. The new
     * role only reaches the server inside a fresh token, so the session is
     * refreshed and the profile re-read before the caller moves on.
     * profileType is OWNER or AGENT (a broker).
     */
    async becomeLister(profileType = 'OWNER') {
      if (this.isClient || this.isAdmin) return
      await customerApi.enableListingAccount({ profile_type: profileType })
      await this.refreshSession()
      await this.loadProfile()
    },

    /** Re-reads the profile so role or verification changes are picked up. */
    async loadProfile() {
      if (!this.accessToken) return null
      try {
        const res = await authApi.me()
        this.persist(null, res.data)
        return res.data
      } catch {
        return null
      }
    },

    async logout(allDevices = false) {
      try {
        if (this.accessToken) {
          await authApi.logout({ refresh_token: this.refreshToken, all_devices: allDevices })
        }
      } catch {
        // A failed revoke must not trap the user in a signed-in state.
      } finally {
        this.clear()
      }
    },
  },
})
