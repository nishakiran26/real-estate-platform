<script setup>
import { computed, onMounted, reactive, ref } from 'vue'
import EmptyState from '@/components/feedback/EmptyState.vue'
import { publicApi } from '@/services/api'
import { useAsync, useSubmit } from '@/composables/useAsync'
import { useSeo } from '@/composables/useSeo'
import { APP_NAME, CONSENT_NOTICE } from '@/utils/site'

/**
 * Career page. Vacancies are added by the administrator; none are invented.
 * Anyone can apply, for a listed vacancy or as a general application.
 */
const { setMeta } = useSeo()
setMeta({ title: 'Career', description: `Work with ${APP_NAME} in Pune.` })

const jobs = useAsync(() => publicApi.careers(), { initial: [] })
onMounted(jobs.run)

const MAX_MB = 5
const form = reactive({ job_id: '', name: '', mobile: '', email: '', message: '' })
const resume = ref(null)
const fileError = ref('')
const done = ref(false)
const formEl = ref(null)

const selectedJob = computed(() => (jobs.data.value || []).find((j) => String(j.id) === String(form.job_id)))

function pick(event) {
  fileError.value = ''
  const file = event.target.files?.[0] || null
  if (file && file.size > MAX_MB * 1024 * 1024) {
    fileError.value = `The resume must be ${MAX_MB} MB or smaller.`
    event.target.value = ''
    resume.value = null
    return
  }
  if (file && !/\.(pdf|docx?)$/i.test(file.name)) {
    fileError.value = 'Upload the resume as a PDF or Word document.'
    event.target.value = ''
    resume.value = null
    return
  }
  resume.value = file
}

function applyFor(job) {
  form.job_id = String(job.id)
  formEl.value?.scrollIntoView({ behavior: 'smooth', block: 'start' })
}

const apply = useSubmit(
  () => {
    if (!resume.value) throw new Error('Please attach your resume (PDF or Word).')
    return publicApi.applyForJob(
      {
        job_id: form.job_id || undefined,
        name: form.name.trim(),
        mobile: form.mobile.trim(),
        email: form.email.trim(),
        message: form.message.trim(),
      },
      resume.value,
    )
  },
  {
    onSuccess: () => {
      done.value = true
    },
  },
)
</script>

<template>
  <div class="container section">
    <h1>Career</h1>
    <p class="muted lead">Interested in working with {{ APP_NAME }}? See our open positions below.</p>

    <div class="layout">
      <section>
        <h2>Open positions</h2>
        <div v-if="jobs.loading.value" class="muted">Loading…</div>
        <EmptyState
          v-else-if="!(jobs.data.value || []).length"
          title="No open positions right now"
          message="You can still send us your resume and we will contact you when a suitable role opens."
        />
        <article v-for="job in jobs.data.value || []" :key="job.id" class="panel job">
          <h3>{{ job.title }}</h3>
          <p class="tiny muted mb-1">
            <span v-if="job.location">{{ job.location }}</span>
            <span v-if="job.location && job.employment_type"> · </span>
            <span v-if="job.employment_type">{{ job.employment_type }}</span>
            <template v-if="job.salary"> · {{ job.salary }}</template>
          </p>
          <p class="pre">{{ job.description }}</p>
          <template v-if="job.eligibility">
            <h4>Eligibility / experience</h4>
            <p class="pre">{{ job.eligibility }}</p>
          </template>
          <button class="btn btn-primary btn-sm" @click="applyFor(job)">Apply for this role</button>
        </article>
      </section>

      <aside ref="formEl" class="panel form-card">
        <h2>Apply</h2>
        <div v-if="done" class="alert alert-success" role="status">
          Thank you, {{ form.name.split(' ')[0] }}. Your application has been received. Our team will
          contact you if your profile matches a role.
        </div>
        <form v-else novalidate @submit.prevent="apply.submit()">
          <div v-if="apply.error.value" class="alert alert-error mb-2">{{ apply.error.value }}</div>

          <label class="field">
            <span class="label">Position</span>
            <select v-model="form.job_id" class="select">
              <option value="">General application</option>
              <option v-for="job in jobs.data.value || []" :key="job.id" :value="String(job.id)">{{ job.title }}</option>
            </select>
            <span v-if="selectedJob?.location" class="field-hint">{{ selectedJob.location }}</span>
          </label>

          <label class="field">
            <span class="label">Full name <span class="req">*</span></span>
            <input v-model="form.name" class="input" :class="{ 'input-error': apply.fieldErrors.value.name }" required autocomplete="name" />
            <span v-if="apply.fieldErrors.value.name" class="field-error">{{ apply.fieldErrors.value.name }}</span>
          </label>
          <label class="field">
            <span class="label">Mobile number <span class="req">*</span></span>
            <input v-model="form.mobile" class="input" :class="{ 'input-error': apply.fieldErrors.value.mobile }" type="tel" inputmode="tel" required autocomplete="tel" placeholder="10-digit mobile number" />
            <span v-if="apply.fieldErrors.value.mobile" class="field-error">{{ apply.fieldErrors.value.mobile }}</span>
          </label>
          <label class="field">
            <span class="label">Email <span class="req">*</span></span>
            <input v-model="form.email" class="input" :class="{ 'input-error': apply.fieldErrors.value.email }" type="email" required autocomplete="email" />
            <span v-if="apply.fieldErrors.value.email" class="field-error">{{ apply.fieldErrors.value.email }}</span>
          </label>
          <label class="field">
            <span class="label">Resume / CV <span class="req">*</span></span>
            <input class="input" type="file" accept=".pdf,.doc,.docx,application/pdf" @change="pick" />
            <span class="field-hint">PDF or Word, up to {{ MAX_MB }} MB.</span>
            <span v-if="fileError" class="field-error">{{ fileError }}</span>
          </label>
          <label class="field">
            <span class="label">Message <span class="muted">(optional)</span></span>
            <textarea v-model="form.message" class="textarea" maxlength="3000"></textarea>
          </label>

          <button class="btn btn-accent btn-block" type="submit" :disabled="apply.submitting.value">
            {{ apply.submitting.value ? 'Sending…' : 'Submit application' }}
          </button>
          <p class="tiny muted mt-1 mb-0">{{ CONSENT_NOTICE }}</p>
        </form>
      </aside>
    </div>
  </div>
</template>

<style scoped>
.lead { max-width: 640px; }
.layout { display: grid; grid-template-columns: minmax(0, 1fr) 400px; gap: 28px; align-items: start; margin-top: 16px; }
.job { padding: 20px; margin-bottom: 14px; }
.job h3 { margin: 0 0 4px; }
.job h4 { font-size: 0.9rem; margin: 10px 0 4px; }
.pre { white-space: pre-line; }
.form-card { padding: 22px; scroll-margin-top: 90px; }
.form-card h2 { margin-top: 0; font-size: 1.2rem; }
@media (max-width: 900px) {
  .layout { grid-template-columns: 1fr; }
}
</style>
