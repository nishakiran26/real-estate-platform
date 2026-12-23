<script setup>
import { reactive, ref } from 'vue'
import { publicApi } from '@/services/api'
import { useAuthStore } from '@/stores/auth'
import { useSubmit } from '@/composables/useAsync'
import { CONFIGURATION_OPTIONS, CONSENT_NOTICE, ENQUIRY_BUDGETS, REQUIREMENT_OPTIONS } from '@/utils/site'

/**
 * The one general enquiry form, used by the homepage popup, the contact page
 * and the broker page. Each enquiry becomes a lead the administrator sees under
 * Enquiries. `source` says where it came from; `withBudget` asks for the
 * requirement and budget, which the homepage popup needs.
 */
const props = defineProps({
  source: { type: String, required: true },
  withBudget: { type: Boolean, default: false },
  withPurpose: { type: Boolean, default: false },
  withMessage: { type: Boolean, default: false },
  // The contact page also asks for a configuration, a preferred location and
  // a budget, all optional.
  withDetails: { type: Boolean, default: false },
  submitLabel: { type: String, default: 'Submit' },
})
const emit = defineEmits(['sent'])

const auth = useAuthStore()

const form = reactive({
  requirement: '',
  purpose: props.withPurpose ? 'BUY' : '',
  budget: '',
  location: '',
  name: auth.user?.full_name || '',
  mobile: auth.user?.mobile || '',
  email: auth.user?.email || '',
  message: '',
})
const done = ref(false)

const send = useSubmit(
  () =>
    publicApi.createLead({
      source: props.source,
      requirement: form.requirement || undefined,
      purpose: form.purpose || undefined,
      budget: form.budget || undefined,
      location: form.location.trim() || undefined,
      name: form.name.trim(),
      mobile: form.mobile.trim(),
      email: form.email.trim() || undefined,
      message: form.message.trim() || undefined,
    }),
  {
    onSuccess: () => {
      done.value = true
      emit('sent')
    },
  },
)

function submit() {
  if (props.withBudget && !form.requirement) {
    send.error.value = 'Please choose what you are looking for.'
    return
  }
  send.submit()
}
</script>

<template>
  <div v-if="done" class="alert alert-success" role="status">
    Thank you, {{ form.name.split(' ')[0] }}. Your enquiry has been received and the NestSpace team
    will contact you on {{ form.mobile }}.
  </div>

  <form v-else class="enquiry-form" novalidate @submit.prevent="submit">
    <div v-if="send.error.value" class="alert alert-error mb-2">{{ send.error.value }}</div>

    <div v-if="withPurpose" class="field">
      <span class="label">I am interested in</span>
      <div class="chips" role="radiogroup">
        <button
          v-for="option in [
            { value: 'BUY', label: 'Buy' },
            { value: 'RENT', label: 'Rent' },
            { value: 'SELL', label: 'Sell' },
          ]"
          :key="option.value"
          type="button"
          class="chip"
          :class="{ active: form.purpose === option.value }"
          role="radio"
          :aria-checked="form.purpose === option.value"
          @click="form.purpose = option.value"
        >
          {{ option.label }}
        </button>
      </div>
    </div>

    <div v-if="withBudget" class="field">
      <span class="label">Looking for <span class="req">*</span></span>
      <div class="chips" role="radiogroup">
        <button
          v-for="option in REQUIREMENT_OPTIONS"
          :key="option"
          type="button"
          class="chip"
          :class="{ active: form.requirement === option }"
          role="radio"
          :aria-checked="form.requirement === option"
          @click="form.requirement = option"
        >
          {{ option }}
        </button>
      </div>
    </div>

    <label class="field">
      <span class="label">Full name <span class="req">*</span></span>
      <input
        v-model="form.name"
        class="input"
        :class="{ 'input-error': send.fieldErrors.value.name }"
        required
        autocomplete="name"
      />
      <span v-if="send.fieldErrors.value.name" class="field-error">{{ send.fieldErrors.value.name }}</span>
    </label>

    <label class="field">
      <span class="label">Mobile number <span class="req">*</span></span>
      <input
        v-model="form.mobile"
        class="input"
        :class="{ 'input-error': send.fieldErrors.value.mobile }"
        type="tel"
        inputmode="tel"
        required
        autocomplete="tel"
        placeholder="10-digit mobile number"
      />
      <span v-if="send.fieldErrors.value.mobile" class="field-error">{{ send.fieldErrors.value.mobile }}</span>
    </label>

    <label v-if="withBudget" class="field">
      <span class="label">Budget <span class="req">*</span></span>
      <select
        v-model="form.budget"
        class="select"
        :class="{ 'input-error': send.fieldErrors.value.budget }"
        required
      >
        <option value="" disabled>Select your budget</option>
        <option v-for="band in ENQUIRY_BUDGETS" :key="band" :value="band">{{ band }}</option>
      </select>
      <span v-if="send.fieldErrors.value.budget" class="field-error">{{ send.fieldErrors.value.budget }}</span>
    </label>

    <template v-if="withDetails">
      <label class="field">
        <span class="label">Property configuration</span>
        <select v-model="form.requirement" class="select">
          <option value="">Any</option>
          <option v-for="option in CONFIGURATION_OPTIONS" :key="option" :value="option">{{ option }}</option>
        </select>
      </label>
      <label class="field">
        <span class="label">Preferred location</span>
        <input v-model="form.location" class="input" maxlength="200" placeholder="For example Baner, Wakad" />
      </label>
      <label class="field">
        <span class="label">Budget</span>
        <select v-model="form.budget" class="select">
          <option value="">Not decided</option>
          <option v-for="band in ENQUIRY_BUDGETS" :key="band" :value="band">{{ band }}</option>
        </select>
      </label>
    </template>

    <label class="field">
      <span class="label">Email <span class="muted">(optional)</span></span>
      <input
        v-model="form.email"
        class="input"
        :class="{ 'input-error': send.fieldErrors.value.email }"
        type="email"
        autocomplete="email"
      />
      <span v-if="send.fieldErrors.value.email" class="field-error">{{ send.fieldErrors.value.email }}</span>
    </label>

    <label v-if="withMessage" class="field">
      <span class="label">Message <span class="muted">(optional)</span></span>
      <textarea v-model="form.message" class="textarea" maxlength="2000"></textarea>
    </label>

    <button class="btn btn-accent btn-block" type="submit" :disabled="send.submitting.value">
      {{ send.submitting.value ? 'Sending…' : submitLabel }}
    </button>
    <p class="tiny muted mt-1 mb-0 consent-note">
      {{ CONSENT_NOTICE }}
      <RouterLink :to="{ name: 'static-page', params: { slug: 'privacy-policy' } }">Privacy Policy</RouterLink>
    </p>
  </form>
</template>

<style scoped>
.chips { display: flex; flex-wrap: wrap; gap: 8px; }
.chip {
  padding: 7px 14px;
  border: 1px solid var(--ink-300);
  border-radius: 999px;
  background: var(--white);
  color: var(--ink-700);
  font-size: 0.86rem;
  font-weight: 600;
  cursor: pointer;
}
.chip.active { border-color: var(--accent-600); background: var(--accent-100); color: var(--accent-700); }
</style>
