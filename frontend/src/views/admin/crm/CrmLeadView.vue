<script setup>
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { adminApi } from '@/services/api'
import { useUiStore } from '@/stores/ui'
import { SOURCE_LABELS, STAGE_LABELS, STAGE_VARIANT, useCrmStore } from '@/stores/crm'
import { formatDateTime } from '@/utils/format'
import { FOLLOW_UP_VARIANT, formatLocalDateTime, whatsappFor } from '@/utils/crm'
import SkeletonCard from '@/components/feedback/SkeletonCard.vue'
import ConfigurationSelect from '@/components/common/ConfigurationSelect.vue'

/**
 * One customer's profile: everything the sales team records about them, the
 * notes box, and the full dated history of notes, changes and enquiries.
 */
const route = useRoute()
const ui = useUiStore()
const crm = useCrmStore()

const lead = ref(null)
const options = ref(null)
const loading = ref(true)
const error = ref('')
const saving = ref(false)

const form = reactive({
  name: '', mobile: '', email: '', property_type: '', location: '', budget: '',
  call_status: '', stage: 'NEW_LEAD', sub_status: '', priority: '', planned_visit_day: '',
  site_visit_date: '', next_follow_up_at: '', assigned_to_id: '', remarks: '',
})

const note = reactive({ kind: 'CALL', body: '', next_follow_up_at: '' })
const savingNote = ref(false)
const historyTab = ref('notes')

const leadId = computed(() => Number(route.params.id))

// The pipeline, as a row of steps; Lost sits apart from it.
const pipeline = computed(() => (options.value?.stages || []).filter((s) => s.value !== 'LOST'))
const stageIndex = computed(() => pipeline.value.findIndex((s) => s.value === lead.value?.stage))

function fill(data) {
  lead.value = data
  Object.assign(form, {
    name: data.name, mobile: data.mobile, email: data.email, property_type: data.property_type,
    location: data.location, budget: data.budget, call_status: data.call_status, stage: data.stage,
    sub_status: data.sub_status, priority: data.priority, planned_visit_day: data.planned_visit_day,
    site_visit_date: data.site_visit_date, next_follow_up_at: data.next_follow_up_at,
    assigned_to_id: data.assigned_to_id ? String(data.assigned_to_id) : '', remarks: data.remarks,
  })
}

async function load() {
  loading.value = true
  error.value = ''
  try {
    const [res, opts] = await Promise.all([adminApi.crmLead(leadId.value), crm.loadOptions()])
    options.value = opts
    fill(res.data)
  } catch (err) {
    error.value = err.message
  } finally {
    loading.value = false
  }
}

async function save() {
  saving.value = true
  try {
    const res = await adminApi.updateCrmLead(leadId.value, {
      ...form,
      assigned_to_id: form.assigned_to_id ? Number(form.assigned_to_id) : 0,
    })
    fill(res.data)
    crm.refresh()
    ui.success('Customer saved')
  } catch (err) {
    ui.error(err.message)
  } finally {
    saving.value = false
  }
}

async function addNote() {
  if (!note.body.trim()) return
  savingNote.value = true
  try {
    const res = await adminApi.addCrmNote(leadId.value, { ...note })
    fill(res.data)
    note.body = ''
    note.next_follow_up_at = ''
    historyTab.value = 'notes'
    crm.refresh()
    ui.success('Note saved')
  } catch (err) {
    ui.error(err.message)
  } finally {
    savingNote.value = false
  }
}

function setStage(value) {
  form.stage = value
}

const KIND_ICON = { CALL: '☎', MEETING: '👥', REQUIREMENT: '📝', SITE_VISIT: '🏠', NOTE: '✎', SYSTEM: '⚙' }

watch(leadId, load)
onMounted(load)
</script>

