<script setup>
import { hasAccountOnDevice } from '@/composables/usePostProperty'
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import EnquiryForm from '@/components/feedback/EnquiryForm.vue'
import { useAuthStore } from '@/stores/auth'
import { useUiStore } from '@/stores/ui'
import { useSeo } from '@/composables/useSeo'
import { useSettingsStore } from '@/stores/settings'
import { trackContact } from '@/utils/track'
import { APP_NAME } from '@/utils/site'

/**
 * For brokers: post properties for sale or rent free, on behalf of owners.
 * Their posts go through the same administrator review as an owner's.
 */
const auth = useAuthStore()
const ui = useUiStore()
const settings = useSettingsStore()
settings.load()
const router = useRouter()
const { setMeta } = useSeo()

setMeta({
  title: 'For Brokers',
  description: `${APP_NAME} provides brokers with a platform to submit eligible property listings and receive customer enquiries.`,
})

const busy = ref(false)

async function start() {
  const target = router.resolve({ name: 'client-property-new' }).fullPath
  if (!auth.isAuthenticated) {
    // A returning visitor logs in; a new one creates an account.
    router.push(hasAccountOnDevice()
      ? { name: 'login', query: { redirect: target } }
      : { name: 'register', query: { type: 'AGENT', redirect: target } })
    return
  }
  if (!auth.isClient && !auth.isAdmin) {
    busy.value = true
    try {
      await auth.becomeLister('AGENT')
    } catch (err) {
      ui.error(err.message || 'Could not set up your broker account')
      return
    } finally {
      busy.value = false
    }
  }
  router.push(target)
}

const benefits = [
  { title: 'Free during launch', text: 'Broker registration and basic Rent/Sell listing submission are currently free during the initial launch phase.' },
  { title: 'Reviewed listings', text: 'Listings are subject to verification, admin review and approval before they are published.' },
  { title: 'Customer enquiries', text: 'Enquiries reach the NestSpace team first and are passed on to you to follow up.' },
  { title: 'Disclose your brokerage', text: 'State your brokerage on each listing. It is shown to customers exactly as you enter it.' },
]
</script>

<template>
  <div>
    <section class="hero">
      <div class="container">
        <h1>For Brokers</h1>
        <p>
          {{ APP_NAME }} provides brokers with a platform to submit eligible property listings and
          receive customer enquiries. Broker registration and basic Rent/Sell listing submission are
          currently free during the initial launch phase. Listings are subject to verification, admin
          review and approval.
        </p>
        <button class="btn btn-accent btn-lg mt-2" :disabled="busy" @click="start">
          {{ busy ? 'Setting up…' : auth.isClient ? 'Post a property' : 'Register as a broker' }}
        </button>
      </div>
    </section>

    <section class="container section layout">
      <div>
        <h2>Why list with {{ APP_NAME }}</h2>
        <div class="grid grid-2">
          <article v-for="item in benefits" :key="item.title" class="panel benefit">
            <h3>{{ item.title }}</h3>
            <p class="muted small mb-0">{{ item.text }}</p>
          </article>
        </div>
        <p class="mt-3">
          Brokers must provide accurate contact and property details, confirm that they are
          authorised to market the property, disclose their brokerage to prospective customers before
          proceeding, and comply with applicable laws and platform terms. Brokers are responsible for
          their own representations, customer arrangements and brokerage agreements.
        </p>
        <div class="alert alert-info mt-3">
          Your posts appear on the site after our team approves them. You can see the status of each
          post under <strong>My listings</strong>.
        </div>
      </div>

      <aside class="panel form-card">
        <h3>Talk to our team</h3>
        <p class="muted small">
          Want to partner with us or list many properties? Leave your number, or call
          <a :href="`tel:${settings.phoneTel}`" @click="trackContact('CALL')"><strong>{{ settings.contactPhone }}</strong></a>.
        </p>
        <EnquiryForm source="BROKER" with-message submit-label="Submit" />
      </aside>
    </section>
  </div>
</template>

<style scoped>
.hero { background: var(--brand-900); color: var(--white); padding: 48px 0 40px; }
.hero h1 { color: var(--white); margin-bottom: 8px; }
.hero p { color: var(--brand-100); max-width: 640px; margin: 0; }
.layout { display: grid; grid-template-columns: minmax(0, 1fr) 380px; gap: 28px; align-items: start; }
.benefit { padding: 18px; }
.benefit h3 { margin: 0 0 6px; font-size: 1.02rem; }
.form-card { padding: 22px; }
.form-card h3 { margin-top: 0; }
@media (max-width: 900px) {
  .layout { grid-template-columns: 1fr; }
}
</style>
