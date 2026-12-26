<script setup>
import { hasAccountOnDevice } from '@/composables/usePostProperty'
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { useUiStore } from '@/stores/ui'
import { useSeo } from '@/composables/useSeo'
import { useSettingsStore } from '@/stores/settings'
import { trackContact } from '@/utils/track'
import { APP_NAME } from '@/utils/site'

/**
 * "Sell Property": the starting point for owners. Posting is free for both
 * sale and rent. Every post is reviewed by the administrator before anyone
 * else can see it, and the page says so up front.
 */
const auth = useAuthStore()
const ui = useUiStore()
const settings = useSettingsStore()
settings.load()
const router = useRouter()
const { setMeta } = useSeo()

setMeta({
  title: 'Post Your Property for Free',
  description: `Owners and brokers can submit Rent and Sell listings in Pune on ${APP_NAME} free. All submissions are reviewed before publication.`,
})

const busy = ref('')

async function post(purpose) {
  const target = router.resolve({ name: 'client-property-new', query: { purpose } }).fullPath

  if (!auth.isAuthenticated) {
    // A returning visitor logs in; a new one creates an account.
    router.push(hasAccountOnDevice()
      ? { name: 'login', query: { redirect: target } }
      : { name: 'register', query: { type: 'OWNER', redirect: target } })
    return
  }

  // A buyer's account can post too: it just needs a listing profile first.
  if (!auth.isClient && !auth.isAdmin) {
    busy.value = purpose
    try {
      await auth.becomeLister('OWNER')
    } catch (err) {
      ui.error(err.message || 'Could not set up your listing account')
      return
    } finally {
      busy.value = ''
    }
  }
  router.push(target)
}

const steps = [
  { title: 'Post your property', text: 'Add photos, price or rent, size and location. It takes about five minutes.' },
  { title: 'We verify it', text: 'Our team checks every post before it is published, so buyers and tenants can trust what they see.' },
  { title: 'Get enquiries', text: 'Once approved, your listing is live. Enquiries reach the NestSpace team, who follow them up with you.' },
]
</script>

<template>
  <div>
    <section class="hero">
      <div class="container">
        <h1>Post Your Property for Free</h1>
        <p>
          Are you a property owner or broker looking to sell or rent out a property in Pune? Submit
          your property details, photos, price or rent, location and contact information through
          {{ APP_NAME }}. Basic Rent and Sell listing submission is currently free for owners and
          brokers. All submissions are subject to review and approval before publication.
        </p>
      </div>
    </section>

    <section class="container section">
      <div class="grid grid-2 options">
        <article class="panel option">
          <span class="badge badge-featured">FREE</span>
          <h2>Post for sale</h2>
          <p class="muted">Flat, villa, bungalow or plot you want to sell.</p>
          <button class="btn btn-accent btn-lg" :disabled="busy !== ''" @click="post('BUY')">
            {{ busy === 'BUY' ? 'Setting up…' : 'Post for sale' }}
          </button>
        </article>

        <article class="panel option">
          <span class="badge badge-featured">FREE</span>
          <h2>Post for rent</h2>
          <p class="muted">Monthly rent, deposit, furnishing and who you prefer as tenants.</p>
          <button class="btn btn-primary btn-lg" :disabled="busy !== ''" @click="post('RENT')">
            {{ busy === 'RENT' ? 'Setting up…' : 'Post for rent' }}
          </button>
        </article>
      </div>

      <div class="alert alert-info mt-3">
        <strong>How approval works:</strong> after you submit, your listing shows as
        <em>Under review</em> in your account. It becomes visible to everyone once our team
        approves it. If something needs fixing we will tell you what.
      </div>

      <p class="mt-3">
        Please provide accurate information and ensure that you are the owner or are authorised to
        publish the property. Keep the listing updated and inform {{ APP_NAME }} when the property is
        sold, rented or no longer available. Free listing submission does not mean {{ APP_NAME }}
        guarantees a sale, rental, enquiry or transaction.
      </p>

      <h2 class="mt-3">How it works</h2>
      <ol class="grid grid-3 steps">
        <li v-for="(step, index) in steps" :key="step.title" class="panel">
          <span class="step-no">{{ index + 1 }}</span>
          <h3>{{ step.title }}</h3>
          <p class="muted small mb-0">{{ step.text }}</p>
        </li>
      </ol>

      <p class="muted mt-3">
        Are you a broker? <RouterLink :to="{ name: 'broker' }">See the broker page</RouterLink>.
        Need help posting? Call
        <a :href="`tel:${settings.phoneTel}`" @click="trackContact('CALL')"><strong>{{ settings.contactPhone }}</strong></a>.
      </p>
    </section>
  </div>
</template>

<style scoped>
.hero { background: var(--brand-900); color: var(--white); padding: 48px 0 40px; }
.hero h1 { color: var(--white); margin-bottom: 8px; }
.hero p { color: var(--brand-100); max-width: 640px; margin: 0; }
.option { padding: 28px; display: flex; flex-direction: column; align-items: flex-start; gap: 6px; }
.option h2 { margin: 6px 0 0; font-size: 1.35rem; }
.option .btn { margin-top: 10px; }
.steps { list-style: none; padding: 0; }
.steps li { padding: 20px; }
.steps h3 { margin: 8px 0 6px; font-size: 1.05rem; }
.step-no {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 30px;
  height: 30px;
  border-radius: 50%;
  background: var(--accent-100);
  color: var(--accent-700);
  font-weight: 700;
}
</style>