<template>
  <div>
    <RouterLink class="tiny" :to="{ name: 'admin-crm' }">← All customers</RouterLink>

    <SkeletonCard v-if="loading" variant="row" :count="4" />
    <div v-else-if="error" class="alert alert-error mt-2">{{ error }}</div>

    <template v-else-if="lead">
      <div class="section-head mt-1">
        <div>
          <h2>{{ lead.name }} <span class="muted lead-code">{{ lead.lead_id }}</span></h2>
          <p class="small">
            <span class="badge" :class="`badge-${STAGE_VARIANT[lead.stage] || 'neutral'}`">{{ STAGE_LABELS[lead.stage] }}</span>
            · First enquiry {{ formatDateTime(lead.lead_date) }} via {{ SOURCE_LABELS[lead.source] || lead.source }}
            · {{ lead.enquiry_count }} enquiry(ies)
            <template v-if="lead.next_follow_up_at">
              · <span class="badge" :class="`badge-${FOLLOW_UP_VARIANT[lead.follow_up_state] || 'neutral'}`">
                Follow-up {{ formatLocalDateTime(lead.next_follow_up_at) }}
              </span>
            </template>
          </p>
        </div>
        <div class="row">
          <a v-if="lead.mobile" class="btn btn-outline" :href="`tel:${lead.mobile}`">Call</a>
          <a v-if="lead.mobile" class="btn btn-whatsapp" :href="whatsappFor(lead.mobile)" target="_blank" rel="noopener">WhatsApp</a>
          <a v-if="lead.email" class="btn btn-outline" :href="`mailto:${lead.email}`">Email</a>
        </div>
      </div>

      <!-- Pipeline -->
      <div class="pipeline panel">
        <button
          v-for="(stage, i) in pipeline"
          :key="stage.value"
          type="button"
          class="step"
          :class="{ done: i <= stageIndex && lead.stage !== 'LOST', chosen: form.stage === stage.value }"
          @click="setStage(stage.value)"
        >
          {{ stage.label }}
        </button>
        <button type="button" class="step lost" :class="{ chosen: form.stage === 'LOST' }" @click="setStage('LOST')">Lost</button>
      </div>
      <p v-if="form.stage !== lead.stage" class="tiny muted">Stage changes to <strong>{{ STAGE_LABELS[form.stage] }}</strong> when you save.</p>

      <div class="layout">
        <!-- Profile -->
        <form class="panel" @submit.prevent="save">
          <div class="panel-head"><h4>Customer profile</h4></div>
          <div class="form-grid">
            <label class="field">
              <span class="label">Customer name <span class="req">*</span></span>
              <input v-model="form.name" class="input" required minlength="2" />
            </label>
            <label class="field">
              <span class="label">Mobile number</span>
              <input v-model="form.mobile" class="input" inputmode="tel" />
            </label>
            <label class="field">
              <span class="label">Email</span>
              <input v-model="form.email" class="input" type="email" />
            </label>
            <label class="field">
              <span class="label">Lead source</span>
              <input class="input" :value="SOURCE_LABELS[lead.source] || lead.source" disabled />
            </label>
            <label class="field">
              <span class="label">Configuration</span>
              <ConfigurationSelect v-model="form.property_type" value-field="label" />
            </label>
            <label class="field">
              <span class="label">Preferred location</span>
              <input v-model="form.location" class="input" />
            </label>
            <label class="field">
              <span class="label">Budget</span>
              <input v-model="form.budget" class="input" />
            </label>
            <label class="field">
              <span class="label">Call status</span>
              <select v-model="form.call_status" class="select">
                <option value="">Not set</option>
                <option v-for="o in options?.call_statuses || []" :key="o.value" :value="o.value">{{ o.label }}</option>
              </select>
            </label>
            <label class="field">
              <span class="label">Lead stage</span>
              <select v-model="form.stage" class="select" required>
                <option v-for="o in options?.stages || []" :key="o.value" :value="o.value">{{ o.label }}</option>
              </select>
            </label>
            <label class="field">
              <span class="label">Sub-status / outcome</span>
              <input v-model="form.sub_status" class="input" list="crm-sub-statuses" maxlength="100" />
              <datalist id="crm-sub-statuses">
                <option v-for="s in options?.sub_statuses || []" :key="s" :value="s" />
              </datalist>
            </label>
            <label class="field">
              <span class="label">Priority</span>
              <select v-model="form.priority" class="select">
                <option value="">Not set</option>
                <option v-for="o in options?.priorities || []" :key="o.value" :value="o.value">{{ o.label }}</option>
              </select>
            </label>
            <label class="field">
              <span class="label">Planned site visit day</span>
              <select v-model="form.planned_visit_day" class="select">
                <option value="">Not set</option>
                <option v-for="d in options?.visit_days || []" :key="d" :value="d">{{ d }}</option>
              </select>
            </label>
            <label class="field">
              <span class="label">Site visit / revisit date</span>
              <input v-model="form.site_visit_date" class="input" type="date" />
            </label>
            <label class="field">
              <span class="label">Next follow-up</span>
              <input v-model="form.next_follow_up_at" class="input" type="datetime-local" />
            </label>
            <label class="field">
              <span class="label">Assigned sales executive</span>
              <select v-model="form.assigned_to_id" class="select">
                <option value="">Not assigned</option>
                <option v-for="o in options?.executives || []" :key="o.value" :value="o.value">{{ o.label }}</option>
              </select>
            </label>
          </div>
          <label class="field">
            <span class="label">Client remarks</span>
            <textarea v-model="form.remarks" class="textarea" rows="3" maxlength="5000"></textarea>
          </label>
          <div v-if="lead.property" class="small mb-2">
            Last enquired about
            <RouterLink :to="{ name: 'property-detail', params: { slug: lead.property.slug } }" target="_blank">{{ lead.property.name }}</RouterLink>
          </div>
          <button class="btn btn-primary" :disabled="saving">{{ saving ? 'Saving…' : 'Save customer' }}</button>
        </form>

        <!-- Notes and history -->
        <div class="side">
          <form class="panel" @submit.prevent="addNote">
            <div class="panel-head"><h4>Add a note</h4></div>
            <div class="kinds">
              <label v-for="k in options?.note_kinds || []" :key="k.value" class="kind" :class="{ active: note.kind === k.value }">
                <input v-model="note.kind" type="radio" :value="k.value" />
                {{ KIND_ICON[k.value] }} {{ k.label }}
              </label>
            </div>
            <textarea
              v-model="note.body"
              class="textarea"
              rows="4"
              maxlength="5000"
              placeholder="What was discussed, what the customer needs, what happens next"
            ></textarea>
            <label class="field mt-1">
              <span class="label">Next follow-up (optional)</span>
              <input v-model="note.next_follow_up_at" class="input" type="datetime-local" />
            </label>
            <button class="btn btn-primary" :disabled="savingNote || !note.body.trim()">
              {{ savingNote ? 'Saving…' : 'Save note' }}
            </button>
          </form>

          <div class="panel">
            <div class="tabs mb-2">
              <button class="tab" :class="{ active: historyTab === 'notes' }" @click="historyTab = 'notes'">
                History ({{ lead.notes.length }})
              </button>
              <button class="tab" :class="{ active: historyTab === 'enquiries' }" @click="historyTab = 'enquiries'">
                Enquiries ({{ lead.enquiries.length }})
              </button>
            </div>

            <ul v-if="historyTab === 'notes'" class="timeline">
              <li v-if="!lead.notes.length" class="muted small">No notes yet.</li>
              <li v-for="n in lead.notes" :key="n.id" :class="{ system: n.kind === 'SYSTEM' }">
                <span class="icon">{{ KIND_ICON[n.kind] || '✎' }}</span>
                <div>
                  <div class="tiny muted">
                    {{ formatDateTime(n.created_at) }} · {{ n.author_name }}
                    <template v-if="n.kind !== 'SYSTEM'"> · {{ (options?.note_kinds || []).find((k) => k.value === n.kind)?.label || n.kind }}</template>
                  </div>
                  <div class="small body">{{ n.body }}</div>
                </div>
              </li>
            </ul>

            <ul v-else class="timeline">
              <li v-for="e in lead.enquiries" :key="e.id">
                <span class="icon">✉</span>
                <div>
                  <div class="tiny muted">{{ formatDateTime(e.created_at) }} · {{ SOURCE_LABELS[e.source] || e.source }}</div>
                  <div class="small body">
                    <template v-if="e.property">{{ e.property.name }}. </template>
                    <template v-if="e.requirement">{{ e.requirement }}. </template>
                    <template v-if="e.budget">Budget {{ e.budget }}. </template>
                    <template v-if="e.location">{{ e.location }}. </template>
                    {{ e.message }}
                    <span v-if="e.page" class="muted">(on {{ e.page }})</span>
                  </div>
                </div>
              </li>
            </ul>
          </div>
        </div>
      </div>
    </template>
  </div>
