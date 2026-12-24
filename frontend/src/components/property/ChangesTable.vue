<script setup>
/**
 * Field-by-field list of changes to a live listing that wait for approval:
 * what the website shows now, and what it will show once approved.
 */
defineProps({
  changes: { type: Array, default: () => [] },
  // Labels for the two columns, as the reader thinks of them.
  fromLabel: { type: String, default: 'On the website now' },
  toLabel: { type: String, default: 'After approval' },
})
</script>

<template>
  <div class="changes-wrap">
    <table class="changes">
      <thead>
        <tr><th>What changed</th><th>{{ fromLabel }}</th><th>{{ toLabel }}</th></tr>
      </thead>
      <tbody>
        <tr v-for="c in changes" :key="c.field">
          <th scope="row">{{ c.field }}</th>
          <td class="from"><span v-if="c.from">{{ c.from }}</span><em v-else class="muted">(empty)</em></td>
          <td class="to"><span v-if="c.to">{{ c.to }}</span><em v-else class="muted">(removed)</em></td>
        </tr>
      </tbody>
    </table>
  </div>
</template>

<style scoped>
.changes-wrap { overflow-x: auto; }
.changes { width: 100%; border-collapse: collapse; font-size: 0.84rem; }
.changes th, .changes td { padding: 8px 10px; border-bottom: 1px solid var(--ink-100); text-align: left; vertical-align: top; }
.changes thead th { font-size: 0.74rem; text-transform: uppercase; letter-spacing: 0.02em; color: var(--ink-600); }
.changes tbody th { font-weight: 600; white-space: nowrap; color: var(--ink-800, var(--ink-700)); }
.changes .from { color: var(--ink-600); text-decoration: line-through; text-decoration-color: var(--ink-300, var(--ink-200)); white-space: pre-line; max-width: 320px; }
.changes .to { color: var(--success-600); font-weight: 600; white-space: pre-line; max-width: 320px; }
</style>
