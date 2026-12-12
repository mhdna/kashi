<template>
  <div class="page-root">
    <v-card flat>
      <v-card-title class="page-heading d-flex flex-wrap align-center ga-3 px-4 py-3">
        <v-icon icon="mdi-door-open" />
        <span>{{ t('Access log') }}</span>
        <v-spacer />
        <v-select
          v-model="branchId"
          class="access-branch"
          data-test="branch"
          density="compact"
          hide-details
          item-title="name"
          item-value="id"
          :items="branches"
          :label="t('Branch')"
          variant="outlined"
        />
        <div class="d-flex align-center ga-1">
          <v-btn
            :aria-label="t('Previous day')"
            data-test="prev-day"
            icon="mdi-chevron-left"
            size="small"
            variant="text"
            @click="day = shiftDay(day, -1)"
          />
          <v-text-field
            v-model="day"
            class="access-day"
            data-test="day"
            density="compact"
            hide-details
            :max="today()"
            type="date"
            variant="outlined"
          />
          <v-btn
            :aria-label="t('Next day')"
            data-test="next-day"
            :disabled="day >= today()"
            icon="mdi-chevron-right"
            size="small"
            variant="text"
            @click="day = shiftDay(day, 1)"
          />
        </div>
      </v-card-title>

      <div class="px-4 pb-2">
        <v-btn-toggle
          v-model="filter"
          data-test="filter"
          density="compact"
          mandatory
          variant="outlined"
        >
          <v-btn v-for="f in ACCESS_FILTERS" :key="f" :data-test="`filter-${f}`" :value="f">
            {{ filterLabels[f] }}
            <span class="ms-2 text-medium-emphasis">{{ counts[f] }}</span>
          </v-btn>
        </v-btn-toggle>
      </div>
      <v-divider />

      <div v-if="!loading && statuses.length > 0" class="px-6 pt-3 text-body-2" data-test="till-statuses">
        <div
          v-for="st in statuses"
          :key="st.code"
          :class="st.tone === 'error' ? 'text-error' : 'text-medium-emphasis'"
          :data-test="`till-status-${st.tone}`"
        >
          {{ t(st.key, st.params) }}
        </div>
      </div>

      <div v-if="loading" class="pa-6 text-medium-emphasis" data-test="loading">{{ t('Loading the access log') }}</div>
      <v-alert
        v-else-if="loadError"
        class="ma-4"
        data-test="error"
        type="error"
        variant="tonal"
      >
        {{ loadError }}
      </v-alert>
      <div v-else-if="rows.length === 0" class="pa-6 text-medium-emphasis" data-test="empty">
        <template v-if="entries.length === 0">
          {{ t('Nothing at the door on this day.') }}
          <div class="text-caption mt-1">{{ t('The till reads the machine every 15 minutes and after each punch.') }}</div>
        </template>
        <template v-else>{{ t('No entries match this filter.') }}</template>
      </div>
      <div v-else class="access-grid pa-4" data-test="grid">
        <div
          v-for="row in rows"
          :key="row.id"
          :class="['access-card', { 'access-card--refused': row.refused }]"
          data-test="row"
        >
          <button
            v-if="row.picture"
            :aria-label="t('Open the picture')"
            class="access-thumb"
            data-test="thumb"
            type="button"
            @click="openPicture(row)"
          >
            <img v-if="thumbs[row.id]" alt="" :src="thumbs[row.id]">
          </button>
          <div v-else class="access-thumb access-thumb--empty text-caption text-medium-emphasis">
            {{ row.pictureWaiting ? t('Coming') : t('No picture') }}
          </div>
          <div class="access-info">
            <div class="d-flex align-baseline ga-2">
              <div class="access-who" data-test="who">
                <template v-if="row.staff">
                  <div class="text-truncate font-weight-medium">{{ row.name }}</div>
                  <div v-if="!row.linked" class="text-caption text-medium-emphasis">
                    {{ t('Machine ID {id}, nobody in kashi has it', { id: row.userId }) }}
                  </div>
                </template>
                <span v-else class="text-medium-emphasis">{{ t('Visitor') }}</span>
              </div>
              <v-spacer />
              <span class="access-time text-no-wrap" data-test="time">{{ row.time }}</span>
            </div>
            <div class="d-flex align-baseline ga-2 text-caption">
              <span class="text-medium-emphasis text-no-wrap" data-test="how">{{ row.method ? t(row.method) : t('Type {n}', { n: row.methodCode }) }}<template v-if="row.door">, {{ t('door {door}', { door: row.door }) }}</template></span>
              <v-spacer />
              <span
                :class="row.refused ? 'text-error font-weight-medium' : 'text-medium-emphasis'"
                data-test="result"
              >{{ row.refused ? t('Refused') : t('Let in') }}</span>
            </div>
          </div>
        </div>
      </div>
    </v-card>

    <v-dialog v-model="pictureDialog" max-width="720">
      <v-card v-if="pictureRow">
        <v-card-title class="text-wrap">
          {{ pictureRow.staff ? pictureRow.name : t('Visitor') }}, {{ pictureRow.time }}
        </v-card-title>
        <v-card-text>
          <img
            v-if="thumbs[pictureRow.id]"
            :alt="t('Picture at the door')"
            class="access-full"
            data-test="full-picture"
            :src="thumbs[pictureRow.id]"
          >
        </v-card-text>
        <v-card-actions>
          <v-spacer />
          <v-btn :text="t('Close')" @click="pictureDialog = false" />
        </v-card-actions>
      </v-card>
    </v-dialog>
  </div>
