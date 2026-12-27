<template>
  <table class="rpt-table rpt-table--compact rpt-days">
    <thead>
      <tr>
        <th class="rpt-days__name" :colspan="columns.length">{{ name }}<slot /></th>
      </tr>
      <tr>
        <th v-for="col in columns" :key="col.key">{{ col.title }}</th>
      </tr>
    </thead>
    <tbody>
      <tr v-for="(row, i) in rows" :key="i" class="rpt-days__day" :class="rowClass(row)">
        <td v-for="col in columns" :key="col.key" :class="alignClass(col)">{{ cell(col, row) }}</td>
      </tr>
    </tbody>
    <tfoot>
      <tr class="rpt-days__total">
        <td v-for="(col, c) in columns" :key="col.key" :class="alignClass(col)">
          {{ c === 0 ? t('Total') : (col.type === 'hours' ? cell(col, total) : '') }}
        </td>
      </tr>
      <tr v-for="figure in figures" :key="figure.label" class="rpt-days__figures">
        <td>{{ figure.label }}</td>
        <td>{{ figure.value }}</td>
        <td v-for="n in columns.length - 2" :key="n" />
      </tr>
    </tfoot>
  </table>
</template>

<script setup>
  import { t } from './reportI18n'
  import { cellValue, displayCell } from './reportKit'

  // One employee's days, the way someone would type them in a spreadsheet:
  // the name on top, a row per day, the total, then a few figures under it.
  defineProps({
    name: { type: String, required: true },
    // reportKit columns.
    columns: { type: Array, required: true },
    rows: { type: Array, required: true },
    total: { type: Object, required: true },
    // [{ label, value }], value already formatted.
    figures: { type: Array, required: true },
    // row => class name
    rowClass: { type: Function, default: () => '' },
  })

  // No figure (a day off, no break) is an empty cell, as in a spreadsheet.
  const cell = (col, row) => (cellValue(col, row) === null ? '' : displayCell(col, row))
  const alignClass = col => (col.type === 'hours' ? 'rpt-right' : '')
</script>
