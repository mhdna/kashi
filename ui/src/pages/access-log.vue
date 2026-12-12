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
      </v-card-title>

      <div class="d-flex flex-wrap align-center ga-3 px-4 pb-3">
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
        <v-select
          v-model="rangePick"
          class="access-range"
          data-test="range"
          density="compact"
          hide-details
          :items="rangeItems"
          :label="t('Days')"
          variant="outlined"
        />
        <template v-if="rangePick === 'custom'">
          <v-text-field
            v-model="customFrom"
            class="access-day"
            data-test="from"
            density="compact"
            hide-details
            :label="t('From')"
            :max="today()"
            type="date"
            variant="outlined"
          />
          <v-text-field
            v-model="customTo"
            class="access-day"
            data-test="to"
            density="compact"
            hide-details
            :label="t('To')"
            :max="today()"
            type="date"
            variant="outlined"
          />
        </template>
        <v-text-field
          v-model="search"
          class="access-search"
          clearable
          data-test="search"
          density="compact"
          hide-details
          :label="t('Search by name')"
          prepend-inner-icon="mdi-magnify"
          variant="outlined"
        />
      </div>
      <v-divider />

      <div v-if="statuses.length > 0" class="px-6 pt-3 text-body-2" data-test="till-statuses">
        <div
          v-for="(st, i) in statuses"
          :key="`${st.code}-${i}`"
          :class="st.tone === 'error' ? 'text-error' : 'text-medium-emphasis'"
          :data-test="`till-status-${st.tone}`"
        >
          {{ t(st.key, st.params) }}
        </div>
      </div>

      <div v-if="loading && entries.length === 0" class="pa-6 text-medium-emphasis" data-test="loading">{{ t('Loading the access log') }}</div>
      <v-alert
        v-else-if="loadError && entries.length === 0"
        class="ma-4"
        data-test="error"
        type="error"
        variant="tonal"
      >
        {{ loadError }}
      </v-alert>
      <div v-else-if="entries.length === 0" class="pa-6 text-medium-emphasis" data-test="empty">
        <template v-if="filtered">{{ t('No entries match these filters.') }}</template>
        <template v-else>
          {{ t('Nothing at the door yet.') }}
          <div class="text-caption mt-1">{{ t('The till reads the machine every minute and after each punch.') }}</div>
        </template>
      </div>
      <div v-else class="pa-4" data-test="feed">
        <section v-for="group in groups" :key="group.day" class="mb-5" data-test="day-group">
          <h3 class="access-day-title text-subtitle-1 mb-2" data-test="day-title">
            {{ t(dayTitle(group.day).key, dayTitle(group.day).params) }}
            <span class="text-medium-emphasis text-body-2 ms-2">{{ group.rows.length }}</span>
          </h3>
          <div class="access-grid" data-test="grid">
            <div
              v-for="row in group.rows"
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
                  <span class="text-medium-emphasis text-no-wrap" data-test="how">{{ howText(row) }}</span>
                  <v-spacer />
                  <span
                    :class="row.refused ? 'text-error font-weight-medium' : 'text-medium-emphasis'"
                    data-test="result"
                  >{{ row.refused ? t('Refused') : t('Let in') }}</span>
                </div>
              </div>
            </div>
          </div>
        </section>

        <div ref="sentinel" class="d-flex justify-center py-4" data-test="more">
          <v-btn
            v-if="next"
            data-test="load-more"
            :loading="loading"
            variant="text"
            @click="loadMore"
          >
            {{ t('Show more') }}
          </v-btn>
          <span v-else-if="olderComing" class="text-caption text-medium-emphasis" data-test="end">{{ t('Older entries are still on the way from the machine.') }}</span>
          <span v-else class="text-caption text-medium-emphasis" data-test="end">{{ t('That is everything.') }}</span>
        </div>
        <div v-if="loadError" class="text-error text-body-2 text-center pb-4" data-test="more-error">{{ loadError }}</div>
      </div>
    </v-card>

    <v-dialog v-model="pictureDialog" class="access-viewer-dialog" fullscreen>
      <div
        v-if="pictureRow"
        class="access-viewer"
        data-test="viewer"
        tabindex="0"
        @keydown="onViewerKey"
      >
        <div class="access-viewer-bar d-flex flex-wrap align-center ga-3 px-4 py-2">
          <div class="me-2">
            <div class="text-subtitle-1 font-weight-medium" data-test="viewer-title">
              {{ pictureRow.staff ? pictureRow.name : t('Visitor') }}
            </div>
            <div class="text-caption access-viewer-sub">
              {{ t(dayTitle(pictureRow.day).key, dayTitle(pictureRow.day).params) }}, {{ pictureRow.time }}, {{ howText(pictureRow) }},
              <span :class="pictureRow.refused ? 'text-error' : ''">{{ pictureRow.refused ? t('Refused') : t('Let in') }}</span>
            </div>
          </div>
          <v-spacer />
          <v-btn
            :aria-label="t('Zoom out')"
            data-test="zoom-out"
            :disabled="view.scale <= 1"
            icon="mdi-magnify-minus-outline"
            variant="text"
            @click="view = zoomOut(view, frameW, frameH)"
          />
          <span class="access-zoom text-body-2" data-test="zoom">{{ percent(view) }}</span>
          <v-btn
            :aria-label="t('Zoom in')"
            data-test="zoom-in"
            :disabled="view.scale >= MAX_ZOOM"
            icon="mdi-magnify-plus-outline"
            variant="text"
            @click="view = zoomIn(view, frameW, frameH)"
          />
          <v-btn
            data-test="zoom-fit"
            :disabled="view.scale === 1"
            variant="text"
            @click="view = resetView()"
          >
            {{ t('Fit') }}
          </v-btn>
          <span class="text-caption access-viewer-sub">{{ pictureIndex + 1 }} / {{ pictureRows.length }}</span>
          <v-btn
            :aria-label="t('Close')"
            data-test="viewer-close"
            icon="mdi-close"
            variant="text"
            @click="pictureDialog = false"
          />
        </div>

        <div
          ref="frame"
          :class="['access-viewer-frame', { 'access-viewer-frame--zoomed': view.scale > 1, 'access-viewer-frame--dragging': dragging }]"
          data-test="viewer-frame"
          @dblclick="onDoubleClick"
          @pointercancel="onPointerUp"
          @pointerdown="onPointerDown"
          @pointermove="onPointerMove"
          @pointerup="onPointerUp"
          @wheel.prevent="onWheel"
        >
          <img
            v-if="thumbs[pictureRow.id]"
            :alt="t('Picture at the door')"
            class="access-full"
            data-test="full-picture"
            draggable="false"
            :src="thumbs[pictureRow.id]"
            :style="{ transform: `translate(${view.x}px, ${view.y}px) scale(${view.scale})` }"
          >
          <v-btn
            :aria-label="t('Newer picture')"
            class="access-nav access-nav--prev"
            data-test="viewer-prev"
            :disabled="pictureIndex <= 0"
            icon="mdi-chevron-left"
            size="large"
            variant="text"
            @click.stop="stepPicture(-1)"
            @pointerdown.stop
          />
          <v-btn
            :aria-label="t('Older picture')"
            class="access-nav access-nav--next"
            data-test="viewer-next"
            :disabled="pictureIndex >= pictureRows.length - 1"
            icon="mdi-chevron-right"
            size="large"
            variant="text"
            @click.stop="stepPicture(1)"
            @pointerdown.stop
          />
        </div>
      </div>
    </v-dialog>
  </div>
