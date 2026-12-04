<template>
  <v-container class="on-account-page px-4 px-md-6 pb-4 pb-md-6 pt-1 pt-md-2" fluid>
    <div class="d-flex align-center flex-wrap ga-3 mb-5">
      <h1 class="text-h4 font-weight-bold">{{ t('On Account') }}</h1>
      <v-spacer />
      <v-btn
        data-test="export-pdf"
        :disabled="loading"
        prepend-icon="mdi-file-pdf-box"
        :text="t('Export PDF')"
        variant="tonal"
        @click="exportPdf"
      />
    </div>

    <v-card class="mb-5" rounded="lg">
      <v-card-text>
        <div class="d-flex flex-wrap ga-2 mb-4" data-test="presets">
          <v-btn
            v-for="p in presets"
            :key="p.key"
            :active="preset === p.key"
            :data-test="`preset-${p.key}`"
            size="small"
            :text="p.title"
            variant="outlined"
            @click="applyPreset(p.key)"
          />
        </div>
        <v-row density="compact">
          <v-col cols="12" lg="3" sm="6">
            <v-text-field
              v-model="from"
              data-test="from"
              density="comfortable"
              hide-details
              :label="t('Start date')"
              type="date"
              variant="outlined"
              @update:model-value="preset = ''"
            />
          </v-col>
          <v-col cols="12" lg="3" sm="6">
            <v-text-field
              v-model="to"
              data-test="to"
              density="comfortable"
              hide-details
              :label="t('End date')"
              type="date"
              variant="outlined"
              @update:model-value="preset = ''"
            />
          </v-col>
          <v-col cols="12" lg="3" sm="6">
            <v-select
              v-model="branchId"
              clearable
              density="comfortable"
              hide-details
              item-title="name"
              item-value="id"
              :items="branches"
              :label="t('Branch')"
              prepend-inner-icon="mdi-store-outline"
              variant="outlined"
            />
          </v-col>
        </v-row>
      </v-card-text>
    </v-card>

    <div class="d-flex flex-wrap align-end ga-8 mb-5">
      <div>
        <div class="text-body-2 text-medium-emphasis">{{ t('Total owed') }}</div>
        <div class="text-h4 font-weight-bold text-error" data-test="total">{{ formatUSD(summary.total) }}</div>
      </div>
      <div>
        <div class="text-body-2 text-medium-emphasis">{{ t('Clients') }}</div>
        <div class="text-h6" data-test="counts">{{ t('{people} people, {sales} sales', { people: summary.people, sales: summary.sales }) }}</div>
      </div>
      <div v-if="summary.excludedPeople">
        <div class="text-body-2 text-medium-emphasis">{{ t('Left out') }}</div>
        <div class="text-h6" data-test="excluded">{{ t('{amount} from {people} people', { amount: formatUSD(summary.excludedTotal), people: summary.excludedPeople }) }}</div>
      </div>
    </div>

    <v-card rounded="lg">
      <v-card-text>
        <div class="d-flex flex-wrap align-center ga-2 mb-3">
          <v-text-field
            v-model="search"
            class="search"
            clearable
            data-test="search"
            density="compact"
            hide-details
            :placeholder="t('Search name or phone')"
            prepend-inner-icon="mdi-magnify"
            variant="outlined"
          />
          <v-spacer />
          <v-btn
            data-test="include-all"
            size="small"
            :text="t('Include all')"
            variant="text"
            @click="setAll(true)"
          />
          <v-btn
            data-test="exclude-all"
            size="small"
            :text="t('Leave all out')"
            variant="text"
            @click="setAll(false)"
          />
        </div>

        <v-progress-linear v-if="loading" class="mb-2" indeterminate />
        <div v-if="!loading && people.length === 0" class="text-medium-emphasis py-6 text-center" data-test="empty">
          {{ t('Nobody owes anything in this period.') }}
        </div>

        <v-table v-else density="comfortable">
          <thead>
            <tr>
              <th class="check" />
              <th>{{ t('Name') }}</th>
              <th>{{ t('Phone') }}</th>
              <th class="text-end">{{ t('Sales') }}</th>
              <th class="text-end">{{ t('Owed') }}</th>
              <th class="check" />
            </tr>
          </thead>
          <tbody>
            <template v-for="p in shown" :key="p.key">
              <tr :class="{ 'left-out': excluded.has(p.key) }" :data-test="`person-${p.key}`">
                <td class="check">
                  <v-checkbox-btn
                    :data-test="`include-${p.key}`"
                    density="compact"
                    :model-value="!excluded.has(p.key)"
                    @update:model-value="toggle(p.key, $event)"
                  />
                </td>
                <td class="font-weight-medium">{{ p.name || t('No client') }}</td>
                <td>{{ p.phone }}</td>
                <td class="text-end">{{ p.sales.length }}</td>
                <td class="text-end font-weight-bold text-error">{{ formatUSD(p.total) }}</td>
                <td class="check">
                  <v-btn
                    :aria-label="t('Show sales')"
                    :data-test="`open-${p.key}`"
                    density="comfortable"
                    :icon="open.has(p.key) ? 'mdi-chevron-up' : 'mdi-chevron-down'"
                    size="small"
                    variant="text"
                    @click="toggleOpen(p.key)"
                  />
                </td>
              </tr>
              <tr v-if="open.has(p.key)" class="sales-row">
                <td colspan="6">
                  <v-table :data-test="`sales-${p.key}`" density="compact">
                    <thead>
                      <tr>
                        <th>{{ t('Date') }}</th>
                        <th>{{ t('Invoice') }}</th>
                        <th>{{ t('Branch') }}</th>
                        <th>{{ t('Salesperson') }}</th>
                        <th class="text-end">{{ t('Sale') }}</th>
                        <th class="text-end">{{ t('Owed') }}</th>
                      </tr>
                    </thead>
                    <tbody>
                      <tr v-for="s in p.sales" :key="s.id">
                        <td>{{ when(s.occurred_at) }}</td>
                        <td>{{ s.branch_invoice_code }}</td>
                        <td>{{ s.branch_name }}</td>
                        <td>{{ s.salesperson_name }}</td>
                        <td class="text-end">{{ formatUSD(s.grand_total) }}</td>
                        <td class="text-end text-error">{{ formatUSD(s.on_account) }}</td>
                      </tr>
                    </tbody>
                  </v-table>
                </td>
              </tr>
            </template>
          </tbody>
        </v-table>
      </v-card-text>
    </v-card>
  </v-container>
