<script setup>
import { formatNumber } from '@/utils/format'

defineProps({
  label: { type: String, required: true },
  value: { type: [Number, String], default: 0 },
  meta: { type: String, default: '' },
  suffix: { type: String, default: '' },
  tone: { type: String, default: 'default' }, // default | success | warning | danger
  // With a route, the whole tile is a link to the page behind the number.
  to: { type: [Object, String], default: null },
})
</script>

<template>
  <component :is="to ? 'RouterLink' : 'div'" :to="to || undefined" class="stat" :class="[`tone-${tone}`, { 'stat-link': to }]">
    <span class="stat-label">{{ label }}</span>
    <div class="stat-value">
      {{ typeof value === 'number' ? formatNumber(value) : value }}<span
        v-if="suffix"
        class="suffix"
        >{{ suffix }}</span
      >
    </div>
    <span v-if="meta" class="stat-meta">{{ meta }}</span>
  </component>
</template>

<style scoped>
.suffix { font-size: 0.9rem; font-weight: 600; color: var(--ink-500); margin-left: 2px; }

.stat-link { display: block; color: inherit; text-decoration: none; cursor: pointer; transition: border-color 120ms ease, box-shadow 120ms ease; }
.stat-link:hover { border-color: var(--brand-500); box-shadow: 0 4px 14px rgba(15, 23, 32, 0.08); }
.stat-link .stat-label::after { content: ' →'; color: var(--brand-600); }
.tone-success { border-left: 3px solid var(--success-600); }
.tone-warning { border-left: 3px solid var(--warning-600); }
.tone-danger { border-left: 3px solid var(--danger-600); }
</style>
