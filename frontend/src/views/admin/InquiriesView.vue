<script setup>
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import GeneralEnquiries from '@/views/admin/GeneralEnquiries.vue'
import { adminApi } from '@/services/api'
import { useUiStore } from '@/stores/ui'
import { INQUIRY_STATUS_VARIANT } from '@/utils/constants'
import { formatDateTime, formatPrice, humanise } from '@/utils/format'
import EmptyState from '@/components/feedback/EmptyState.vue'
import SkeletonCard from '@/components/feedback/SkeletonCard.vue'
import PaginationBar from '@/components/common/PaginationBar.vue'

const route = useRoute()
const router = useRouter()
const ui = useUiStore()

const STATUSES = ['NEW', 'CONTACTED', 'SITE_VISIT_SCHEDULED', 'NEGOTIATING', 'CLOSED_WON', 'CLOSED_LOST']

// Every enquiry reaches the NestSpace team first. The lister sees it only
// after it is passed on here.
async function toggleShare(lead) {
  const next = !lead.shared_with_client
  try {
    await adminApi.shareInquiry(lead.id, next)
    lead.shared_with_client = next
    ui.success(next ? 'Passed on to the lister' : 'Kept with the NestSpace team')
  } catch (err) {
    ui.error(err.message)
  }
}

async function setStatus(lead, status) {
  const previous = lead.status
  lead.status = status
  try {
    await adminApi.updateInquiryStatus(lead.id, { status })
  } catch (err) {
    lead.status = previous
    ui.error(err.message)
  }
}
// General enquiries come from the site forms; property enquiries are about a
// particular listing. The tab is in the URL so the menu can link to each.
const tab = computed(() => (route.query.tab === 'general' ? 'general' : 'property'))
function setTab(next) {
  router.replace({ query: { ...route.query, tab: next === 'general' ? 'general' : undefined } })
  if (next !== 'general') load(1)
}

const items = ref([])
const meta = ref(null)
const loading = ref(true)
const error = ref('')
const status = ref('')
const search = ref('')

async function load(page = 1) {
  loading.value = true
  error.value = ''
  try {
    const res = await adminApi.inquiries({
      page,
      per_page: 25,
      status: status.value,
      q: search.value,
    })
    items.value = res.data || []
    meta.value = res.meta || null
  } catch (err) {
    error.value = err.message
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  if (tab.value === 'property') load()
})
</script>

<template>
  <div>
    <div class="section-head">
      <div>
        <h2>Enquiries</h2>
        <p v-if="tab === 'property'">{{ meta?.total || 0 }} enquiry(ies) about listings</p>
      </div>
    </div>

    <div class="tabs mb-2" role="tablist">
      <button class="tab" :class="{ active: tab === 'general' }" role="tab" @click="setTab('general')">
        General enquiries
      </button>
      <button class="tab" :class="{ active: tab === 'property' }" role="tab" @click="setTab('property')">
        Property enquiries
      </button>
    </div>

    <GeneralEnquiries v-if="tab === 'general'" />

    <template v-else>
    <div v-if="error" class="alert alert-error mb-2">{{ error }}</div>

    <div class="toolbar panel">
      <input
        v-model="search"
        class="input"
        type="search"
        placeholder="Search by buyer name, mobile or project"
        @keyup.enter="load(1)"
      />
      <select v-model="status" class="select" @change="load(1)">
        <option value="">All statuses</option>
        <option value="NEW">New</option>
        <option value="CONTACTED">Contacted</option>
        <option value="SITE_VISIT_SCHEDULED">Site visit scheduled</option>
        <option value="NEGOTIATING">Negotiating</option>
        <option value="CLOSED_WON">Closed - won</option>
        <option value="CLOSED_LOST">Closed - lost</option>
      </select>
      <button class="btn btn-outline" @click="load(1)">Apply</button>
    </div>

    <SkeletonCard v-if="loading" variant="row" :count="6" />

    <EmptyState v-else-if="!items.length" icon="✉️" title="No inquiries match this filter" />

    <div v-else class="table-wrap">
      <table class="table">
        <thead>
          <tr>
            <th>Buyer</th>
            <th>Project</th>
            <th>Interest</th>
            <th>Source</th>
            <th>Received</th>
            <th>Status</th>
            <th>Lister</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="lead in items" :key="lead.id">
            <td>
              <strong>{{ lead.name }}</strong>
              <!-- The lister sees these only once the enquiry is passed on. -->
              <div class="tiny"><a :href="`tel:${lead.mobile}`">{{ lead.mobile }}</a></div>
              <div v-if="lead.email" class="tiny muted">{{ lead.email }}</div>
              <div v-if="lead.message" class="tiny muted message">{{ lead.message }}</div>
            </td>
            <td class="small">{{ lead.property?.name || '-' }}</td>
            <td class="small">
              {{ lead.configuration || 'Any' }}
              <div v-if="lead.budget" class="tiny muted">{{ formatPrice(lead.budget) }}</div>
            </td>
            <td class="tiny">{{ lead.source }}</td>
            <td class="tiny">{{ formatDateTime(lead.created_at) }}</td>
            <td>
              <select class="select select-sm" :value="lead.status" @change="setStatus(lead, $event.target.value)">
                <option v-for="s in STATUSES" :key="s" :value="s">{{ humanise(s) }}</option>
              </select>
              <span class="badge mt-1" :class="`badge-${INQUIRY_STATUS_VARIANT[lead.status] || 'neutral'}`">
                {{ humanise(lead.status) }}
              </span>
            </td>
            <td>
              <button class="btn btn-sm" :class="lead.shared_with_client ? 'btn-outline' : 'btn-primary'" @click="toggleShare(lead)">
                {{ lead.shared_with_client ? 'Shared · undo' : 'Pass to lister' }}
              </button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <PaginationBar :meta="meta" @change="load" />
    </template>
  </div>
</template>

<style scoped>
.tabs { display: inline-flex; gap: 4px; padding: 4px; background: var(--ink-100); border-radius: var(--radius); }
.tab { padding: 8px 16px; border: 0; border-radius: var(--radius-sm); background: none; font-weight: 600; color: var(--ink-600); cursor: pointer; }
.tab.active { background: var(--white); color: var(--brand-800); box-shadow: var(--shadow-sm); }
.message { max-width: 280px; white-space: pre-line; }
.toolbar { display: grid; grid-template-columns: 1fr 210px auto; gap: 10px; padding: 14px; margin-bottom: 16px; }

@media (max-width: 700px) {
  .toolbar { grid-template-columns: 1fr; }
}
</style>
