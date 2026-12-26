<script setup>
import { computed, onMounted, reactive, ref } from 'vue'
import { customerApi } from '@/services/api'
import { useAuthStore } from '@/stores/auth'
import { usePropertyStore } from '@/stores/property'
import { useUiStore } from '@/stores/ui'
import { useSubmit } from '@/composables/useAsync'
import ConfigurationSelect from '@/components/common/ConfigurationSelect.vue'
import { formatPrice } from '@/utils/format'

const auth = useAuthStore()
const store = usePropertyStore()
const ui = useUiStore()

/** The blank form: what Clear preferences goes back to. */
const EMPTY_PREFS = {
  preferred_city: '',
  preferred_locality: '',
  min_budget: 0,
  max_budget: 0,
  property_type: '',
  bhk: 0,
  configuration: '',
  purpose: 'BUY',
  looking_to_buy: false,
  looking_to_rent: false,
  monthly_rent_min: 0,
  monthly_rent_max: 0,
  preferred_furnishing: '',
}

// Saved preferences are shown locked, with Change preferences to edit them;
// until something is saved the form is open with Save preferences.
const saved = ref(false)
const editing = ref(true)

/** Whether the stored preferences say anything at all. */
function hasAny(p) {
  return Boolean(
    p.preferred_city || p.preferred_locality || p.property_type || p.preferred_furnishing ||
      Number(p.min_budget) || Number(p.max_budget) || Number(p.bhk) || p.configuration ||
      Number(p.monthly_rent_min) || Number(p.monthly_rent_max) ||
      p.looking_to_buy || p.looking_to_rent,
  )
}

const prefs = reactive({
  preferred_city: '',
  preferred_locality: '',
  min_budget: 0,
  max_budget: 0,
  property_type: '',
  bhk: 0,
  configuration: '',
  purpose: 'BUY',
  looking_to_buy: false,
  looking_to_rent: false,
  monthly_rent_min: 0,
  monthly_rent_max: 0,
  preferred_furnishing: '',
})

const channels = reactive({
  email_enabled: true,
  sms_enabled: true,
  whatsapp_enabled: false,
  in_app_enabled: true,
})

const consent = reactive({
  property_updates: false,
  new_project_alerts: false,
  promotional: false,
  whatsapp: false,
  email: true,
})

/**
 * The budget steps (60 Lakh … 3 Cr), from the same bands as the searches. An
 * amount saved before the dropdowns existed is kept as an extra option, so
 * opening the page never changes it.
 */
const budgetSteps = computed(() => {
  const steps = store.budgetRanges
    .filter((range) => range.min > 0)
    .map((range) => ({ value: range.min, label: range.label.replace(/ and above$/i, '') }))
  for (const amount of [Number(prefs.min_budget), Number(prefs.max_budget)]) {
    if (amount > 0 && !steps.some((step) => step.value === amount)) {
      steps.push({ value: amount, label: formatPrice(amount).replace('₹', '') })
    }
  }
  return steps.sort((a, b) => a.value - b.value)
})
const minBudgetOptions = computed(() =>
  budgetSteps.value.filter((step) => !Number(prefs.max_budget) || step.value <= Number(prefs.max_budget)),
)
const maxBudgetOptions = computed(() =>
  budgetSteps.value.filter((step) => step.value >= (Number(prefs.min_budget) || 0)),
)

const localityOptions = computed(() => {
  const city = store.cities.find((item) => item.name === prefs.preferred_city)
  return city ? store.localities.filter((locality) => locality.city_id === city.id) : []
})

onMounted(async () => {
  await store.loadReference()
  const [p, n] = await Promise.all([
    customerApi.preferences().catch(() => null),
    customerApi.notificationPreferences().catch(() => null),
  ])
  if (p?.data) Object.assign(prefs, p.data)
  // A bedroom count saved before the configuration list shows as that BHK.
  if (!prefs.configuration && Number(prefs.bhk) > 0) {
    prefs.configuration = Number(prefs.bhk) > 6 ? '6-plus-bhk' : `${Number(prefs.bhk)}-bhk`
  }
  saved.value = hasAny(prefs)
  editing.value = !saved.value
  if (n?.data) Object.assign(channels, n.data)
  if (auth.user?.consent) Object.assign(consent, auth.user.consent)
})

function preferencePayload() {
  return {
    ...prefs,
      min_budget: Number(prefs.min_budget) || 0,
      max_budget: Number(prefs.max_budget) || 0,
      // The server sets the bedroom count from the configuration.
      bhk: 0,
      configuration: prefs.configuration || '',
      monthly_rent_min: Number(prefs.monthly_rent_min) || 0,
      monthly_rent_max: Number(prefs.monthly_rent_max) || 0,
  }
}

