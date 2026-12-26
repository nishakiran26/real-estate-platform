<script setup>
import BrandLogo from '@/components/layout/BrandLogo.vue'
import NotificationBell from '@/components/layout/NotificationBell.vue'
import UserMenu from '@/components/layout/UserMenu.vue'
import CompareTray from '@/components/property/CompareTray.vue'
import BackButton from '@/components/common/BackButton.vue'
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { RouterView, useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { useCrmStore } from '@/stores/crm'
import { useUiStore } from '@/stores/ui'
import { usePropertyStore } from '@/stores/property'

const auth = useAuthStore()
const route = useRoute()
const router = useRouter()
const sidebarOpen = ref(false)
// Properties picked for comparison on the dashboard show in the same tray as
// on the public site, with its Compare button.
const properties = usePropertyStore()

// Back on every dashboard page but the start page; with no earlier page it
// goes to the start page of this account's dashboard.
const DASHBOARD_HOMES = ['admin-dashboard', 'client-dashboard', 'customer-dashboard']
const showBack = computed(() => !DASHBOARD_HOMES.includes(route.name))
const backFallback = computed(() => {
  const home = DASHBOARD_HOMES.find((name) => name.split('-')[0] === String(route.name || '').split('-')[0])
  return { name: home || 'home' }
})

/**
 * One shell serves all three consoles; the navigation is derived from the
 * caller's role, so a customer never sees a builder or admin link at all.
 */
// The administrator adds and edits listings with the same form owners use,
// under /client, so the admin menu stays up there too.
const inAdminConsole = computed(
  () => route.path.startsWith('/admin') || (auth.isAdmin && route.path.startsWith('/client')),
)

// An employee sees only the admin pages of the modules given to them.
function allowedInConsole(item) {
  if (auth.isAdmin) return true
  if (item.adminOnly) return false
  const meta = router.resolve({ name: item.name }).meta || {}
  if (meta.adminOnly) return false
  return !meta.module || auth.can(meta.module)
}

const sections = computed(() => {
  if (inAdminConsole.value) {
    return adminSections()
      .map((section) => ({ ...section, items: section.items.filter(allowedInConsole) }))
      .filter((section) => section.items.length)
  }
  return memberSections()
})

function adminSections() {
    return [
      {
        label: 'Overview',
        items: [
          { name: 'admin-dashboard', label: 'Dashboard', icon: '▤' },
          { name: 'admin-analytics', label: 'Analytics', icon: '◷' },
        ],
      },
      {
        label: 'Projects',
        items: [
          { name: 'admin-properties', query: { project: 'true' }, label: 'Projects', icon: '⌂' },
          { name: 'client-property-new', label: 'Add a project', icon: '＋', adminOnly: true },
        ],
      },
      {
        label: 'Property posts',
        items: [
          { name: 'admin-approvals', label: 'Waiting for approval', icon: '✓' },
          { name: 'admin-properties', query: { project: 'false' }, label: 'Owner & broker posts', icon: '⌂' },
          { name: 'admin-reports', label: 'Reported listings', icon: '⚠' },
        ],
      },
      {
        label: 'Customers & enquiries',
        items: [
          { name: 'admin-crm-enquiries', label: 'New enquiries', icon: '✉', badge: 'enquiries' },
          { name: 'admin-crm', label: 'Customers (CRM)', icon: '☺', badge: 'followups' },
          { name: 'admin-inquiries', label: 'Property enquiries', icon: '⌂' },
          { name: 'admin-brochures', label: 'Brochure downloads', icon: '📘' },
          { name: 'admin-careers', label: 'Careers', icon: '💼' },
        ],
      },
      {
        label: 'Users',
        items: [
          { name: 'admin-users', label: 'All users', icon: '☺' },
          { name: 'admin-clients', label: 'Owners, brokers & builders', icon: '⚒' },
          { name: 'admin-employees', label: 'Employees', icon: '🪪' },
        ],
      },
      {
        label: 'Platform',
        items: [
          { name: 'admin-locations', label: 'Cities & localities', icon: '⚑' },
          { name: 'admin-amenities', label: 'Amenities', icon: '❋' },
          { name: 'admin-content', label: 'Homepage content & pages', icon: '❐' },
          { name: 'admin-settings', label: 'Site settings', icon: '⚙' },
          { name: 'admin-audit', label: 'Audit log', icon: '⎗' },
        ],
      },
      {
        label: 'My account',
        items: [{ name: 'admin-account', label: 'Account details', icon: '👤' }],
      },
    ]
}

function memberSections() {
  if (route.path.startsWith('/client')) {
    return [
      {
        label: 'Overview',
        items: [{ name: 'client-dashboard', label: 'Dashboard', icon: '▤' }],
      },
      {
        label: 'Listings',
        items: [
          { name: 'client-properties', label: 'My listings', icon: '⌂' },
          { name: 'client-property-new', label: 'Post a property', icon: '＋' },
        ],
      },
      {
        label: 'Business',
        items: [
          { name: 'client-leads', label: 'Leads', icon: '✉' },
          { name: 'client-visits', label: 'Visit requests', icon: '📅' },
          { name: 'client-profile', label: 'Company profile', icon: '⚒' },
          { name: 'client-settings', label: 'Settings', icon: '⚙' },
        ],
      },
    ]
  }

  return [
    {
      label: 'My account',
      items: [
        { name: 'customer-dashboard', label: 'Dashboard', icon: '▤' },
        { name: 'customer-saved', label: 'Saved properties', icon: '♥' },
        { name: 'customer-visits', label: 'My visits', icon: '⌚' },
        { name: 'customer-saved-searches', label: 'Saved searches', icon: '🔔' },
        { name: 'customer-recent', label: 'Recently viewed', icon: '◷' },
        { name: 'customer-notifications', label: 'Notifications', icon: '✉' },
      ],
    },
    // The dashboard follows what the customer said they are here for, so both
    // catalogues stay one click away. Someone who signed up to rent and later
    // decides to buy should not have to work out how to get there.
    {
      label: 'Browse',
      items: [
        { name: 'rent', label: 'Homes to rent', icon: '🔑' },
        { name: 'properties', label: 'Property to buy', icon: '⌂' },
      ],
    },
    {
      label: 'Settings',
      items: [
        { name: 'customer-profile', label: 'Profile', icon: '☺' },
        { name: 'customer-preferences', label: 'Preferences', icon: '⚙' },
      ],
    },
  ]
}

const consoleName = computed(() => {
  if (inAdminConsole.value) return 'Admin console'
  if (route.path.startsWith('/client')) return 'My listings'
  return 'My account'
})

// Several admin items share a route and differ by query, so the route name
// alone cannot say which one is open.
function isCurrent(item) {
  if (route.name !== item.name) return false
  const wanted = item.query || {}
  const keys = new Set([...Object.keys(wanted), ...['project', 'tab'].filter((k) => k in route.query)])
  return [...keys].every((key) => String(route.query[key] ?? '') === String(wanted[key] ?? ''))
}

watch(() => route.fullPath, () => (sidebarOpen.value = false))

// Administrators see new enquiries arrive: a count in the menu, the bell, and
// a toast when one comes in while the console is open.
const crm = useCrmStore()
const ui = useUiStore()
function badgeFor(item) {
  if (item.badge === 'enquiries') return crm.unseenEnquiries
  if (item.badge === 'followups') return crm.followUpsDue
  return 0
}
watch(
  () => auth.isAdmin,
  (isAdmin) => {
    if (isAdmin) {
      crm.start((arrived) => arrived.slice(0, 3).forEach((n) => ui.info(n.title)))
    } else {
      crm.stop()
    }
  },
  { immediate: true },
)
onBeforeUnmount(() => crm.stop())

async function logout() {
  await auth.logout()
  router.push({ name: 'home' })
}
</script>

<template>
  <div class="dash">
    <aside class="sidebar" :class="{ open: sidebarOpen }">
      <RouterLink :to="{ name: 'home' }" class="brand">
        <span class="brand-text">
          <BrandLogo dark size="21px" />
        </span>
      </RouterLink>

      <nav class="side-nav">
        <div v-for="section in sections" :key="section.label" class="nav-section">
          <span class="nav-label">{{ section.label }}</span>
          <RouterLink
            v-for="item in section.items"
            :key="item.label"
            :to="{ name: item.name, query: item.query }"
            class="nav-item"
            :class="{ current: isCurrent(item) }"
          >
            <span class="nav-icon" aria-hidden="true">{{ item.icon }}</span>
            {{ item.label }}
            <span v-if="badgeFor(item)" class="nav-badge" :title="item.badge === 'followups' ? 'Follow-ups due' : 'Not seen yet'">
              {{ badgeFor(item) }}
            </span>
          </RouterLink>
        </div>
      </nav>

      <div class="side-foot">
        <RouterLink :to="{ name: 'home' }" class="nav-item">
          <span class="nav-icon" aria-hidden="true">←</span> Back to site
        </RouterLink>
        <button class="nav-item" @click="logout">
          <span class="nav-icon" aria-hidden="true">⏻</span> Log out
        </button>
      </div>
    </aside>

    <div class="content">
      <header class="topbar">
        <button class="burger only-mobile" aria-label="Menu" @click="sidebarOpen = !sidebarOpen">
          ☰
        </button>
        <BackButton v-if="showBack" :fallback="backFallback" />
        <h2 class="page-title">{{ route.meta.title || consoleName }}</h2>
        <NotificationBell v-if="auth.isAdmin" />
        <div class="user">
          <div class="user-meta hide-mobile">
            <strong class="small">{{ auth.displayName }}</strong>
            <span class="tiny muted">{{ auth.accountLabel }}<template v-if="auth.nestspaceId"> · {{ auth.nestspaceId }}</template></span>
          </div>
          <UserMenu />
        </div>
      </header>

      <div
        v-if="auth.needsVerification"
        class="verify-banner"
        role="status"
      >
        Your email address is not verified yet.
        <RouterLink :to="{ name: 'verify-otp', query: { email: auth.user?.email } }">Verify now</RouterLink>
      </div>

      <main class="page" :class="{ 'with-tray': properties.compareCount }">
        <RouterView />
      </main>
    </div>

    <CompareTray />

    <div v-if="sidebarOpen" class="scrim only-mobile" @click="sidebarOpen = false"></div>
  </div>
</template>

<style scoped>
.dash { display: grid; grid-template-columns: 250px 1fr; min-height: 100vh; }

/* Room for the comparison tray, so it never covers the last row. */
.page.with-tray { padding-bottom: 96px; }

.sidebar {
  background: var(--brand-900);
  color: var(--ink-300);
  padding: 18px 14px;
  display: flex;
  flex-direction: column;
  gap: 22px;
  position: sticky;
  top: 0;
  height: 100vh;
  overflow-y: auto;
}

.brand { display: flex; align-items: center; gap: 10px; padding: 0 6px; }
.brand-mark {
  width: 32px; height: 32px;
  display: grid; place-items: center;
  border-radius: 9px;
  background: var(--brand-500);
  color: var(--white);
  font-weight: 800;
  font-family: var(--font-display);
}
.brand-text { display: flex; flex-direction: column; line-height: 1.1; }
.brand-text strong { color: var(--white); font-size: 0.95rem; }
.brand-text em { font-style: normal; font-size: 0.68rem; color: var(--brand-100); letter-spacing: 0.06em; text-transform: uppercase; }

.side-nav { display: flex; flex-direction: column; gap: 20px; flex: 1; }
.nav-section { display: flex; flex-direction: column; gap: 2px; }
.nav-label {
  padding: 0 10px 6px;
  font-size: 0.66rem;
  font-weight: 800;
  letter-spacing: 0.09em;
  text-transform: uppercase;
  color: rgba(255, 255, 255, 0.38);
}

.nav-item {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 9px 10px;
  border-radius: var(--radius);
  color: rgba(255, 255, 255, 0.76);
  font-size: 0.87rem;
  font-weight: 500;
  background: none;
  border: 0;
  cursor: pointer;
  text-align: left;
  width: 100%;
  transition: all var(--transition);
}
.nav-item:hover { background: rgba(255, 255, 255, 0.08); color: var(--white); }
.nav-item.current {
  background: var(--brand-600);
  color: var(--white);
  font-weight: 600;
}
.nav-icon { width: 18px; text-align: center; opacity: 0.85; }
.nav-badge {
  margin-left: auto; min-width: 20px; height: 20px; padding: 0 6px; border-radius: 999px;
  display: inline-grid; place-items: center; background: var(--accent-600); color: var(--white);
  font-size: 0.72rem; font-weight: 700;
}

.side-foot { display: flex; flex-direction: column; gap: 2px; border-top: 1px solid rgba(255, 255, 255, 0.1); padding-top: 12px; }

.content { display: flex; flex-direction: column; min-width: 0; }

.topbar {
  position: sticky;
  top: 0;
  z-index: 20;
  height: 62px;
  display: flex;
  align-items: center;
  gap: 14px;
  padding: 0 22px;
  background: rgba(255, 255, 255, 0.95);
  backdrop-filter: blur(8px);
  border-bottom: 1px solid var(--ink-200);
}
.page-title { margin: 0; font-size: 1.05rem; flex: 1; }

.user { display: flex; align-items: center; gap: 10px; }
.user-meta { display: flex; flex-direction: column; align-items: flex-end; line-height: 1.2; }

.verify-banner {
  padding: 10px 22px;
  background: var(--warning-100);
  color: var(--warning-600);
  font-size: 0.85rem;
  border-bottom: 1px solid #f0dcae;
}
.verify-banner a { color: var(--warning-600); font-weight: 700; text-decoration: underline; }

.page { padding: 22px; flex: 1; }

.burger {
  width: 36px; height: 36px;
  border: 1px solid var(--ink-200);
  border-radius: var(--radius);
  background: var(--white);
  cursor: pointer;
  font-size: 1rem;
}

.scrim { position: fixed; inset: 0; background: rgba(15, 23, 32, 0.45); z-index: 40; }

@media (max-width: 900px) {
  .dash { grid-template-columns: 1fr; }
  .sidebar {
    position: fixed;
    left: 0; top: 0; bottom: 0;
    width: 250px;
    z-index: 50;
    transform: translateX(-100%);
    transition: transform 200ms ease;
  }
  .sidebar.open { transform: translateX(0); }
  .page { padding: 16px; }
}
</style>
