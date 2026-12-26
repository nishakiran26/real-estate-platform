import { defineStore } from 'pinia'
import { customerApi, publicApi } from '@/services/api'
import { useAuthStore } from './auth'

const COMPARE_KEY = 'rera_compare'
const MAX_COMPARE = 4

function readCompare() {
  try {
    return JSON.parse(localStorage.getItem(COMPARE_KEY) || '[]')
  } catch {
    return []
  }
}

/**
 * Search results, reference data for the filters, the comparison tray and
 * favourite state. Reference data is fetched once and reused by every filter
 * panel on the site.
 */
export const usePropertyStore = defineStore('property', {
  state: () => ({
    results: [],
    meta: null,
    loading: false,
    error: '',

    reference: null,
    referenceLoading: false,

    compare: readCompare(),
    favoriteIds: new Set(),
  }),

  getters: {
    cities: (state) => state.reference?.cities || [],
    // A–Z, whatever order the API sent them in, so every locality list in the
    // app reads alphabetically.
    // Popular localities first, in the order NestSpace set (Kharadi, then
    // Hinjawadi, in Pune); the rest A–Z.
    localities: (state) =>
      [...(state.reference?.localities || [])].sort((a, b) => {
        if (a.is_popular !== b.is_popular) return a.is_popular ? -1 : 1
        if (a.is_popular && a.display_order !== b.display_order) return (a.display_order || 0) - (b.display_order || 0)
        return a.name.localeCompare(b.name)
      }),
    liveCities: (state) => (state.reference?.cities || []).filter((city) => city.is_live),
    amenities: (state) => state.reference?.amenities || [],
    propertyTypes: (state) => state.reference?.property_types || [],
    // The configuration master list ({ value, label, group, bedrooms }), and
    // the same grouped under its headings for the dropdown.
    configurations: (state) => state.reference?.configurations || [],
    configurationGroups: (state) => {
      const options = state.reference?.configurations || []
      const order = state.reference?.configuration_groups || [...new Set(options.map((o) => o.group))]
      return order.map((label) => ({ label, options: options.filter((o) => o.group === label) }))
    },
    constructionStatuses: (state) => state.reference?.construction_status || [],
    budgetRanges: (state) => state.reference?.budget_ranges || [],
    sortOptions: (state) => state.reference?.sort_options || [],

    // Rental vocabulary, served by /meta so it can change without a deploy.
    rentRanges: (state) => state.reference?.rent_ranges || [],
    furnishingOptions: (state) => state.reference?.furnishing || [],
    tenantPreferences: (state) => state.reference?.tenant_preference || [],
    availabilityOptions: (state) => state.reference?.availability || [],
    rentalPhotoTypes: (state) => state.reference?.rental_photo_types || [],
    includedItemOptions: (state) => state.reference?.included_items || [],
    /** The master entry for a code or a label, or null. */
    configurationFor: (state) => (value) => {
      if (!value) return null
      const key = String(value).toLowerCase().replace(/\s+/g, '')
      return (state.reference?.configurations || []).find(
        (o) => o.value === value || o.label.toLowerCase().replace(/\s+/g, '') === key,
      ) || null
    },
    compareCount: (state) => state.compare.length,
    compareIds: (state) => state.compare.map((item) => item.id),
    canCompareMore: (state) => state.compare.length < MAX_COMPARE,
  },

  actions: {
    /** Loads cities, localities, amenities and filter enumerations once. */
    async loadReference(force = false) {
      if (this.reference && !force) return this.reference
      if (this.referenceLoading) return this.reference
      this.referenceLoading = true
      try {
        const res = await publicApi.meta()
        this.reference = res.data
        return this.reference
      } catch {
        return null
      } finally {
        this.referenceLoading = false
      }
    },

    localitiesForCity(citySlug) {
      if (!citySlug) return this.localities
      const city = this.cities.find((item) => item.slug === citySlug)
      if (!city) return []
      return this.localities.filter((locality) => locality.city_id === city.id)
    },

    async search(params) {
      this.loading = true
      this.error = ''
      try {
        const res = await publicApi.properties(params)
        this.results = res.data || []
        this.meta = res.meta || null
        this.syncFavoritesFromCards(this.results)
        return this.results
      } catch (err) {
        this.error = err.message
        this.results = []
        this.meta = null
        return []
      } finally {
        this.loading = false
      }
    },

    syncFavoritesFromCards(cards) {
      for (const card of cards) {
        if (card.is_favorite) this.favoriteIds.add(card.id)
      }
    },

    isFavorite(propertyId) {
      return this.favoriteIds.has(propertyId)
    },

    /**
     * Toggles a saved property. Returns 'added', 'removed', or 'unauthenticated'
     * so the caller can prompt for a login without this store knowing about the
     * router.
     */
    async toggleFavorite(propertyId) {
      const auth = useAuthStore()
      if (!auth.isAuthenticated) return 'unauthenticated'

      if (this.favoriteIds.has(propertyId)) {
        this.favoriteIds.delete(propertyId)
        try {
          await customerApi.removeFavorite(propertyId)
          return 'removed'
        } catch (err) {
          this.favoriteIds.add(propertyId) // roll back the optimistic update
          throw err
        }
      }

      this.favoriteIds.add(propertyId)
      try {
        await customerApi.addFavorite(propertyId)
        return 'added'
      } catch (err) {
        this.favoriteIds.delete(propertyId)
        throw err
      }
    },

    async loadFavorites() {
      const auth = useAuthStore()
      if (!auth.isAuthenticated) return []
      try {
        const res = await customerApi.favorites({ per_page: 100 })
        this.favoriteIds = new Set((res.data || []).map((card) => card.id))
        return res.data || []
      } catch {
        return []
      }
    },

    // --- Comparison tray ---------------------------------------------------

    inCompare(propertyId) {
      return this.compare.some((item) => item.id === propertyId)
    },

    toggleCompare(card) {
      if (this.inCompare(card.id)) {
        this.compare = this.compare.filter((item) => item.id !== card.id)
      } else {
        if (this.compare.length >= MAX_COMPARE) return false
        this.compare = [...this.compare, { id: card.id, name: card.name, slug: card.slug }]
      }
      this.persistCompare()
      return true
    },

    clearCompare() {
      this.compare = []
      this.persistCompare()
    },

    persistCompare() {
      localStorage.setItem(COMPARE_KEY, JSON.stringify(this.compare))
    },
  },
})

export { MAX_COMPARE }
