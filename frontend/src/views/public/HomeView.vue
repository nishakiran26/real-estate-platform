<script setup>
import { computed, onMounted, ref } from 'vue'
import { publicApi } from '@/services/api'
import { usePropertyStore } from '@/stores/property'
import { useSeo } from '@/composables/useSeo'
import HeroSearch from '@/components/property/HeroSearch.vue'
import PropertyGrid from '@/components/property/PropertyGrid.vue'
import EnquiryPopup from '@/components/feedback/EnquiryPopup.vue'
import { APP_NAME } from '@/utils/site'
import { usePostProperty } from '@/composables/usePostProperty'

const { startPosting } = usePostProperty()

// Who can post free: everyone.
const POSTERS = ['Owners', 'Customers', 'Brokers', 'Builders']

// The four things people come to do, in the order the business asked for.
// Searching opens results; listing opens the form (after sign-up or login).
const ACTIONS = [
  { key: 'buy', title: 'Find a Property on Buy', text: 'I am looking to buy a property.', to: { name: 'properties' }, icon: 'buy' },
  { key: 'rent', title: 'Find a Property on Rent', text: 'I am looking for a rental home.', to: { name: 'rent' }, icon: 'rent' },
  { key: 'let', title: 'List Your Property on Rent', text: 'I am an owner and want to rent out my property.', purpose: 'RENT', icon: 'let' },
  { key: 'sell', title: 'List Your Property on Sale', text: 'I want to sell my property.', purpose: 'BUY', icon: 'sell' },
]

const store = usePropertyStore()
const { setMeta } = useSeo()

const home = ref(null)
const loading = ref(true)
const recentlyViewed = ref([])
const enquiry = ref(null)
const projects = ref([])
const projectsLoading = ref(true)

// The location chips: popular localities of the live city (Pune), Kharadi
// first. Each opens that locality's own listing page.
const popularLocalities = computed(() => {
  const live = new Map(store.cities.filter((city) => city.is_live).map((city) => [city.id, city.slug]))
  return store.localities
    .filter((locality) => locality.is_popular && live.has(locality.city_id))
    .slice(0, 6)
    .map((locality) => ({ ...locality, citySlug: live.get(locality.city_id) }))
})

// Pune is live; every other city is shown as coming soon, plus a tile for the
// cities that are not in the list yet.
const cityTiles = computed(() => {
  const live = store.cities.filter((city) => city.is_live)
  const upcoming = store.cities.filter((city) => !city.is_live)
  return [...live, ...upcoming]
})

async function loadProjects() {
  try {
    const res = await publicApi.properties({ purpose: 'BUY', project: 'true', per_page: 6 })
    projects.value = res.data || []
  } catch {
    projects.value = []
  } finally {
    projectsLoading.value = false
  }
}

onMounted(async () => {
  setMeta({
    title: 'Buy, Rent or Sell Property in Pune',
    description: `${APP_NAME}: verified flats, villas and new projects to buy or rent in Pune. Owners and brokers post free. Mumbai and Bengaluru coming soon.`,
  })

  loadProjects()
  await store.loadReference()
  try {
    const res = await publicApi.homepage()
    home.value = res.data
  } finally {
    loading.value = false
  }

  // Works for anonymous visitors too: the API keys this on the session cookie.
  try {
    const res = await publicApi.recentlyViewed(4)
    recentlyViewed.value = res.data || []
  } catch {
    recentlyViewed.value = []
  }
})
</script>

