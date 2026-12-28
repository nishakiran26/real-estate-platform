<script setup>
import { reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { authApi } from '@/services/api'
import { useAuthStore } from '@/stores/auth'
import { useSettingsStore } from '@/stores/settings'
import { useUiStore } from '@/stores/ui'
import { useSubmit } from '@/composables/useAsync'
import { afterLoginTarget } from '@/router/access'

const auth = useAuthStore()
const settings = useSettingsStore()
settings.load()
const ui = useUiStore()
const router = useRouter()
const route = useRoute()

// password: email or mobile number, plus password.
// otp: a code sent to the mobile. Shown now, usable once SMS is switched on.
const mode = ref('password')
const otpSent = ref(false)
const form = reactive({
  identifier: typeof route.query.email === 'string' ? route.query.email : '',
  password: '',
  mobile: '',
  code: '',
})

/** Accepts "+91 98765 43210" as well as "9876543210". */
function cleanMobile(value) {
  let mobile = String(value || '').replace(/\D/g, '')
  if (mobile.length === 12 && mobile.startsWith('91')) mobile = mobile.slice(2)
  return mobile
}

function credentials() {
  const id = form.identifier.trim()
  return id.includes('@')
    ? { email: id, password: form.password }
    : { mobile: cleanMobile(id), password: form.password }
}

function afterLogin() {
  const redirect = route.query.redirect
  ui.success(`Welcome back, ${auth.displayName.split(' ')[0]}`)
  router.push(afterLoginTarget(redirect, auth, router))
}

const passwordLogin = useSubmit(() => auth.login(credentials()), { onSuccess: afterLogin })

const sendCode = useSubmit(
  () => authApi.sendOtp({ mobile: cleanMobile(form.mobile), purpose: 'LOGIN' }),
  {
    successMessage: 'Verification code sent',
    onSuccess: () => {
      otpSent.value = true
    },
  },
)

const otpLogin = useSubmit(
  () => auth.loginWithOtp({ mobile: cleanMobile(form.mobile), code: form.code.trim() }),
  { onSuccess: afterLogin },
)
</script>

<template>
  <div class="auth-card panel">
    <h1>Log in</h1>
    <p class="muted small">
      New here?
      <RouterLink :to="{ name: 'register', query: route.query.redirect ? { redirect: route.query.redirect } : {} }">
        Create an account
      </RouterLink>
    </p>

    <div class="tabs" role="tablist">
      <button
        class="tab"
        :class="{ active: mode === 'password' }"
        role="tab"
        :aria-selected="mode === 'password'"
        @click="mode = 'password'"
      >
        Password
      </button>
      <button
        class="tab"
        :class="{ active: mode === 'otp' }"
        role="tab"
        :aria-selected="mode === 'otp'"
        @click="mode = 'otp'"
      >
        Mobile OTP
        <span v-if="!settings.mobileOtpEnabled" class="soon">Soon</span>
      </button>
    </div>

    <form v-if="mode === 'password'" @submit.prevent="passwordLogin.submit()">
      <div v-if="passwordLogin.error.value" class="alert alert-error mb-2">{{ passwordLogin.error.value }}</div>

      <label class="field">
        <span class="label">Email or mobile number <span class="req">*</span></span>
        <input
          v-model="form.identifier"
          class="input"
          :class="{ 'input-error': passwordLogin.fieldErrors.value.email || passwordLogin.fieldErrors.value.mobile }"
          required
          autocomplete="username"
          placeholder="you@example.com or 98765 43210"
        />
        <span v-if="passwordLogin.fieldErrors.value.email || passwordLogin.fieldErrors.value.mobile" class="field-error">
          {{ passwordLogin.fieldErrors.value.email || passwordLogin.fieldErrors.value.mobile }}
        </span>
      </label>

      <label class="field">
        <span class="label">Password</span>
        <input
          v-model="form.password"
          class="input"
          type="password"
          required
          autocomplete="current-password"
          placeholder="Your password"
        />
      </label>

      <div class="row-between mb-2">
        <RouterLink class="small" :to="{ name: 'forgot-password' }">Forgot password?</RouterLink>
      </div>

      <button class="btn btn-primary btn-block" type="submit" :disabled="passwordLogin.submitting.value">
        <span v-if="passwordLogin.submitting.value" class="spinner"></span>
        {{ passwordLogin.submitting.value ? 'Signing in…' : 'Log in' }}
      </button>
    </form>

    <!-- Mobile OTP: switched on once an SMS provider is connected. -->
    <div v-else-if="!settings.mobileOtpEnabled" class="alert alert-info">
      Login with a mobile OTP is coming soon. For now, please log in with your email or mobile
      number and password.
      <button class="btn btn-primary btn-block mt-2" type="button" @click="mode = 'password'">
        Log in with password
      </button>
    </div>

    <form v-else @submit.prevent="otpSent ? otpLogin.submit() : sendCode.submit()">
      <div v-if="otpLogin.error.value || sendCode.error.value" class="alert alert-error mb-2">
        {{ otpLogin.error.value || sendCode.error.value }}
      </div>

      <label class="field">
        <span class="label">Mobile number</span>
        <input
          v-model="form.mobile"
          class="input"
          inputmode="numeric"
          required
          :disabled="otpSent"
          autocomplete="tel"
          placeholder="10-digit mobile number"
        />
      </label>

      <label v-if="otpSent" class="field">
        <span class="label">Verification code</span>
        <input
          v-model="form.code"
          class="input code-input"
          inputmode="numeric"
          autocomplete="one-time-code"
          maxlength="6"
          required
          placeholder="000000"
        />
      </label>

      <button
        class="btn btn-primary btn-block"
        type="submit"
        :disabled="otpLogin.submitting.value || sendCode.submitting.value"
      >
        {{ otpSent ? 'Verify and log in' : 'Send verification code' }}
      </button>

      <button
        v-if="otpSent"
        class="btn btn-ghost btn-block mt-1"
        type="button"
        :disabled="sendCode.submitting.value"
        @click="sendCode.submit()"
      >
        Resend code
      </button>
    </form>
  </div>
</template>

<style scoped>
.auth-card h1 { font-size: 1.6rem; margin-bottom: 4px; }

.tabs {
  display: flex;
  gap: 4px;
  margin: 20px 0 18px;
  padding: 4px;
  background: var(--ink-100);
  border-radius: var(--radius);
}
.tab {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  padding: 8px 10px;
  border: 0;
  border-radius: var(--radius-sm);
  background: none;
  font-size: 0.85rem;
  font-weight: 600;
  color: var(--ink-600);
  cursor: pointer;
  transition: all var(--transition);
}
.tab.active { background: var(--white); color: var(--brand-800); box-shadow: var(--shadow-sm); }
.soon {
  font-size: 0.68rem;
  padding: 1px 6px;
  border-radius: 999px;
  background: var(--ink-200);
  color: var(--ink-600);
}

.code-input { letter-spacing: 0.4em; text-align: center; font-size: 1.2rem; font-weight: 700; }
</style>
