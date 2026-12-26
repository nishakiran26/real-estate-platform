<script setup>
import { computed } from 'vue'
import logoUrl from '@/assets/images/nestspace-logo.png'

/**
 * The NestSpace logo (house in a nest, "Nest" navy, "Space" orange).
 * `size` keeps its old meaning, the height of the lettering, so every place
 * that used the drawn wordmark gets the picture at a matching size. On navy
 * backgrounds (`dark`) the logo sits on a white panel, since "Nest" is navy.
 */
const props = defineProps({
  dark: { type: Boolean, default: false },
  size: { type: String, default: '26px' },
})

// The picture is about 1.65 times as tall as its lettering.
const height = computed(() => `calc(${props.size} * 1.65)`)
</script>

<template>
  <span class="logo" :class="{ dark }">
    <img :src="logoUrl" alt="NestSpace" :style="{ height }" />
  </span>
</template>

<style scoped>
.logo { display: inline-flex; align-items: center; line-height: 0; }
.logo img { display: block; width: auto; max-width: 100%; }
.dark {
  background: var(--white);
  padding: 5px 10px;
  border-radius: 10px;
}
</style>
