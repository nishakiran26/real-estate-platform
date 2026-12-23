<script setup>
import { onMounted, reactive, ref } from 'vue'
import { adminApi } from '@/services/api'
import { useSettingsStore } from '@/stores/settings'
import { useUiStore } from '@/stores/ui'

/**
 * The central contact details every page uses. The business email and domain
 * stay empty until the business supplies them; nothing shows them until then.
 */
const settings = useSettingsStore()
const ui = useUiStore()
const form = reactive({
  contact_phone: '',
  whatsapp_number: '',
  business_email: '',
  domain: '',
  grievance_contact: '',
  service_area: '',
})
const saving = ref(false)
const error = ref('')
const fieldErrors = ref({})

function fill() {
  form.contact_phone = settings.contactPhone
  form.whatsapp_number = settings.whatsappNumber
  form.business_email = settings.businessEmail
  form.domain = settings.domain
  form.grievance_contact = settings.grievanceContact
  form.service_area = settings.serviceArea
}

async function save() {
  saving.value = true
  error.value = ''
  fieldErrors.value = {}
  try {
    const res = await adminApi.saveSettings({ ...form })
    settings.apply(res.data)
    fill()
    ui.success('Settings saved')
  } catch (err) {
    error.value = err.message
    fieldErrors.value = err.fields || {}
  } finally {
    saving.value = false
  }
}

onMounted(async () => {
  await settings.load(true)
  fill()
})
</script>

<template>
  <div class="stack">
    <section class="panel">
      <div class="panel-head"><h3>Contact details</h3></div>
      <p class="muted small">
        Shown in the header, footer, contact page and on every project's Call, WhatsApp and Email
        buttons. Enquiries always come to the NestSpace team first.
      </p>
      <div v-if="error" class="alert alert-error mb-2">{{ error }}</div>
      <form class="form-grid" @submit.prevent="save">
        <label class="field">
          <span class="label">Phone number</span>
          <input v-model="form.contact_phone" class="input" placeholder="+91 9373238195" />
          <span v-if="fieldErrors.contact_phone" class="field-error">{{ fieldErrors.contact_phone }}</span>
        </label>
        <label class="field">
          <span class="label">WhatsApp number</span>
          <input v-model="form.whatsapp_number" class="input" placeholder="Same as the phone number" />
        </label>
        <label class="field">
          <span class="label">Business email</span>
          <input v-model="form.business_email" class="input" type="email" placeholder="Not set yet" />
          <span class="field-hint">Leave empty until the official address is confirmed. Email buttons appear once it is set.</span>
          <span v-if="fieldErrors.business_email" class="field-error">{{ fieldErrors.business_email }}</span>
        </label>
        <label class="field">
          <span class="label">Website domain</span>
          <input v-model="form.domain" class="input" placeholder="Not set yet" />
          <span class="field-hint">For reference only; the server's HTTPS setup is separate.</span>
        </label>
        <label class="field">
          <span class="label">Grievance contact</span>
          <input v-model="form.grievance_contact" class="input" placeholder="Name, phone or email of the grievance officer" />
        </label>
        <label class="field">
          <span class="label">Service area</span>
          <input v-model="form.service_area" class="input" />
        </label>
        <div>
          <button class="btn btn-primary" type="submit" :disabled="saving">{{ saving ? 'Saving…' : 'Save settings' }}</button>
        </div>
      </form>
    </section>

    <section class="panel">
      <div class="panel-head"><h3>Features</h3></div>
      <ul class="small mb-0">
        <li>Email OTP: <strong>on</strong></li>
        <li>
          Mobile OTP: <strong>{{ settings.mobileOtpEnabled ? 'on' : 'off' }}</strong>
          <span class="muted"> · switched on by the server setting OTP_MOBILE_ENABLED once an SMS provider is connected</span>
        </li>
        <li>Payments: <strong>off</strong> <span class="muted"> · listing and viewing are free during launch</span></li>
        <li>NestSpace MahaRERA agent registration: <strong>{{ settings.agentReraNumber }}</strong></li>
      </ul>
    </section>

    <section class="panel">
      <div class="panel-head"><h3>Website pages</h3></div>
      <p class="small mb-0">
        About Us, Privacy Policy, Terms, RERA Disclaimer and the other legal pages are edited under
        <RouterLink :to="{ name: 'admin-content' }">Homepage content → Pages</RouterLink>. The legal
        pages should be reviewed by a Maharashtra real-estate lawyer before launch.
      </p>
    </section>
  </div>
</template>
