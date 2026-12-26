<script setup>
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { adminApi } from '@/services/api'
import { useUiStore } from '@/stores/ui'
import { PRIORITY_VARIANT, SOURCE_LABELS, STAGE_LABELS, STAGE_VARIANT, useCrmStore } from '@/stores/crm'
import { formatDateTime, humanise } from '@/utils/format'
import { FOLLOW_UP_VARIANT, formatLocalDate, formatLocalDateTime } from '@/utils/crm'
import EmptyState from '@/components/feedback/EmptyState.vue'
import SkeletonCard from '@/components/feedback/SkeletonCard.vue'
import PaginationBar from '@/components/common/PaginationBar.vue'
import ConfigurationSelect from '@/components/common/ConfigurationSelect.vue'

/**
 * Customers: one profile per person, whichever way they got in touch. The
 * quick filters are the sales team's working lists; the Google Sheets bar
 * shows whether the copy in the sheet is up to date.
 */
const route = useRoute()
const router = useRouter()
const ui = useUiStore()
const crm = useCrmStore()

const VIEWS = [
  { key: '', label: 'All customers' },
  { key: 'new', label: 'New leads', count: 'new_leads' },
  { key: 'today', label: "Today's follow-ups", count: 'todays_follow_ups' },
  { key: 'overdue', label: 'Pending follow-ups', count: 'overdue_follow_ups' },
  { key: 'visits', label: 'Site visits', count: 'upcoming_visits' },
]

const due = computed(() => String(route.query.due || ''))
const items = ref([])
const meta = ref(null)
const loading = ref(true)
const error = ref('')
const filters = reactive({ q: '', stage: '', priority: '', assigned: '', source: '' })
const options = ref(null)

const sheets = ref(null)
const syncing = ref(false)

const adding = ref(false)
const saving = ref(false)
const draft = reactive({ name: '', mobile: '', email: '', property_type: '', location: '', budget: '', remarks: '' })

async function load(page = 1) {
  loading.value = true
  error.value = ''
  try {
    const res = await adminApi.crmLeads({ page, per_page: 25, due: due.value, ...filters })
    items.value = res.data || []
    meta.value = res.meta || null
  } catch (err) {
    error.value = err.message
  } finally {
    loading.value = false
  }
}

async function loadSheets() {
  sheets.value = (await adminApi.sheetStatus().catch(() => null))?.data || null
}

async function sync(all = false) {
  if (all) {
    const confirmed = await ui.confirm({
      title: 'Send every customer to Google Sheets again?',
      message: 'Use this for a new or cleared sheet. Rows are matched on Lead ID, so nothing is duplicated.',
      confirmLabel: 'Send all',
    })
    if (!confirmed) return
  }
  syncing.value = true
  try {
    const res = await adminApi.syncSheets(all)
    ui.success(`Google Sheets is up to date (${res.data?.synced || 0} sent)`)
  } catch (err) {
    ui.error(err.message)
  } finally {
    syncing.value = false
    loadSheets()
  }
}

function setView(key) {
  router.replace({ query: { ...route.query, due: key || undefined } })
}

async function addCustomer() {
  saving.value = true
  try {
    const res = await adminApi.createCrmLead({ ...draft })
    ui.success(res.message || 'Customer added')
    Object.keys(draft).forEach((k) => (draft[k] = ''))
    adding.value = false
    router.push({ name: 'admin-crm-lead', params: { id: res.data.id } })
  } catch (err) {
    ui.error(err.message)
  } finally {
    saving.value = false
  }
}

watch(due, () => load(1))

onMounted(async () => {
  load()
  loadSheets()
  options.value = await crm.loadOptions().catch(() => null)
})
</script>

