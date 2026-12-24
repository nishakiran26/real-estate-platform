<script setup>
import BrandLogo from '@/components/layout/BrandLogo.vue'
import { computed } from 'vue'
import { usePropertyStore } from '@/stores/property'
import { useSettingsStore } from '@/stores/settings'
import { trackContact } from '@/utils/track'
import { AGENT_RERA_TEXT, APP_NAME } from '@/utils/site'

const properties = usePropertyStore()
const settings = useSettingsStore()
settings.load()
const year = new Date().getFullYear()

const page = (slug) => ({ name: 'static-page', params: { slug } })

/** The Company column, in the order the business asked for. */
const COMPANY = [
  { label: 'About Us', to: page('about-us') },
  { label: 'Contact Us', to: { name: 'contact' } },
  { label: 'Privacy Policy', to: page('privacy-policy') },
  { label: 'RERA Disclaimer', to: page('rera-disclaimer') },
  { label: 'Terms & Conditions', to: page('terms-and-conditions') },
  { label: 'Post Your Property Free', to: { name: 'sell' } },
  { label: 'For Brokers', to: { name: 'broker' } },
  { label: 'Career', to: { name: 'careers' } },
]

/** The other legal pages. Their wording is pending legal review. */
const LEGAL = [
  { label: 'Property Listing Disclaimer', slug: 'property-listing-disclaimer' },
  { label: 'Broker T&C', slug: 'broker-terms' },
  { label: 'Owner T&C', slug: 'owner-terms' },
  { label: 'Builder / Developer Terms', slug: 'builder-terms' },
  { label: 'Refund & Cancellation', slug: 'refund-cancellation-policy' },
  { label: 'Grievance Redressal', slug: 'grievance-redressal' },
  { label: 'Cookie Policy', slug: 'cookie-policy' },
]

// Pune is live; the other cities show as upcoming.
const cities = computed(() =>
  [...properties.cities].sort((a, b) => Number(b.is_live) - Number(a.is_live)).slice(0, 6),
)
</script>

<template>
  <footer class="site-footer">
    <div class="container">
      <div class="footer-grid">
        <div>
          <div class="brand">
            <BrandLogo dark size="26px" />
          </div>
          <p class="small muted mt-1">
            Buy, rent or sell homes in Pune. Every listing is reviewed by our team before it is
            published.
          </p>
          <a class="footer-call" :href="`tel:${settings.phoneTel}`" @click="trackContact('CALL')">✆ {{ settings.contactPhone }}</a>
          <div v-if="settings.businessEmail" class="mt-1">
            <a class="footer-call" :href="`mailto:${settings.businessEmail}`" @click="trackContact('EMAIL')">✉ {{ settings.businessEmail }}</a>
          </div>
        </div>

        <nav aria-labelledby="footer-explore">
          <h4 id="footer-explore">Explore</h4>
          <RouterLink :to="{ name: 'properties' }">Buy</RouterLink>
          <RouterLink :to="{ name: 'rent' }">Rent</RouterLink>
          <RouterLink :to="{ name: 'projects' }">Projects</RouterLink>
          <RouterLink :to="{ name: 'properties', query: { status: 'READY_TO_MOVE' } }">
            Ready to move
          </RouterLink>
          <RouterLink :to="{ name: 'properties', query: { status: 'UNDER_CONSTRUCTION' } }">
            Under construction
          </RouterLink>
          <RouterLink :to="{ name: 'compare' }">Compare properties</RouterLink>
        </nav>

        <nav aria-labelledby="footer-cities">
          <h4 id="footer-cities">Popular cities</h4>
          <template v-for="city in cities" :key="city.id">
            <RouterLink v-if="city.is_live" :to="{ name: 'city', params: { citySlug: city.slug } }">
              Property in {{ city.name }}
            </RouterLink>
            <span v-else class="muted small">{{ city.name }} <span class="soon">· Upcoming soon</span></span>
          </template>
        </nav>

        <nav aria-labelledby="footer-company">
          <h4 id="footer-company">Company</h4>
          <RouterLink v-for="item in COMPANY" :key="item.label" :to="item.to">{{ item.label }}</RouterLink>
        </nav>
      </div>

      <nav class="legal-links" aria-label="Legal">
        <RouterLink v-for="item in LEGAL" :key="item.slug" :to="page(item.slug)">{{ item.label }}</RouterLink>
      </nav>

      <div class="disclaimer">
        <strong>RERA disclaimer.</strong>
        Project RERA registration details are shown wherever applicable. Please verify each
        project's registration, promoter details and approvals on the official MahaRERA website
        before making a booking or payment. Display of information on {{ APP_NAME }} does not mean
        that MahaRERA has approved or endorsed {{ APP_NAME }}, a project, a property or a transaction.
        <div class="agent">{{ AGENT_RERA_TEXT }}</div>
      </div>

      <div class="footer-base">
        <span class="tiny muted">© {{ year }} {{ APP_NAME }}. All rights reserved.</span>
        <span class="tiny muted">Service area: {{ settings.serviceArea }}</span>
      </div>
    </div>
  </footer>
</template>

<style scoped>
.site-footer {
  margin-top: 48px;
  background: var(--brand-900);
  color: var(--ink-300);
  padding: 44px 0 24px;
}

.footer-grid {
  display: grid;
  grid-template-columns: 1.6fr repeat(3, 1fr);
  gap: 32px;
}

.brand { display: flex; align-items: center; gap: 10px; color: var(--white); }
.footer-call { display: inline-block; margin-top: 10px; color: var(--accent-500); font-weight: 700; }
.brand-mark {
  width: 32px;
  height: 32px;
  display: grid;
  place-items: center;
  border-radius: 9px;
  background: var(--brand-500);
  color: var(--white);
  font-weight: 800;
  font-family: var(--font-display);
}

h4 {
  color: var(--white);
  font-size: 0.82rem;
  text-transform: uppercase;
  letter-spacing: 0.07em;
  margin-bottom: 14px;
}

nav { display: flex; flex-direction: column; gap: 9px; }
nav a { color: var(--ink-300); font-size: 0.87rem; }
nav a:hover { color: var(--white); }

.disclaimer {
  margin-top: 36px;
  padding: 16px 18px;
  border-radius: var(--radius);
  background: rgba(255, 255, 255, 0.05);
  border: 1px solid rgba(255, 255, 255, 0.08);
  font-size: 0.8rem;
  line-height: 1.6;
  color: var(--ink-300);
}
.disclaimer strong { color: var(--white); }

.footer-base {
  margin-top: 20px;
  padding-top: 16px;
  border-top: 1px solid rgba(255, 255, 255, 0.09);
  display: flex;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
}
.footer-base a { color: var(--ink-300); }
.footer-base a:hover { color: var(--white); }
.muted { color: var(--ink-400); }
.soon { font-size: 0.72rem; color: var(--ink-400); }
.legal-links { display: flex; flex-wrap: wrap; gap: 6px 16px; margin-top: 18px; flex-direction: row; }
.legal-links a { color: var(--ink-300); font-size: 0.78rem; }
.legal-links a:hover { color: var(--white); }
.agent { margin-top: 8px; color: var(--white); }

@media (max-width: 860px) {
  .footer-grid { grid-template-columns: repeat(2, 1fr); gap: 26px; }
}
@media (max-width: 520px) {
  .footer-grid { grid-template-columns: 1fr; }
}
</style>
