<template>
  <v-card class="w-100 h-100 d-flex flex-column" :class="{ 'overflow-y-auto': xs }">
    <v-toolbar color="transparent" density="compact" flat>
      <v-btn icon variant="text" @click="$refs.calendar.prev()">
        <v-icon icon="mdi-chevron-left" />
      </v-btn>
      <v-btn icon variant="text" @click="$refs.calendar.next()">
        <v-icon icon="mdi-chevron-right" />
      </v-btn>

      <v-toolbar-title class="text-subtitle-1 font-weight-medium">
        {{ title }}
      </v-toolbar-title>

      <v-spacer />

      <v-autocomplete
        v-if="!xs"
        v-model="selectedEvent"
        class="me-3"
        clearable
        density="compact"
        hide-details
        item-title="name"
        :items="searchEvents"
        :placeholder="t('Search events')"
        prepend-inner-icon="mdi-magnify"
        return-object
        variant="outlined"
        width="280"
        @update:model-value="goToEvent"
      />

      <!-- Phones: icon-only buttons so the toolbar fits on one line. -->
      <template v-if="xs">
        <v-btn :aria-label="t('Manage events')" icon="mdi-calendar-plus" variant="text" @click="manageOpen = true" />
        <v-btn :aria-label="t('Events picture')" icon="mdi-image" variant="text" @click="openPoster" />
        <v-btn :aria-label="t('Today')" icon="mdi-calendar-today" variant="text" @click="goToToday" />
      </template>
      <template v-else>
        <v-btn
          class="me-2"
          prepend-icon="mdi-calendar-plus"
          :text="t('Events')"
          variant="tonal"
          @click="manageOpen = true"
        />
        <v-btn
          class="me-2"
          prepend-icon="mdi-image"
          :text="t('Picture')"
          variant="tonal"
          @click="openPoster"
        />
        <v-btn prepend-icon="mdi-calendar-today" :text="t('Today')" variant="tonal" @click="goToToday" />
      </template>
    </v-toolbar>

    <!-- Phones: the search gets its own full-width row. -->
    <div v-if="xs" class="px-3 pb-2">
      <v-autocomplete
        v-model="selectedEvent"
        clearable
        density="compact"
        hide-details
        item-title="name"
        :items="searchEvents"
        :placeholder="t('Search events')"
        prepend-inner-icon="mdi-magnify"
        return-object
        variant="outlined"
        @update:model-value="goToEvent"
      />
    </div>

    <v-divider />

    <!-- Phones: the grid gets a fixed share of the screen and the card
         scrolls on to the month's event list below it. -->
    <v-sheet :class="{ 'flex-grow-1': !xs, 'flex-shrink-0': xs }" :style="xs ? '' : 'min-height: 0;'">
      <v-calendar
        ref="calendar"
        v-model="value"
        :event-color="getEventColor"
        :events="events"
        :style="xs ? 'height: 60vh;' : 'height: 100%;'"
        :type="type"
        :weekdays="weekday"
        @change="getEvents"
      >
        <template #event="{ event }">
          <!-- A phone's day cell is ~50px: just the event's icon there; the
               names are in the list below the grid. -->
          <div class="d-flex align-center px-1" :class="{ 'justify-center': xs }" style="gap: 4px; overflow: hidden;">
            <v-icon v-if="event.icon" :icon="event.icon" size="14" />
            <span v-if="!xs" class="text-truncate">{{ event.name }}</span>
          </div>
        </template>
      </v-calendar>
    </v-sheet>

    <v-list v-if="xs" class="py-0" density="compact" lines="two">
      <v-list-subheader>{{ title }}</v-list-subheader>
      <v-list-item v-if="monthEvents.length === 0" class="text-medium-emphasis" :title="t('No events this month')" />
      <v-list-item
        v-for="event in monthEvents"
        :key="`${event.name}-${event.start.getTime()}`"
        :subtitle="eventDates(event)"
        :title="event.name"
      >
        <template #prepend>
          <v-avatar :color="event.color" size="32">
            <v-icon :icon="event.icon || 'mdi-calendar-star'" size="18" />
          </v-avatar>
        </template>
      </v-list-item>
    </v-list>

    <!-- Manage events: add / remove custom events and hide built-ins -->
    <v-dialog v-model="manageOpen" max-width="560" scrollable>
      <v-card>
        <v-card-title class="text-subtitle-1 d-flex align-center">
          {{ t('Calendar events') }}
          <v-spacer />
          <v-btn icon="mdi-close" size="small" variant="text" @click="manageOpen = false" />
        </v-card-title>
        <v-divider />

        <v-card-text>
          <template v-if="canEdit">
            <div class="text-subtitle-2 mb-2">{{ t('Add an event') }}</div>
            <v-row dense>
              <v-col cols="12" sm="6">
                <v-text-field
                  v-model="form.name"
                  density="compact"
                  hide-details
                  :label="t('Name')"
                  variant="outlined"
                />
              </v-col>
              <v-col cols="12" sm="6">
                <DateRangePicker v-model:from="form.start_date" v-model:to="form.end_date" />
              </v-col>
              <v-col cols="6" sm="6">
                <v-select
                  v-model="form.color"
                  density="compact"
                  hide-details
                  :items="colorOptions"
                  :label="t('Colour')"
                  variant="outlined"
                >
                  <template #prepend-inner>
                    <v-icon :color="form.color" icon="mdi-square" size="14" />
                  </template>
                </v-select>
              </v-col>
              <v-col cols="6" sm="6">
                <v-select
                  v-model="form.icon"
                  density="compact"
                  hide-details
                  :items="CALENDAR_ICONS"
                  :label="t('Icon')"
                  variant="outlined"
                >
                  <template #prepend-inner>
                    <v-icon :icon="form.icon || 'mdi-calendar-star'" size="16" />
                  </template>
                  <template #item="{ props: itemProps, item }">
                    <v-list-item v-bind="itemProps" :title="item.raw.replace('mdi-', '')">
                      <template #prepend>
                        <v-icon :icon="item.raw" />
                      </template>
                    </v-list-item>
                  </template>
                </v-select>
              </v-col>
            </v-row>
            <div class="d-flex justify-end mt-2">
              <v-btn
                :disabled="!canAdd"
                :loading="adding"
                prepend-icon="mdi-plus"
                size="small"
                :text="t('Add event')"
                variant="tonal"
                @click="addEvent"
              />
            </div>
          </template>

          <template v-if="customEvents.length > 0">
            <v-divider class="my-4" />
            <div class="text-subtitle-2 mb-1">{{ t('Your events') }}</div>
            <v-list density="compact">
              <v-list-item
                v-for="ev in customEvents"
                :key="ev.id"
                :subtitle="dateRangeLabel(ev.start_date, ev.end_date)"
                :title="ev.name"
              >
                <template #prepend>
                  <v-icon :color="ev.color" :icon="ev.icon" />
                </template>
                <template #append>
                  <v-btn
                    v-if="canEdit"
                    color="error"
                    icon="mdi-delete"
                    size="small"
                    variant="text"
                    @click="removeEvent(ev.id)"
                  />
                </template>
              </v-list-item>
            </v-list>
          </template>

          <v-divider class="my-4" />
          <div class="text-subtitle-2 mb-1">{{ t('Built-in events') }}</div>
          <v-select
            class="mb-2"
            density="compact"
            :disabled="!canEditSettings"
            hide-details
            item-title="title"
            item-value="value"
            :items="businessTypeItems"
            :label="t('Type of business')"
            :model-value="settingsStore.businessType"
            variant="outlined"
            @update:model-value="changeBusinessType"
          >
            <template #prepend-inner>
              <v-icon :icon="BUSINESS_TYPES[settingsStore.businessType]?.icon" size="18" />
            </template>
          </v-select>
          <p class="text-caption text-medium-emphasis mb-1">
            {{ t('The type picks which events are listed. Turn one off to hide it from the calendar and the appbar card.') }}
          </p>
          <template v-for="group in builtinGroups" :key="group.key">
            <v-list-subheader class="d-flex align-center px-0">
              <v-icon class="me-2" :icon="group.icon" size="16" />
              {{ group.title }}
              <v-spacer />
              <v-btn
                :disabled="!canEditSettings"
                size="x-small"
                :text="groupAllOn(group) ? 'Turn all off' : 'Turn all on'"
                variant="text"
                @click="toggleGroup(group)"
              />
            </v-list-subheader>
            <v-list density="compact">
              <v-list-item
                v-for="ev in group.events"
                :key="ev.name"
                :title="ev.name"
              >
                <template #prepend>
                  <v-icon :color="ev.color" :icon="ev.icon" />
                </template>
                <template #append>
                  <v-checkbox
                    color="primary"
                    density="compact"
                    :disabled="!canEditSettings"
                    hide-details
                    :model-value="!hiddenSet.has(ev.name)"
                    @update:model-value="toggleBuiltinEvent(ev.name)"
                  />
                </template>
              </v-list-item>
            </v-list>
          </template>
        </v-card-text>
      </v-card>
    </v-dialog>
    <!-- The month's events as a picture to send to people. -->
    <v-dialog v-model="posterOpen" max-width="560" scrollable>
      <v-card>
        <v-card-title class="text-subtitle-1 d-flex align-center">
          Events of {{ title }}
          <v-spacer />
          <v-btn icon="mdi-close" size="small" variant="text" @click="posterOpen = false" />
        </v-card-title>
        <v-divider />
        <v-card-text class="pa-3">
          <v-img v-if="posterUrl" :src="posterUrl" />
        </v-card-text>
        <v-divider />
        <v-card-actions>
          <v-spacer />
          <v-btn
            v-if="canShare"
            prepend-icon="mdi-share-variant"
            :text="t('Share')"
            variant="tonal"
            @click="sharePoster"
          />
          <v-btn
            color="primary"
            prepend-icon="mdi-download"
            :text="t('Download')"
            variant="flat"
            @click="downloadPoster"
          />
        </v-card-actions>
      </v-card>
    </v-dialog>
  </v-card>
