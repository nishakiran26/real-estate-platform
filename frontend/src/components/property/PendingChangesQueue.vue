<script setup>
import { onMounted, ref } from 'vue'
import { adminApi } from '@/services/api'
import { formatDateTime, humanise } from '@/utils/format'

/** Live listings whose owners changed them; the changes wait for approval. */
const rows = ref([])
const total = ref(0)
const loading = ref(true)
const error = ref('')

async function load() {
  loading.value = true
  try {
    const res = await adminApi.pendingRevisions({ per_page: 50 })
    rows.value = res.data || []
    total.value = res.meta?.total ?? rows.value.length
  } catch (err) {
    error.value = err.message
  } finally {
    loading.value = false
  }
}
onMounted(load)
</script>

<template>
  <section v-if="loading || error || rows.length" class="panel mb-3 pending-queue">
    <div class="panel-head">
      <h3>Changes to live listings <span v-if="total" class="badge badge-warning">{{ total }}</span></h3>
      <span class="tiny muted">The website keeps the approved version until you approve the changes.</span>
    </div>
    <div v-if="error" class="alert alert-error">{{ error }}</div>
    <div v-else-if="loading" class="skeleton" style="height: 60px"></div>
    <ul v-else class="queue">
      <li v-for="row in rows" :key="row.id">
        <div class="grow">
          <RouterLink :to="{ name: 'admin-property-detail', params: { id: row.property_id } }" class="name">
            {{ row.property_name }}
          </RouterLink>
          <div class="tiny muted">
            {{ row.locality }}{{ row.city ? `, ${row.city}` : '' }} · {{ humanise(row.purpose) }} ·
            {{ row.posted_by || humanise(row.posted_by_type) }} · updated {{ formatDateTime(row.updated_at) }}
          </div>
          <div class="tiny fields">
            Changed: {{ row.changes.map((c) => c.field).join(', ') || 'photos' }}
          </div>
        </div>
        <RouterLink :to="{ name: 'admin-property-detail', params: { id: row.property_id } }" class="btn btn-outline btn-sm">
          Review changes
        </RouterLink>
      </li>
    </ul>
  </section>
</template>

<style scoped>
.queue { list-style: none; margin: 0; padding: 0; }
.queue li { display: flex; align-items: center; gap: 12px; padding: 10px 0; border-bottom: 1px solid var(--ink-100); }
.queue li:last-child { border-bottom: 0; }
.name { font-weight: 700; }
.fields { margin-top: 2px; color: var(--ink-700); }
</style>
