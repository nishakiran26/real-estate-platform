<script setup>
import { computed } from 'vue'
import { useAuthStore } from '@/stores/auth'
import NestSpaceId from '@/components/common/NestSpaceId.vue'

/**
 * The top of every Account details page: what kind of account this is and its
 * permanent NestSpace ID. Neither can be edited here; the ID never changes,
 * even when the name, email or mobile does.
 */
const auth = useAuthStore()
const otherTypes = computed(() => auth.accountTypes.filter((t) => t.type !== auth.accountType && t.nestspace_id))
</script>

<template>
  <section class="panel identity" data-test="account-identity">
    <div class="row">
      <div class="cell">
        <span class="label">Account type</span>
        <strong class="type">{{ auth.accountLabel }}</strong>
      </div>
      <div v-if="auth.nestspaceId" class="cell">
        <span class="label">NestSpace ID</span>
        <NestSpaceId :id="auth.nestspaceId" />
      </div>
    </div>
    <ul v-if="otherTypes.length" class="others">
      <li v-for="t in otherTypes" :key="t.type" class="small">
        Also a {{ t.label }}: <NestSpaceId :id="t.nestspace_id" compact />
      </li>
    </ul>
    <p class="tiny muted note">
      Your ID stays the same for good, even if you change your name, email or mobile number. Quote it when you contact
      NestSpace. Your account type is set by NestSpace and cannot be changed here.
    </p>
  </section>
</template>

<style scoped>
.identity { display: flex; flex-direction: column; gap: 10px; }
.row { display: flex; flex-wrap: wrap; gap: 16px 40px; }
.cell { display: flex; flex-direction: column; gap: 4px; min-width: 0; }
.label { font-size: 0.78rem; color: var(--ink-500); font-weight: 600; text-transform: uppercase; letter-spacing: 0.04em; }
.type { font-size: 1.05rem; color: var(--brand-800); }
.others { list-style: none; margin: 0; padding: 0; display: flex; flex-direction: column; gap: 6px; }
.note { margin: 0; }
</style>
