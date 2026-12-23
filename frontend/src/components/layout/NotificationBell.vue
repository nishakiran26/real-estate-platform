<script setup>
import { onBeforeUnmount, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { useCrmStore } from '@/stores/crm'
import { relativeTime } from '@/utils/format'

/**
 * The administrator's notifications: new enquiries, follow-ups that have come
 * due, leads assigned to them and Google Sheets problems.
 */
const crm = useCrmStore()
const router = useRouter()
const open = ref(false)
const root = ref(null)

async function openNotification(n) {
  open.value = false
  await crm.markRead(n)
  if (n.link) router.push(n.link)
}

function onDocumentClick(event) {
  if (open.value && root.value && !root.value.contains(event.target)) open.value = false
}

onMounted(() => document.addEventListener('click', onDocumentClick))
onBeforeUnmount(() => document.removeEventListener('click', onDocumentClick))
</script>

<template>
  <div ref="root" class="bell-wrap">
    <button
      class="bell"
      type="button"
      :aria-label="`Notifications${crm.unreadNotifications ? `, ${crm.unreadNotifications} unread` : ''}`"
      @click="open = !open"
    >
      <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M12 22a2.5 2.5 0 0 0 2.45-2h-4.9A2.5 2.5 0 0 0 12 22zm7-6V11a7 7 0 0 0-5.5-6.84V3.5a1.5 1.5 0 0 0-3 0v.66A7 7 0 0 0 5 11v5l-2 2v1h18v-1z"/></svg>
      <span v-if="crm.unreadNotifications" class="dot">{{ crm.unreadNotifications > 9 ? '9+' : crm.unreadNotifications }}</span>
    </button>

    <div v-if="open" class="menu" role="menu">
      <div class="menu-head">
        <strong class="small">Notifications</strong>
        <button v-if="crm.unreadNotifications" class="link tiny" type="button" @click="crm.markAllRead()">Mark all read</button>
      </div>
      <p v-if="!crm.notifications.length" class="muted small empty">Nothing yet.</p>
      <button
        v-for="n in crm.notifications"
        :key="n.id"
        type="button"
        class="item"
        :class="{ unread: !n.read_at }"
        @click="openNotification(n)"
      >
        <strong class="small">{{ n.title }}</strong>
        <span class="tiny muted">{{ n.message }}</span>
        <span class="tiny muted">{{ relativeTime(n.created_at) }}</span>
      </button>
    </div>
  </div>
</template>

<style scoped>
.bell-wrap { position: relative; margin-right: 12px; }
.bell {
  position: relative; width: 38px; height: 38px; border-radius: 50%; border: 1px solid var(--ink-200);
  background: var(--white); display: grid; place-items: center; cursor: pointer;
}
.bell svg { width: 19px; height: 19px; fill: var(--ink-600); }
.dot {
  position: absolute; top: -4px; right: -4px; min-width: 18px; height: 18px; padding: 0 5px; border-radius: 999px;
  background: var(--danger-600); color: var(--white); font-size: 0.68rem; font-weight: 700; display: grid; place-items: center;
}
.menu {
  position: absolute; right: 0; top: 46px; width: min(360px, 90vw); max-height: 70vh; overflow-y: auto;
  background: var(--white); border: 1px solid var(--ink-200); border-radius: var(--radius-lg); box-shadow: var(--shadow-lg, 0 10px 30px rgba(0,0,0,.12));
  z-index: 50;
}
.menu-head { display: flex; justify-content: space-between; align-items: center; padding: 12px 14px; border-bottom: 1px solid var(--ink-100); }
.link { background: none; border: 0; color: var(--brand-700, #1f4e8c); cursor: pointer; font-weight: 600; }
.empty { padding: 14px; margin: 0; }
.item {
  display: flex; flex-direction: column; gap: 2px; width: 100%; text-align: left; padding: 10px 14px;
  border: 0; border-bottom: 1px solid var(--ink-100); background: none; cursor: pointer;
}
.item:hover { background: var(--ink-50); }
.item.unread { background: var(--accent-100); }
</style>
