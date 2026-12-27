<template>
  <table class="rpt-table rpt-table--compact rpt-days">
    <thead>
      <tr>
        <th class="rpt-days__name" :colspan="width">{{ branch ? `${name} | ${branch}` : name }}<slot /></th>
      </tr>
      <tr>
        <template v-for="(half, h) in halves" :key="h">
          <th v-for="(col, c) in columns" :key="col.key" :class="[alignClass(col), splitClass(h, c)]">{{ col.title }}</th>
        </template>
      </tr>
    </thead>
    <tbody>
      <tr v-for="(_, i) in halves[0]" :key="i" class="rpt-days__day">
        <template v-for="(half, h) in halves" :key="h">
          <td v-for="(col, c) in columns" :key="col.key" :class="[alignClass(col), splitClass(h, c), half[i] ? rowClass(half[i]) : '']">
            <span v-if="c === 0 && half[i] && swatch(half[i])" class="rpt-swatch" :style="{ background: swatch(half[i]) }" />{{ half[i] ? cell(col, half[i]) : '' }}
          </td>
        </template>
      </tr>
    </tbody>
    <tfoot>
      <!-- The total closes the last half, under the hours it adds up. -->
      <tr class="rpt-days__total">
        <template v-for="(half, h) in halves" :key="h">
          <td v-for="(col, c) in columns" :key="col.key" :class="[alignClass(col), splitClass(h, c)]">
            {{ h === 0 && c === 0 ? t('Total') : (h === halves.length - 1 && col.type === 'hours' ? cell(col, total) : '') }}
          </td>
        </template>
      </tr>
      <tr v-for="(line, i) in figureLines" :key="i" class="rpt-days__figures">
        <template v-for="(figure, h) in line" :key="h">
          <td :class="splitClass(h, 0)" :colspan="workedAt">{{ figure?.label }}</td>
          <td class="rpt-right">{{ figure?.value }}</td>
          <td v-if="workedAt + 1 < columns.length" :colspan="columns.length - workedAt - 1" />
        </template>
      </tr>
    </tfoot>
  </table>
</template>

<script setup>
  import { computed } from 'vue'
  import { t } from './reportI18n'
  import { cellValue, displayCell } from './reportKit'

  // One employee's days as a single spreadsheet-like table: their name on
  // top, a row per day (split: the days in two halves side by side), the
  // total, then a few figures under it.
  const props = defineProps({
    name: { type: String, required: true },
    branch: { type: String, default: '' },
    // reportKit columns, one of them keyed 'worked'.
    columns: { type: Array, required: true },
    rows: { type: Array, required: true },
    total: { type: Object, required: true },
    // [{ label, value }], value already formatted.
    figures: { type: Array, required: true },
    split: { type: Boolean, default: false },
    // row => class name / branch colour ('' for none)
    rowClass: { type: Function, default: () => '' },
    swatch: { type: Function, default: () => '' },
  })

  const halves = computed(() => {
    if (!props.split) {return [props.rows]}
    const at = Math.ceil(props.rows.length / 2)
    return [props.rows.slice(0, at), props.rows.slice(at)]
  })
  const width = computed(() => props.columns.length * halves.value.length)
  // The figures' values line up under the hours worked, one per half.
  const workedAt = computed(() => props.columns.findIndex(c => c.key === 'worked'))
  // They read down the first half, then down the second.
  const figureLines = computed(() => {
    const lines = Math.ceil(props.figures.length / halves.value.length)
    return Array.from({ length: lines }, (_, i) => halves.value.map((__, h) => props.figures[h * lines + i] ?? null))
  })

  // No figure (a day off, no break) is an empty cell, as in a spreadsheet.
  const cell = (col, row) => (cellValue(col, row) === null ? '' : displayCell(col, row))
  // The second half starts with a heavier line, not with an empty column.
  const splitClass = (h, c) => (h > 0 && c === 0 ? 'rpt-days__split' : '')
  const alignClass = col => (col.type === 'hours' ? 'rpt-right' : '')
</script>
