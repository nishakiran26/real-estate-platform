<script setup>
import BrandLogo from '@/components/layout/BrandLogo.vue'
import UserMenu from '@/components/layout/UserMenu.vue'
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

/** Opens a WhatsApp chat with the central number, with a greeting ready to send. */
const whatsappHref = () => settings.whatsappLink('Hi NestSpace, I would like to know more about your properties.')

/** The main menu, in the order the business asked for. */
const NAV = [
  { label: 'Home', to: { name: 'home' }, exact: true },
  { label: 'Buy', to: { name: 'properties' } },
  { label: 'Rent', to: { name: 'rent' } },
  { label: 'Sell', to: { name: 'sell' } },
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
        <!-- Opens WhatsApp (app on a phone, WhatsApp Web on a computer) to message us. -->
        <a
          :href="whatsappHref()"
          target="_blank"
          rel="noopener"
          class="wa-link"
          title="Message us on WhatsApp"
          aria-label="Message us on WhatsApp"
          @click="trackContact('WHATSAPP')"
        >
          <svg class="wa-icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M12.04 2C6.57 2 2.13 6.43 2.13 11.9c0 1.75.46 3.46 1.33 4.96L2 22l5.27-1.38a9.9 9.9 0 0 0 4.77 1.22h.01c5.46 0 9.9-4.44 9.9-9.9A9.86 9.86 0 0 0 12.04 2zm0 18.1h-.01a8.2 8.2 0 0 1-4.19-1.15l-.3-.18-3.13.82.84-3.05-.2-.31a8.2 8.2 0 0 1-1.26-4.37c0-4.54 3.7-8.23 8.25-8.23a8.2 8.2 0 0 1 8.23 8.24c0 4.54-3.7 8.23-8.23 8.23zm4.51-6.16c-.25-.12-1.46-.72-1.69-.8-.23-.09-.39-.13-.56.12-.16.25-.64.8-.78.96-.14.17-.29.19-.54.06-.25-.12-1.04-.38-1.98-1.22-.73-.65-1.23-1.46-1.37-1.7-.14-.25-.02-.38.11-.5.11-.11.25-.29.37-.43.12-.15.16-.25.25-.42.08-.16.04-.31-.02-.43-.06-.12-.56-1.34-.76-1.84-.2-.48-.41-.42-.56-.43h-.48a.92.92 0 0 0-.66.31c-.23.25-.87.85-.87 2.07 0 1.22.89 2.4 1.01 2.56.12.17 1.75 2.67 4.24 3.74.59.26 1.05.41 1.41.52.59.19 1.13.16 1.56.1.48-.07 1.46-.6 1.67-1.17.2-.58.2-1.07.14-1.17-.06-.1-.22-.17-.47-.29z"/></svg>
        </a>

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

        <UserMenu v-if="auth.isAuthenticated" />
        <template v-else>
          <RouterLink :to="{ name: 'login' }" class="btn btn-ghost btn-sm hide-mobile">
            Log in
          </RouterLink>
          <RouterLink :to="{ name: 'register' }" class="btn btn-primary btn-sm hide-mobile">
            Create Account
          </RouterLink>
        </template>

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
        <a :href="whatsappHref()" target="_blank" rel="noopener" class="mobile-wa" @click="trackContact('WHATSAPP')"><svg class="wa-icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M12.04 2C6.57 2 2.13 6.43 2.13 11.9c0 1.75.46 3.46 1.33 4.96L2 22l5.27-1.38a9.9 9.9 0 0 0 4.77 1.22h.01c5.46 0 9.9-4.44 9.9-9.9A9.86 9.86 0 0 0 12.04 2zm0 18.1h-.01a8.2 8.2 0 0 1-4.19-1.15l-.3-.18-3.13.82.84-3.05-.2-.31a8.2 8.2 0 0 1-1.26-4.37c0-4.54 3.7-8.23 8.25-8.23a8.2 8.2 0 0 1 8.23 8.24c0 4.54-3.7 8.23-8.23 8.23zm4.51-6.16c-.25-.12-1.46-.72-1.69-.8-.23-.09-.39-.13-.56.12-.16.25-.64.8-.78.96-.14.17-.29.19-.54.06-.25-.12-1.04-.38-1.98-1.22-.73-.65-1.23-1.46-1.37-1.7-.14-.25-.02-.38.11-.5.11-.11.25-.29.37-.43.12-.15.16-.25.25-.42.08-.16.04-.31-.02-.43-.06-.12-.56-1.34-.76-1.84-.2-.48-.41-.42-.56-.43h-.48a.92.92 0 0 0-.66.31c-.23.25-.87.85-.87 2.07 0 1.22.89 2.4 1.01 2.56.12.17 1.75 2.67 4.24 3.74.59.26 1.05.41 1.41.52.59.19 1.13.16 1.56.1.48-.07 1.46-.6 1.67-1.17.2-.58.2-1.07.14-1.17-.06-.1-.22-.17-.47-.29z"/></svg> WhatsApp us</a>
        <a :href="`tel:${settings.phoneTel}`" @click="trackContact('CALL')" class="mobile-call"><svg class="phone-icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M6.6 10.8a15.1 15.1 0 0 0 6.6 6.6l2.2-2.2a1 1 0 0 1 1-.25 11.4 11.4 0 0 0 3.6.57 1 1 0 0 1 1 1V20a1 1 0 0 1-1 1A17 17 0 0 1 3 4a1 1 0 0 1 1-1h3.5a1 1 0 0 1 1 1c0 1.25.2 2.45.57 3.57a1 1 0 0 1-.25 1z"/></svg> Call {{ settings.contactPhone }}</a>
        <template v-if="!auth.isAuthenticated">
          <RouterLink :to="{ name: 'login' }">Log in</RouterLink>
          <RouterLink :to="{ name: 'register' }">Create an account</RouterLink>
        </template>
        <template v-else>
          <RouterLink :to="auth.isTeam ? { name: 'admin-account' } : auth.isClient ? { name: 'client-settings' } : { name: 'customer-profile' }">Account details</RouterLink>
          <button class="dropdown-item" @click="logout">Log out</button>
        </template>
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
  /* Brand-blue outline: orange is kept for the Post Property FREE button. */
  background: var(--white);
  border: 1.5px solid var(--brand-700);
  color: var(--brand-700);
  font-weight: 700;
  font-size: 0.88rem;
  white-space: nowrap;
}
.call-link:hover { background: var(--brand-50); color: var(--brand-800); border-color: var(--brand-800); }

.wa-icon { width: 1.25em; height: 1.25em; fill: currentColor; flex-shrink: 0; vertical-align: -0.25em; }
.wa-link {
  display: inline-grid;
  place-items: center;
  width: 36px;
  height: 36px;
  border-radius: var(--radius-full);
  background: #25d366;
  color: var(--white);
  font-size: 1rem;
  flex-shrink: 0;
}
.wa-link:hover { background: #1f9d55; color: var(--white); }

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
.mobile-menu .mobile-call { color: var(--brand-700); }
.mobile-menu .mobile-wa { color: #1f9d55; }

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
