<script setup>
import { computed, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { authApi } from '@/services/api'
import { useAuthStore } from '@/stores/auth'
import { useUiStore } from '@/stores/ui'
import { useSubmit } from '@/composables/useAsync'

const auth = useAuthStore()
const ui = useUiStore()
const router = useRouter()
const route = useRoute()

// Mobile first: it is how most people register, and email is optional.
const channel = ref('mobile')
const form = reactive({ code: '' })

// Registration already sent a mobile code, so a person arriving from there
// gets the code box straight away instead of being asked to send another.
const sent = ref(route.query.sent === '1')

const hasEmail = computed(() => Boolean(auth.user?.email))
const target = computed(() =>
  channel.value === 'mobile' ? auth.user?.mobile : auth.user?.email,
)
const purpose = computed(() =>
  channel.value === 'mobile' ? 'MOBILE_VERIFY' : 'EMAIL_VERIFY',
)
const alreadyVerified = computed(() =>
  channel.value === 'mobile' ? auth.user?.mobile_verified : auth.user?.email_verified,
)

function switchTo(next) {
  channel.value = next
  sent.value = false
  form.code = ''
}

const send = useSubmit(
  () =>
    authApi.sendOtp(
      channel.value === 'mobile'
        ? { mobile: auth.user?.mobile, purpose: purpose.value }
        : { email: auth.user?.email, purpose: purpose.value },
    ),
  {
    successMessage: 'Verification code sent',
    onSuccess: () => {
      sent.value = true
    },
  },
)

const verify = useSubmit(
  () =>
    authApi.verifyOtp(
      channel.value === 'mobile'
        ? { mobile: auth.user?.mobile, code: form.code.trim(), purpose: purpose.value }
        : { email: auth.user?.email, code: form.code.trim(), purpose: purpose.value },
    ),
  {
    onSuccess: async () => {
      await auth.loadProfile()
      ui.success(channel.value === 'mobile' ? 'Mobile number verified' : 'Email verified')
      form.code = ''
      sent.value = false
      // Once the mobile number is verified the account is ready to use.
      if (channel.value === 'mobile') next()
    },
  },
)

/** Continues to where the person was going, or to their dashboard. */
function next() {
  const redirect = route.query.redirect
  router.push(typeof redirect === 'string' && redirect.startsWith('/') ? redirect : auth.homeRoute)
}
</script>

<template>
  <div class="auth-card panel">
    <h1>Verify your account</h1>
    <p class="muted small">
      Enter the 6-digit code we sent you. Verifying your number lets owners and our team reach you
      and keeps your account secure.
    </p>

    <div v-if="hasEmail" class="tabs" role="tablist">
      <button
        class="tab"
        :class="{ active: channel === 'mobile' }"
        role="tab"
        @click="switchTo('mobile')"
      >
        Mobile
        <span v-if="auth.user?.mobile_verified" class="badge badge-success">✓</span>
      </button>
      <button
        class="tab"
        :class="{ active: channel === 'email' }"
        role="tab"
        @click="switchTo('email')"
      >
        Email
        <span v-if="auth.user?.email_verified" class="badge badge-success">✓</span>
      </button>
    </div>

    <div v-if="alreadyVerified" class="alert alert-success">
      Your {{ channel === 'mobile' ? 'mobile number' : 'email' }} is verified.
    </div>

    <form v-else @submit.prevent="sent ? verify.submit() : send.submit()">
      <div v-if="send.error.value || verify.error.value" class="alert alert-error mb-2">
        {{ send.error.value || verify.error.value }}
      </div>

      <p class="small">
        <template v-if="sent">We have sent a 6-digit code to</template>
        <template v-else>We will send a 6-digit code to</template>
        <strong> {{ target }}</strong>.
      </p>

      <label v-if="sent" class="field">
        <span class="label">Verification code</span>
        <input
          v-model="form.code"
          class="input code-input"
          inputmode="numeric"
          autocomplete="one-time-code"
          maxlength="6"
          required
        />
        <span class="field-hint">The code is valid for 5 minutes.</span>
      </label>

      <button
        class="btn btn-primary btn-block"
        type="submit"
        :disabled="send.submitting.value || verify.submitting.value"
      >
        {{ sent ? 'Verify' : 'Send code' }}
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
    </form>

    <button class="btn btn-ghost btn-block mt-2" @click="next">
      {{ alreadyVerified ? 'Continue' : 'Skip for now' }}
    </button>
  </div>
</template>

<style scoped>
.auth-card h1 { font-size: 1.5rem; margin-bottom: 4px; }

.tabs {
  display: flex;
  gap: 4px;
  margin: 18px 0;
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
}
.tab.active { background: var(--white); color: var(--brand-800); box-shadow: var(--shadow-sm); }

.code-input { letter-spacing: 0.4em; text-align: center; font-size: 1.2rem; font-weight: 700; }
</style>
