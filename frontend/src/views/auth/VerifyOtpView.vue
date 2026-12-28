<script setup>
import { computed, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { authApi } from '@/services/api'
import { useAuthStore } from '@/stores/auth'
import { useUiStore } from '@/stores/ui'
import { useSubmit } from '@/composables/useAsync'
import { afterLoginTarget } from '@/router/access'

const auth = useAuthStore()
const ui = useUiStore()
const router = useRouter()
const route = useRoute()

/**
 * Optional email verification, offered after registration when an email was
 * given and from the dashboard banner. The account works without it.
 */
const email = computed(() =>
  (typeof route.query.email === 'string' && route.query.email) || auth.user?.email || '',
)
const form = reactive({ code: '' })
// Registration and login already sent a code; ?sent=1 opens the code box.
const sent = ref(route.query.sent === '1')
const alreadyVerified = computed(() => Boolean(auth.user?.email_verified) && auth.user?.email === email.value)

function redirectTarget() {
  const redirect = route.query.redirect
  return typeof redirect === 'string' && redirect.startsWith('/') ? redirect : null
}

function next() {
  if (auth.isAuthenticated) {
    router.push(afterLoginTarget(route.query.redirect, auth, router))
  } else {
    const query = { email: email.value }
    if (redirectTarget()) query.redirect = redirectTarget()
    router.push({ name: 'login', query })
  }
}

const send = useSubmit(() => authApi.sendOtp({ email: email.value, purpose: 'EMAIL_VERIFY' }), {
  successMessage: 'A new code is on its way to your email',
  onSuccess: () => {
    sent.value = true
    form.code = ''
  },
})

const verify = useSubmit(
  () => auth.verifyOtp({ email: email.value, code: form.code.trim(), purpose: 'EMAIL_VERIFY' }),
  {
    onSuccess: () => {
      ui.success(auth.isAuthenticated ? 'Email verified. Welcome to NestSpace!' : 'Email verified. Please log in.')
      next()
    },
  },
)
</script>

<template>
  <div class="auth-card panel">
    <h1>Verify your email</h1>

    <div v-if="!email" class="alert alert-error mt-2">
      We could not tell which email to verify. Please
      <RouterLink :to="{ name: 'login' }">log in</RouterLink> again and we will send a new code.
    </div>

    <div v-else-if="alreadyVerified" class="mt-2">
      <div class="alert alert-success">Your email {{ email }} is verified.</div>
      <button class="btn btn-primary btn-block mt-2" @click="next">Continue</button>
    </div>

    <form v-else class="mt-2" @submit.prevent="sent ? verify.submit() : send.submit()">
      <p class="muted small">
        Verifying your email lets us send you updates about your enquiries. The code is for
        verification only; it does not sign you up for marketing.
      </p>

      <div v-if="send.error.value || verify.error.value" class="alert alert-error mb-2">
        {{ verify.error.value || send.error.value }}
      </div>

      <p class="small">
        <template v-if="sent">We have sent a 6-digit code to</template>
        <template v-else>We will send a 6-digit code to</template>
        <strong> {{ email }}</strong>.
      </p>

      <label v-if="sent" class="field">
        <span class="label">Verification code</span>
        <input
          v-model="form.code"
          class="input code-input"
          inputmode="numeric"
          autocomplete="one-time-code"
          maxlength="6"
          pattern="[0-9]{6}"
          required
        />
        <span class="field-hint">Check your inbox and spam folder. The code expires in a few minutes.</span>
      </label>

      <button
        class="btn btn-primary btn-block"
        type="submit"
        :disabled="send.submitting.value || verify.submitting.value"
      >
        <span v-if="verify.submitting.value" class="spinner"></span>
        {{ sent ? 'Verify email' : 'Send code' }}
      </button>

      <button
        v-if="sent"
        class="btn btn-ghost btn-block mt-1"
        type="button"
        :disabled="send.submitting.value"
        @click="send.submit()"
      >
        Didn't get it? Send a new code
      </button>

      <button v-if="auth.isAuthenticated" class="btn btn-ghost btn-block mt-1" type="button" @click="next">
        Skip for now
      </button>
    </form>
  </div>
</template>

<style scoped>
.auth-card h1 { font-size: 1.5rem; margin-bottom: 4px; }
.code-input { letter-spacing: 0.4em; text-align: center; font-size: 1.2rem; font-weight: 700; }
</style>
