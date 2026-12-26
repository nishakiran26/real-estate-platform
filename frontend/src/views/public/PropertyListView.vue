<script setup>
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { customerApi, publicApi } from '@/services/api'
import { usePropertyStore } from '@/stores/property'
import { useAuthStore } from '@/stores/auth'
import { useUiStore } from '@/stores/ui'
import { useSeo } from '@/composables/useSeo'
import { formatPrice } from '@/utils/format'
import FilterPanel from '@/components/property/FilterPanel.vue'
import PropertyGrid from '@/components/property/PropertyGrid.vue'
import PaginationBar from '@/components/common/PaginationBar.vue'

const route = useRoute()
const router = useRouter()
const store = usePropertyStore()
const auth = useAuthStore()
const ui = useUiStore()
const { setMeta } = useSeo()

const FILTER_KEYS = [
  'city', 'locality', 'property_type', 'status', 'configuration',
  'min_price', 'max_price', 'min_area', 'max_area',
  'rera_verified', 'amenities', 'builder', 'q',
  // Rental criteria. They travel in the URL like every other filter, so a rent
  // search stays shareable.
  'min_rent', 'max_rent', 'furnishing', 'tenant_preference', 'available_from',
  'pet_allowed',
]

const filters = reactive(Object.fromEntries(FILTER_KEYS.map((key) => [key, ''])))
const sort = ref('relevance')
const page = ref(1)
const mobileFiltersOpen = ref(false)

/**
 * The URL is the source of truth for a search, so a result page can be shared,
 * bookmarked and reopened with the browser back button intact.
 */
function readQuery() {
  const query = route.query
  for (const key of FILTER_KEYS) {
    filters[key] = query[key] !== undefined ? String(query[key]) : ''
  }
  // The /city/:citySlug and /city/:citySlug/:localitySlug routes carry the
  // location in the path instead of the query string.
  if (route.params.citySlug) filters.city = String(route.params.citySlug)
  if (route.params.localitySlug) filters.locality = String(route.params.localitySlug)
  // An older link searched by bedrooms (?bhk=2); it becomes that BHK.
  if (!filters.configuration && Number(query.bhk) > 0) {
    filters.configuration = Number(query.bhk) > 6 ? '6-plus-bhk' : `${Number(query.bhk)}-bhk`
  }

  sort.value = query.sort ? String(query.sort) : 'relevance'
  page.value = Number(query.page) || 1
}

// The page for a location: /city/pune/kharadi to buy, /rent/pune/kharadi to
// rent. Projects keep the location in the query string.
const LOCATION_ROUTES = {
  BUY: ['properties', 'city', 'locality'],
  RENT: ['rent', 'rent-city', 'rent-locality'],
}

function locationTarget(forPurpose = purpose.value) {
  if (isProjects.value) return { name: 'projects' }
  const [base, cityRoute, localityRoute] = LOCATION_ROUTES[forPurpose]
  if (filters.city && filters.locality) {
    return { name: localityRoute, params: { citySlug: filters.city, localitySlug: filters.locality } }
  }
  if (filters.city) return { name: cityRoute, params: { citySlug: filters.city } }
  return { name: base }
}

function writeQuery(extra = {}) {
  const location = locationTarget()
  const inPath = location.params || {}
  const query = {}
  for (const key of FILTER_KEYS) {
    // Location that lives in the path is not duplicated in the query string.
    if (key === 'city' && inPath.citySlug) continue
    if (key === 'locality' && inPath.localitySlug) continue
    if (filters[key] !== '' && filters[key] !== undefined) query[key] = filters[key]
  }
  if (sort.value && sort.value !== 'relevance') query.sort = sort.value
  const target = { ...query, ...extra }
  if (Number(target.page) === 1) delete target.page
  router.push({ ...location, query: target })
}

// The city and locality as records, for their real names ("Viman Nagar, Pune").
const cityRecord = computed(() => store.cities.find((item) => item.slug === filters.city) || null)
const localityRecord = computed(() =>
  store.localities.find(
    (item) => item.slug === filters.locality && (!cityRecord.value || item.city_id === cityRecord.value.id),
  ) || null,
)
const cityName = computed(() => cityRecord.value?.name || (filters.city ? titleCase(filters.city) : ''))
const localityName = computed(() => localityRecord.value?.name || (filters.locality ? titleCase(filters.locality) : ''))
const placeName = computed(() =>
  localityName.value ? [localityName.value, cityName.value].filter(Boolean).join(', ') : cityName.value,
)

