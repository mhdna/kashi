<template>
  <div class="rpt-kpis">
    <RptHide class="rpt-kpis__hide" :part="part" />
    <table class="rpt-kpis__table">
      <tbody>
        <tr v-for="kpi in items" :key="kpi.label" class="rpt-kpi">
          <td class="rpt-kpi__label">{{ kpi.label }}</td>
          <td class="rpt-kpi__value">{{ kpi.value }}</td>
          <td v-if="hasHints" class="rpt-kpi__hint">{{ kpi.hint }}</td>
        </tr>
      </tbody>
    </table>
  </div>
</template>

<script setup>
  // Headline numbers as the rows of a small table, the way they'd be typed
  // in a spreadsheet: [{ label, value, hint? }], value already formatted.
  import { computed } from 'vue'
  import RptHide from './RptHide.vue'

  const props = defineProps({
    items: { type: Array, required: true },
    // The part key, for its Hide button.
    part: { type: String, default: '' },
  })
  const hasHints = computed(() => props.items.some(k => k.hint))
</script>
