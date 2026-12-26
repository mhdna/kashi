<template>
  <p v-if="rows.length === 0" class="rpt-empty">{{ empty }}</p>
  <table v-else class="rpt-table" :class="{ 'rpt-table--compact': compact }">
    <thead>
      <tr>
        <th v-if="numbered" class="rpt-num">#</th>
        <th v-for="col in columns" :key="col.key" :class="alignClass(col)">{{ col.title }}</th>
      </tr>
    </thead>
    <tbody>
      <tr v-for="(row, i) in shownRows" :key="i" :class="rowClass ? rowClass(row) : ''">
        <td v-if="numbered" class="rpt-num">{{ i + 1 }}</td>
        <td v-for="col in columns" :key="col.key" :class="[alignClass(col), col.cellClass ? col.cellClass(row) : '']">
          {{ displayCell(col, row) }}
        </td>
      </tr>
    </tbody>
    <tfoot v-if="total">
      <tr>
        <td v-if="numbered" />
        <td v-for="col in columns" :key="col.key" :class="alignClass(col)">
          {{ total[col.key] === undefined ? '' : displayCell(col, total) }}
        </td>
      </tr>
    </tfoot>
  </table>
  <p v-if="rows.length > shownRows.length" class="rpt-note">
    {{ t('Showing the first {n} of {total} rows; the CSV export has them all.', { n: shownRows.length, total: rows.length }) }}
  </p>
</template>

<script setup>
  import { computed } from 'vue'
  import { t } from './reportI18n'
  import { displayCell } from './reportKit'

  // A printed table. columns: [{ key, title, type?, value? }] (see
  // reportKit's column types); total: an optional footer row keyed like rows.
  const props = defineProps({
    columns: { type: Array, required: true },
    rows: { type: Array, required: true },
    total: { type: Object, default: null },
    limit: { type: Number, default: 0 },
    numbered: { type: Boolean, default: false },
    compact: { type: Boolean, default: false },
    empty: { type: String, default: () => t('Nothing in this period.') },
    // row => class name, to colour a row (e.g. 'rpt-row--warn').
    rowClass: { type: Function, default: null },
  })

  const shownRows = computed(() => (props.limit > 0 ? props.rows.slice(0, props.limit) : props.rows))

  // columns: { cellClass: row => '…' } colours a cell's text (e.g.
  // 'rpt-up' / 'rpt-down').
  // Codes, phone numbers and dates stay on one line.
  const NOWRAP = new Set(['product_code', 'phone', 'client_phone', 'invoice_code'])
  function alignClass (col) {
    const isDate = col.type === 'date' || col.type === 'datetime'
    if (col.right || (col.type && col.type !== 'text' && !isDate)) {return 'rpt-right'}
    return isDate || NOWRAP.has(col.key) ? 'rpt-nowrap' : ''
  }
</script>