const savePrefs = useSubmit(() => customerApi.savePreferences(preferencePayload()), {
  successMessage: 'Search preferences saved',
  onSuccess: () => {
    saved.value = hasAny(prefs)
    editing.value = !saved.value
  },
})

/** Wipes the stored preferences after a confirmation, and opens the blank form. */
async function clearPrefs() {
  const confirmed = await ui.confirm({
    title: 'Clear your preferences?',
    message: 'Your city, budget and other choices will be removed, and dashboard recommendations will no longer follow them.',
    confirmLabel: 'Clear preferences',
    danger: true,
  })
  if (!confirmed) return
  const before = { ...prefs }
  Object.assign(prefs, EMPTY_PREFS)
  try {
    await customerApi.savePreferences(preferencePayload())
    saved.value = false
    editing.value = true
    ui.success('Your preferences have been cleared')
  } catch (err) {
    Object.assign(prefs, before)
    ui.error(err?.message || 'Could not clear your preferences. Please try again.')
  }
}

const saveChannels = useSubmit(() => customerApi.saveNotificationPreferences(channels), {
  successMessage: 'Notification channels updated',
})

const saveConsent = useSubmit(() => customerApi.updateConsent(consent), {
  successMessage: 'Communication preferences updated',
  onSuccess: () => auth.loadProfile(),
})

async function unsubscribeAll() {
  const confirmed = await ui.confirm({
    title: 'Unsubscribe from all marketing?',
    message:
      'You will stop receiving project alerts and promotional messages. Transactional messages such as OTP and inquiry updates still apply.',
    confirmLabel: 'Unsubscribe',
    danger: true,
  })
  if (!confirmed) return
  await customerApi.unsubscribe()
  Object.assign(consent, {
    property_updates: false,
    new_project_alerts: false,
    promotional: false,
    whatsapp: false,
  })
  await auth.loadProfile()
  ui.success('You have been unsubscribed from marketing communication')
}
</script>

