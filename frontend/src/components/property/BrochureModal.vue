<script setup>
import { onBeforeUnmount, onMounted, reactive, ref } from 'vue'
import { publicApi } from '@/services/api'
import http from '@/services/http'
import { useAuthStore } from '@/stores/auth'
import { useSubmit } from '@/composables/useAsync'

/**
 * Brochure access: name and email, then the 6-digit code we email. No account
 * is needed. The server logs every request and download, and releases the
 * file only through the short-lived link returned after verification.
 */
const props = defineProps({
  property: { type: Object, required: true },
  documentId: { type: Number, default: 0 },
})
const emit = defineEmits(['close'])

const auth = useAuthStore()
const step = ref('details') // details | code | ready
const form = reactive({
  name: auth.user?.full_name || '',
  email: auth.user?.email || '',
  code: '',
})
const sentTo = ref('')
const link = ref(null)

const request = useSubmit(
  () =>
    publicApi.brochureCode(props.property.id, {
      name: form.name.trim(),
      email: form.email.trim(),
      document_id: props.documentId || undefined,
    }),
  {
    onSuccess: (res) => {
      sentTo.value = res.data?.sent_to || form.email.trim()
      form.code = ''
      step.value = 'code'
    },
  },
)

const verify = useSubmit(
  () => publicApi.brochureVerify(props.property.id, { email: form.email.trim(), code: form.code.trim() }),
  {
    onSuccess: (res) => {
      link.value = res.data
      step.value = 'ready'
      open()
    },
  },
)

/** The API answers with a path under /api/v1; resolve it against the API base. */
function open() {
  if (!link.value?.download_url) return
  const path = link.value.download_url.replace(/^\/api\/v1/, '')
  window.open(String(http.defaults.baseURL).replace(/\/$/, '') + path, '_blank', 'noopener')
}

function onKey(event) {
  if (event.key === 'Escape') emit('close')
}
onMounted(() => window.addEventListener('keydown', onKey))
onBeforeUnmount(() => window.removeEventListener('keydown', onKey))
</script>

<template>
  <div class="modal-backdrop" role="dialog" aria-modal="true" aria-labelledby="brochure-title" @click.self="emit('close')">
    <div class="modal">
      <div class="modal-head">
        <div>
          <h3 id="brochure-title">Download brochure</h3>
          <p class="tiny muted mb-0">{{ property.name }}</p>
        </div>
        <button class="close" aria-label="Close" @click="emit('close')">×</button>
      </div>

      <form v-if="step === 'details'" novalidate @submit.prevent="request.submit()">
        <p class="small muted">
          Enter your name and email. We will email you a 6-digit code to confirm the address. No
          account is needed.
        </p>
        <div v-if="request.error.value" class="alert alert-error mb-2">{{ request.error.value }}</div>
        <label class="field">
          <span class="label">Full name <span class="req">*</span></span>
          <input v-model="form.name" class="input" :class="{ 'input-error': request.fieldErrors.value.name }" required autocomplete="name" />
          <span v-if="request.fieldErrors.value.name" class="field-error">{{ request.fieldErrors.value.name }}</span>
        </label>
        <label class="field">
          <span class="label">Email <span class="req">*</span></span>
          <input v-model="form.email" class="input" :class="{ 'input-error': request.fieldErrors.value.email }" type="email" required autocomplete="email" />
          <span v-if="request.fieldErrors.value.email" class="field-error">{{ request.fieldErrors.value.email }}</span>
        </label>
        <button class="btn btn-primary btn-block" type="submit" :disabled="request.submitting.value">
          <span v-if="request.submitting.value" class="spinner"></span>
          {{ request.submitting.value ? 'Sending code…' : 'Send code' }}
        </button>
        <p class="tiny muted mt-1 mb-0">
          The code is only for verification; it does not sign you up for marketing.
        </p>
      </form>

      <form v-else-if="step === 'code'" novalidate @submit.prevent="verify.submit()">
        <p class="small">We have emailed a 6-digit code to <strong>{{ sentTo }}</strong>.</p>
        <div v-if="verify.error.value" class="alert alert-error mb-2">{{ verify.error.value }}</div>
        <label class="field">
          <span class="label">Verification code</span>
          <input
            v-model="form.code"
            class="input code-input"
            inputmode="numeric"
            autocomplete="one-time-code"
            maxlength="6"
            required
          />
          <span class="field-hint">Check your inbox and spam folder.</span>
        </label>
        <button class="btn btn-primary btn-block" type="submit" :disabled="verify.submitting.value || form.code.trim().length !== 6">
          <span v-if="verify.submitting.value" class="spinner"></span>
          Verify and download
        </button>
        <div class="row-between mt-1">
          <button class="btn btn-ghost btn-sm" type="button" @click="step = 'details'">Change email</button>
          <button class="btn btn-ghost btn-sm" type="button" :disabled="request.submitting.value" @click="request.submit()">
            Send a new code
          </button>
        </div>
      </form>

      <div v-else class="sent">
        <div class="sent-icon" aria-hidden="true">✓</div>
        <h4>Your brochure is ready</h4>
        <p class="small muted">If the download did not start, use the button below. The link works for 30 minutes.</p>
        <button class="btn btn-primary" @click="open">Download {{ link?.file_name || 'brochure' }}</button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.modal-backdrop {
  position: fixed;
  inset: 0;
  background: rgba(15, 23, 32, 0.5);
  display: grid;
  place-items: center;
  padding: 20px;
  z-index: 1100;
  overflow-y: auto;
}
.modal {
  background: var(--white);
  border-radius: var(--radius-lg);
  padding: 24px;
  width: min(460px, 100%);
  box-shadow: var(--shadow-lg);
}
.modal-head { display: flex; align-items: flex-start; justify-content: space-between; gap: 12px; margin-bottom: 14px; }
.modal-head h3 { margin-bottom: 2px; }
.close { border: 0; background: none; font-size: 1.5rem; line-height: 1; color: var(--ink-400); cursor: pointer; }
.close:hover { color: var(--ink-700); }
.code-input { letter-spacing: 0.4em; text-align: center; font-size: 1.2rem; font-weight: 700; }
.sent { text-align: center; padding: 10px 6px 4px; }
.sent-icon {
  width: 44px; height: 44px; margin: 0 auto 12px; border-radius: 50%;
  display: grid; place-items: center; background: var(--success-100); color: var(--success-600);
  font-size: 1.25rem; font-weight: 800;
}
</style>
