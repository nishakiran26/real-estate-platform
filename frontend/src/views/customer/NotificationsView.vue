<script setup>
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { customerApi } from '@/services/api'
import { relativeTime } from '@/utils/format'
import PaginationBar from '@/components/common/PaginationBar.vue'
import EmptyState from '@/components/feedback/EmptyState.vue'

/**
 * The buyer's notifications (visit updates, price drops, saved-search
 * matches), newest first. Opening one marks it read and follows its link.
 */
const router = useRouter()
const items = ref([])
const meta = ref(null)
const loading = ref(true)
const error = ref('')

async function load(page = 1) {
  loading.value = true
  error.value = ''
  try {
    const res = await customerApi.notifications({ page, per_page: 20 })
    items.value = res.data || []
    meta.value = res.meta || null
  } catch (err) {
    error.value = err.message || 'Could not load your notifications.'
  } finally {
    loading.value = false
  }
}

const unreadCount = () => items.value.filter((n) => !n.read_at).length

async function openNotification(n) {
  if (!n.read_at) {
    n.read_at = new Date().toISOString()
    customerApi.markNotificationRead(n.id).catch(() => {})
  }
  if (!n.link) return
  if (/^https?:\/\//i.test(n.link)) window.open(n.link, '_blank', 'noopener')
  else router.push(n.link)
}

async function markAllRead() {
  await customerApi.markAllNotificationsRead().catch(() => {})
  const now = new Date().toISOString()
  for (const n of items.value) if (!n.read_at) n.read_at = now
}

onMounted(() => load())
</script>

<template>
  <div>
    <div v-if="error" class="alert alert-error mb-2">{{ error }}</div>

    <div class="section-head">
      <div>
        <h2>Notifications</h2>
        <p>{{ meta?.total || 0 }} notification(s)</p>
      </div>
      <button v-if="unreadCount()" class="btn btn-outline btn-sm" type="button" @click="markAllRead">
        Mark all as read
      </button>
    </div>

    <div v-if="loading" class="skeleton" style="height: 220px"></div>

    <EmptyState
      v-else-if="!items.length"
      icon="🔔"
      title="No notifications yet"
      message="Updates on your visits, saved searches and shortlisted properties will appear here."
    />

    <ul v-else class="list">
      <li v-for="n in items" :key="n.id">
        <button type="button" class="item" :class="{ unread: !n.read_at, linked: n.link }" @click="openNotification(n)">
          <span v-if="!n.read_at" class="dot" aria-label="Unread"></span>
          <span class="text">
            <strong>{{ n.title }}</strong>
            <span v-if="n.message" class="small muted">{{ n.message }}</span>
            <span class="tiny muted">{{ relativeTime(n.created_at) }}</span>
          </span>
        </button>
      </li>
    </ul>

    <PaginationBar :meta="meta" @change="load" />
  </div>
</template>

<style scoped>
.list { list-style: none; margin: 0; padding: 0; display: flex; flex-direction: column; gap: 8px; }
.item {
  width: 100%;
  display: flex;
  align-items: flex-start;
  gap: 12px;
  padding: 14px 16px;
  text-align: left;
  background: var(--white);
  border: 1px solid var(--ink-200);
  border-radius: var(--radius-lg);
  cursor: default;
}
.item.linked { cursor: pointer; }
.item.linked:hover { border-color: var(--brand-500); }
.item.unread { background: var(--brand-50); border-color: var(--brand-100); }
.dot { width: 9px; height: 9px; margin-top: 6px; border-radius: 50%; background: var(--accent-600); flex-shrink: 0; }
.text { display: flex; flex-direction: column; gap: 3px; min-width: 0; }
</style>