<template>
  <div>
    <div class="section-head">
      <div>
        <h2>Customers</h2>
        <p>{{ meta?.total || 0 }} customer(s). Each has a Lead ID and the full history of their enquiries and notes.</p>
      </div>
      <div class="row">
        <RouterLink class="btn btn-outline" :to="{ name: 'admin-crm-enquiries' }">
          New enquiries
          <span v-if="crm.unseenEnquiries" class="count">{{ crm.unseenEnquiries }}</span>
        </RouterLink>
        <button class="btn btn-primary" @click="adding = !adding">{{ adding ? 'Close' : 'Add customer' }}</button>
      </div>
    </div>

    <!-- Google Sheets -->
    <div v-if="sheets" class="sheets panel" :class="{ failing: sheets.failing }">
      <template v-if="!sheets.enabled">
        <span><strong>Google Sheets:</strong> not connected yet.</span>
        <span class="tiny muted">The server needs the web app address; see docs/google-sheets-sync.md.</span>
      </template>
      <template v-else>
        <span>
          <strong>Google Sheets:</strong>
          <template v-if="sheets.failing">
            sync failing for {{ sheets.failing }} customer(s) — {{ sheets.last_error }}
          </template>
          <template v-else-if="sheets.pending">{{ sheets.pending }} change(s) waiting to be sent</template>
          <template v-else>up to date</template>
        </span>
        <span v-if="sheets.last_synced_at" class="tiny muted">Last sent {{ formatDateTime(sheets.last_synced_at) }}</span>
        <span class="grow"></span>
        <button class="btn btn-outline btn-sm" :disabled="syncing" @click="sync(false)">
          {{ syncing ? 'Sending…' : 'Sync now' }}
        </button>
        <button class="btn btn-ghost btn-sm" :disabled="syncing" @click="sync(true)">Send all again</button>
      </template>
    </div>

    <!-- Add a customer by hand -->
    <form v-if="adding" class="panel add" @submit.prevent="addCustomer">
      <div class="panel-head"><h4>Add a customer</h4></div>
      <p class="tiny muted">For a walk-in, a phone call to the office or a referral. A mobile number already in the CRM opens that customer instead.</p>
      <div class="form-grid">
        <label class="field">
          <span class="label">Name <span class="req">*</span></span>
          <input v-model="draft.name" class="input" required minlength="2" />
        </label>
        <label class="field">
          <span class="label">Mobile number <span class="req">*</span></span>
          <input v-model="draft.mobile" class="input" required inputmode="tel" />
        </label>
        <label class="field">
          <span class="label">Email</span>
          <input v-model="draft.email" class="input" type="email" />
        </label>
        <label class="field">
          <span class="label">Configuration</span>
          <ConfigurationSelect v-model="draft.property_type" value-field="label" />
        </label>
        <label class="field">
          <span class="label">Preferred location</span>
          <input v-model="draft.location" class="input" />
        </label>
        <label class="field">
          <span class="label">Budget</span>
          <input v-model="draft.budget" class="input" placeholder="₹80 L – ₹1 Cr" />
        </label>
      </div>
      <label class="field">
        <span class="label">Client remarks</span>
        <textarea v-model="draft.remarks" class="textarea" rows="2"></textarea>
      </label>
      <button class="btn btn-primary" :disabled="saving">{{ saving ? 'Saving…' : 'Add customer' }}</button>
    </form>

    <div class="views mb-2">
      <button
        v-for="view in VIEWS"
        :key="view.key"
        class="chip"
        :class="{ active: due === view.key }"
        @click="setView(view.key)"
      >
        {{ view.label }}
        <span v-if="view.count && crm.summary?.[view.count]" class="count">{{ crm.summary[view.count] }}</span>
      </button>
    </div>

    <div v-if="error" class="alert alert-error mb-2">{{ error }}</div>

    <div class="toolbar panel">
      <input v-model="filters.q" class="input" type="search" placeholder="Name, mobile, email or location" @keyup.enter="load(1)" />
      <select v-model="filters.stage" class="select" @change="load(1)">
        <option value="">All stages</option>
        <option v-for="(label, key) in STAGE_LABELS" :key="key" :value="key">{{ label }}</option>
      </select>
      <select v-model="filters.priority" class="select" @change="load(1)">
        <option value="">Any priority</option>
        <option value="HOT">Hot</option>
        <option value="WARM">Warm</option>
        <option value="COLD">Cold</option>
      </select>
      <select v-model="filters.assigned" class="select" @change="load(1)">
        <option value="">Any executive</option>
        <option value="none">Not assigned</option>
        <option v-for="exec in options?.executives || []" :key="exec.value" :value="exec.value">{{ exec.label }}</option>
      </select>
      <select v-model="filters.source" class="select" @change="load(1)">
        <option value="">All sources</option>
        <option v-for="(label, key) in SOURCE_LABELS" :key="key" :value="key">{{ label }}</option>
      </select>
      <button class="btn btn-outline" @click="load(1)">Apply</button>
    </div>

    <SkeletonCard v-if="loading" variant="row" :count="6" />

    <EmptyState v-else-if="!items.length" icon="☺" title="No customers match this filter" />

    <div v-else class="table-wrap">
      <table class="table">
        <thead>
          <tr>
            <th>Lead ID</th>
            <th>Customer</th>
            <th>Looking for</th>
            <th>Stage</th>
            <th>Priority</th>
            <th>Next follow-up</th>
            <th>Site visit</th>
            <th>Executive</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="lead in items" :key="lead.id" class="clickable" @click="router.push({ name: 'admin-crm-lead', params: { id: lead.id } })">
            <td class="small">
              <RouterLink :to="{ name: 'admin-crm-lead', params: { id: lead.id } }" @click.stop>
                <strong>{{ lead.lead_id }}</strong>
              </RouterLink>
              <div class="tiny muted">{{ formatDateTime(lead.lead_date) }}</div>
            </td>
            <td class="small">
              <strong>{{ lead.name }}</strong>
              <div class="tiny">{{ lead.mobile || lead.email }}</div>
              <div class="tiny muted">{{ SOURCE_LABELS[lead.source] || lead.source }}<template v-if="lead.enquiry_count > 1"> · {{ lead.enquiry_count }} enquiries</template></div>
            </td>
            <td class="small">
              <div v-if="lead.property_type">{{ lead.property_type }}</div>
              <div v-if="lead.location" class="tiny muted">{{ lead.location }}</div>
              <div v-if="lead.budget" class="tiny muted">{{ lead.budget }}</div>
              <div v-if="lead.property" class="tiny muted">{{ lead.property.name }}</div>
            </td>
            <td class="small">
              <span class="badge" :class="`badge-${STAGE_VARIANT[lead.stage] || 'neutral'}`">
                {{ STAGE_LABELS[lead.stage] || lead.stage }}
              </span>
              <div v-if="lead.sub_status" class="tiny muted mt-1">{{ lead.sub_status }}</div>
              <div v-if="lead.call_status" class="tiny muted">{{ humanise(lead.call_status) }}</div>
            </td>
            <td>
              <span v-if="lead.priority" class="badge" :class="`badge-${PRIORITY_VARIANT[lead.priority]}`">
                {{ humanise(lead.priority) }}
              </span>
            </td>
            <td class="small nowrap">
              <span v-if="lead.next_follow_up_at" class="badge" :class="`badge-${FOLLOW_UP_VARIANT[lead.follow_up_state] || 'neutral'}`">
                {{ formatLocalDateTime(lead.next_follow_up_at) }}
              </span>
            </td>
            <td class="small nowrap">
              <template v-if="lead.site_visit_date">{{ formatLocalDate(lead.site_visit_date) }}</template>
              <div v-if="lead.planned_visit_day" class="tiny muted">Prefers {{ lead.planned_visit_day }}</div>
            </td>
            <td class="small">{{ lead.assigned_to || '—' }}</td>
          </tr>
        </tbody>
      </table>
    </div>

    <PaginationBar :meta="meta" @change="load" />
  </div>
</template>

<style scoped>
.toolbar { display: grid; grid-template-columns: 1fr repeat(4, 150px) auto; gap: 10px; padding: 14px; margin-bottom: 16px; }
.views { display: flex; flex-wrap: wrap; gap: 8px; }
.chip {
  display: inline-flex; align-items: center; gap: 6px; padding: 7px 14px; border-radius: 999px;
  border: 1px solid var(--ink-200); background: var(--white); font-weight: 600; color: var(--ink-600); cursor: pointer;
}
.chip.active { background: var(--brand-800); border-color: var(--brand-800); color: var(--white); }
.count {
  display: inline-grid; place-items: center; min-width: 20px; height: 20px; padding: 0 6px; border-radius: 999px;
  background: var(--accent-600); color: var(--white); font-size: 0.72rem; font-weight: 700;
}
.sheets { display: flex; flex-wrap: wrap; align-items: center; gap: 10px; padding: 12px 16px; margin-bottom: 16px; }
.sheets.failing { border-left: 3px solid var(--danger-600); }
.add { margin-bottom: 16px; }
.nowrap { white-space: nowrap; }
.clickable { cursor: pointer; }
@media (max-width: 900px) {
  .toolbar { grid-template-columns: 1fr 1fr; }
}
</style>
