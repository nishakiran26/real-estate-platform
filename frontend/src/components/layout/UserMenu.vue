<script setup>
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import NestSpaceId from '@/components/common/NestSpaceId.vue'

/**
 * The signed-in person's initials, top right. Clicking them opens a menu with
 * their name, email, account type and permanent NestSpace ID, then the pages
 * for that kind of account, then Log out. Used on the public site and in
 * every dashboard.
 */
const auth = useAuthStore()
const route = useRoute()
const router = useRouter()

const open = ref(false)
const root = ref(null)

// The account's other types, each with its own ID (a client who later lists
// a flat keeps the client ID as well).
const otherTypes = computed(() => auth.accountTypes.filter((t) => t.type !== auth.accountType && t.nestspace_id))

// Each kind of account gets its own menu.
const links = computed(() => {
  const type = auth.accountType
  if (type === 'ADMIN') {
    return [
      { label: 'Account details', to: { name: 'admin-account' }, icon: '👤' },
      { label: 'Admin dashboard', to: { name: 'admin-dashboard' }, icon: '▦' },
      { label: 'Employees', to: { name: 'admin-employees' }, icon: '🪪' },
      { label: 'All users', to: { name: 'admin-users' }, icon: '☺' },
    ]
  }
  if (type === 'EMPLOYEE') {
    return [
      { label: 'Account details', to: { name: 'admin-account' }, icon: '👤' },
      { label: 'My work area', to: auth.homeRoute, icon: '▦' },
    ]
  }
  if (type === 'BROKER' || type === 'OWNER' || type === 'BUILDER') {
    const items = [
      { label: 'Account details', to: { name: 'client-settings' }, icon: '👤' },
      { label: 'My dashboard', to: { name: 'client-dashboard' }, icon: '▦' },
      { label: type === 'BUILDER' ? 'My projects' : 'My listings', to: { name: 'client-properties' }, icon: '⌂' },
      { label: 'Post a property', to: { name: 'client-property-new' }, icon: '＋' },
      { label: 'My leads', to: { name: 'client-leads' }, icon: '✉' },
      {
        label: type === 'BUILDER' ? 'Company profile' : type === 'BROKER' ? 'Business profile' : 'My profile',
        to: { name: 'client-profile' },
        icon: '🏢',
      },
    ]
    if (auth.isCustomer) items.push({ label: 'My shortlisted properties', to: { name: 'customer-saved' }, icon: '♥' })
    return items
  }
  return [
    { label: 'Account details', to: { name: 'customer-profile' }, icon: '👤' },
    { label: 'My dashboard', to: { name: 'customer-dashboard' }, icon: '▦' },
    { label: 'My shortlisted properties', to: { name: 'customer-saved' }, icon: '♥' },
    { label: 'My preferences', to: { name: 'customer-preferences' }, icon: '⚙' },
  ]
})

function close() {
  open.value = false
}
function onDocumentClick(event) {
  if (open.value && root.value && !root.value.contains(event.target)) close()
}
function onKey(event) {
  if (event.key === 'Escape') close()
}
onMounted(() => {
  document.addEventListener('click', onDocumentClick)
  document.addEventListener('keydown', onKey)
})
onBeforeUnmount(() => {
  document.removeEventListener('click', onDocumentClick)
  document.removeEventListener('keydown', onKey)
})
watch(() => route.fullPath, close)

async function logout() {
  close()
  await auth.logout()
  router.push({ name: 'home' })
}
</script>

<template>
  <div ref="root" class="user-menu">
    <button
      type="button"
      class="avatar"
      :aria-expanded="open"
      aria-haspopup="menu"
      :title="auth.displayName"
      @click="open = !open"
    >
      {{ auth.initials }}
    </button>

    <div v-if="open" class="menu" role="menu">
      <div class="menu-head">
        <span class="avatar avatar-lg" aria-hidden="true">{{ auth.initials }}</span>
        <div class="who">
          <strong class="truncate">{{ auth.displayName }}</strong>
          <span class="tiny muted truncate">{{ auth.user?.email || auth.user?.mobile }}</span>
          <span class="tiny role" data-test="account-label">{{ auth.accountLabel }}</span>
        </div>
      </div>
      <div v-if="auth.nestspaceId" class="menu-id">
        <span class="tiny muted">NestSpace ID</span>
        <NestSpaceId :id="auth.nestspaceId" compact />
        <span v-for="t in otherTypes" :key="t.type" class="tiny muted other-id">
          {{ t.label }}: <strong>{{ t.nestspace_id }}</strong>
        </span>
      </div>

      <RouterLink v-for="item in links" :key="item.label" :to="item.to" class="menu-item" role="menuitem">
        <span class="icon" aria-hidden="true">{{ item.icon }}</span>{{ item.label }}
      </RouterLink>

      <button type="button" class="menu-item logout" role="menuitem" @click="logout">
        <span class="icon" aria-hidden="true">⏻</span>Log out
      </button>
    </div>
  </div>
</template>

<style scoped>
.user-menu { position: relative; }
.avatar {
  width: 36px;
  height: 36px;
  display: grid;
  place-items: center;
  border-radius: 50%;
  border: 1px solid var(--ink-200);
  background: var(--brand-50);
  color: var(--brand-800);
  font-weight: 700;
  font-size: 0.82rem;
  cursor: pointer;
}
button.avatar:hover,
button.avatar[aria-expanded='true'] { background: var(--brand-100); border-color: var(--brand-300, var(--ink-300)); }
.avatar-lg { width: 42px; height: 42px; flex: none; cursor: default; }

.menu {
  position: absolute;
  top: calc(100% + 8px);
  right: 0;
  z-index: 60;
  width: 280px;
  /* On a phone the menu must not run off the left edge. */
  max-width: calc(100vw - 24px);
  max-height: calc(100vh - 80px);
  overflow-y: auto;
  background: var(--white);
  border: 1px solid var(--ink-200);
  border-radius: var(--radius);
  box-shadow: var(--shadow-lg);
  padding: 6px;
  display: flex;
  flex-direction: column;
}
.menu-head {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 10px 10px 12px;
  border-bottom: 1px solid var(--ink-100);
  margin-bottom: 4px;
}
.who { display: flex; flex-direction: column; min-width: 0; line-height: 1.3; }
.menu-id {
  display: flex;
  flex-direction: column;
  gap: 4px;
  padding: 2px 10px 10px;
  border-bottom: 1px solid var(--ink-100);
  margin-bottom: 4px;
}
.other-id strong { color: var(--ink-700); }
.role { color: var(--brand-700, var(--brand-800)); font-weight: 600; }
.menu-item {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 9px 10px;
  border-radius: var(--radius-sm);
  color: var(--ink-700);
  font-size: 0.88rem;
  font-weight: 500;
  text-align: left;
  background: none;
  border: 0;
  cursor: pointer;
  text-decoration: none;
}
.menu-item:hover { background: var(--ink-100); color: var(--brand-800); }
.icon { width: 18px; text-align: center; }
.logout { margin-top: 4px; border-top: 1px solid var(--ink-100); border-radius: 0 0 var(--radius-sm) var(--radius-sm); color: var(--danger-600); }
.logout:hover { background: var(--danger-100, var(--ink-100)); color: var(--danger-600); }
</style>
