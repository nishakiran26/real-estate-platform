<script setup>
import { onMounted, ref } from 'vue'
import { adminApi } from '@/services/api'
import { useUiStore } from '@/stores/ui'
import { formatDateTime } from '@/utils/format'
import EmptyState from '@/components/feedback/EmptyState.vue'
import SkeletonCard from '@/components/feedback/SkeletonCard.vue'
import PaginationBar from '@/components/common/PaginationBar.vue'

/**
 * General enquiries: requirements left from the homepage popup, the broker
 * page and the contact page. They are not tied to a listing, so they are kept
 * apart from the property enquiries that go to each lister.
 */
const ui = useUiStore()

const SOURCES = { HOME_POPUP: 'Homepage popup', BROKER: 'Broker page', CONTACT: 'Contact page' }
const STATUS_VARIANT = { NEW: 'warning', CONTACTED: 'info', CLOSED: 'success' }
const PURPOSES = { BUY: 'Buy', RENT: 'Rent', SELL: 'Sell' }

const items = ref([])
const meta = ref(null)
const loading = ref(true)
const error = ref('')
const status = ref('')
const source = ref('')
const search = ref('')

async function load(page = 1) {
  loading.value = true
  error.value = ''
  try {
    const res = await adminApi.leads({
      page,
      per_page: 25,
      status: status.value,
      source: source.value,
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

async function setStatus(lead, next) {
  const previous = lead.status
  lead.status = next
  try {
    await adminApi.updateLead(lead.id, { status: next, remarks: lead.remarks || '' })
    ui.success('Enquiry updated')
  } catch (err) {
    lead.status = previous
    ui.error(err.message)
  }
}

onMounted(() => load())
</script>

<template>
  <div>
    <div v-if="error" class="alert alert-error mb-2">{{ error }}</div>

    <p class="muted small">{{ meta?.total || 0 }} enquiry(ies) from the website forms</p>

    <div class="toolbar panel">
      <input
        v-model="search"
        class="input"
        type="search"
        placeholder="Search by name, mobile or email"
        @keyup.enter="load(1)"
      />
      <select v-model="status" class="select" @change="load(1)">
        <option value="">All statuses</option>
        <option value="NEW">New</option>
        <option value="CONTACTED">Contacted</option>
        <option value="CLOSED">Closed</option>
      </select>
      <select v-model="source" class="select" @change="load(1)">
        <option value="">All sources</option>
        <option v-for="(label, key) in SOURCES" :key="key" :value="key">{{ label }}</option>
      </select>
      <button class="btn btn-outline" @click="load(1)">Apply</button>
    </div>

    <SkeletonCard v-if="loading" variant="row" :count="6" />

    <EmptyState v-else-if="!items.length" icon="✉️" title="No enquiries match this filter" />

    <div v-else class="table-wrap">
      <table class="table">
        <thead>
          <tr>
            <th>Person</th>
            <th>Looking for</th>
            <th>Source</th>
            <th>Received</th>
            <th>Status</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="lead in items" :key="lead.id">
            <td>
              <strong>{{ lead.name }}</strong>
              <div class="tiny">
                <a :href="`tel:${lead.mobile}`">{{ lead.mobile }}</a>
              </div>
              <div v-if="lead.email" class="tiny muted">{{ lead.email }}</div>
            </td>
            <td class="small">
              <div v-if="lead.purpose">{{ PURPOSES[lead.purpose] || lead.purpose }}</div>
              <div v-if="lead.requirement">{{ lead.requirement }}</div>
              <div v-if="lead.location" class="tiny muted">Location: {{ lead.location }}</div>
              <div v-if="lead.budget" class="tiny muted">Budget: {{ lead.budget }}</div>
              <div v-if="lead.message" class="tiny muted message">{{ lead.message }}</div>
            </td>
            <td class="small">{{ SOURCES[lead.source] || lead.source }}</td>
            <td class="tiny">{{ formatDateTime(lead.created_at) }}</td>
            <td>
              <select
                class="select select-sm"
                :class="`status-${STATUS_VARIANT[lead.status] || 'neutral'}`"
                :value="lead.status"
                @change="setStatus(lead, $event.target.value)"
              >
                <option value="NEW">New</option>
                <option value="CONTACTED">Contacted</option>
                <option value="CLOSED">Closed</option>
              </select>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <PaginationBar :meta="meta" @change="load" />
  </div>
</template>

<style scoped>
.toolbar { display: grid; grid-template-columns: 1fr 160px 170px auto; gap: 10px; padding: 14px; margin-bottom: 16px; }
.message { max-width: 320px; white-space: pre-line; margin-top: 4px; }
.select-sm { padding: 6px 30px 6px 10px; font-size: 0.84rem; min-width: 120px; }
.status-warning { border-color: var(--warning-600); }
.status-success { border-color: var(--success-600); }
@media (max-width: 700px) {
  .toolbar { grid-template-columns: 1fr; }
}
</style>
