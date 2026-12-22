<script setup>
import EnquiryForm from '@/components/feedback/EnquiryForm.vue'
import { useSeo } from '@/composables/useSeo'
import { APP_NAME, CONTACT_PHONE_DISPLAY, CONTACT_PHONE_TEL } from '@/utils/site'

const { setMeta } = useSeo()
setMeta({
  title: 'Contact us',
  description: `Call ${APP_NAME} on ${CONTACT_PHONE_DISPLAY} or leave your requirement and we will call you back.`,
})
</script>

<template>
  <div class="container section layout">
    <div>
      <h1>Contact us</h1>
      <p class="muted">
        Buying, renting or selling in Pune? Call us or leave your details and our team will get back
        to you.
      </p>

      <a class="call panel" :href="`tel:${CONTACT_PHONE_TEL}`">
        <span class="call-icon" aria-hidden="true">📞</span>
        <span>
          <span class="tiny muted">Call us</span><br />
          <strong>{{ CONTACT_PHONE_DISPLAY }}</strong>
        </span>
      </a>

      <p class="small muted mt-2">
        Owners and brokers can post properties free on the
        <RouterLink :to="{ name: 'sell' }">Sell Property</RouterLink> page.
      </p>
    </div>

    <section class="panel form-card">
      <h2>Send us your requirement</h2>
      <EnquiryForm source="CONTACT" with-purpose with-message submit-label="Send" />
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
