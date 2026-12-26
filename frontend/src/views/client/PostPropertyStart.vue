<script setup>
import { onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'

/**
 * Where "+ Post Property FREE" lands after sign-in: an owner, broker, builder
 * or administrator goes straight to the form; a buyer's account is first set
 * up for posting (free, same account), then goes to the form.
 */
const auth = useAuthStore()
const route = useRoute()
const router = useRouter()
const error = ref('')

async function go() {
  error.value = ''
  const purpose = String(route.query.purpose || '').toUpperCase()
  const query = purpose === 'RENT' || purpose === 'BUY' ? { purpose } : {}
  try {
    if (!auth.isClient && !auth.isAdmin) await auth.becomeLister('OWNER')
    router.replace({ name: 'client-property-new', query })
  } catch (err) {
    error.value = err.message || 'Could not set up your account for posting'
  }
}

onMounted(go)
</script>

<template>
  <div class="container section start">
    <div v-if="error" class="panel">
      <h2>Almost there</h2>
      <p class="alert alert-error">{{ error }}</p>
      <button class="btn btn-primary" @click="go">Try again</button>
    </div>
    <div v-else class="panel">
      <div class="skeleton" style="height: 18px; width: 220px"></div>
      <p class="muted mt-2 mb-0">Opening the Post Your Property form…</p>
    </div>
  </div>
</template>

<style scoped>
.start { max-width: 560px; }
</style>
