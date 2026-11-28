<template>
  <div class="page-root">
    <v-card class="bk-card" flat>
      <v-card-title class="page-heading d-flex flex-wrap align-center ga-3 px-4 py-3">
        <v-icon icon="mdi-bullhorn" />
        <span>{{ t('How They Found Us') }}</span>
        <v-spacer />
        <v-select
          v-model="branchIds"
          class="source-branches"
          data-test="branches"
          density="compact"
          hide-details
          item-title="name"
          item-value="id"
          :items="branches"
          multiple
          persistent-placeholder
          :placeholder="t('All Branches')"
          variant="outlined"
        />
        <DateRangePicker v-model="dateRange" clearable />
        <v-btn
          data-test="edit-options"
          prepend-icon="mdi-pencil"
          :text="t('Options')"
          variant="text"
          @click="optionsDialog = true"
        />
        <v-btn prepend-icon="mdi-refresh" :text="t('Reload')" variant="text" @click="load" />
      </v-card-title>
      <v-progress-linear v-if="loading" color="primary" indeterminate />
      <v-divider />

      <v-card-text>
        <p class="text-body-2 text-medium-emphasis mb-4" data-test="summary">
          {{ t('{answered} of {added} new customers answered', totals) }}
        </p>

        <p v-if="!loading && totals.answered === 0" class="text-body-1" data-test="empty">
          {{ t('No answers for these dates and branches. The till asks when a cashier adds a new customer.') }}
        </p>
        <template v-else-if="totals.answered > 0">
          <div class="source-bars mb-8">
            <div v-for="row in ranked" :key="row.id" class="source-bar" data-test="source-bar">
              <div class="source-bar-name">{{ t(row.name) }}</div>
              <div class="source-bar-track">
                <div class="source-bar-fill bg-primary" :style="{ width: `${row.width}%` }" />
              </div>
              <div class="source-bar-value">{{ t('{n} customers, {share}%', { n: row.client_count, share: row.share }) }}</div>
            </div>
          </div>

          <div class="text-subtitle-1 font-weight-medium mb-2">{{ t('By branch') }}</div>
          <v-table data-test="by-branch" density="comfortable">
            <thead>
              <tr>
                <th>{{ t('Branch') }}</th>
                <th v-for="row in ranked" :key="row.id" class="text-end">{{ t(row.name) }}</th>
                <th class="text-end">{{ t('Total') }}</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="line in byBranch" :key="line.branchId">
                <td>{{ branchName(line.branchId) }}</td>
                <td
                  v-for="(value, i) in line.values"
                  :key="ranked[i].id"
                  class="text-end"
                  :class="{ 'font-weight-bold text-primary': value > 0 && value === line.top }"
                >{{ value }}</td>
                <td class="text-end font-weight-medium">{{ line.total }}</td>
              </tr>
            </tbody>
          </v-table>
        </template>
      </v-card-text>
    </v-card>

    <ClientSourcesDialog v-model="optionsDialog" :can-edit="canEdit" @update:model-value="open => open || load()" />
  </div>
</template>

<script setup>
  import { computed, onMounted, ref, watch } from 'vue'
  import ClientSourcesDialog from '@/components/Clients/ClientSourcesDialog.vue'
  import DateRangePicker from '@/components/DateRangePicker.vue'
  import { authFetch } from '@/composables/useApi'
  import { useBranches } from '@/composables/useBranches'
  import { useNotify } from '@/composables/useNotify'
  import { usePageAccess } from '@/composables/usePageAccess'
  import { API_BASE } from '@/config'
  import { t } from '@/i18n'
  import { branchBreakdown, rankedSources, reportQuery, reportTotals } from '@/utils/clientSourceReport'

  const notify = useNotify()
  const { branches, fetchBranches } = useBranches()
  const { canEdit } = usePageAccess()
  const branchIds = ref([])
  const dateRange = ref([])
  const sources = ref([])
  const rows = ref([])
  const loading = ref(false)
  const optionsDialog = ref(false)

  const ranked = computed(() => rankedSources(sources.value, rows.value))
  const totals = computed(() => reportTotals(rows.value))
  const byBranch = computed(() => branchBreakdown(ranked.value, rows.value))

  function branchName (id) {
    if (id === 0) {return t('No branch')}
    return branches.value.find(b => b.id === id)?.name ?? t('Branch #{id}', { id })
  }

  // Only the newest request's answer is shown: a slow older one is dropped.
  let latest = 0
  async function load () {
    const mine = ++latest
    loading.value = true
    try {
      const res = await authFetch(`${API_BASE}/client_source_report${reportQuery(dateRange.value, branchIds.value)}`)
      const data = await res.json().catch(() => ({}))
      if (!res.ok) {throw new Error(data.error || t('Request failed with status {status}', { status: res.status }))}
      if (mine !== latest) {return}
      sources.value = data.sources ?? []
      rows.value = data.rows ?? []
    } catch (error) {
      if (mine !== latest) {return}
      rows.value = []
      notify.error(error.message)
    } finally {
      if (mine === latest) {loading.value = false}
    }
  }

  watch([branchIds, dateRange], load)
  onMounted(() => {
    fetchBranches().catch(error => notify.error(error.message))
    load()
  })
</script>

<style scoped>
.source-branches {
  flex: 0 1 260px;
  min-width: 200px;
}
.source-bars {
  display: grid;
  row-gap: 14px;
  max-width: 900px;
}
.source-bar {
  display: grid;
  grid-template-columns: minmax(110px, 200px) 1fr minmax(140px, max-content);
  align-items: center;
  column-gap: 16px;
}
.source-bar-fill {
  height: 18px;
  border-radius: 3px;
}
.source-bar-value {
  font-variant-numeric: tabular-nums;
}
@media (max-width: 600px) {
  .source-bar {
    grid-template-columns: 1fr max-content;
    row-gap: 4px;
  }
  .source-bar-track {
    grid-row: 2;
    grid-column: 1 / -1;
  }
}
</style>
