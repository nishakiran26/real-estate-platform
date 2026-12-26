<script setup>
import { computed, onMounted } from 'vue'
import { RouterView, useRoute } from 'vue-router'
import BackButton from '@/components/common/BackButton.vue'
import SiteHeader from '@/components/layout/SiteHeader.vue'
import SiteFooter from '@/components/layout/SiteFooter.vue'
import CompareTray from '@/components/property/CompareTray.vue'
import { usePropertyStore } from '@/stores/property'
import { useAuthStore } from '@/stores/auth'

const properties = usePropertyStore()
const auth = useAuthStore()
const route = useRoute()
// Every page but the home page has a Back button; a route can name where it
// goes when there is no earlier page (meta.backFallback).
const showBack = computed(() => route.name !== 'home' && !route.meta.hideBack)
const backFallback = computed(() => route.meta.backFallback || { name: 'home' })

onMounted(() => {
  // Filter reference data is shared by every public page, so it is fetched once
  // for the whole session rather than per view.
  properties.loadReference()
  if (auth.isAuthenticated) properties.loadFavorites()
})
</script>

<template>
  <div class="shell">
    <SiteHeader />
    <main class="main">
      <div v-if="showBack" class="container back-row">
        <BackButton :fallback="backFallback" />
      </div>
      <RouterView />
    </main>
    <SiteFooter />
    <CompareTray />
  </div>
</template>

<style scoped>
.shell {
  min-height: 100vh;
  display: flex;
  flex-direction: column;
}
.main { flex: 1; }
.back-row { padding-top: 14px; }
</style>
