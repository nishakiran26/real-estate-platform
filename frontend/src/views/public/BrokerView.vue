<script setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import EnquiryForm from '@/components/feedback/EnquiryForm.vue'
import { useAuthStore } from '@/stores/auth'
import { useUiStore } from '@/stores/ui'
import { useSeo } from '@/composables/useSeo'
import { APP_NAME, CONTACT_PHONE_DISPLAY, CONTACT_PHONE_TEL } from '@/utils/site'

/**
 * For brokers: post properties for sale or rent free, on behalf of owners.
 * Their posts go through the same administrator review as an owner's.
 */
const auth = useAuthStore()
const ui = useUiStore()
const router = useRouter()
const { setMeta } = useSeo()

setMeta({
  title: 'For brokers — post properties free',
  description: `Brokers can post properties for sale and rent on ${APP_NAME} free and receive buyer and tenant enquiries.`,
})

const busy = ref(false)

async function start() {
  const target = router.resolve({ name: 'client-property-new' }).fullPath
  if (!auth.isAuthenticated) {
    router.push({ name: 'register', query: { type: 'AGENT', redirect: target } })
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
  { title: 'Free listings', text: 'Post as many sale and rental properties as you handle, at no cost.' },
  { title: 'Verified platform', text: 'Every post is checked by our team, so buyers trust the listings they see.' },
  { title: 'Direct enquiries', text: 'Buyers and tenants contact you directly, and you track them in one place.' },
  { title: 'Pune first', text: 'We are live in Pune. Mumbai, Bengaluru and more cities are coming soon.' },
]
</script>

<template>
  <div>
    <section class="hero">
      <div class="container">
        <h1>Brokers: post properties free</h1>
        <p>List sale and rental properties for your clients and get enquiries from serious buyers and tenants.</p>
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
        <div class="alert alert-info mt-3">
          Your posts appear on the site after our team approves them. You can see the status of each
          post under <strong>My listings</strong>.
        </div>
      </div>

      <aside class="panel form-card">
        <h3>Talk to our team</h3>
        <p class="muted small">
          Want to partner with us or list many properties? Leave your number, or call
          <a :href="`tel:${CONTACT_PHONE_TEL}`"><strong>{{ CONTACT_PHONE_DISPLAY }}</strong></a>.
        </p>
        <EnquiryForm source="BROKER" with-message submit-label="Request a call" />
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
