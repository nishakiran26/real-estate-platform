<script setup>
import { computed } from 'vue'
import { wordCount } from '@/utils/words'

/** Shows how many words a description has against its minimum. */
const props = defineProps({
  text: { type: String, default: '' },
  min: { type: Number, required: true },
  // A recommendation only: shown in grey rather than red when short.
  recommended: { type: Boolean, default: false },
})
const count = computed(() => wordCount(props.text))
const met = computed(() => count.value >= props.min)
</script>

<template>
  <span class="word-counter" :class="{ met, short: !met && !recommended && count > 0 }" aria-live="polite">
    <template v-if="recommended">{{ min }} words or more recommended · {{ count }} written</template>
    <template v-else-if="met">✓ {{ count }} words (minimum {{ min }})</template>
    <template v-else>Minimum {{ min }} words · {{ count }} written, {{ min - count }} more needed</template>
  </span>
</template>

<style scoped>
.word-counter { display: block; margin-top: 5px; font-size: 0.8rem; color: var(--ink-600); }
.word-counter.short { color: var(--danger-600); }
.word-counter.met { color: var(--success-600); }
</style>