// Buy and Rent for the same place, keeping the BHK and property type. Budgets
// differ (price against monthly rent), so they are not carried over.
function purposeTarget(forPurpose) {
  const target = locationTarget(forPurpose)
  const query = {}
  for (const key of ['configuration', 'property_type']) if (filters[key]) query[key] = filters[key]
  if (!target.params?.citySlug && filters.city) query.city = filters.city
  if (!target.params?.localitySlug && filters.locality) query.locality = filters.locality
  return { ...target, query }
}

// Filters beyond the location itself.
const extraFilters = computed(() =>
  FILTER_KEYS.some((key) => key !== 'city' && key !== 'locality' && filters[key] !== '' && filters[key] !== undefined),
)

// Other places in the same city to try when this one has nothing.
const otherLocalities = computed(() => {
  const all = store.localitiesForCity(filters.city || 'pune').filter((item) => item.slug !== filters.locality)
  const popular = all.filter((item) => item.is_popular)
  return (popular.length ? popular : all).slice(0, 6)
})

function localityLink(locality) {
  const [, , localityRoute] = LOCATION_ROUTES[purpose.value]
  return { name: localityRoute, params: { citySlug: filters.city || 'pune', localitySlug: locality.slug } }
}

// "Hinjewadi" and "Hinjawadi" are the same place: a link with the other
// spelling opens the real page instead of an empty one.
function skeleton(slug) {
  return String(slug).toLowerCase().replace(/[^a-z]/g, '').replace(/[aeiouy]/g, '')
}
function correctedLocality() {
  if (!filters.locality || localityRecord.value || !store.localities.length) return null
  const wanted = skeleton(filters.locality)
  return store.localitiesForCity(filters.city).find((item) => skeleton(item.slug) === wanted) || null
}

// Purpose comes from the route, not a control: /rent is the rent page and
// /properties is the buy page, so the URL alone says which catalogue is shown.
const purpose = computed(() => (route.meta.purpose === 'RENT' ? 'RENT' : 'BUY'))
const isRent = computed(() => purpose.value === 'RENT')

// /projects is the sale catalogue narrowed to builder projects.
const isProjects = computed(() => route.meta.project === true)

// A city that is not live yet has no listings by design, so it gets an
// explanation instead of an empty results page.
const upcomingCity = computed(() => {
  const city = store.cities.find((item) => item.slug === filters.city)
  return city && !city.is_live ? city : null
})

async function load() {
  const params = {
    ...filters,
    purpose: purpose.value,
    ...(isProjects.value ? { project: 'true' } : {}),
    sort: sort.value,
    page: page.value,
    per_page: 12,
  }
  await store.search(params)
  updateSeo()
  loadRentGuide()
}

// What a flat here actually goes for. It answers the question a renter has
// before they can judge any single listing, and it is shown only when there are
// enough listings behind it to mean something.
const rentGuide = ref(null)

async function loadRentGuide() {
  if (!isRent.value) {
    rentGuide.value = null
    return
  }
  const city = store.cities.find((item) => item.slug === filters.city)
  const locality = store.localities.find((item) => item.slug === filters.locality)
  try {
    const res = await publicApi.rentGuide({
      city_id: city?.id,
      locality_id: locality?.id,
      bhk: bedroomsOfFilter() || undefined,
    })
    // A single listing is not a market rate, so below that the guide stays off
    // rather than presenting one flat as what the area costs.
    rentGuide.value = (res.data?.listings || 0) >= 3 ? res.data : null
  } catch {
    rentGuide.value = null
  }
}

/** The bedroom count of the chosen configuration, for a BHK one; else 0. */
function bedroomsOfFilter() {
  const option = store.configurationFor(filters.configuration)
  return option && option.group === 'APARTMENTS & BHK' ? option.bedrooms : 0
}

// Saving a search is only useful once it is a search. A locality, a BHK or a
// rent ceiling is enough to be worth watching; "everything" is not, and would
// notify on every flat posted.
const canSaveSearch = computed(
  () => Boolean(filters.locality || filters.configuration || filters.max_rent || filters.min_rent),
)
const savingSearch = ref(false)

