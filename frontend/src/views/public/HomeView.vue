<script setup>
import { computed, onMounted, ref } from 'vue'
import { publicApi } from '@/services/api'
import { usePropertyStore } from '@/stores/property'
import { useSeo } from '@/composables/useSeo'
import HeroSearch from '@/components/property/HeroSearch.vue'
import PropertyGrid from '@/components/property/PropertyGrid.vue'
import EnquiryPopup from '@/components/feedback/EnquiryPopup.vue'
import { APP_NAME } from '@/utils/site'

const store = usePropertyStore()
const { setMeta } = useSeo()

const home = ref(null)
const loading = ref(true)
const recentlyViewed = ref([])
const enquiry = ref(null)
const projects = ref([])
const projectsLoading = ref(true)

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
        <h1 class="display">
          Buy, rent or sell your home<br />
          with listings you can trust.
        </h1>
        <p class="lede">
          Every listing on {{ APP_NAME }} is checked by our team before it is published. New
          projects show their RERA registration, and owners and brokers post free.
        </p>

        <HeroSearch class="hero-search-wrap" />

        <button class="enquire-btn" type="button" @click="enquiry?.show()">
          Can't find it? Tell us your requirement →
        </button>

        <div class="quick-links">
          <span class="tiny">Popular:</span>
          <RouterLink
            v-for="locality in store.localities.filter((l) => l.is_popular).slice(0, 5)"
            :key="locality.id"
            :to="{ name: 'properties', query: { city: 'pune', locality: locality.slug } }"
            class="quick-chip"
          >
            {{ locality.name }}
          </RouterLink>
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

    <section class="section-tight">
      <div class="container">
        <div class="post-cta card">
          <div>
            <span class="badge badge-featured">FREE</span>
            <h3>Post your property free</h3>
            <p class="small muted mb-0">
              Owners and brokers can list flats, villas and bungalows for sale or rent at no cost.
              Our team reviews each post before it goes live.
            </p>
          </div>
          <div class="row-wrap">
            <RouterLink class="btn btn-accent" :to="{ name: 'sell' }">Sell / rent out</RouterLink>
            <RouterLink class="btn btn-outline" :to="{ name: 'broker' }">I am a broker</RouterLink>
          </div>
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

@media (max-width: 640px) {
  .hero { padding: 36px 0 30px; }
}
</style>