<template>
  <div>
    <section class="hero">
      <div class="container hero-inner">
        <p class="eyebrow">Now live in Pune · Mumbai &amp; Bengaluru coming soon</p>
        <h1 class="display">Find Your Dream Home – Buy with 0% Brokerage</h1>

        <!-- Buying through NestSpace is brokerage-free; Broker and Rent may
             carry a brokerage charge, marked * and kept apart from Buy. -->
        <!-- <div class="hero-options" role="navigation" aria-label="What are you looking for?"> -->
          <!-- <RouterLink class="opt opt-buy" :to="{ name: 'properties' }">
            <span class="opt-name">Buy</span>
            <span class="opt-tag">0% Brokerage</span>
          </RouterLink> -->
          <!-- <span class="opt-divider" aria-hidden="true"></span> -->
          <!-- <div class="opt-group">
            <RouterLink class="opt" :to="{ name: 'broker' }">
              <span class="opt-name">Broker<span class="star">*</span></span>
            </RouterLink>
            <RouterLink class="opt" :to="{ name: 'rent' }">
              <span class="opt-name">Rent<span class="star">*</span></span>
            </RouterLink>
          </div> -->
        <!-- </div> -->
        <!-- <p class="footnote"><span class="star">*</span> Brokerage charges may apply.</p> -->

        <p class="lede">
          Every listing on {{ APP_NAME }} is checked by our team before it is published, and new
          projects show their RERA registration.
        </p>

        <HeroSearch class="hero-search-wrap" />

        <button class="enquire-btn" type="button" @click="enquiry?.show()">
          Can't find it? Tell us your requirement →
        </button>

        <div class="quick-links">
          <span class="tiny">Popular:</span>
          <RouterLink
            v-for="locality in popularLocalities"
            :key="locality.id"
            :to="{ name: 'locality', params: { citySlug: locality.citySlug, localitySlug: locality.slug } }"
            class="quick-chip"
            :data-test="`locality-${locality.slug}`"
          >
            {{ locality.name }}
          </RouterLink>
        </div>
      </div>
    </section>

    <!-- What would you like to do? Four equal cards, then free posting. -->
    <section class="actions-section">
      <div class="container">
        <div class="action-grid">
          <component
            :is="item.to ? 'RouterLink' : 'button'"
            v-for="item in ACTIONS"
            :key="item.key"
            :to="item.to"
            :type="item.to ? undefined : 'button'"
            class="action-card"
            :class="`action-${item.key}`"
            @click="item.purpose && startPosting(item.purpose)"
          >
            <span class="action-icon" aria-hidden="true">
              <svg v-if="item.icon === 'buy'" viewBox="0 0 24 24"><path d="M3 11.5 12 4l9 7.5" /><path d="M5 10v10h14V10" /><circle cx="12" cy="14.5" r="2.6" /><path d="m14 16.5 2.5 2.5" /></svg>
              <svg v-else-if="item.icon === 'rent'" viewBox="0 0 24 24"><path d="M3 11.5 12 4l9 7.5" /><path d="M5 10v10h14V10" /><circle cx="10" cy="15" r="2" /><path d="M12 15h5M15.5 15v2" /></svg>
              <svg v-else-if="item.icon === 'let'" viewBox="0 0 24 24"><path d="M4 21V9l8-5 8 5v12" /><path d="M9 21v-6h6v6" /><path d="M7 3v3" /><rect x="14" y="7.5" width="6" height="4" rx="0.8" /></svg>
              <svg v-else viewBox="0 0 24 24"><path d="M4 21V9l8-5 8 5v12" /><path d="M9 21v-6h6v6" /><path d="M15 3.5h5v4h-5z" /><path d="M17.5 7.5V10" /></svg>
            </span>
            <span class="action-title">{{ item.title }}</span>
            <span class="action-text">{{ item.text }}</span>
          </component>
        </div>

        <div class="post-free">
          <button type="button" class="post-free-big" @click="startPosting()">
            <span class="free-pill">100% FREE</span>
            <span>+ POST PROPERTY FREE</span>
          </button>
          <p class="post-free-note">
            For
            <template v-for="(who, i) in POSTERS" :key="who">{{ i ? (i === POSTERS.length - 1 ? ' and ' : ', ') : '' }}{{ who }}</template>.
            No registration fees. No listing charges.
          </p>
        </div>
      </div>
    </section>

    <section v-if="home?.banners?.length" class="section-tight">
      <div class="container">
        <div class="banner-strip">
          <a
            v-for="banner in home.banners"
            :key="banner.id"
            class="promo-banner"
            :href="banner.cta_link || banner.link_url || '#'"
          >
            <img :src="banner.image_url" :alt="banner.title" loading="lazy" />
            <div class="promo-body">
              <h3>{{ banner.title }}</h3>
              <p class="small">{{ banner.subtitle }}</p>
              <span v-if="banner.cta_text" class="promo-cta">{{ banner.cta_text }} →</span>
            </div>
          </a>
        </div>
      </div>
    </section>

    <section class="section">
      <div class="container">
        <div class="section-head">
          <div>
            <h2>Featured properties</h2>
            <p>Handpicked homes, checked by our team</p>
          </div>
          <RouterLink class="btn btn-outline btn-sm" :to="{ name: 'properties' }">
            View all
          </RouterLink>
        </div>
        <PropertyGrid :properties="home?.featured || []" :loading="loading" :skeleton-count="3" />
      </div>
    </section>

    <section v-if="!loading && home?.new_launches?.length" class="section band">
      <div class="container">
        <div class="section-head">
          <div>
            <h2>Newly launched</h2>
            <p>Projects that opened for booking recently</p>
          </div>
          <RouterLink
            class="btn btn-outline btn-sm"
            :to="{ name: 'properties', query: { sort: 'newest' } }"
          >
            See all new launches
          </RouterLink>
        </div>
        <PropertyGrid :properties="home.new_launches" :skeleton-count="3" />
      </div>
    </section>

    <section v-if="!loading && home?.ready_to_move?.length" class="section">
      <div class="container">
        <div class="section-head">
          <div>
            <h2>Ready to move</h2>
            <p>Homes with possession available now</p>
          </div>
          <RouterLink
            class="btn btn-outline btn-sm"
            :to="{ name: 'properties', query: { status: 'READY_TO_MOVE' } }"
          >
            View all
          </RouterLink>
        </div>
        <PropertyGrid :properties="home.ready_to_move" :skeleton-count="3" />
      </div>
    </section>

    <!-- Rentals stand apart from every sale strip above. A monthly rent shown
         next to sale prices reads as a sale price, so the heading, the wording
         and the "View all" link all say rent before a single card is seen. -->
    <section v-if="!loading && home?.rentals?.length" class="section band">
      <div class="container">
        <div class="section-head">
          <div>
            <h2>Homes to rent</h2>
            <p>Available now, with monthly rent and deposit</p>
          </div>
          <RouterLink class="btn btn-outline btn-sm" :to="{ name: 'rent' }">
            View all rentals
          </RouterLink>
        </div>
        <PropertyGrid :properties="home.rentals" :skeleton-count="3" />
      </div>
    </section>

    <section v-if="projectsLoading || projects.length" class="section">
      <div class="container">
        <div class="section-head">
          <div>
            <h2>New projects</h2>
            <p>RERA-registered developments, published by our team</p>
          </div>
          <RouterLink class="btn btn-outline btn-sm" :to="{ name: 'projects' }">
            All projects
          </RouterLink>
        </div>
        <PropertyGrid :properties="projects" :loading="projectsLoading" :skeleton-count="3" />
      </div>
    </section>

    <section v-if="store.cities.length" class="section">
      <div class="container">
        <div class="section-head">
          <div>
            <h2>Cities</h2>
            <p>Live in Pune today, with more cities on the way</p>
          </div>
        </div>
        <div class="grid grid-4">
          <template v-for="city in cityTiles" :key="city.id">
            <RouterLink
              v-if="city.is_live"
              class="city-tile card"
              :to="{ name: 'city', params: { citySlug: city.slug } }"
            >
              <span class="badge badge-success">LIVE</span>
              <strong>{{ city.name }}</strong>
              <span class="tiny muted">{{ city.state }}</span>
            </RouterLink>
            <div v-else class="city-tile card upcoming" aria-disabled="true">
              <span class="badge badge-neutral">UPCOMING SOON</span>
              <strong>{{ city.name }}</strong>
              <span class="tiny muted">{{ city.state }}</span>
            </div>
          </template>
          <div class="city-tile card upcoming" aria-disabled="true">
            <span class="badge badge-neutral">UPCOMING SOON</span>
            <strong>Other cities</strong>
            <span class="tiny muted">Across India</span>
          </div>
        </div>
      </div>
    </section>

    <section v-if="!loading && home?.upcoming?.length" class="section band">
      <div class="container">
        <div class="section-head">
          <div>
            <h2>Upcoming projects</h2>
            <p>Register early interest before launch</p>
          </div>
        </div>
        <PropertyGrid :properties="home.upcoming" :skeleton-count="3" />
      </div>
    </section>

    <section v-if="recentlyViewed.length" class="section">
      <div class="container">
        <div class="section-head">
          <div>
            <h2>Pick up where you left off</h2>
            <p>Properties you viewed recently</p>
          </div>
        </div>
        <PropertyGrid :properties="recentlyViewed" compact />
      </div>
    </section>

    <section class="section">
      <div class="container">
        <div class="trust card">
          <div>
            <h3>Every listing is checked before it goes live</h3>
            <p class="small muted mb-0">
              Posts from owners and brokers are reviewed by our team before anyone else can see
              them. New projects also show their RERA registration number, authority and
              completion date so you can check them yourself before you commit.
            </p>
          </div>
          <RouterLink
            class="btn btn-primary"
            :to="{ name: 'static-page', params: { slug: 'rera-disclaimer' } }"
          >
            Read the disclaimer
          </RouterLink>
        </div>
      </div>
    </section>

    <EnquiryPopup ref="enquiry" />
  </div>
