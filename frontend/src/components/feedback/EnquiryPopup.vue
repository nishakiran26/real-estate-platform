<script setup>
import { onBeforeUnmount, onMounted, ref } from 'vue'
import EnquiryForm from '@/components/feedback/EnquiryForm.vue'
import { useAuthStore } from '@/stores/auth'
import { useSettingsStore } from '@/stores/settings'
import { trackContact } from '@/utils/track'
import { APP_NAME } from '@/utils/site'

/**
 * The homepage requirement popup. It opens once, when a visitor lands on the
 * site: a refresh or coming back to the homepage in the same visit does not
 * bring it back. After someone sends an enquiry it stays away for 30 days.
 * Administrators never get it. The page can still open it on demand through
 * show(), for anyone who closed it and changed their mind.
 */
const SEEN_KEY = 'nestspace_enquiry_seen' // sessionStorage: shown this visit
const SENT_KEY = 'nestspace_enquiry_sent_until' // localStorage: sent recently
const DAY = 24 * 60 * 60 * 1000
// Short: just long enough for the page to draw first, so the popup feels instant.
const DELAY_MS = 800

const auth = useAuthStore()
const settings = useSettingsStore()
const open = ref(false)
let timer = null

function shouldOpenOnLanding() {
  if (auth.isAdmin) return false
  try {
    if (sessionStorage.getItem(SEEN_KEY)) return false
    return (Number(localStorage.getItem(SENT_KEY)) || 0) <= Date.now()
  } catch {
    // Storage refused (private browsing): show it, as on any first landing.
    return true
  }
}

function remember(storage, key, value) {
  try {
    storage.setItem(key, value)
  } catch {
    // See shouldOpenOnLanding().
  }
}

function close() {
  open.value = false
}

/** Opens the form now: the visitor asked for it. */
function show() {
  clearTimeout(timer)
  open.value = true
}
defineExpose({ show })

function onSent() {
  remember(localStorage, SENT_KEY, String(Date.now() + 30 * DAY))
  // Leave the thank-you message up long enough to be read.
  setTimeout(() => {
    open.value = false
  }, 2500)
}

function onKey(event) {
  if (event.key === 'Escape' && open.value) close()
}

onMounted(() => {
  window.addEventListener('keydown', onKey)
  if (!shouldOpenOnLanding()) return
  timer = setTimeout(() => {
    // Counted as seen once it is on screen, so a refresh does not repeat it.
    remember(sessionStorage, SEEN_KEY, '1')
    open.value = true
  }, DELAY_MS)
})

onBeforeUnmount(() => {
  clearTimeout(timer)
  window.removeEventListener('keydown', onKey)
})
</script>

<template>
  <Teleport to="body">
    <Transition name="fade">
      <div v-if="open" class="popup-scrim" @click.self="close">
        <div class="popup panel" role="dialog" aria-modal="true" aria-labelledby="enquiry-title">
          <button class="close" type="button" aria-label="Close" @click="close">×</button>

          <h2 id="enquiry-title">Looking for a home in Pune?</h2>
          <p class="muted small">
            Tell us what you need and the {{ APP_NAME }} team will call you with matching options.
            It is free.
          </p>

          <EnquiryForm
            source="HOME_POPUP"
            with-budget
            submit-label="Submit"
            @sent="onSent"
          />

          <p class="tiny muted mt-2 mb-0 call">
            Prefer to talk now? Call
            <a :href="`tel:${settings.phoneTel}`" @click="trackContact('CALL')">{{ settings.contactPhone }}</a>
          </p>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<style scoped>
.popup-scrim {
  position: fixed;
  inset: 0;
  z-index: 200;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 16px;
  background: rgba(11, 34, 57, 0.55);
}
.popup {
  position: relative;
  width: 100%;
  max-width: 460px;
  max-height: calc(100vh - 32px);
  overflow-y: auto;
  padding: 26px 24px 20px;
}
.popup h2 { margin: 0 32px 6px 0; font-size: 1.3rem; }
.close {
  position: absolute;
  top: 10px;
  right: 12px;
  width: 34px;
  height: 34px;
  border: 0;
  border-radius: 50%;
  background: var(--ink-100);
  color: var(--ink-700);
  font-size: 1.4rem;
  line-height: 1;
  cursor: pointer;
}
.close:hover { background: var(--ink-200); }
.call { text-align: center; }
.call a { font-weight: 700; color: var(--accent-700); }

.fade-enter-active, .fade-leave-active { transition: opacity 0.2s ease; }
.fade-enter-from, .fade-leave-to { opacity: 0; }

@media (max-width: 520px) {
  .popup-scrim { align-items: flex-end; padding: 0; }
  .popup { max-width: none; border-radius: 16px 16px 0 0; max-height: 92vh; }
}
</style>