</template>

<script setup>
  import { t } from '@/i18n'
  import { computed, onMounted, ref, watch } from 'vue'
  import { useRoute } from 'vue-router'
  import { useDisplay, useTheme  } from 'vuetify'
  import colors from 'vuetify/util/colors'
  import gbLogo from '@/assets/gb-logo.png'
  import { useCalendarEvents } from '@/composables/useCalendarEvents'
  import { useNotify } from '@/composables/useNotify'
  import { usePageAccess } from '@/composables/usePageAccess'
  import { BUSINESS_TYPES, CALENDAR_ICONS, EVENT_LISTS, eventsForBusiness, getEventsForRange } from '@/data/retailCalendarEvents'
  import { useAuthStore } from '@/stores/auth'
  import { useSettingsStore } from '@/stores/settings'
  import { canvasToBlob, drawMonthPoster } from '@/utils/monthPoster'

  // Read-only roles keep the page but lose add/edit/delete (see usePageAccess).
  const { canEdit } = usePageAccess()
  // The built-in event toggles write the global app settings, which the API
  // gates on the System section, not Calendar.
  const auth = useAuthStore()
  const canEditSettings = computed(() => auth.canEdit('system'))
  const { xs } = useDisplay()

  const settingsStore = useSettingsStore()
  const { listCalendarEvents, createCalendarEvent, deleteCalendarEvent } = useCalendarEvents()

  const type = ref('month')
  const weekday = ref([0, 1, 2, 3, 4, 5, 6])
  const value = ref('')
  const events = ref([])
  const rangeStart = ref(null)
  const selectedEvent = ref(null)

  // User-defined events + the currently visible calendar range, kept so we
  // can re-merge after an add / delete / hide without a page change.
  const customEvents = ref([])
  const lastRange = ref(null)

  const manageOpen = ref(false)
  const notify = useNotify()
  const adding = ref(false)
  const form = ref(blankForm())

  const colorOptions = [
    'primary', 'red', 'pink', 'purple', 'indigo', 'blue',
    'teal', 'green', 'orange', 'brown', 'blue-grey',
  ]

  function blankForm () {
    return { name: '', icon: 'mdi-calendar-star', color: 'primary', start_date: '', end_date: '' }
  }

  const canAdd = computed(() => {
    const f = form.value
    return f.name.trim() !== '' && f.start_date !== '' && f.end_date !== '' && f.end_date >= f.start_date
  })

  // --- Events picture ----------------------------------------------------
  const theme = useTheme()
  const posterOpen = ref(false)
  const posterUrl = ref('')
  let posterBlob = null
  const canShare = typeof navigator !== 'undefined' && !!navigator.canShare

  // "deep-orange" -> colors.deepOrange.base, "blue-darken-2" -> colors.blue.darken2,
  // theme names ("primary") -> the live theme colour.
  function colorToHex (name) {
    if (!name) return null
    if (name.startsWith('#')) return name
    const themed = theme.current.value.colors[name]
    if (themed) return themed
    const m = /^(.*?)(?:-(lighten|darken|accent)-(\d))?$/.exec(name)
    const family = m[1].replaceAll(/-(\w)/g, (_, c) => c.toUpperCase())
    return colors[family]?.[m[2] ? `${m[2]}${m[3]}` : 'base'] ?? null
  }

  async function openPoster () {
    try {
      const logo = new Image()
      logo.src = gbLogo
      await logo.decode()
      const canvas = drawMonthPoster({
        logo,
        month: rangeStart.value ?? new Date(),
        events: events.value,
        colorToHex,
      })
      posterBlob = await canvasToBlob(canvas)
      if (posterUrl.value) URL.revokeObjectURL(posterUrl.value)
      posterUrl.value = URL.createObjectURL(posterBlob)
      posterOpen.value = true
    } catch (error) {
      notify.error(error.message)
    }
  }

  function posterFileName () {
    const d = rangeStart.value ?? new Date()
    return `events-${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}.png`
  }

  function downloadPoster () {
    const a = document.createElement('a')
    a.href = posterUrl.value
    a.download = posterFileName()
    a.click()
  }

  async function sharePoster () {
    const file = new File([posterBlob], posterFileName(), { type: 'image/png' })
    if (!navigator.canShare({ files: [file] })) return downloadPoster()
    try {
      await navigator.share({ files: [file], title: `Events of ${title.value}` })
    } catch (error) {
      if (error.name !== 'AbortError') notify.error(error.message)
    }
  }

  const hiddenSet = computed(() => new Set(settingsStore.hiddenBuiltinEvents))

  // The built-in events of this business type, grouped by list for the
  // manage dialog. Lebanon first: it is part of every business type.
  const businessEvents = computed(() => eventsForBusiness(settingsStore.businessType))

  const builtinGroups = computed(() =>
    Object.entries(EVENT_LISTS)
      .map(([key, list]) => ({
        key,
        ...list,
        events: businessEvents.value.filter(e => e.list === key),
      }))
      .filter(group => group.events.length > 0),
  )

  const businessTypeItems = Object.entries(BUSINESS_TYPES)
    .map(([value, type]) => ({ value, title: type.title, icon: type.icon }))

  async function changeBusinessType (type) {
    try {
      await settingsStore.setBusinessType(type)
    } catch (error) {
      notify.error(error.message)
    }
  }

  // Turn a whole list on or off in one save.
  function groupAllOn (group) {
    return group.events.every(e => !hiddenSet.value.has(e.name))
  }

  async function toggleGroup (group) {
    const hidden = new Set(settingsStore.hiddenBuiltinEvents)
    const turnOn = !groupAllOn(group)
    for (const e of group.events) {
      if (turnOn) {
        hidden.delete(e.name)
      } else {
        hidden.add(e.name)
      }
    }
    try {
      await settingsStore.setHiddenBuiltinEvents([...hidden])
    } catch (error) {
      notify.error(error.message)
    }
  }

  const searchEvents = computed(() => {
    const year = rangeStart.value?.getFullYear() ?? new Date().getFullYear()

    const builtin = businessEvents.value
      .filter(event => !hiddenSet.value.has(event.name))
      .flatMap(event => event.dates(year).map(({ start, end, allDay }) => ({
        name: event.name,
        start,
        end,
        allDay,
      })))

    const custom = customEvents.value.map(ev => ({
      name: ev.name,
      start: new Date(`${String(ev.start_date).slice(0, 10)}T00:00:00`),
      end: new Date(`${String(ev.end_date).slice(0, 10)}T00:00:00`),
      allDay: true,
    }))

    return [...builtin, ...custom]
  })

  const title = computed(() => {
    if (!rangeStart.value) return ''
    return rangeStart.value.toLocaleDateString(undefined, { month: 'long', year: 'numeric' })
  })

  function renderRange () {
    if (!lastRange.value) return
    const { start, end } = lastRange.value
    events.value = getEventsForRange(start, end, {
      custom: customEvents.value,
      hidden: settingsStore.hiddenBuiltinEvents,
      businessType: settingsStore.businessType,
    })
  }

  function getEvents ({ start, end }) {
    rangeStart.value = new Date(`${start.date}T00:00:00`)
    lastRange.value = { start, end }
    renderRange()
  }

  // Phone list under the grid: the shown month's events, by start date.
  // events.value covers the whole visible grid (it spills into the
  // neighbouring months), so keep only those overlapping this month.
  const monthEvents = computed(() => {
    if (!rangeStart.value) return []
    const first = new Date(rangeStart.value.getFullYear(), rangeStart.value.getMonth(), 1)
    const last = new Date(rangeStart.value.getFullYear(), rangeStart.value.getMonth() + 1, 0, 23, 59, 59)
    return events.value
      .filter(event => event.end >= first && event.start <= last)
      .toSorted((a, b) => a.start - b.start)
  })

  function eventDates (event) {
    const opts = { month: 'short', day: 'numeric' }
    const s = event.start.toLocaleDateString(undefined, opts)
    const e = event.end.toLocaleDateString(undefined, opts)
    return s === e ? s : `${s} to ${e}`
  }

  function getEventColor (event) {
    return event.color
  }

  function dateRangeLabel (start, end) {
    const opts = { month: 'short', day: 'numeric', year: 'numeric' }
    const s = new Date(`${String(start).slice(0, 10)}T00:00:00`).toLocaleDateString(undefined, opts)
    const e = new Date(`${String(end).slice(0, 10)}T00:00:00`).toLocaleDateString(undefined, opts)
    return s === e ? s : `${s} to ${e}`
  }

  async function loadCustom () {
    try {
      customEvents.value = await listCalendarEvents()
    } catch (error) {
      notify.error(error.message)
    }
    renderRange()
  }

  async function addEvent () {
    if (!canAdd.value) return
    adding.value = true
    try {
      await createCalendarEvent({
        name: form.value.name.trim(),
        icon: form.value.icon.trim() || 'mdi-calendar-star',
        color: form.value.color,
        start_date: form.value.start_date,
        end_date: form.value.end_date,
      })
      form.value = blankForm()
      await loadCustom()
    } catch (error) {
      notify.error(error.message)
    } finally {
      adding.value = false
    }
  }

  async function removeEvent (id) {
    try {
      await deleteCalendarEvent(id)
      await loadCustom()
    } catch (error) {
      notify.error(error.message)
    }
  }

  async function toggleBuiltinEvent (name) {
    try {
      await settingsStore.toggleBuiltinEventHidden(name)
    } catch (error) {
      notify.error(error.message)
    }
  }

  // Re-merge whenever the hidden-built-ins set changes from the toggles.
  watch(() => settingsStore.hiddenBuiltinEvents, renderRange, { deep: true })
  watch(() => settingsStore.businessType, renderRange)

  onMounted(loadCustom)

  // ?date=YYYY-MM-DD&event=Name (the Upcoming events menu): show that month
  // with the event picked in the search. Watched, as the menu can be used
  // while already on this page.
  const route = useRoute()
  function openFromQuery () {
    const date = typeof route.query.date === 'string' ? route.query.date : ''
    if (!/^\d{4}-\d{2}-\d{2}$/.test(date)) return
    value.value = date
    const name = typeof route.query.event === 'string' ? route.query.event : ''
    const start = new Date(`${date}T00:00:00`).getTime()
    selectedEvent.value = searchEvents.value.find(e => e.name === name && e.start.getTime() === start)
      ?? (name ? { name, start: new Date(start) } : null)
  }
  watch(() => [route.query.date, route.query.event], openFromQuery, { immediate: true })

  function goToToday () {
    const today = new Date()
    const month = String(today.getMonth() + 1).padStart(2, '0')
    const day = String(today.getDate()).padStart(2, '0')
    value.value = `${today.getFullYear()}-${month}-${day}`
  }

  function goToEvent (event) {
    if (!event?.start) return

    const date = event.start
    const month = String(date.getMonth() + 1).padStart(2, '0')
    const day = String(date.getDate()).padStart(2, '0')
    value.value = `${date.getFullYear()}-${month}-${day}`
  }
</script>