</template>

<style scoped>
.enquire-btn {
  display: inline-block;
  margin: 0 0 20px; /* the search box above already leaves 16px */
  padding: 8px 16px;
  border: 1px solid rgba(255, 255, 255, 0.5);
  border-radius: 999px;
  background: rgba(255, 255, 255, 0.12);
  color: var(--white);
  font-weight: 600;
  font-size: 0.9rem;
  cursor: pointer;
}
.enquire-btn:hover { background: var(--accent-600); border-color: var(--accent-600); }
.post-cta {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 20px;
  flex-wrap: wrap;
  padding: 22px 24px;
  border-left: 4px solid var(--accent-600);
}
.post-cta h3 { margin: 6px 0 4px; }

/* Buy (0% brokerage) stands apart from Broker* and Rent*. */
.hero-options { display: flex; align-items: center; gap: 14px; flex-wrap: wrap; margin: 4px 0 6px; }
.opt {
  display: inline-flex; align-items: center; gap: 10px;
  padding: 10px 20px; border-radius: var(--radius-full);
  background: rgba(255, 255, 255, 0.12); border: 1px solid rgba(255, 255, 255, 0.3);
  color: var(--white); font-weight: 700; font-size: 1rem;
  transition: all var(--transition);
}
.opt:hover { background: rgba(255, 255, 255, 0.22); color: var(--white); }
.opt-buy { background: var(--white); border-color: var(--white); color: var(--brand-800); padding: 11px 22px; }
.opt-buy:hover { background: var(--brand-50); color: var(--brand-800); }
.opt-tag {
  padding: 3px 10px; border-radius: var(--radius-full);
  background: var(--success-600); color: var(--white);
  font-size: 0.78rem; font-weight: 800; letter-spacing: 0.02em;
}
.opt-divider { width: 1px; height: 30px; background: rgba(255, 255, 255, 0.35); }
.opt-group { display: flex; gap: 10px; flex-wrap: wrap; }
.star { color: #ffcf70; font-weight: 800; }
.footnote { font-size: 0.78rem; color: rgba(255, 255, 255, 0.75); margin: 0 0 14px; }

/* The four actions, under the search. */
.actions-section { padding: 20px 0 4px; }
.action-grid { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: 12px; }
/* Compact: a small icon beside the title and one line of text. */
.action-card {
  display: grid; grid-template-columns: auto 1fr; grid-template-rows: auto auto;
  column-gap: 10px; row-gap: 2px; align-items: center;
  padding: 12px 14px;
  background: var(--white); border: 1px solid var(--ink-200); border-radius: var(--radius);
  box-shadow: var(--shadow-sm); color: var(--ink-700); text-align: left; font: inherit; cursor: pointer;
  transition: transform var(--transition), box-shadow var(--transition), border-color var(--transition);
}
.action-card:hover { transform: translateY(-2px); box-shadow: var(--shadow-lg); border-color: var(--brand-500, var(--brand-600)); color: var(--ink-700); }
.action-card:focus-visible { outline: 3px solid var(--brand-600); outline-offset: 2px; }
.action-icon {
  grid-row: 1 / span 2;
  width: 38px; height: 38px; display: grid; place-items: center; border-radius: 10px;
  background: var(--brand-50); color: var(--brand-700);
}
.action-icon svg { width: 22px; height: 22px; fill: none; stroke: currentColor; stroke-width: 1.7; stroke-linecap: round; stroke-linejoin: round; }
.action-let .action-icon, .action-sell .action-icon { background: #fff1e8; color: var(--accent-600); }
.action-title { font-weight: 700; font-size: 0.9rem; color: var(--ink-900); line-height: 1.25; }
.action-text { font-size: 0.78rem; color: var(--ink-600); line-height: 1.3; }

.post-free { display: flex; flex-direction: column; align-items: center; gap: 8px; margin-top: 22px; }
.post-free-big {
  position: relative; display: inline-flex; align-items: center; gap: 12px;
  padding: 16px 34px; border: 0; border-radius: var(--radius-full);
  background: linear-gradient(135deg, #f07a2c 0%, var(--accent-600) 100%); color: var(--white);
  font: inherit; font-size: 1.12rem; font-weight: 800; letter-spacing: 0.04em; cursor: pointer;
  box-shadow: 0 10px 24px rgba(224, 98, 26, 0.35); transition: transform var(--transition), box-shadow var(--transition);
}
.post-free-big:hover { transform: translateY(-2px); box-shadow: 0 14px 30px rgba(224, 98, 26, 0.45); }
.post-free-big:focus-visible { outline: 3px solid var(--brand-700); outline-offset: 3px; }
.free-pill {
  padding: 4px 10px; border-radius: var(--radius-full); background: var(--white); color: var(--accent-600);
  font-size: 0.72rem; font-weight: 800; letter-spacing: 0.06em;
}
.post-free-note { margin: 0; font-size: 0.85rem; color: var(--ink-600); text-align: center; }

/* Free posting, open to everyone. */
.free-post {
  display: flex; align-items: center; justify-content: space-between; gap: 22px; flex-wrap: wrap;
  padding: 26px 28px; border-radius: var(--radius-lg);
  background: linear-gradient(120deg, var(--brand-800) 0%, var(--brand-600, var(--brand-700, var(--brand-800))) 100%);
  color: var(--white); box-shadow: var(--shadow-lg);
}
.free-copy h2 { color: var(--white); margin: 8px 0 6px; font-size: clamp(1.25rem, 2.6vw, 1.7rem); }
.free-badge {
  display: inline-block; padding: 4px 12px; border-radius: var(--radius-full);
  background: var(--accent-600); color: var(--white); font-size: 0.74rem; font-weight: 800; letter-spacing: 0.06em;
}
.who { display: flex; flex-wrap: wrap; gap: 8px; margin: 0; font-weight: 600; color: rgba(255, 255, 255, 0.9); }
.who .sep { color: rgba(255, 255, 255, 0.45); }
.free-action { display: flex; flex-direction: column; align-items: center; gap: 6px; }
.post-free-btn { font-size: 1.05rem; padding: 14px 28px; white-space: nowrap; }
.free-note { margin: 0; font-size: 0.82rem; color: rgba(255, 255, 255, 0.85); }
.city-tile.upcoming { opacity: 0.7; cursor: default; }
.city-tile .badge { align-self: flex-start; margin-bottom: 4px; }
.hero {
  background:
    linear-gradient(180deg, rgba(11, 34, 57, 0.9) 0%, rgba(20, 52, 86, 0.86) 100%),
    url('https://images.unsplash.com/photo-1486406146926-c627a92ad1ab?w=1800&q=80&auto=format&fit=crop')
      center / cover no-repeat;
  color: var(--white);
  padding: 62px 0 48px;
}

.hero-inner { max-width: 900px; }

.eyebrow {
  display: inline-block;
  margin-bottom: 12px;
  padding: 4px 12px;
  border-radius: var(--radius-full);
  background: rgba(255, 255, 255, 0.16);
  font-size: 0.76rem;
  font-weight: 700;
  letter-spacing: 0.05em;
  text-transform: uppercase;
}

.hero h1 { color: var(--white); margin-bottom: 12px; }

.lede {
  max-width: 620px;
  color: rgba(255, 255, 255, 0.82);
  font-size: 1rem;
  margin-bottom: 26px;
}

.hero-search-wrap { margin-bottom: 16px; }

.quick-links { display: flex; align-items: center; gap: 8px; flex-wrap: wrap; color: rgba(255, 255, 255, 0.7); }
.quick-chip {
  padding: 4px 12px;
  border-radius: var(--radius-full);
  background: rgba(255, 255, 255, 0.12);
  color: var(--white);
  font-size: 0.8rem;
  font-weight: 600;
}
.quick-chip:hover { background: rgba(255, 255, 255, 0.22); color: var(--white); }

.band { background: var(--white); border-block: 1px solid var(--ink-200); }

.banner-strip { display: grid; grid-template-columns: repeat(auto-fit, minmax(300px, 1fr)); gap: 16px; }

.promo-banner {
  position: relative;
  border-radius: var(--radius-lg);
  overflow: hidden;
  min-height: 150px;
  display: flex;
  align-items: flex-end;
  color: var(--white);
}
.promo-banner img { position: absolute; inset: 0; width: 100%; height: 100%; object-fit: cover; }
.promo-banner::after {
  content: '';
  position: absolute;
  inset: 0;
  background: linear-gradient(90deg, rgba(11, 34, 57, 0.86) 25%, rgba(11, 34, 57, 0.3) 100%);
}
.promo-body { position: relative; z-index: 1; padding: 18px 20px; }
.promo-body h3 { color: var(--white); margin-bottom: 4px; font-size: 1.05rem; }
.promo-body p { color: rgba(255, 255, 255, 0.8); margin-bottom: 6px; }
.promo-cta { font-size: 0.84rem; font-weight: 700; }

.city-tile {
  padding: 18px;
  display: flex;
  flex-direction: column;
  gap: 2px;
  transition: all var(--transition);
}
.city-tile:hover { border-color: var(--brand-500); transform: translateY(-2px); }
.city-tile strong { color: var(--ink-900); }

.trust {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 22px;
  padding: 24px;
  background: var(--brand-50);
  border-color: var(--brand-100);
  flex-wrap: wrap;
}
.trust h3 { margin-bottom: 6px; }
.trust p { max-width: 640px; }

@media (max-width: 960px) {
  .action-grid { grid-template-columns: repeat(2, minmax(0, 1fr)); }
}

@media (max-width: 420px) {
  .action-grid { grid-template-columns: 1fr; }
}

@media (max-width: 640px) {
  .action-grid { gap: 10px; }
  .action-card { padding: 10px 12px; }
  .action-icon { width: 34px; height: 34px; }

  .hero { padding: 36px 0 30px; }
  .opt-divider { display: none; }
  .hero-options { gap: 10px; }
  .opt { padding: 9px 16px; font-size: 0.95rem; }
  .free-post { padding: 22px 18px; text-align: center; justify-content: center; }
  .post-free-big { width: 100%; justify-content: center; padding: 15px 18px; font-size: 1rem; }
  .who { justify-content: center; }
  .free-action { width: 100%; }
  .post-free-btn { width: 100%; }
}
</style>
