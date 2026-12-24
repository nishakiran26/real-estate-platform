<script setup>
import PropertiesView from './PropertiesView.vue'
import PendingChangesQueue from '@/components/property/PendingChangesQueue.vue'
</script>

<template>
  <div>
    <!-- Edits to listings already on the website, kept aside until approved. -->
    <PendingChangesQueue />
    <!-- The queue is the property table pinned to the pending statuses; keeping
         one implementation means the two screens cannot drift apart. -->
    <PropertiesView queue-mode />
  </div>
</template>
