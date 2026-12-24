<script setup>
import { onMounted, reactive, ref } from 'vue'
import { useRoute } from 'vue-router'
import { adminApi } from '@/services/api'
import { useUiStore } from '@/stores/ui'
import { formatDateTime } from '@/utils/format'
import EmptyState from '@/components/feedback/EmptyState.vue'
import PaginationBar from '@/components/common/PaginationBar.vue'
import WordCounter from '@/components/common/WordCounter.vue'
import { MIN_WORDS, wordCount } from '@/utils/words'

/** Vacancies shown on the Career page, and the applications sent in. */
const ui = useUiStore()
const route = useRoute()
const tab = ref(route.query.tab === 'applications' ? 'applications' : 'vacancies')

// --- Vacancies --------------------------------------------------------------
const jobs = ref([])
const editing = ref(null) // null | 'new' | job id
const blank = () => ({ title: '', description: '', eligibility: '', location: 'Pune', employment_type: '', salary: '', status: 'OPEN', display_order: 0 })
const job = reactive(blank())
const savingJob = ref(false)
// An older vacancy whose description is left as it was is not held to the
// minimum; a new or changed one is (the server checks the same).
const originalDescription = ref('')

async function loadJobs() {
  try {
    jobs.value = (await adminApi.jobs()).data || []
  } catch (err) {
    ui.error(err.message)
  }
}

function edit(item) {
  Object.assign(job, blank(), item || {})
  originalDescription.value = item?.description || ''
  editing.value = item ? item.id : 'new'
}

async function saveJob() {
  const words = wordCount(job.description)
  const changed = editing.value === 'new' || String(job.description || '').trim() !== originalDescription.value.trim()
  if (changed && words < MIN_WORDS.job) {
    ui.error(`Role description: please write at least ${MIN_WORDS.job} words (${words} written).`)
    return
  }
  savingJob.value = true
  try {
    const payload = { ...job, display_order: Number(job.display_order) || 0 }
    if (editing.value === 'new') await adminApi.createJob(payload)
    else await adminApi.updateJob(editing.value, payload)
    ui.success('Vacancy saved')
    editing.value = null
    await loadJobs()
  } catch (err) {
    ui.error(err.message)
  } finally {
    savingJob.value = false
  }
}

async function setOpen(item, open) {
  try {
    await adminApi.updateJob(item.id, { ...item, status: open ? 'OPEN' : 'CLOSED' })
    await loadJobs()
  } catch (err) {
    ui.error(err.message)
  }
}

async function remove(item) {
  const ok = await ui.confirm({ title: `Delete ${item.title}?`, message: 'Applications already received are kept.', danger: true, confirmLabel: 'Delete' })
  if (!ok) return
  try {
    await adminApi.deleteJob(item.id)
    await loadJobs()
  } catch (err) {
    ui.error(err.message)
  }
}

// --- Applications -------------------------------------------------------------
const apps = ref([])
const appsMeta = ref(null)
const appStatus = ref('')
const STATUSES = ['NEW', 'SHORTLISTED', 'REJECTED', 'HIRED']
const STATUS_VARIANT = { NEW: 'warning', SHORTLISTED: 'info', REJECTED: 'neutral', HIRED: 'success' }

async function loadApps(page = 1) {
  try {
    const res = await adminApi.jobApplications({ page, per_page: 25, status: appStatus.value })
    apps.value = res.data || []
    appsMeta.value = res.meta || null
  } catch (err) {
    ui.error(err.message)
  }
}

async function setAppStatus(app, status) {
  const previous = app.status
  app.status = status
  try {
    await adminApi.updateJobApplication(app.id, { status, remarks: app.remarks || '' })
  } catch (err) {
    app.status = previous
    ui.error(err.message)
  }
}

async function downloadResume(app) {
  try {
    const blob = await adminApi.resume(app.id)
    const url = URL.createObjectURL(blob instanceof Blob ? blob : blob.data)
    const a = document.createElement('a')
    a.href = url
    a.download = app.resume_name || 'resume'
    a.click()
    setTimeout(() => URL.revokeObjectURL(url), 5000)
  } catch (err) {
    ui.error(err.message || 'Could not download the resume')
  }
}

onMounted(() => {
  loadJobs()
  loadApps()
})
</script>