</template>

<script setup lang="ts">
  import { computed, nextTick, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
  import { useAccessLog } from '@/composables/useAccessLog'
  import { useBranches } from '@/composables/useBranches'
  import { t } from '@/i18n'
  import { ACCESS_FILTERS, accessRows, appendPage, DAY_RANGES, dayRange, dayTitle, groupByDay, historyPending, tillStatuses, today } from '@/utils/accessLog'
  import { MAX_ZOOM, pan, percent, resetView, toggle, wheel, zoomIn, zoomOut } from '@/utils/pictureZoom'

  // Every entry at a branch's attendance machine door, newest first, more
  // on scroll: staff punches, visitors and refused faces, with the machine's
  // snapshot. The till reads them from the machine and sends them to kashi.

  const PAGE_SIZE = 60

  const { listAccessLogPage, fetchAccessPicture } = useAccessLog()
  const { branches, fetchBranches } = useBranches()

  const branchId = ref(null)
  const filter = ref('all')
  const rangePick = ref('all')
  const customFrom = ref('')
  const customTo = ref('')
  const search = ref('')
  const entries = ref([])
  const next = ref(null)
  const counts = ref({ all: 0, staff: 0, visitors: 0, refused: 0 })
  const tills = ref([])
  const statuses = computed(() => tillStatuses(tills.value))
  const olderComing = computed(() => historyPending(tills.value))
  const loading = ref(false)
  const loadError = ref('')
  const thumbs = reactive({})
  const sentinel = ref(null)

  const filterLabels = computed(() => ({
    all: t('All'),
    staff: t('Staff'),
    visitors: t('Visitors'),
    refused: t('Refused'),
  }))
  const rangeLabels = {
    all: 'All time',
    today: 'Today',
    yesterday: 'Yesterday',
    week: 'Last 7 days',
    month: 'Last 30 days',
    thisMonth: 'This month',
    custom: 'Pick days',
  }
  const rangeItems = computed(() => DAY_RANGES.map(value => ({ value, title: t(rangeLabels[value]) })))
  const rows = computed(() => accessRows(entries.value))
  const groups = computed(() => groupByDay(rows.value))
  const range = computed(() => dayRange(rangePick.value, new Date(), { from: customFrom.value, to: customTo.value }))
  const filtered = computed(() => filter.value !== 'all' || Boolean(range.value.from || range.value.to) || Boolean((search.value ?? '').trim()))

  function howText (row) {
    const how = row.method ? t(row.method) : t('Type {n}', { n: row.methodCode })
    return row.door ? `${how}, ${t('door {door}', { door: row.door })}` : how
  }

  function dropThumbs () {
    for (const id of Object.keys(thumbs)) {
      URL.revokeObjectURL(thumbs[id])
      delete thumbs[id]
    }
  }

  // Pictures load a few at a time, in feed order, so a long page doesn't
  // fire hundreds of requests at once. A new search cancels the old one.
  let loadToken = 0
  const pictureQueue = []
  let pictureWorkers = 0
  function queuePictures (newRows, token) {
    pictureQueue.push(...newRows.filter(r => r.picture).map(r => ({ id: r.id, token })))
    while (pictureWorkers < 4 && pictureQueue.length > 0) {
      pictureWorkers++
      pictureWorker().finally(() => { pictureWorkers-- })
    }
  }
  async function pictureWorker () {
    while (pictureQueue.length > 0) {
      const job = pictureQueue.shift()
      if (job.token !== loadToken || thumbs[job.id]) {continue}
      try {
        const url = await fetchAccessPicture(job.id)
        if (job.token === loadToken) {
          thumbs[job.id] = url
        } else {
          URL.revokeObjectURL(url)
        }
      } catch {
        // A missing picture just stays empty.
      }
    }
  }

  async function fetchPage (token, cursor) {
    loading.value = true
    loadError.value = ''
    try {
      const page = await listAccessLogPage({
        branchId: branchId.value,
        filter: filter.value,
        from: range.value.from,
        to: range.value.to,
        search: search.value ?? '',
        next: cursor,
        pageSize: PAGE_SIZE,
      })
      if (token !== loadToken) {return}
      const before = new Set(entries.value.map(e => e.id))
      entries.value = appendPage(entries.value, page.entries)
      next.value = page.next
      counts.value = page.counts
      tills.value = page.tills
      queuePictures(accessRows(page.entries.filter(e => !before.has(e.id))), token)
    } catch (error) {
      if (token !== loadToken) {return}
      loadError.value = error.message || t('The access log could not be loaded')
    } finally {
      if (token === loadToken) {loading.value = false}
    }
    // A short first page may not fill the screen: keep going while the
    // bottom is still in view.
    await nextTick()
    if (token === loadToken && sentinelVisible) {loadMore()}
  }

  function reload () {
    if (!branchId.value) {return}
    const token = ++loadToken
    pictureQueue.length = 0
    dropThumbs()
    entries.value = []
    next.value = null
    fetchPage(token, null)
  }

  function loadMore () {
    if (loading.value || !next.value || !branchId.value) {return}
    fetchPage(loadToken, next.value)
  }

  // Infinite scroll: the bottom of the feed coming into view loads more.
  let observer = null
  let sentinelVisible = false
  watch(sentinel, el => {
    observer?.disconnect()
    sentinelVisible = false
    if (!el || typeof IntersectionObserver === 'undefined') {return}
    observer = new IntersectionObserver(seen => {
      sentinelVisible = seen.some(s => s.isIntersecting)
      if (sentinelVisible) {loadMore()}
    }, { rootMargin: '600px' })
    observer.observe(el)
  })

  let searchTimer = null
  watch(search, () => {
    clearTimeout(searchTimer)
    searchTimer = setTimeout(reload, 300)
  })
  watch([branchId, filter, () => range.value.from, () => range.value.to], reload)

  // The picture viewer: big, with zoom (buttons, wheel, double click, keys),
  // drag to move a zoomed picture, and arrows through the loaded pictures.
  const pictureDialog = ref(false)
  const pictureRow = ref(null)
  const view = ref(resetView())
  const frame = ref(null)
  const frameW = ref(0)
  const frameH = ref(0)
  const dragging = ref(false)
  let dragFrom = null

  const pictureRows = computed(() => rows.value.filter(r => r.picture))
  const pictureIndex = computed(() => pictureRows.value.findIndex(r => r.id === pictureRow.value?.id))

  function measure () {
    const rect = frame.value?.getBoundingClientRect?.()
    frameW.value = rect?.width ?? 0
    frameH.value = rect?.height ?? 0
  }

  function showPicture (row) {
    pictureRow.value = row
    view.value = resetView()
  }

  async function openPicture (row) {
    showPicture(row)
    pictureDialog.value = true
    await nextTick()
    measure()
    document.querySelector('[data-test="viewer"]')?.focus?.()
  }

  function stepPicture (step) {
    const target = pictureRows.value[pictureIndex.value + step]
    if (target) {showPicture(target)}
    // Reaching the oldest loaded picture loads the next page.
    if (step > 0 && pictureIndex.value >= pictureRows.value.length - 3) {loadMore()}
  }

  function pointerOffset (event) {
    const rect = frame.value?.getBoundingClientRect?.()
    if (!rect) {return { px: 0, py: 0 }}
    return { px: event.clientX - rect.left - rect.width / 2, py: event.clientY - rect.top - rect.height / 2 }
  }

  function onWheel (event) {
    measure()
    const { px, py } = pointerOffset(event)
    view.value = wheel(view.value, event.deltaY, frameW.value, frameH.value, px, py)
  }

  function onDoubleClick (event) {
    measure()
    const { px, py } = pointerOffset(event)
    view.value = toggle(view.value, frameW.value, frameH.value, px, py)
  }

  function onPointerDown (event) {
    if (view.value.scale <= 1) {return}
    measure()
    dragging.value = true
    dragFrom = { x: event.clientX, y: event.clientY }
    event.currentTarget?.setPointerCapture?.(event.pointerId)
  }

  function onPointerMove (event) {
    if (!dragging.value || !dragFrom) {return}
    view.value = pan(view.value, event.clientX - dragFrom.x, event.clientY - dragFrom.y, frameW.value, frameH.value)
    dragFrom = { x: event.clientX, y: event.clientY }
  }

  function onPointerUp () {
    dragging.value = false
    dragFrom = null
  }

  function onViewerKey (event) {
    measure()
    switch (event.key) {
      case 'ArrowLeft': { stepPicture(-1); break }
      case 'ArrowRight': { stepPicture(1); break }
      case '+':
      case '=': { view.value = zoomIn(view.value, frameW.value, frameH.value); break }
      case '-': { view.value = zoomOut(view.value, frameW.value, frameH.value); break }
      case '0': { view.value = resetView(); break }
      default: { return }
    }
    event.preventDefault()
  }

  onMounted(async () => {
    await fetchBranches()
    branchId.value = branches.value[0]?.id ?? null
  })
  onBeforeUnmount(() => {
    loadToken++
    pictureQueue.length = 0
    clearTimeout(searchTimer)
    observer?.disconnect()
    dropThumbs()
  })
</script>

<style scoped>
.access-branch { max-width: 220px; }
.access-range { max-width: 180px; }
.access-day { max-width: 170px; }
.access-search { max-width: 240px; min-width: 180px; }
.access-day-title { font-weight: 500; }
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

.access-viewer {
  display: flex;
  flex-direction: column;
  width: 100%;
  height: 100%;
  background: #0d0d0d;
  color: #f2f2f2;
  outline: none;
}
.access-viewer-bar { background: #181818; border-bottom: 1px solid #2a2a2a; }
.access-viewer-sub { color: #b0b0b0; }
.access-zoom { min-width: 48px; text-align: center; font-variant-numeric: tabular-nums; }
.access-viewer-frame {
  position: relative;
  flex: 1;
  overflow: hidden;
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: zoom-in;
  touch-action: none;
  user-select: none;
}
.access-viewer-frame--zoomed { cursor: grab; }
.access-viewer-frame--dragging { cursor: grabbing; }
.access-full {
  width: 100%;
  height: 100%;
  object-fit: contain;
  transform-origin: center;
  transition: transform 0.12s ease-out;
}
.access-viewer-frame--dragging .access-full { transition: none; }
.access-nav {
  position: absolute;
  top: 50%;
  transform: translateY(-50%);
  color: #f2f2f2;
  background: rgba(0, 0, 0, 0.45);
}
.access-nav--prev { left: 12px; }
.access-nav--next { right: 12px; }
</style>
