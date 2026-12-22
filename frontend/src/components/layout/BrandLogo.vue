<script setup>
/**
 * The NestSpace wordmark: an orange roof with a chimney over "Nest" + "Space",
 * a small window beside the N. Drawn in SVG and text, so it stays sharp at any
 * size. `dark` is for navy backgrounds, where "Nest" turns white.
 */
defineProps({
  dark: { type: Boolean, default: false },
  size: { type: String, default: '26px' },
})
</script>

<template>
  <span class="logo" :class="{ dark }" :style="{ fontSize: size }" aria-label="NestSpace">
    <svg class="roof" viewBox="0 0 100 38" aria-hidden="true">
      <path d="M6 36 L46 6 L86 36 M68 22.5 V8 H78 V30" />
    </svg>
    <svg class="window" viewBox="0 0 10 10" aria-hidden="true">
      <rect x="0" y="0" width="4.3" height="4.3" rx="0.6" />
      <rect x="5.7" y="0" width="4.3" height="4.3" rx="0.6" />
      <rect x="0" y="5.7" width="4.3" height="4.3" rx="0.6" />
      <rect x="5.7" y="5.7" width="4.3" height="4.3" rx="0.6" />
    </svg>
    <span aria-hidden="true">Nest</span><span class="space" aria-hidden="true">Space</span>
  </span>
</template>

<style scoped>
.logo {
  display: inline-flex;
  align-items: flex-end;
  position: relative;
  padding-top: 0.52em;
  font-family: 'Poppins', var(--font-sans);
  font-weight: 800;
  line-height: 1;
  letter-spacing: -0.025em;
  color: var(--brand-900);
  white-space: nowrap;
}
.roof {
  position: absolute;
  left: -0.08em;
  top: 0;
  width: 2.05em;
  height: 0.74em;
  overflow: visible;
}
.roof path {
  fill: none;
  stroke: var(--accent-500);
  stroke-width: 9;
  stroke-linecap: round;
  stroke-linejoin: round;
}
.window { width: 0.36em; height: 0.36em; margin: 0 0.1em 0.12em 0.04em; flex-shrink: 0; }
.window rect { fill: currentColor; }
.space { color: var(--accent-500); }
.dark { color: var(--white); }
</style>
