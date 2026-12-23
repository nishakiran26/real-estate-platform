<script setup>
import EnquiryForm from '@/components/feedback/EnquiryForm.vue'
import { useSeo } from '@/composables/useSeo'
import { useSettingsStore } from '@/stores/settings'
import { trackContact } from '@/utils/track'
import { APP_NAME } from '@/utils/site'

const settings = useSettingsStore()
settings.load()

const { setMeta } = useSeo()
setMeta({
  title: 'Contact NestSpace',
  description: `Looking to buy, rent or sell a property in Pune? Contact ${APP_NAME} or submit your requirement.`,
})
</script>

<template>
  <div class="container section layout">
    <div>
      <h1>Contact NestSpace</h1>
      <p class="muted">
        Looking to buy, rent or sell a property in Pune? Contact our team or submit your requirement
        using the enquiry form. We will review your enquiry and contact you using the details
        provided.
      </p>

      <a class="call panel" :href="`tel:${settings.phoneTel}`" @click="trackContact('CALL')">
        <span class="call-icon" aria-hidden="true">📞</span>
        <span>
          <span class="tiny muted">Call</span><br />
          <strong>{{ settings.contactPhone }}</strong>
        </span>
      </a>

      <p class="mt-2 mb-0"><strong>Service area:</strong> {{ settings.serviceArea }}</p>
      <p v-if="settings.businessEmail" class="mt-1 mb-0">
        <strong>Email:</strong> <a :href="`mailto:${settings.businessEmail}`" @click="trackContact('EMAIL')">{{ settings.businessEmail }}</a>
      </p>

      <p class="small muted mt-2">
        Owners and brokers can post properties free on the
        <RouterLink :to="{ name: 'sell' }">Sell Property</RouterLink> page.
      </p>
    </div>

    <section class="panel form-card">
      <h2>Submit your requirement</h2>
      <EnquiryForm source="CONTACT" with-purpose with-details with-message submit-label="Submit" />
    </section>
  </div>
</template>

<style scoped>
.layout { display: grid; grid-template-columns: minmax(0, 1fr) 420px; gap: 32px; align-items: start; }
.call { display: inline-flex; align-items: center; gap: 14px; padding: 16px 22px; margin-top: 8px; color: var(--ink-900); }
.call strong { font-size: 1.25rem; color: var(--accent-700); }
.call-icon { font-size: 1.6rem; }
.form-card { padding: 24px; }
.form-card h2 { margin-top: 0; font-size: 1.2rem; }
@media (max-width: 900px) {
  .layout { grid-template-columns: 1fr; }
}
</style>