async function saveSearch() {
  if (!auth.isAuthenticated) {
    // The search is kept in the URL, so signing in returns to exactly it.
    router.push({ name: 'login', query: { redirect: route.fullPath } })
    return
  }
  savingSearch.value = true
  try {
    const city = store.cities.find((item) => item.slug === filters.city)
    const locality = store.localities.find((item) => item.slug === filters.locality)
    const res = await customerApi.saveRentalAlert({
      city_id: city?.id || 0,
      locality_id: locality?.id || 0,
      bhk: Math.min(bedroomsOfFilter(), 10),
      configuration: filters.configuration || '',
      min_rent: Number(filters.min_rent) || 0,
      max_rent: Number(filters.max_rent) || 0,
      furnishing: filters.furnishing || '',
      tenant_preference: filters.tenant_preference || '',
    })
    ui.success(res.message || 'Search saved')
  } catch (err) {
    ui.error(err.message)
  } finally {
    savingSearch.value = false
  }
}

const heading = computed(() => {
  const parts = []
  const configuration = store.configurationFor(filters.configuration)
  // A locality page: "Properties in Kharadi, Pune", "2 BHK Properties for rent in …".
  if (filters.locality) {
    if (configuration) parts.push(configuration.label)
    parts.push(
      filters.property_type
        ? labelFor(store.propertyTypes, filters.property_type)
        : isProjects.value
          ? 'New projects'
          : 'Properties',
    )
    if (isRent.value) parts.push('for rent')
    parts.push(`in ${placeName.value}`)
    return parts.join(' ')
  }
  if (configuration) parts.push(configuration.label)
  parts.push(
    filters.property_type
      ? labelFor(store.propertyTypes, filters.property_type)
      : isRent.value
        ? 'Rentals'
        : isProjects.value
          ? 'New projects'
          : 'Properties for sale',
  )
  if (isRent.value) parts.push('for Rent')
  if (filters.city) parts.push(`in ${cityName.value}`)
  return parts.join(' ')
})

function updateSeo() {
  const total = store.meta?.total || 0
  setMeta({
    title: heading.value,
    description: isRent.value
      ? `${total} ${heading.value.toLowerCase()} with monthly rent, deposit, furnishing and availability. Contact owners directly.`
      : `${total} RERA-registered ${heading.value.toLowerCase()} with verified registration details, carpet area, price and possession dates.`,
  })
}

// Renters look for homes, buyers for projects.
const resultNoun = computed(() => {
  const total = store.meta?.total || 0
  if (isRent.value) return total === 1 ? 'home' : 'homes'
  if (isProjects.value) return total === 1 ? 'project' : 'projects'
  return total === 1 ? 'property' : 'properties'
})

function labelFor(options, value) {
  return options.find((option) => option.value === value)?.label || 'Properties'
}

function titleCase(slug) {
  return String(slug)
    .split('-')
    .map((part) => part.charAt(0).toUpperCase() + part.slice(1))
    .join(' ')
}

function onApply() {
  page.value = 1
  mobileFiltersOpen.value = false
  writeQuery({ page: 1 })
}

function onReset() {
  // On a city or locality page, clearing filters keeps the place: the
  // customer came here for Kharadi and should not have to pick it again.
  const keep = route.params.citySlug ? { city: filters.city, locality: filters.locality } : {}
  for (const key of FILTER_KEYS) filters[key] = keep[key] || ''
  page.value = 1
  sort.value = 'relevance'
  // Clearing filters must not silently move a renter to the buy catalogue.
  router.push(locationTarget())
}

function changePage(next) {
  page.value = next
  writeQuery({ page: next })
  window.scrollTo({ top: 0, behavior: 'smooth' })
}

function changeSort(value) {
  sort.value = value
  page.value = 1
  writeQuery({ page: 1 })
}

function openPage() {
  readQuery()
  const fixed = correctedLocality()
  if (fixed) {
    filters.locality = fixed.slug
    router.replace({ ...locationTarget(), query: route.query })
    return
  }
  load()
}

onMounted(async () => {
  await store.loadReference()
  openPage()
})

// Reacting to the route rather than to the controls keeps back/forward working.
watch(() => route.fullPath, openPage)
</script>