<template>
  <div class="stack">
    <section class="panel">
      <div class="panel-head">
        <h3>What are you looking for?</h3>
      </div>
      <p class="muted small">
        These drive the recommendations on your dashboard and the alerts you receive.
      </p>

      <form @submit.prevent="savePrefs.submit()">
        <!-- Locked once saved; Change preferences opens it again. -->
        <fieldset class="prefs-fields" :disabled="!editing">
        <!-- The intent decides which catalogue the dashboard recommends from.
             Both can be on: it is one account, not two. -->
        <fieldset class="intents">
          <legend class="label">I am looking to</legend>
          <label class="check">
            <input v-model="prefs.looking_to_rent" type="checkbox" />
            <span>Rent a home</span>
          </label>
          <label class="check">
            <input v-model="prefs.looking_to_buy" type="checkbox" />
            <span>Buy a property</span>
          </label>
        </fieldset>

        <div v-if="prefs.looking_to_rent" class="form-grid">
          <label class="field">
            <span class="label">Rent from (₹ per month)</span>
            <input v-model="prefs.monthly_rent_min" class="input" type="number" min="0" />
          </label>
          <label class="field">
            <span class="label">Rent up to (₹ per month)</span>
            <input v-model="prefs.monthly_rent_max" class="input" type="number" min="0" />
          </label>
          <label class="field">
            <span class="label">Furnishing</span>
            <select v-model="prefs.preferred_furnishing" class="select">
              <option value="">No preference</option>
              <option value="UNFURNISHED">Unfurnished</option>
              <option value="SEMI_FURNISHED">Semi-furnished</option>
              <option value="FULLY_FURNISHED">Fully furnished</option>
            </select>
          </label>
        </div>

        <div class="form-grid">
          <label class="field">
            <span class="label">Preferred city</span>
            <select v-model="prefs.preferred_city" class="select">
              <option value="">No preference</option>
              <option v-for="city in store.cities" :key="city.id" :value="city.name">
                {{ city.name }}
              </option>
            </select>
          </label>

          <label class="field">
            <span class="label">Preferred locality</span>
            <select v-model="prefs.preferred_locality" class="select" :disabled="!localityOptions.length">
              <option value="">No preference</option>
              <option
                v-for="locality in localityOptions"
                :key="locality.id"
                :value="locality.name"
              >
                {{ locality.name }}
              </option>
            </select>
          </label>

          <label class="field">
            <span class="label">Low budget</span>
            <select v-model.number="prefs.min_budget" class="select">
              <option :value="0">No minimum</option>
              <option v-for="step in minBudgetOptions" :key="step.value" :value="step.value">
                {{ step.label }}
              </option>
            </select>
          </label>

          <label class="field">
            <span class="label">High budget</span>
            <select v-model.number="prefs.max_budget" class="select">
              <option :value="0">No maximum</option>
              <option v-for="step in maxBudgetOptions" :key="step.value" :value="step.value">
                {{ step.label }}
              </option>
            </select>
          </label>

          <label class="field">
            <span class="label">Property type</span>
            <select v-model="prefs.property_type" class="select">
              <option value="">Any</option>
              <option v-for="type in store.propertyTypes" :key="type.value" :value="type.value">
                {{ type.label }}
              </option>
            </select>
          </label>

          <label class="field">
            <span class="label">Configuration</span>
            <ConfigurationSelect v-model="prefs.configuration" />
          </label>

          <label class="field">
            <span class="label">Purpose</span>
            <select v-model="prefs.purpose" class="select">
              <option value="BUY">Buy to live in</option>
              <option value="INVEST">Invest</option>
              <option value="RENT">Rent</option>
            </select>
          </label>
        </div>

        </fieldset>

        <div class="row mt-2">
          <button
            v-if="editing"
            class="btn btn-primary"
            type="submit"
            :disabled="savePrefs.submitting.value"
          >
            Save preferences
          </button>
          <button v-else class="btn btn-primary" type="button" @click="editing = true">
            Change preferences
          </button>
          <button
            v-if="saved"
            class="btn btn-ghost"
            type="button"
            :disabled="savePrefs.submitting.value"
            @click="clearPrefs"
          >
            Clear preferences
          </button>
        </div>
      </form>
    </section>

    <section class="panel">
      <div class="panel-head"><h3>How we contact you</h3></div>
      <p class="muted small">
        Each consent is separate and can be withdrawn at any time. Withdrawing consent never affects
        transactional messages such as OTP codes.
      </p>

      <div class="two-col">
        <form @submit.prevent="saveConsent.submit()">
          <span class="label">Marketing consent</span>
          <label class="check">
            <input v-model="consent.property_updates" type="checkbox" />
            <span>Updates on projects I have shown interest in</span>
          </label>
          <label class="check">
            <input v-model="consent.new_project_alerts" type="checkbox" />
            <span>New project launches in my preferred locations</span>
          </label>
          <label class="check">
            <input v-model="consent.promotional" type="checkbox" />
            <span>Offers and promotional communication</span>
          </label>
          <label class="check">
            <input v-model="consent.whatsapp" type="checkbox" />
            <span>Contact me on WhatsApp</span>
          </label>
          <label class="check">
            <input v-model="consent.email" type="checkbox" />
            <span>Contact me by email</span>
          </label>

          <div class="row mt-2">
            <button class="btn btn-primary" type="submit" :disabled="saveConsent.submitting.value">
              Save consent
            </button>
            <button class="btn btn-ghost" type="button" @click="unsubscribeAll">
              Unsubscribe from all
            </button>
          </div>
        </form>

        <form @submit.prevent="saveChannels.submit()">
          <span class="label">Delivery channels</span>
          <label class="check">
            <input v-model="channels.email_enabled" type="checkbox" />
            <span>Email</span>
          </label>
          <label class="check">
            <input v-model="channels.sms_enabled" type="checkbox" />
            <span>SMS</span>
          </label>
          <label class="check">
            <input v-model="channels.whatsapp_enabled" type="checkbox" />
            <span>WhatsApp</span>
          </label>
          <label class="check">
            <input v-model="channels.in_app_enabled" type="checkbox" />
            <span>In-app notifications</span>
          </label>

          <button
            class="btn btn-primary mt-2"
            type="submit"
            :disabled="saveChannels.submitting.value"
          >
            Save channels
          </button>
        </form>
      </div>
    </section>
  </div>
</template>

<style scoped>
.intents {
  border: 1px solid var(--line-200);
  border-radius: var(--radius-md);
  padding: 12px 14px;
  margin-bottom: 16px;
  display: flex;
  flex-wrap: wrap;
  gap: 8px 20px;
  align-items: center;
}
.prefs-fields { border: 0; padding: 0; margin: 0; min-width: 0; }
.prefs-fields:disabled .input,
.prefs-fields:disabled .select { background: var(--ink-50, #f7f8fa); color: var(--ink-700); }
.intents legend {
  padding: 0 6px;
}
.two-col { display: grid; grid-template-columns: repeat(auto-fit, minmax(280px, 1fr)); gap: 26px; }
</style>
