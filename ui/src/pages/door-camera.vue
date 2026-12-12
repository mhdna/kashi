<template>
  <div class="page-root">
    <v-card flat>
      <v-card-title class="page-heading d-flex flex-wrap align-center ga-3 px-4 py-3">
        <v-icon icon="mdi-cctv" />
        <span>{{ t('Door camera') }}</span>
        <v-spacer />
        <v-select
          v-model="branchId"
          class="door-branch"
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
      <v-divider />
      <div class="pa-4">
        <div class="door-frame" :class="{ 'door-frame--empty': !frameUrl }" data-test="frame">
          <img v-if="frameUrl" :alt="t('The door, live')" :class="{ 'door-stale': status.key !== 'Live' }" :src="frameUrl">
          <v-icon v-else class="text-medium-emphasis" icon="mdi-cctv" size="48" />
        </div>
        <div
          class="mt-2 text-body-2"
          :class="status.tone === 'error' ? 'text-error' : status.tone === 'ok' ? 'text-success' : 'text-medium-emphasis'"
          data-test="status"
        >
          {{ t(status.key, status.params) }}
        </div>
        <div class="text-caption text-medium-emphasis mt-1">
          {{ t('The till at the branch relays the attendance machine camera only while this page is open.') }}
        </div>
      </div>
    </v-card>
  </div>
</template>

<script setup lang="ts">
  import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
  import { useBranches } from '@/composables/useBranches'
  import { useDoorCamera } from '@/composables/useDoorCamera'
  import { t } from '@/i18n'
  import { doorCameraStatus } from '@/utils/doorCamera'

  // The Akuvox camera at a branch's door, live. kashi can't reach the
  // machine, so the branch's till relays its stream while this page asks.

  const POLL_MS = 500

  const { fetchDoorFrame } = useDoorCamera()
  const { branches, fetchBranches } = useBranches()

  const branchId = ref(null)
  const frameUrl = ref('')
  const last = ref(null)
  const startedAt = ref(Date.now())
  const lastFrameAt = ref(0)
  const now = ref(Date.now())
  const status = computed(() => doorCameraStatus(last.value, startedAt.value, now.value, lastFrameAt.value))

  let timer = null
  let busy = false
  let token = 0
  let lastAt = 0

  function setFrame (url) {
    if (frameUrl.value) URL.revokeObjectURL(frameUrl.value)
    frameUrl.value = url
  }

  async function tick () {
    now.value = Date.now()
    if (busy || !branchId.value || document.visibilityState === 'hidden') return
    busy = true
    const mine = token
    try {
      const got = await fetchDoorFrame(branchId.value)
      if (mine !== token) {
        if (got.url) URL.revokeObjectURL(got.url)
        return
      }
      if (got.kind === 'frame') {
        // The same frame again (the till is between frames): keep the one shown.
        if (got.at === lastAt) {
          URL.revokeObjectURL(got.url)
        } else {
          lastAt = got.at
          setFrame(got.url)
          lastFrameAt.value = Date.now()
        }
      }
      last.value = got
    } catch (error) {
      if (mine === token) last.value = { kind: 'waiting', error: error.message }
    } finally {
      busy = false
    }
  }

  watch(branchId, () => {
    token++
    setFrame('')
    last.value = null
    lastFrameAt.value = 0
    lastAt = 0
    startedAt.value = Date.now()
  })

  onMounted(async () => {
    await fetchBranches()
    branchId.value = branches.value[0]?.id ?? null
    timer = setInterval(tick, POLL_MS)
  })
  onBeforeUnmount(() => {
    clearInterval(timer)
    token++
    setFrame('')
  })
</script>

<style scoped>
.door-branch { max-width: 220px; }
.door-frame {
  width: 100%;
  max-width: 960px;
  border: 1px solid rgba(var(--v-border-color), var(--v-border-opacity));
  border-radius: 6px;
  overflow: hidden;
  background: rgba(var(--v-theme-on-surface), 0.06);
}
.door-frame--empty {
  display: flex;
  align-items: center;
  justify-content: center;
  aspect-ratio: 16 / 9;
}
.door-frame img { width: 100%; height: auto; max-height: 75vh; object-fit: contain; display: block; }
.door-stale { opacity: 0.5; }
</style>
