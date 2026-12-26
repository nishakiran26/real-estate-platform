<script setup>
import { ref } from 'vue'

/**
 * A NestSpace ID (NS-CLI-000001 and the like) with a button that copies it.
 * The ID is permanent, so people quote it to the NestSpace team.
 */
const props = defineProps({
  id: { type: String, required: true },
  compact: { type: Boolean, default: false },
})

const copied = ref(false)
let timer = null

async function copy() {
  try {
    if (navigator.clipboard?.writeText) {
      await navigator.clipboard.writeText(props.id)
    } else {
      // Older browsers and plain http pages have no clipboard API.
      const area = document.createElement('textarea')
      area.value = props.id
      area.setAttribute('readonly', '')
      area.style.position = 'fixed'
      area.style.opacity = '0'
      document.body.appendChild(area)
      area.select()
      document.execCommand('copy')
      document.body.removeChild(area)
    }
    copied.value = true
    clearTimeout(timer)
    timer = setTimeout(() => (copied.value = false), 1800)
  } catch {
    copied.value = false
  }
}
</script>

<template>
  <span class="ns-id" :class="{ compact }">
    <code class="code" data-test="nestspace-id">{{ id }}</code>
    <button
      type="button"
      class="copy"
      :aria-label="copied ? 'Copied' : `Copy ID ${id}`"
      :title="copied ? 'Copied' : 'Copy ID'"
      data-test="copy-id"
      @click.stop="copy"
    >
      {{ copied ? '✓ Copied' : '⧉ Copy' }}
    </button>
  </span>
</template>

<style scoped>
.ns-id {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  max-width: 100%;
  flex-wrap: wrap;
}
.code {
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  font-size: 0.86rem;
  font-weight: 700;
  letter-spacing: 0.02em;
  color: var(--brand-800);
  background: var(--brand-50);
  border: 1px solid var(--ink-200);
  border-radius: 6px;
  padding: 2px 8px;
  white-space: nowrap;
}
.compact .code { font-size: 0.78rem; padding: 1px 6px; }
.copy {
  border: 1px solid var(--ink-200);
  background: var(--white);
  color: var(--ink-700);
  border-radius: 6px;
  font-size: 0.74rem;
  padding: 2px 8px;
  cursor: pointer;
  white-space: nowrap;
  min-height: 26px;
}
.copy:hover { background: var(--ink-50, #f5f6f8); }
</style>