</template>

<style scoped>
.lead-code { font-size: 1rem; font-weight: 600; }
.layout { display: grid; grid-template-columns: minmax(0, 1.4fr) minmax(0, 1fr); gap: 16px; align-items: start; }
.side { display: flex; flex-direction: column; gap: 16px; }
.pipeline { display: flex; flex-wrap: wrap; gap: 6px; padding: 10px; margin-bottom: 6px; }
.step {
  flex: 1; min-width: 100px; padding: 8px 10px; border: 1px solid var(--ink-200); border-radius: var(--radius-sm);
  background: var(--white); font-weight: 600; font-size: 0.82rem; color: var(--ink-600); cursor: pointer;
}
.step.done { background: var(--success-100); color: var(--success-600); border-color: var(--success-100); }
.step.chosen { outline: 2px solid var(--brand-700, #1f4e8c); outline-offset: 1px; }
.step.lost { flex: 0 0 auto; }
.step.lost.chosen { background: var(--ink-100); }
.kinds { display: flex; flex-wrap: wrap; gap: 6px; margin-bottom: 8px; }
.kind { padding: 5px 10px; border: 1px solid var(--ink-200); border-radius: 999px; font-size: 0.8rem; cursor: pointer; }
.kind input { display: none; }
.kind.active { background: var(--brand-800); color: var(--white); border-color: var(--brand-800); }
.tabs { display: inline-flex; gap: 4px; padding: 4px; background: var(--ink-100); border-radius: var(--radius); }
.tab { padding: 6px 12px; border: 0; border-radius: var(--radius-sm); background: none; font-weight: 600; color: var(--ink-600); cursor: pointer; }
.tab.active { background: var(--white); color: var(--brand-800); box-shadow: var(--shadow-sm); }
.timeline { list-style: none; margin: 0; padding: 0; display: flex; flex-direction: column; gap: 12px; max-height: 560px; overflow-y: auto; }
.timeline li { display: grid; grid-template-columns: 24px 1fr; gap: 8px; }
.timeline .icon { text-align: center; }
.timeline .body { white-space: pre-line; margin-top: 2px; }
.timeline li.system .body { color: var(--ink-600); }
@media (max-width: 960px) {
  .layout { grid-template-columns: 1fr; }
}
</style>
