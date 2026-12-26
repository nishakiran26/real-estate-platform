<script setup>
import { computed, reactive, ref, watch } from 'vue'
import { publicApi } from '@/services/api'
import { useAuthStore } from '@/stores/auth'
import { useUiStore } from '@/stores/ui'
import { usePropertyStore } from '@/stores/property'
import { useSubmit } from '@/composables/useAsync'
import { CONSENT_NOTICE } from '@/utils/site'
import ConfigurationSelect from '@/components/common/ConfigurationSelect.vue'

/**
 * The project enquiry form. Every enquiry goes to the NestSpace team first
 * (not straight to the builder); they follow it up.
 */
const props = defineProps({
  property: { type: Object, required: true },
  compact: { type: Boolean, default: false },
  // Pre-selects a configuration, for the "Enquire" button on a price row.
  configuration: { type: String, default: '' },
})
const emit = defineEmits(['sent'])

const auth = useAuthStore()
const ui = useUiStore()
const sent = ref(false)
// The budget options are the same as on the searches, from the server.
const properties = usePropertyStore()
const budgetBands = computed(() => properties.budgetRanges)

/** Maps a listing's unit onto the configuration list, by its label. */
function asOption(name) {
  return properties.configurationFor(String(name || '').trim())?.label || ''
}

// A signed-in buyer should not retype what the platform already knows.
const form = reactive({
  name: auth.user?.full_name || '',
  mobile: auth.user?.mobile || '',
  email: auth.user?.email || '',
  configuration: asOption(props.configuration),
  budget_band: '',
  message: `I am interested in ${props.property.name}. Please share more details.`,
  consent_contact: false,
})

watch(
  () => props.configuration,
  (value) => {
    form.configuration = asOption(value)
  },
)
// The list may arrive after the form opens; the unit asked about is then filled in.
properties.loadReference().then(() => {
  if (!form.configuration) form.configuration = asOption(props.configuration)
})

function budgetFields() {
  const band = form.budget_band === '' ? null : budgetBands.value[Number(form.budget_band)]
  return band ? { budget: band.min || 0, budget_label: band.label } : { budget: 0 }
}

const { submit, submitting, error, fieldErrors } = useSubmit(
  () =>
    publicApi.createInquiry({
      property_id: props.property.id,
      name: form.name.trim(),
      mobile: form.mobile.trim(),
      email: form.email.trim() || undefined,
      message: form.message.trim(),
      configuration: form.configuration || undefined,
      // The option as picked, for the team, plus its lower end as an amount.
      ...budgetFields(),
      source: 'WEB',
      consent_contact: form.consent_contact,
    }),
  {
    onSuccess: () => {
      sent.value = true
      ui.success('Thank you. Your enquiry has been received.')
      emit('sent')
    },
  },
)
</script>

<template>
  <div class="inquiry">
    <div v-if="sent" class="sent" role="status">
      <div class="sent-icon" aria-hidden="true">✓</div>
      <h4>Enquiry received</h4>
      <p class="small muted mb-0">
        Thank you, {{ form.name.split(' ')[0] }}. The NestSpace team has your details and will contact
        you on {{ form.mobile }}.
      </p>
    </div>

    <form v-else novalidate @submit.prevent="submit">
      <h4 v-if="!compact">Submit to Expert &amp; Consultant</h4>
      <p v-if="!compact" class="small muted">
        Our property consultant will call you with details of {{ property.name }}.
      </p>

      <div v-if="error" class="alert alert-error mb-2">{{ error }}</div>

      <label class="field">
        <span class="label">Full name <span class="req">*</span></span>
        <input
          v-model="form.name"
          class="input"
          :class="{ 'input-error': fieldErrors.name }"
          required
          autocomplete="name"
          placeholder="Your full name"
        />
        <span v-if="fieldErrors.name" class="field-error">{{ fieldErrors.name }}</span>
      </label>

      <label class="field">
        <span class="label">Mobile number <span class="req">*</span></span>
        <input
          v-model="form.mobile"
          class="input"
          :class="{ 'input-error': fieldErrors.mobile }"
          required
          type="tel"
          inputmode="tel"
          autocomplete="tel"
          placeholder="10-digit mobile number"
        />
        <span v-if="fieldErrors.mobile" class="field-error">{{ fieldErrors.mobile }}</span>
      </label>

      <label class="field">
        <span class="label">Email <span class="muted">(optional)</span></span>
        <input
          v-model="form.email"
          class="input"
          :class="{ 'input-error': fieldErrors.email }"
          type="email"
          autocomplete="email"
          placeholder="you@example.com"
        />
        <span v-if="fieldErrors.email" class="field-error">{{ fieldErrors.email }}</span>
      </label>

      <div class="form-grid">
        <label class="field">
          <span class="label">Configuration</span>
          <ConfigurationSelect v-model="form.configuration" value-field="label" :invalid="Boolean(fieldErrors.configuration)" />
          <span v-if="fieldErrors.configuration" class="field-error">{{ fieldErrors.configuration }}</span>
        </label>

        <label class="field">
          <span class="label">Budget</span>
          <select v-model="form.budget_band" class="select">
            <option value="">Select budget</option>
            <option v-for="(band, index) in budgetBands" :key="band.label" :value="String(index)">{{ band.label }}</option>
          </select>
        </label>
      </div>

      <label class="field">
        <span class="label">Message <span class="muted">(optional)</span></span>
        <textarea v-model="form.message" class="textarea" rows="3" maxlength="2000"></textarea>
      </label>

      <!-- Consent is explicit and unbundled: the enquiry is not stored without it. -->
      <label class="check">
        <input v-model="form.consent_contact" type="checkbox" required />
        <span class="tiny">
          I agree that NestSpace may contact me about this enquiry by phone, WhatsApp or email.<span class="req">*</span>
        </span>
      </label>
      <span v-if="fieldErrors.consent_contact" class="field-error">
        {{ fieldErrors.consent_contact }}
      </span>

      <button class="btn btn-primary btn-block mt-1" type="submit" :disabled="submitting">
        <span v-if="submitting" class="spinner"></span>
        {{ submitting ? 'Sending…' : 'Submit' }}
      </button>
      <p class="tiny muted mt-1 mb-0">
        {{ CONSENT_NOTICE }}
        <RouterLink :to="{ name: 'static-page', params: { slug: 'privacy-policy' } }">Privacy Policy</RouterLink>
      </p>
    </form>
  </div>
</template>

<style scoped>
.inquiry h4 { margin-bottom: 4px; }
.inquiry form > .field:first-of-type { margin-top: 14px; }

.sent { text-align: center; padding: 18px 6px; }
.sent-icon {
  width: 42px;
  height: 42px;
  margin: 0 auto 12px;
  border-radius: 50%;
  display: grid;
  place-items: center;
  background: var(--success-100);
  color: var(--success-600);
  font-size: 1.2rem;
  font-weight: 800;
}
</style>
