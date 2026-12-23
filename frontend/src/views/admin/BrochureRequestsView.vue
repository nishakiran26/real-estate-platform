<script setup>
import { onMounted, ref } from 'vue'
import { adminApi } from '@/services/api'
import { formatDateTime } from '@/utils/format'
import EmptyState from '@/components/feedback/EmptyState.vue'
import PaginationBar from '@/components/common/PaginationBar.vue'

/** Who asked for which brochure, whether they verified, and how often they downloaded it. */
const items = ref([])
const meta = ref(null)
const error = ref('')
const verified = ref('')
const search = ref('')

async function load(page = 1) {
  error.value = ''
  try {
    const res = await adminApi.brochureRequests({ page, per_page: 25, verified: verified.value, q: search.value })
    items.value = res.data || []
    meta.value = res.meta || null
  } catch (err) {
    error.value = err.message
  }
}
onMounted(() => load())
</script>

<template>
  <div>
    <div v-if="error" class="alert alert-error mb-2">{{ error }}</div>
    <p class="muted small">
      Brochures are released only after the visitor verifies their email with a code. Every request
      is logged here.
    </p>
    <div class="toolbar panel mb-2">
      <input v-model="search" class="input" type="search" placeholder="Search by name or email" @keyup.enter="load(1)" />
      <select v-model="verified" class="select" @change="load(1)">
        <option value="">All requests</option>
        <option value="true">Verified</option>
        <option value="false">Not verified</option>
      </select>
      <button class="btn btn-outline" @click="load(1)">Apply</button>
    </div>
    <EmptyState v-if="!items.length" icon="📘" title="No brochure requests yet" />
    <div v-else class="table-wrap">
      <table class="table">
        <thead><tr><th>Person</th><th>Project</th><th>Requested</th><th>Verified</th><th class="num">Downloads</th></tr></thead>
        <tbody>
          <tr v-for="item in items" :key="item.id">
            <td><strong>{{ item.name }}</strong><div class="tiny"><a :href="`mailto:${item.email}`">{{ item.email }}</a></div></td>
            <td class="small">
              <RouterLink :to="{ name: 'admin-property-detail', params: { id: item.property_id } }">{{ item.property_name }}</RouterLink>
            </td>
            <td class="tiny muted">{{ formatDateTime(item.created_at) }}</td>
            <td>
              <span class="badge" :class="item.verified ? 'badge-success' : 'badge-neutral'">{{ item.verified ? 'Verified' : 'Not verified' }}</span>
            </td>
            <td class="num">
              {{ item.download_count }}
              <div v-if="item.last_download_at" class="tiny muted">{{ formatDateTime(item.last_download_at) }}</div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
    <PaginationBar :meta="meta" @change="load" />
  </div>
</template>

<style scoped>
.toolbar { display: flex; gap: 10px; padding: 12px; }
</style>