<template>
  <div>
    <div class="tabs mb-2">
      <button class="btn btn-sm" :class="tab === 'vacancies' ? 'btn-primary' : 'btn-outline'" @click="tab = 'vacancies'">Vacancies</button>
      <button class="btn btn-sm" :class="tab === 'applications' ? 'btn-primary' : 'btn-outline'" @click="tab = 'applications'">
        Applications <span v-if="appsMeta?.total">({{ appsMeta.total }})</span>
      </button>
    </div>

    <template v-if="tab === 'vacancies'">
      <div class="row-between mb-2">
        <p class="muted small mb-0">Open vacancies are listed on the Career page. Salary is shown only if you enter it.</p>
        <button class="btn btn-primary btn-sm" @click="edit(null)">Add vacancy</button>
      </div>

      <form v-if="editing" class="panel mb-2" @submit.prevent="saveJob">
        <div class="form-grid">
          <label class="field"><span class="label">Title <span class="req">*</span></span><input v-model="job.title" class="input" required maxlength="200" /></label>
          <label class="field"><span class="label">Location</span><input v-model="job.location" class="input" maxlength="200" /></label>
          <label class="field"><span class="label">Employment type</span><input v-model="job.employment_type" class="input" placeholder="Full-time, part-time, internship…" maxlength="50" /></label>
          <label class="field"><span class="label">Salary (optional)</span><input v-model="job.salary" class="input" maxlength="100" /></label>
          <label class="field"><span class="label">Status</span>
            <select v-model="job.status" class="select"><option value="OPEN">Open</option><option value="CLOSED">Closed</option></select>
          </label>
          <label class="field"><span class="label">Display order</span><input v-model="job.display_order" class="input" type="number" min="0" /></label>
        </div>
        <label class="field"><span class="label">Role description <span class="req">*</span> <span class="tiny muted">(minimum {{ MIN_WORDS.job }} words)</span></span><textarea v-model="job.description" class="textarea" rows="4" required></textarea><WordCounter :text="job.description" :min="MIN_WORDS.job" /></label>
        <label class="field"><span class="label">Eligibility / experience</span><textarea v-model="job.eligibility" class="textarea" rows="3"></textarea></label>
        <div class="row">
          <button class="btn btn-primary" type="submit" :disabled="savingJob">{{ savingJob ? 'Saving…' : 'Save vacancy' }}</button>
          <button class="btn btn-ghost" type="button" @click="editing = null">Cancel</button>
        </div>
      </form>

      <EmptyState v-if="!jobs.length" icon="💼" title="No vacancies yet" message="Add one when there is a real opening. The Career page still accepts general applications." />
      <div v-else class="table-wrap">
        <table class="table">
          <thead><tr><th>Title</th><th>Location / type</th><th>Status</th><th></th></tr></thead>
          <tbody>
            <tr v-for="item in jobs" :key="item.id">
              <td><strong>{{ item.title }}</strong><div v-if="item.salary" class="tiny muted">{{ item.salary }}</div></td>
              <td class="small">{{ item.location }}<span v-if="item.employment_type"> · {{ item.employment_type }}</span></td>
              <td><span class="badge" :class="item.status === 'OPEN' ? 'badge-success' : 'badge-neutral'">{{ item.status === 'OPEN' ? 'Open' : 'Closed' }}</span></td>
              <td class="row-wrap">
                <button class="btn btn-outline btn-sm" @click="edit(item)">Edit</button>
                <button class="btn btn-outline btn-sm" @click="setOpen(item, item.status !== 'OPEN')">{{ item.status === 'OPEN' ? 'Close' : 'Reopen' }}</button>
                <button class="btn btn-ghost btn-sm" @click="remove(item)">Delete</button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </template>

    <template v-else>
      <div class="toolbar panel mb-2">
        <select v-model="appStatus" class="select" @change="loadApps(1)">
          <option value="">All statuses</option>
          <option v-for="s in STATUSES" :key="s" :value="s">{{ s.charAt(0) + s.slice(1).toLowerCase() }}</option>
        </select>
      </div>
      <EmptyState v-if="!apps.length" icon="📄" title="No applications yet" />
      <div v-else class="table-wrap">
        <table class="table">
          <thead><tr><th>Applicant</th><th>Position</th><th>Received</th><th>Resume</th><th>Status</th></tr></thead>
          <tbody>
            <tr v-for="app in apps" :key="app.id">
              <td>
                <strong>{{ app.name }}</strong>
                <div class="tiny"><a :href="`tel:${app.mobile}`">{{ app.mobile }}</a> · <a :href="`mailto:${app.email}`">{{ app.email }}</a></div>
                <div v-if="app.message" class="tiny muted message">{{ app.message }}</div>
              </td>
              <td class="small">{{ app.job_title }}</td>
              <td class="tiny muted">{{ formatDateTime(app.created_at) }}</td>
              <td><button v-if="app.has_resume" class="btn btn-outline btn-sm" @click="downloadResume(app)">Download</button></td>
              <td>
                <select class="select select-sm" :value="app.status" @change="setAppStatus(app, $event.target.value)">
                  <option v-for="s in STATUSES" :key="s" :value="s">{{ s.charAt(0) + s.slice(1).toLowerCase() }}</option>
                </select>
                <span class="badge mt-1" :class="`badge-${STATUS_VARIANT[app.status] || 'neutral'}`">{{ app.status }}</span>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <PaginationBar :meta="appsMeta" @change="loadApps" />
    </template>
  </div>
</template>

<style scoped>
.tabs { display: flex; gap: 8px; }
.toolbar { display: flex; gap: 10px; padding: 12px; }
.message { max-width: 360px; white-space: pre-line; }
</style>
