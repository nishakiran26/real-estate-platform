<script setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { useUiStore } from '@/stores/ui'
import { useSeo } from '@/composables/useSeo'
import { APP_NAME, CONTACT_PHONE_DISPLAY, CONTACT_PHONE_TEL } from '@/utils/site'

/**
 * "Sell Property": the starting point for owners. Posting is free for both
 * sale and rent. Every post is reviewed by the administrator before anyone
 * else can see it, and the page says so up front.
 */
const auth = useAuthStore()
const ui = useUiStore()
const router = useRouter()
const { setMeta } = useSeo()

setMeta({
  title: 'Sell or rent out your property free',
  description: `Post your flat, house or villa for sale or rent on ${APP_NAME} free. Our team checks every post before it goes live.`,
})

const busy = ref('')

async function post(purpose) {
  const target = router.resolve({ name: 'client-property-new', query: { purpose } }).fullPath

  if (!auth.isAuthenticated) {
    router.push({ name: 'register', query: { type: 'OWNER', redirect: target } })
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
  { title: 'Get enquiries', text: 'Once approved, your listing is live and interested people contact you directly.' },
]
</script>

<template>
  <div>
    <section class="hero">
      <div class="container">
        <h1>Sell or rent out your property — free</h1>
        <p>
          No listing fee and no commission to {{ APP_NAME }}. Every post is checked by our team
          before it goes live.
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
        <a :href="`tel:${CONTACT_PHONE_TEL}`"><strong>{{ CONTACT_PHONE_DISPLAY }}</strong></a>.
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