</template>

<script setup lang="ts">
  import { computed, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
  import { useAccessLog } from '@/composables/useAccessLog'
  import { useBranches } from '@/composables/useBranches'
  import { t } from '@/i18n'
  import { ACCESS_FILTERS, accessCounts, accessRows, shiftDay, tillStatuses, today } from '@/utils/accessLog'

  // Every entry at a branch's attendance machine door, one day at a time:
  // staff punches, visitors and refused faces, with the machine's snapshot.
  // The till reads them from the machine and sends them every 15 minutes.

  const { listAccessLog, fetchAccessPicture } = useAccessLog()
  const { branches, fetchBranches } = useBranches()

  const branchId = ref(null)
  const day = ref(today())
  const filter = ref('all')
  const entries = ref([])
  const tills = ref([])
  const statuses = computed(() => tillStatuses(tills.value))
  const loading = ref(false)
  const loadError = ref('')
  const thumbs = reactive({})
  const pictureDialog = ref(false)
  const pictureRow = ref(null)

  const filterLabels = computed(() => ({
    all: t('All'),
    staff: t('Staff'),
    visitors: t('Visitors'),
    refused: t('Refused'),
  }))
  const rows = computed(() => accessRows(entries.value, filter.value))
  const counts = computed(() => accessCounts(entries.value))

  function dropThumbs () {
    for (const id of Object.keys(thumbs)) {
      URL.revokeObjectURL(thumbs[id])
      delete thumbs[id]
    }
  }

  // Pictures load a few at a time, newest first, so a busy day doesn't fire
  // hundreds of requests at once. A newer load cancels an older one.
  let loadToken = 0
  async function loadPictures (token) {
    const queue = accessRows(entries.value).filter(r => r.picture)
    const worker = async () => {
      while (queue.length > 0 && token === loadToken) {
        const row = queue.shift()
        try {
          const url = await fetchAccessPicture(row.id)
          if (token === loadToken) {
            thumbs[row.id] = url
          } else {
            URL.revokeObjectURL(url)
          }
        } catch {
          // A missing picture just stays empty.
        }
      }
    }
    await Promise.all([worker(), worker(), worker(), worker()])
  }

  async function load () {
    if (!branchId.value || !day.value) {return}
    const token = ++loadToken
    loading.value = true
    loadError.value = ''
    dropThumbs()
    try {
      const answer = await listAccessLog(branchId.value, day.value)
      if (token !== loadToken) {return}
      entries.value = answer.entries
      tills.value = answer.tills
    } catch (error) {
      if (token !== loadToken) {return}
      entries.value = []
      tills.value = []
      loadError.value = error.message || t('The access log could not be loaded')
    } finally {
      if (token === loadToken) {loading.value = false}
    }
    if (token === loadToken) {loadPictures(token)}
  }

  function openPicture (row) {
    pictureRow.value = row
    pictureDialog.value = true
  }

  watch([branchId, day], load)

  onMounted(async () => {
    await fetchBranches()
    branchId.value = branches.value[0]?.id ?? null
  })
  onBeforeUnmount(() => {
    loadToken++
    dropThumbs()
  })
</script>

<style scoped>
.access-branch { max-width: 220px; }
.access-day { width: 170px; }
.access-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(220px, 1fr));
  gap: 12px;
}
.access-card {
  display: flex;
  flex-direction: column;
  border: 1px solid rgba(var(--v-border-color), var(--v-border-opacity));
  border-radius: 6px;
  overflow: hidden;
}
.access-card--refused { border-color: rgba(var(--v-theme-error), 0.6); }
.access-thumb {
  display: block;
  width: 100%;
  aspect-ratio: 4 / 3;
  padding: 0;
  border: 0;
  background: rgba(var(--v-theme-on-surface), 0.06);
  cursor: zoom-in;
}
.access-thumb--empty { display: flex; align-items: center; justify-content: center; cursor: default; }
.access-thumb img { width: 100%; height: 100%; object-fit: cover; display: block; }
.access-thumb:focus-visible { outline: 2px solid rgb(var(--v-theme-primary)); outline-offset: -2px; }
.access-info { padding: 8px 10px 10px; display: flex; flex-direction: column; gap: 2px; }
.access-who { min-width: 0; }
.access-time { font-variant-numeric: tabular-nums; }
.access-full { display: block; max-width: 100%; margin: 0 auto; }
</style>
