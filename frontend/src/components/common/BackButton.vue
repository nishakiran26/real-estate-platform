<script setup>
import { useRouter } from 'vue-router'

/**
 * "← Back": returns to the page the visitor came from on this site. Opened
 * from a link, a bookmark or a fresh tab there is no such page, so it goes to
 * `fallback` instead of leaving the site.
 */
const props = defineProps({
  fallback: { type: [Object, String], default: () => ({ name: 'home' }) },
  label: { type: String, default: 'Back' },
})

const router = useRouter()

function goBack() {
  if (typeof window !== 'undefined' && window.history.state?.back) {
    router.back()
  } else {
    router.push(props.fallback)
  }
}
</script>

<template>
  <button type="button" class="back-btn" @click="goBack">
    <span aria-hidden="true">←</span> {{ label }}
  </button>
</template>

<style scoped>
.back-btn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 6px 12px;
  border: 1px solid var(--ink-200);
  border-radius: var(--radius);
  background: var(--white);
  color: var(--brand-700);
  font-weight: 600;
  font-size: 0.86rem;
  line-height: 1.2;
  cursor: pointer;
  white-space: nowrap;
}
.back-btn:hover { background: var(--brand-50); border-color: var(--brand-700); }
</style>