<template>
  <div class="container listing">
    <nav class="crumbs tiny" aria-label="Breadcrumb">
      <RouterLink :to="{ name: 'home' }">Home</RouterLink>
      <span aria-hidden="true">/</span>
      <RouterLink :to="{ name: isRent ? 'rent' : isProjects ? 'projects' : 'properties' }">
        {{ isRent ? 'Rent' : isProjects ? 'Projects' : 'Buy' }}
      </RouterLink>
      <template v-if="filters.city">
        <span aria-hidden="true">/</span>
        <RouterLink v-if="filters.locality && !isProjects" :to="{ name: LOCATION_ROUTES[purpose][1], params: { citySlug: filters.city } }">
          {{ cityName }}
        </RouterLink>
        <span v-else>{{ cityName }}</span>
      </template>
      <template v-if="filters.locality">
        <span aria-hidden="true">/</span>
        <span>{{ localityName }}</span>
      </template>
    </nav>

    <header class="listing-head">
      <div>
        <h1 data-test="listing-heading">{{ heading }}</h1>
        <p class="muted small mb-0">
          <template v-if="store.loading">Searching…</template>
          <template v-else>
            {{ store.meta?.total || 0 }} {{ resultNoun }} found
          </template>
        </p>
      </div>

      <div class="row">
        <!-- Buy or rent in the same place, without choosing it again. -->
        <nav v-if="filters.city && !isProjects" class="purpose-switch" aria-label="Buy or rent">
          <RouterLink :to="purposeTarget('BUY')" :class="{ on: !isRent }" data-test="switch-buy">Buy</RouterLink>
          <RouterLink :to="purposeTarget('RENT')" :class="{ on: isRent }" data-test="switch-rent">Rent</RouterLink>
        </nav>
        <!-- Offered on rent only, and only once the search has been narrowed:
             saving "every flat in Pune" would notify on the whole catalogue. -->
        <button
          v-if="isRent && canSaveSearch"
          class="btn btn-outline btn-sm"
          :disabled="savingSearch"
          @click="saveSearch"
        >
          {{ savingSearch ? 'Saving…' : '🔔 Save this search' }}
        </button>
        <button class="btn btn-outline btn-sm only-mobile" @click="mobileFiltersOpen = true">
          Filters
        </button>
        <label class="sort">
          <span class="visually-hidden">Sort results</span>
          <select class="select" :value="sort" @change="changeSort($event.target.value)">
            <option v-for="option in store.sortOptions" :key="option.value" :value="option.value">
              {{ option.label }}
            </option>
          </select>
        </label>
      </div>
    </header>

    <div class="layout">
      <div class="filters-column hide-mobile">
        <FilterPanel v-model="filters" :purpose="purpose" @apply="onApply" @reset="onReset" />
      </div>

      <div class="results">
        <div v-if="store.error" class="alert alert-error mb-2">{{ store.error }}</div>

        <!-- The question a renter has before they can judge any single listing. -->
        <div v-if="rentGuide" class="rent-guide panel">
          <div>
            <span class="tiny muted">Typical rent here</span>
            <strong class="guide-value">{{ formatPrice(rentGuide.average_rent) }}</strong>
            <span class="tiny muted">per month</span>
          </div>
          <div class="guide-range tiny muted">
            {{ formatPrice(rentGuide.min_rent) }} – {{ formatPrice(rentGuide.max_rent) }}
            across {{ rentGuide.listings }} available listings
          </div>
        </div>

        <div v-if="upcomingCity" class="panel upcoming-city">
          <span class="badge badge-neutral">Upcoming soon</span>
          <h3>We are coming to {{ upcomingCity.name }} soon</h3>
          <p class="muted">
            Listings are live in Pune today. Leave your requirement and we will call you when
            {{ upcomingCity.name }} opens.
          </p>
          <div class="row">
            <RouterLink class="btn btn-primary" :to="{ name: route.name, query: { city: 'pune' } }">
              See Pune listings
            </RouterLink>
            <RouterLink class="btn btn-outline" :to="{ name: 'contact' }">Leave a requirement</RouterLink>
          </div>
        </div>

        <!-- A locality with nothing listed yet: say so plainly and offer the
             other Pune locations, rather than an empty page. -->
        <div
          v-else-if="filters.locality && !store.loading && !store.error && !store.results.length && !extraFilters"
          class="panel empty-place"
          data-test="empty-locality"
        >
          <h3>No properties currently available in this location</h3>
          <p class="muted">
            There are no {{ isRent ? 'homes for rent' : 'properties' }} listed in {{ placeName }} right now. New
            listings are checked and added regularly. Explore other {{ cityName || 'Pune' }} locations:
          </p>
          <div class="place-chips">
            <RouterLink v-for="item in otherLocalities" :key="item.id" :to="localityLink(item)" class="place-chip">
              {{ item.name }}
            </RouterLink>
          </div>
          <div class="row">
            <RouterLink class="btn btn-primary" :to="{ name: LOCATION_ROUTES[purpose][1], params: { citySlug: filters.city || 'pune' } }">
              See all {{ isRent ? 'rentals' : 'properties' }} in {{ cityName || 'Pune' }}
            </RouterLink>
            <RouterLink class="btn btn-outline" :to="purposeTarget(isRent ? 'BUY' : 'RENT')">
              {{ isRent ? 'Properties to buy' : 'Homes to rent' }} in {{ localityName }}
            </RouterLink>
          </div>
        </div>

        <PropertyGrid
          v-else
          :properties="store.results"
          :loading="store.loading"
          :skeleton-count="6"
          :empty-title="isRent ? 'No rentals match these filters' : isProjects ? 'No projects match these filters' : 'No properties match these filters'"
          :empty-message="
            isRent
              ? 'Try widening the rent range, changing the furnishing, or searching a nearby locality.'
              : 'Try widening the budget, removing an amenity, or searching a nearby locality.'
          "
        >
          <template #empty>
            <button class="btn btn-outline" @click="onReset">Clear all filters</button>
          </template>
        </PropertyGrid>

        <PaginationBar :meta="store.meta" @change="changePage" />
      </div>
    </div>

    <Transition name="sheet">
      <div v-if="mobileFiltersOpen" class="sheet-backdrop" @click.self="mobileFiltersOpen = false">
        <div class="sheet">
          <div class="sheet-head">
            <strong>Filters</strong>
            <button class="btn btn-ghost btn-sm" @click="mobileFiltersOpen = false">Close</button>
          </div>
          <FilterPanel v-model="filters" :purpose="purpose" @apply="onApply" @reset="onReset" />
        </div>
      </div>
    </Transition>
  </div>
