<script setup>
import { onMounted, ref } from 'vue'
import { adminApi } from '@/services/api'
import { useUiStore } from '@/stores/ui'
import { SOURCE_LABELS, STAGE_LABELS, useCrmStore } from '@/stores/crm'
import { formatDateTime } from '@/utils/format'
import EmptyState from '@/components/feedback/EmptyState.vue'
import SkeletonCard from '@/components/feedback/SkeletonCard.vue'
import PaginationBar from '@/components/common/PaginationBar.vue'

/**
 * New Enquiries: everything that came in, newest first — website forms,
 * pop-ups, property enquiries, visit and brochure requests, and presses of the
 * WhatsApp, Call and Email buttons. Each one with contact details is filed on
 * the customer's profile; a button press from a visitor who was not signed in
 * is recorded with the page and time only.
 */
const ui = useUiStore()
const crm = useCrmStore()

const items = ref([])
const meta = ref(null)
const loading = ref(true)
const error = ref('')
const unseenOnly = ref(false)
const source = ref('')
const search = ref('')

const CLICK_SOURCES = ['WHATSAPP', 'CALL', 'EMAIL']

async function load(page = 1) {
  loading.value = true
  error.value = ''
  try {
    const res = await adminApi.crmEnquiries({
      page, per_page: 25, unseen: unseenOnly.value || undefined, source: source.value, q: search.value,
    })
    items.value = res.data || []
    meta.value = res.meta || null
  } catch (err) {
    error.value = err.message
  } finally {
    loading.value = false
  }
}

async function markSeen(item) {
  try {
    await adminApi.markEnquiriesSeen({ ids: [item.id] })
    item.seen = true
    crm.refresh()
  } catch (err) {
    ui.error(err.message)
  }
}

async function markAllSeen() {
  try {
    await adminApi.markEnquiriesSeen({ all: true })
    items.value.forEach((item) => (item.seen = true))
    crm.refresh()
    ui.success('All enquiries marked as seen')
  } catch (err) {
    ui.error(err.message)
  }
}

onMounted(() => load())
</script>

<template>
  <div>
    <div class="section-head">
      <div>
        <h2>New enquiries</h2>
        <p>
          Every enquiry and contact attempt, with its source and time.
          <strong v-if="crm.unseenEnquiries">{{ crm.unseenEnquiries }} not seen yet.</strong>
        </p>
      </div>
      <div class="row">
        <RouterLink class="btn btn-outline" :to="{ name: 'admin-crm' }">All customers</RouterLink>
        <button class="btn btn-primary" :disabled="!crm.unseenEnquiries" @click="markAllSeen">
          Mark all as seen
        </button>
      </div>
    </div>

    <div v-if="error" class="alert alert-error mb-2">{{ error }}</div>

    <div class="toolbar panel">
      <input
        v-model="search"
        class="input"
        type="search"
        placeholder="Search by name, mobile or email"
        @keyup.enter="load(1)"
      />
      <select v-model="source" class="select" @change="load(1)">
        <option value="">All sources</option>
        <option v-for="(label, key) in SOURCE_LABELS" :key="key" :value="key">{{ label }}</option>
      </select>
      <label class="check">
        <input v-model="unseenOnly" type="checkbox" @change="load(1)" />
        <span>Not seen only</span>
      </label>
      <button class="btn btn-outline" @click="load(1)">Apply</button>
    </div>

    <SkeletonCard v-if="loading" variant="row" :count="6" />

    <EmptyState v-else-if="!items.length" icon="✉️" title="No enquiries match this filter" />

    <div v-else class="table-wrap">
      <table class="table">
        <thead>
          <tr>
            <th>Received</th>
            <th>Source</th>
            <th>Customer</th>
            <th>Details</th>
            <th>Profile</th>
            <th></th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="item in items" :key="item.id" :class="{ seen: item.seen }">
            <td class="tiny nowrap">
              <span v-if="!item.seen" class="dot" title="Not seen yet"></span>
              {{ formatDateTime(item.created_at) }}
            </td>
            <td class="small">
              <span class="badge" :class="CLICK_SOURCES.includes(item.source) ? 'badge-info' : 'badge-featured'">
                {{ SOURCE_LABELS[item.source] || item.source }}
              </span>
              <div v-if="item.page" class="tiny muted mt-1">on {{ item.page }}</div>
            </td>
            <td class="small">
              <template v-if="item.name || item.mobile || item.email">
                <strong>{{ item.name || 'No name given' }}</strong>
                <div v-if="item.mobile" class="tiny"><a :href="`tel:${item.mobile}`">{{ item.mobile }}</a></div>
                <div v-if="item.email" class="tiny muted">{{ item.email }}</div>
              </template>
              <span v-else class="muted tiny">Visitor was not signed in and left no details</span>
            </td>
            <td class="small">
              <RouterLink
                v-if="item.property"
                :to="{ name: 'property-detail', params: { slug: item.property.slug } }"
                target="_blank"
              >
                {{ item.property.name }}
              </RouterLink>
              <div v-if="item.requirement">{{ item.requirement }}</div>
              <div v-if="item.location" class="tiny muted">Location: {{ item.location }}</div>
              <div v-if="item.budget" class="tiny muted">Budget: {{ item.budget }}</div>
              <div v-if="item.message" class="tiny muted message">{{ item.message }}</div>
            </td>
            <td class="small">
              <RouterLink v-if="item.lead_id" :to="{ name: 'admin-crm-lead', params: { id: item.lead_id } }">
                {{ item.lead_code }}
              </RouterLink>
              <div v-if="item.lead_stage" class="tiny muted">{{ STAGE_LABELS[item.lead_stage] || item.lead_stage }}</div>
              <span v-if="!item.lead_id" class="tiny muted">—</span>
            </td>
            <td>
              <button v-if="!item.seen" class="btn btn-ghost btn-sm" @click="markSeen(item)">Mark seen</button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <PaginationBar :meta="meta" @change="load" />
  </div>
</template>

<style scoped>
.toolbar { display: grid; grid-template-columns: 1fr 200px auto auto; gap: 10px; align-items: center; padding: 14px; margin-bottom: 16px; }
.message { max-width: 320px; white-space: pre-line; margin-top: 4px; }
.nowrap { white-space: nowrap; }
.dot { display: inline-block; width: 8px; height: 8px; border-radius: 50%; background: var(--accent-600, #d97706); margin-right: 6px; }
tr.seen td { color: var(--ink-500); }
@media (max-width: 700px) {
  .toolbar { grid-template-columns: 1fr; }
}
</style>
