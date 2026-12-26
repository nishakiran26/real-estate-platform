<script setup>
import { computed } from 'vue'
import { usePropertyStore } from '@/stores/property'

/**
 * The one Configuration dropdown, used by every search, form and filter. The
 * list comes from the server's configuration master, grouped under headings
 * (APARTMENTS & BHK, INDEPENDENT PROPERTIES, PLOTS & LAND) that cannot be
 * chosen. `valueField` says what is bound: the code ("2.5-bhk", for searches
 * and listings) or the label ("2.5 BHK", for enquiries). A saved value not on
 * the list is still shown, so opening an older record never changes it.
 */
const props = defineProps({
  modelValue: { type: String, default: '' },
  anyLabel: { type: String, default: 'Any Configuration' },
  // The blank choice can be offered as a disabled prompt instead of "Any".
  required: { type: Boolean, default: false },
  valueField: { type: String, default: 'value' }, // value | label
  id: { type: String, default: undefined },
  invalid: { type: Boolean, default: false },
  disabled: { type: Boolean, default: false },
  // Leaves off the standard select styling, for a host that styles its own.
  plain: { type: Boolean, default: false },
})
const emit = defineEmits(['update:modelValue', 'change'])

const store = usePropertyStore()
store.loadReference()

const groups = computed(() => store.configurationGroups)
const isKnown = computed(() =>
  !props.modelValue ||
  store.configurations.some((o) => o[props.valueField] === props.modelValue),
)

function onChange(event) {
  emit('update:modelValue', event.target.value)
  emit('change', event.target.value)
}
</script>

<template>
  <select
    :id="id"
    class="config-select"
    :class="{ select: !plain, 'input-error': invalid }"
    :value="modelValue"
    :disabled="disabled"
    @change="onChange"
  >
    <option value="" :disabled="required">{{ anyLabel }}</option>
    <optgroup v-for="group in groups" :key="group.label" :label="group.label">
      <option v-for="option in group.options" :key="option.value" :value="option[valueField]">
        {{ option.label }}
      </option>
    </optgroup>
    <option v-if="!isKnown" :value="modelValue">{{ modelValue }}</option>
  </select>
</template>

<style scoped>
.config-select optgroup {
  font-style: normal;
  font-weight: 700;
  font-size: 0.78rem;
  color: var(--ink-500);
  letter-spacing: 0.04em;
}
.config-select option { font-weight: 500; color: var(--ink-900); font-size: 0.92rem; }
</style>