</template>

<style scoped>
.listing { padding: 22px 0 40px; }

.purpose-switch {
  display: inline-flex;
  border: 1px solid var(--ink-200);
  border-radius: 999px;
  padding: 3px;
  background: var(--white);
}
.purpose-switch a {
  padding: 5px 16px;
  border-radius: 999px;
  font-size: 0.86rem;
  font-weight: 600;
  color: var(--ink-600);
  text-decoration: none;
}
.purpose-switch a.on { background: var(--brand-700, var(--brand-800)); color: var(--white); }

.empty-place { text-align: center; padding: 32px 20px; display: flex; flex-direction: column; align-items: center; gap: 12px; }
.empty-place h3 { margin: 0; }
.empty-place p { max-width: 520px; margin: 0; }
.empty-place .row { justify-content: center; flex-wrap: wrap; }
.place-chips { display: flex; flex-wrap: wrap; gap: 8px; justify-content: center; }
.place-chip {
  border: 1px solid var(--ink-200);
  border-radius: 999px;
  padding: 6px 14px;
  font-size: 0.86rem;
  color: var(--brand-800);
  background: var(--brand-50);
  text-decoration: none;
}
.place-chip:hover { border-color: var(--brand-700, var(--brand-800)); }

.crumbs { display: flex; gap: 7px; color: var(--ink-500); margin-bottom: 14px; flex-wrap: wrap; }
.crumbs a { color: var(--ink-600); }

.listing-head {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: 16px;
  margin-bottom: 20px;
  flex-wrap: wrap;
}
.listing-head h1 { font-size: 1.6rem; margin-bottom: 4px; }
.upcoming-city { text-align: center; padding: 40px 24px; }
.upcoming-city h3 { margin: 12px 0 6px; }
.upcoming-city .row { justify-content: center; gap: 10px; }

.sort .select { min-width: 190px; height: 38px; padding-block: 0; }

.layout { display: grid; grid-template-columns: 288px 1fr; gap: 24px; align-items: start; }

.sheet-backdrop {
  position: fixed;
  inset: 0;
  background: rgba(15, 23, 32, 0.5);
  z-index: 200;
  display: flex;
  align-items: flex-end;
}
.sheet {
  background: var(--ink-50);
  width: 100%;
  max-height: 88vh;
  overflow-y: auto;
  border-radius: var(--radius-xl) var(--radius-xl) 0 0;
  padding: 16px;
}
.sheet-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 12px;
}

.sheet-enter-active, .sheet-leave-active { transition: opacity 180ms ease; }
.sheet-enter-from, .sheet-leave-to { opacity: 0; }

@media (max-width: 980px) {
  .layout { grid-template-columns: 1fr; }
  .filters-column { display: none; }
}

.rent-guide {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 14px;
  flex-wrap: wrap;
  padding: 12px 16px;
  margin-bottom: 14px;
}
.guide-value { font-size: 1.15rem; margin: 0 6px; }
</style>
