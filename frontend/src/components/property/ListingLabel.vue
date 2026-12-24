<script setup>
/**
 * Who posted a listing. A broker listing always says brokerage applies and
 * shows the broker's own words about it; an owner listing is labelled only
 * once an administrator has verified the poster really is the owner.
 * Projects carry no label.
 */
defineProps({
  property: { type: Object, required: true },
  compact: { type: Boolean, default: false },
})
</script>

<template>
  <div v-if="property.listing_label === 'BROKER'" class="label broker" :class="{ compact }">
    <strong>Broker listing – Brokerage applicable.</strong>
    <template v-if="!compact">
      Brokerage/fee is as disclosed by the broker and must be agreed directly before proceeding.
    </template>
    <div v-if="property.brokerage_details" class="fee">
      Brokerage disclosed: <strong>{{ property.brokerage_details }}</strong>
    </div>
  </div>
  <div v-else-if="property.listing_label === 'OWNER'" class="label owner" :class="{ compact }">
    <strong>Owner listing</strong>
  </div>
</template>

<style scoped>
.label {
  padding: 8px 12px;
  border-radius: var(--radius-sm);
  font-size: 0.82rem;
  line-height: 1.45;
}
.label.compact { padding: 4px 8px; font-size: 0.74rem; }
.broker { background: var(--warning-100, #fff4e0); color: var(--ink-800); border: 1px solid var(--warning-300, #f5c97a); }
.owner { display: inline-block; background: var(--success-100); color: var(--success-700, #1f6b3a); }
.fee { margin-top: 3px; }
</style>