</template>

<script setup lang="ts">
  import { computed, onMounted, ref, watch } from 'vue'
  import { authFetch } from '@/composables/useApi'
  import { useBranches } from '@/composables/useBranches'
  import { useNotify } from '@/composables/useNotify'
  import { API_BASE } from '@/config'
  import { t } from '@/i18n'
  import { formatUSD } from '@/utils/money'
  import { groupByPerson, matchesSearch, presetRange, reportTables, summarize } from '@/utils/onAccount'
  import { printReport } from '@/utils/reportExport'
  import { performanceSheet } from '@/utils/salespersonPdf'

  const STORE_KEY = 'kashi.onAccount'
  const { branches, fetchBranches } = useBranches()
  const notify = useNotify()

  const presets = [
    { key: 'cycle', title: t('26th of last month to yesterday') },
    { key: 'yesterday', title: t('Yesterday') },
    { key: 'week', title: t('Last 7 days') },
    { key: 'month', title: t('This month') },
    { key: 'last-month', title: t('Last month') },
    { key: 'all', title: t('All time') },
  ]

  // The period, branch and who is left out are remembered between visits.
  function saved () {
    try {
      return JSON.parse(localStorage.getItem(STORE_KEY)) || {}
    } catch {
      return {}
    }
  }
  const memory = saved()
  const preset = ref(memory.preset ?? 'cycle')
  const start = (preset.value && presetRange(preset.value)) || { from: memory.from ?? '', to: memory.to ?? '' }
  const from = ref(start.from)
  const to = ref(start.to)
  const branchId = ref(memory.branchId ?? null)
  const excluded = ref(new Set(Array.isArray(memory.excluded) ? memory.excluded : []))
  const search = ref('')
  const open = ref(new Set())
  const sales = ref([])
  const loading = ref(false)

  const people = computed(() => groupByPerson(sales.value))
  const shown = computed(() => people.value.filter(p => matchesSearch(p, search.value)))
  const summary = computed(() => summarize(people.value, excluded.value))

  function remember () {
    localStorage.setItem(STORE_KEY, JSON.stringify({
      preset: preset.value, from: from.value, to: to.value, branchId: branchId.value, excluded: [...excluded.value],
    }))
  }

  function applyPreset (key) {
    const range = presetRange(key)
    from.value = range.from
    to.value = range.to
    preset.value = key
  }
  function toggle (key, include) {
    const next = new Set(excluded.value)
    if (include) {next.delete(key)} else {next.add(key)}
    excluded.value = next
    remember()
  }
  // Applies to the people the search shows, so "leave all out, then tick two" works.
  function setAll (include) {
    const next = new Set(excluded.value)
    for (const p of shown.value) {
      if (include) {next.delete(p.key)} else {next.add(p.key)}
    }
    excluded.value = next
    remember()
  }
  function toggleOpen (key) {
    const next = new Set(open.value)
    if (next.has(key)) {next.delete(key)} else {next.add(key)}
    open.value = next
  }

  const when = at => new Date(at).toLocaleString(undefined, { dateStyle: 'medium', timeStyle: 'short', timeZone: 'Asia/Beirut' })
  const day = at => new Date(at).toLocaleDateString(undefined, { dateStyle: 'medium', timeZone: 'Asia/Beirut' })
  const periodLabel = computed(() => (from.value || to.value) ? `${from.value || '…'} → ${to.value || '…'}` : t('All time'))

  let loadSeq = 0
  async function load () {
    const seq = ++loadSeq
    const stale = () => seq !== loadSeq
    if (from.value && to.value && from.value > to.value) return
    loading.value = true
    const params = new URLSearchParams()
    if (from.value) {params.set('from', from.value)}
    if (to.value) {params.set('to', to.value)}
    if (branchId.value) {params.set('branch_id', branchId.value)}
    try {
      const response = await authFetch(`${API_BASE}/on_account_report?${params}`)
      if (stale()) return
      if (!response.ok) throw new Error(t('Failed to load on account sales ({status})', { status: response.status }))
      const data = await response.json()
      if (stale()) return
      sales.value = data?.sales ?? []
    } catch (error) {
      if (stale()) return
      notify.error(error.message)
      sales.value = []
    } finally {
      if (!stale()) {loading.value = false}
    }
  }

  async function exportPdf () {
    const branch = branchId.value == null ? t('All branches') : (branches.value.find(b => b.id === branchId.value)?.name ?? '')
    const tables = reportTables(people.value, excluded.value, { money: formatUSD, date: day, noClient: t('No client'), t })
    const sheet = performanceSheet({
      title: t('On Account'),
      period: periodLabel.value,
      branch,
      generated: new Date().toLocaleString(undefined, { dateStyle: 'medium', timeStyle: 'short' }),
      tables,
    })
    try {
      await printReport(sheet, { title: `${t('On Account')} ${periodLabel.value}` })
    } catch (error) {
      notify.error(error.message)
    }
  }

  watch([from, to, branchId], () => {
    remember()
    load()
  })
  onMounted(() => {
    fetchBranches()
    load()
  })
</script>

<style scoped>
.check { width: 44px; }
.search { max-width: 320px; }
.left-out td { opacity: 0.45; }
.sales-row > td { background: rgba(var(--v-theme-on-surface), 0.03); }
</style>
