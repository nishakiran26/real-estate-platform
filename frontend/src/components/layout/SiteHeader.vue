<script setup>
import BrandLogo from '@/components/layout/BrandLogo.vue'
import { ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { usePropertyStore } from '@/stores/property'
import { useSettingsStore } from '@/stores/settings'
import { trackContact } from '@/utils/track'

const auth = useAuthStore()
// The central NestSpace number, as set by the administrator.
const settings = useSettingsStore()
settings.load()
const properties = usePropertyStore()
const router = useRouter()
const route = useRoute()

const menuOpen = ref(false)
const accountOpen = ref(false)

/** The main menu, in the order the business asked for. */
const NAV = [
  { label: 'Home', to: { name: 'home' }, exact: true },
  { label: 'Buy', to: { name: 'properties' } },
  { label: 'Rent', to: { name: 'rent' } },
  { label: 'Sell Property', to: { name: 'sell' } },
  { label: 'Broker', to: { name: 'broker' } },
  { label: 'Projects', to: { name: 'projects' } },
  { label: 'Career', to: { name: 'careers' } },
  { label: 'About Us', to: { name: 'static-page', params: { slug: 'about-us' } } },
  { label: 'Contact Us', to: { name: 'contact' } },
]

watch(
  () => route.fullPath,
  () => {
    menuOpen.value = false
    accountOpen.value = false
  },
)

async function logout() {
  await auth.logout()
  router.push({ name: 'home' })
}
</script>

<template>
  <header class="site-header">
    <div class="container bar">
      <RouterLink :to="{ name: 'home' }" class="brand">
        <BrandLogo size="27px" />
      </RouterLink>

      <nav class="nav hide-mobile" aria-label="Main">
        <RouterLink
          v-for="item in NAV"
          :key="item.label"
          :to="item.to"
          :exact-active-class="item.exact ? 'router-link-active' : ''"
          :active-class="item.exact ? '' : 'router-link-active'"
        >
          {{ item.label }}
        </RouterLink>
      </nav>

      <div class="actions">
        <!-- One permanent number. On a phone, tapping it opens the dialler. -->
        <a :href="`tel:${settings.phoneTel}`" @click="trackContact('CALL')" class="call-link" :title="`Call ${settings.contactPhone}`">
          <svg class="phone-icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M6.6 10.8a15.1 15.1 0 0 0 6.6 6.6l2.2-2.2a1 1 0 0 1 1-.25 11.4 11.4 0 0 0 3.6.57 1 1 0 0 1 1 1V20a1 1 0 0 1-1 1A17 17 0 0 1 3 4a1 1 0 0 1 1-1h3.5a1 1 0 0 1 1 1c0 1.25.2 2.45.57 3.57a1 1 0 0 1-.25 1z"/></svg>
          <span class="call-number">{{ settings.contactPhone }}</span>
        </a>

        <RouterLink
          v-if="auth.isAuthenticated && auth.isCustomer"
          :to="{ name: 'customer-saved' }"
          class="icon-link hide-mobile"
          title="Saved properties"
        >
          <span aria-hidden="true">♥</span>
          <span v-if="properties.favoriteIds.size" class="count">{{ properties.favoriteIds.size }}</span>
          <span class="visually-hidden">Saved properties</span>
        </RouterLink>

        <template v-if="auth.isAuthenticated">
          <div class="account">
            <button class="avatar" :aria-expanded="accountOpen" @click="accountOpen = !accountOpen">
              {{ auth.initials }}
            </button>
            <div v-if="accountOpen" class="dropdown" @click="accountOpen = false">
              <div class="dropdown-head">
                <strong class="truncate">{{ auth.displayName }}</strong>
                <span class="tiny muted truncate">{{ auth.user?.email || auth.user?.mobile }}</span>
              </div>
              <RouterLink v-if="auth.isAdmin" :to="{ name: 'admin-dashboard' }">
                Admin console
              </RouterLink>
              <RouterLink v-if="auth.isClient && !auth.isAdmin" :to="{ name: 'client-dashboard' }">
                My listings
              </RouterLink>
              <RouterLink v-if="auth.isCustomer" :to="{ name: 'customer-dashboard' }">
                My dashboard
              </RouterLink>
              <RouterLink v-if="auth.isCustomer" :to="{ name: 'customer-saved' }">
                Saved properties
              </RouterLink>
              <RouterLink v-if="auth.isCustomer" :to="{ name: 'customer-inquiries' }">
                My inquiries
              </RouterLink>
              <button class="dropdown-item" @click="logout">Log out</button>
            </div>
          </div>
        </template>

        <RouterLink v-else :to="{ name: 'login' }" class="btn btn-ghost btn-sm hide-mobile">
          Log in
        </RouterLink>

        <button
          class="burger"
          :aria-expanded="menuOpen"
          aria-label="Menu"
          @click="menuOpen = !menuOpen"
        >
          <span></span><span></span><span></span>
        </button>
      </div>
    </div>

    <Transition name="slide">
      <div v-if="menuOpen" class="mobile-menu">
        <RouterLink v-for="item in NAV" :key="item.label" :to="item.to">
          {{ item.label }}
        </RouterLink>
        <a :href="`tel:${settings.phoneTel}`" @click="trackContact('CALL')" class="mobile-call"><svg class="phone-icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M6.6 10.8a15.1 15.1 0 0 0 6.6 6.6l2.2-2.2a1 1 0 0 1 1-.25 11.4 11.4 0 0 0 3.6.57 1 1 0 0 1 1 1V20a1 1 0 0 1-1 1A17 17 0 0 1 3 4a1 1 0 0 1 1-1h3.5a1 1 0 0 1 1 1c0 1.25.2 2.45.57 3.57a1 1 0 0 1-.25 1z"/></svg> Call {{ settings.contactPhone }}</a>
        <template v-if="!auth.isAuthenticated">
          <RouterLink :to="{ name: 'login' }">Log in</RouterLink>
          <RouterLink :to="{ name: 'register' }">Create an account</RouterLink>
        </template>
        <button v-else class="dropdown-item" @click="logout">Log out</button>
      </div>
    </Transition>
  </header>
</template>

<style scoped>
.phone-icon { width: 1em; height: 1em; fill: currentColor; flex-shrink: 0; vertical-align: -0.12em; }
.site-header {
  position: sticky;
  top: 0;
  z-index: 100;
  background: rgba(255, 255, 255, 0.94);
  backdrop-filter: blur(10px);
  border-bottom: 1px solid var(--ink-200);
}

.bar {
  height: var(--header-height);
  display: flex;
  align-items: center;
  gap: 18px;
}

.brand { display: flex; align-items: center; gap: 10px; flex-shrink: 0; }
.brand-mark {
  width: 34px;
  height: 34px;
  display: grid;
  place-items: center;
  border-radius: 9px;
  background: var(--brand-700);
  color: var(--white);
  font-weight: 800;
  font-family: var(--font-display);
}
.brand-text { display: flex; flex-direction: column; line-height: 1.05; }
.brand-text strong { color: var(--ink-900); font-size: 1rem; letter-spacing: 0.02em; }
.brand-text em { font-style: normal; font-size: 0.72rem; color: var(--ink-500); letter-spacing: 0.1em; text-transform: uppercase; }

.nav { display: flex; align-items: center; gap: 4px; margin-left: 12px; }
.nav a {
  color: var(--ink-700);
  font-weight: 600;
  font-size: 0.88rem;
  padding: 7px 10px;
  border-radius: var(--radius-sm);
  white-space: nowrap;
}
.nav a:hover, .nav a.router-link-active { color: var(--brand-700); background: var(--brand-50); }
/* Sell Property and Broker are the two new entry points, so they stand out. */

.call-link {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 7px 12px;
  border-radius: var(--radius);
  background: var(--accent-600);
  color: var(--white);
  font-weight: 700;
  font-size: 0.88rem;
  white-space: nowrap;
}
.call-link:hover { background: var(--accent-700); color: var(--white); }

.actions { display: flex; align-items: center; gap: 10px; margin-left: auto; }

.icon-link { position: relative; padding: 6px; color: var(--ink-600); font-size: 1.1rem; }
.icon-link:hover { color: var(--danger-600); }
.icon-link .count {
  position: absolute;
  top: -2px;
  right: -4px;
  min-width: 16px;
  height: 16px;
  padding: 0 4px;
  border-radius: var(--radius-full);
  background: var(--danger-600);
  color: var(--white);
  font-size: 0.64rem;
  font-weight: 700;
  display: grid;
  place-items: center;
}

.account { position: relative; }
.avatar {
  width: 36px;
  height: 36px;
  border-radius: 50%;
  border: 1px solid var(--ink-200);
  background: var(--brand-50);
  color: var(--brand-800);
  font-weight: 700;
  font-size: 0.82rem;
  cursor: pointer;
}
.avatar:hover { background: var(--brand-100); }

.dropdown {
  position: absolute;
  top: calc(100% + 8px);
  right: 0;
  min-width: 220px;
  background: var(--white);
  border: 1px solid var(--ink-200);
  border-radius: var(--radius);
  box-shadow: var(--shadow-lg);
  padding: 6px;
  display: flex;
  flex-direction: column;
}
.dropdown-head {
  display: flex;
  flex-direction: column;
  padding: 10px 12px;
  border-bottom: 1px solid var(--ink-100);
  margin-bottom: 4px;
}
.dropdown a,
.dropdown-item {
  padding: 9px 12px;
  border-radius: var(--radius-sm);
  color: var(--ink-700);
  font-size: 0.88rem;
  text-align: left;
  background: none;
  border: 0;
  cursor: pointer;
  font-weight: 500;
}
.dropdown a:hover,
.dropdown-item:hover { background: var(--ink-100); color: var(--brand-800); }

.burger {
  /* Shown whenever the full menu does not fit; see the media query below. */
  display: none;
  width: 38px;
  height: 38px;
  place-items: center;
  gap: 4px;
  border: 1px solid var(--ink-200);
  border-radius: var(--radius);
  background: var(--white);
  cursor: pointer;
}
.burger span { width: 16px; height: 2px; background: var(--ink-700); border-radius: 2px; }

.mobile-menu {
  border-top: 1px solid var(--ink-200);
  background: var(--white);
  padding: 14px 20px 18px;
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.mobile-menu a,
.mobile-menu .dropdown-item {
  padding: 11px 4px;
  border-bottom: 1px solid var(--ink-100);
  color: var(--ink-700);
  font-weight: 600;
}
.mobile-menu .mobile-call { color: var(--accent-700); }

.slide-enter-active, .slide-leave-active { transition: opacity 160ms ease; }
.slide-enter-from, .slide-leave-to { opacity: 0; }

@media (max-width: 1180px) {
  .nav { display: none; }
  .burger { display: grid; }
}
/* On a phone the button shows the icon only; the menu repeats the number. */
@media (max-width: 560px) {
  .call-number { display: none; }
}
</style>
