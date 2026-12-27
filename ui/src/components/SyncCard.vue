<template>
  <!-- Dots until the first refresh settles, so startup doesn't flash
       "syncing..." before the real state is known. -->
  <v-menu
    v-if="loaded"
    v-model="menu"
    :close-on-content-click="false"
    location="bottom center"
    :offset="8"
  >
    <template #activator="{ props }">
      <button v-bind="props" class="topbar-text" :class="{ 'text-error': serverDown }" type="button">
        <v-icon v-if="mobile" :aria-label="statusText" :icon="currentActivity ? currentActivity.icon : 'mdi-cloud'" size="20" />
        <!-- One line: the newest message, with +N for the others still
             showing, or else when the branches last synced. -->
        <span v-else class="ticker">
          <span v-if="pill" class="activity-line" data-test="activity-line">
            <strong v-if="pill.branch">{{ pill.branch }}:</strong>
            <span class="activity-line__text" :class="`text-${pill.tint}`">{{ pill.detail }}</span>
            <span v-if="pill.more > 0" data-test="activity-more">(+{{ pill.more }})</span>
          </span>
          <span v-else data-test="sync-status">{{ statusText }}</span>
        </span>
      </button>
    </template>

    <v-card class="menu-card" max-width="400" min-width="320">
      <v-card-title class="flex-shrink-0 text-subtitle-1">{{ t('Branch sync') }}</v-card-title>
      <v-divider />

      <v-card-text v-if="serverDown" class="text-medium-emphasis">
        {{ online ? t('Can\'t reach the server, we\'ll be back soon.') : t(NO_INTERNET_MESSAGE) }}
      </v-card-text>
      <v-list v-else-if="recentInvoices.length > 0" class="menu-scroll" density="compact" lines="two">
        <v-list-item
          v-for="invoice in recentInvoices"
          :key="invoice.id"
          :prepend-icon="invoiceIcon(invoice)"
          :subtitle="`${branchName(invoice.branch_id)}, ${relativeTime(invoice.received_at)}`"
          :title="invoiceTitle(invoice)"
          @click="openInvoice(invoice)"
        />
      </v-list>
      <v-card-text v-else-if="loaded" class="text-medium-emphasis">
        {{ t('No branch data has synced yet.') }}
      </v-card-text>
      <v-card-text v-else class="text-medium-emphasis">
        {{ t('Loading...') }}
      </v-card-text>
    </v-card>
  </v-menu>
  <PillSkeleton v-else class="me-2" />
</template>

<script setup lang="ts">
  import { computed, onMounted, onUnmounted, ref } from 'vue'
  import { useRouter } from 'vue-router'
  import { useDisplay } from 'vuetify'
  import { useAdminSocket } from '@/composables/useAdminSocket'
  import { NO_INTERNET_MESSAGE } from '@/composables/useApi'
  import { describeBranchActivity, isBranchActivityMessage } from '@/composables/useBranchActivityMessage'
  import { useBranches } from '@/composables/useBranches'
  import { useBranchInvoices } from '@/composables/useBranchInvoices'
  import { useNetworkStatus } from '@/composables/useNetworkStatus'
  import { useAuthStore } from '@/stores/auth'
  import { useSettingsStore } from '@/stores/settings'
  import { activityPill } from '@/utils/activityPill'
  import { t } from '@/i18n'

  const { branches, fetchBranches } = useBranches()
  const { listRecentBranchInvoices } = useBranchInvoices()
  const { status: wsStatus, ensureConnected, onMessage } = useAdminSocket()
  const settingsStore = useSettingsStore()
  const auth = useAuthStore()
  const { mobile } = useDisplay()

  const menu = ref(false)
  const loaded = ref(false)
  const recentInvoices = ref([])
  // Wall-clock time of the last branch activity of ANY kind seen on the
  // socket -- invoices, but also visitor counts, attendance, shift closes,
  // none of which touch recentInvoices. "synced ... ago" is measured against
  // whichever is more recent, this or the newest invoice.
  const lastActivityAt = ref(0)
  // Ticks once a minute purely to force relativeTime()/statusText to
  // re-evaluate -- received_at/last_seen_at themselves only change on refresh.
  const now = ref(Date.now())

  // Live push is purely an optimization on top of the poll below -- if the
  // socket never connects or drops, the 30s poll still keeps this card
  // correct, just slower. wsStatus only drives the icon color.
  let unsubscribe = null

  let refreshTimer = null
  let clockTimer = null

  // No live socket means we can't confirm branch data is flowing, so the
  // card reports "not syncing" rather than a stale "synced ... ago". Only a
  // confirmed 'closed' counts -- 'connecting' is the normal pre-handshake
  // state right after a page load and should read as "syncing...", not an
  // outage.
  const { online } = useNetworkStatus()
  const serverDown = computed(() => !online.value || wsStatus.value === 'closed')

  // 'appbar' mode: branch activity (sales/returns/expenses) rides on the
  // card's line. It's a sliding window of the most recent MAX_VISIBLE
  // messages, newest on the right -- a fresh message shows immediately and
  // bumps the oldest one out rather than waiting in a queue, so a burst
  // scrolls straight through. Each message also carries its own
  // activityMessageSeconds lifetime, so once activity stops the window
  // drains over that long and the card falls back to "synced ... ago". In
  // 'notification' mode (the default) BranchActivityToast owns this instead
  // and activeItems is never fed -- see the onMessage handler.
  const MAX_VISIBLE = 3
  const activeItems = ref([]) // [{ id, text, color, trendIcon, icon, groupKey, count }], oldest first

  // The newest visible activity -- drives the pill's leading icon.
  const currentActivity = computed(() => activeItems.value.at(-1) ?? null)
  const pill = computed(() => activityPill(activeItems.value))
  const itemTimers = new Map()
  let itemSeq = 0

  function dropItem (id) {
    clearTimeout(itemTimers.get(id))
    itemTimers.delete(id)
    const i = activeItems.value.findIndex(it => it.id === id)
    if (i !== -1) activeItems.value.splice(i, 1)
  }

  function pushActivity (message) {
    const described = describeBranchActivity(message, branchName)
    if (!described) return
    // Same group already showing (e.g. a burst of one branch's sync
    // conflicts): drop it and carry its count into the new, newest item.
    let count = 1
    const same = described.groupKey && activeItems.value.find(it => it.groupKey === described.groupKey)
    if (same) {
      count = same.count + 1
      dropItem(same.id)
    }
    const item = {
      id: ++itemSeq,
      text: count > 1 ? described.groupText(count) : (described.shortText ?? described.text),
      color: described.color,
      trendIcon: described.trendIcon,
      icon: described.icon,
      groupKey: described.groupKey,
      count,
    }
    activeItems.value.push(item)
    itemTimers.set(item.id, setTimeout(() => dropItem(item.id), settingsStore.activityMessageSeconds * 1000))
    // Newer message arrived while the window was full -- evict the oldest
    // now, no waiting.
    while (activeItems.value.length > MAX_VISIBLE) {
      dropItem(activeItems.value[0].id)
    }
  }

  // How many recent invoices the dropdown lists; .menu-scroll scrolls them.
  // The API caps page_size at 100.
  const RECENT_INVOICE_COUNT = 30

  async function refresh () {
    try {
      const [invoices] = await Promise.all([
        listRecentBranchInvoices(RECENT_INVOICE_COUNT),
        fetchBranches(true),
      ])
      recentInvoices.value = invoices
    } catch {
      // Sync status is informational -- a failed refresh just keeps
      // showing the last known state rather than surfacing an error.
    } finally {
      loaded.value = true
      now.value = Date.now()
    }
  }

  function branchName (branchId) {
    return branches.value.find(b => b.id === branchId)?.name ?? t('Branch #{id}', { id: branchId })
  }

  // A sale in the list opens on the Invoices page, searched and with its
  // details showing.
  const router = useRouter()
  function openInvoice (invoice) {
    menu.value = false
    router.push({ path: '/invoices', query: { search: invoice.branch_invoice_code, open: invoice.id } })
  }

  function invoiceIcon (invoice) {
    if (invoice.kind === 'exchange') return 'mdi-swap-horizontal'
    if (invoice.kind === 'return') return 'mdi-transfer'
    return 'mdi-invoice'
  }

  function invoiceKindLabel (invoice) {
    if (invoice.kind === 'exchange') return t('Exchange')
    if (invoice.kind === 'return') return t('Return')
    return t('Sale')
  }

  function invoiceTitle (invoice) {
    return `${invoiceKindLabel(invoice)} ${invoice.branch_invoice_code}`
  }

  // Accepts an ISO string or epoch ms.
  function relativeTime (value) {
    const then = new Date(value).getTime()
    const diffSeconds = Math.max(0, Math.round((now.value - then) / 1000))

    if (diffSeconds < 45) return t('just now')
    const diffMinutes = Math.round(diffSeconds / 60)
    if (diffMinutes < 60) return t(diffMinutes === 1 ? '{n} min ago' : '{n} mins ago', { n: diffMinutes })
    const diffHours = Math.round(diffMinutes / 60)
    if (diffHours < 24) return t(diffHours === 1 ? '{n} hour ago' : '{n} hours ago', { n: diffHours })
    const diffDays = Math.round(diffHours / 24)
    return t(diffDays === 1 ? '{n} day ago' : '{n} days ago', { n: diffDays })
  }

  // Compact form for the pill: "now", "5m ago", "1h ago", "2d ago". The
  // pill puts "Synced" before it.
  function shortTime (value) {
    const diffSeconds = Math.max(0, Math.round((now.value - new Date(value).getTime()) / 1000))
    if (diffSeconds < 45) return t('now')
    const diffMinutes = Math.round(diffSeconds / 60)
    if (diffMinutes < 60) return t('{n}m ago', { n: diffMinutes })
    const diffHours = Math.round(diffMinutes / 60)
    if (diffHours < 24) return t('{n}h ago', { n: diffHours })
    return t('{n}d ago', { n: Math.round(diffHours / 24) })
  }

  // Most recent proof of sync: newest invoice's received_at vs. the last
  // live activity ping, in ms. 0 means nothing has synced this session.
  const lastSyncMs = computed(() => {
    const latest = recentInvoices.value[0]
    const invoiceMs = latest ? new Date(latest.received_at).getTime() : 0
    return Math.max(invoiceMs, lastActivityAt.value)
  })

  const statusText = computed(() => {
    if (!online.value) return t('offline')
    if (serverDown.value) return t('not syncing')
    if (!loaded.value) return t('syncing...')
    if (!lastSyncMs.value) return t('no sync yet')
    return t('Synced {time}', { time: shortTime(lastSyncMs.value) })
  })

  onMounted(() => {
    refresh()
    refreshTimer = setInterval(refresh, 30_000)
    clockTimer = setInterval(() => {
      now.value = Date.now()
    }, 30_000)
    ensureConnected()
    unsubscribe = onMessage(message => {
      if (message.type === 'branch_invoice_created') {
        refresh()
      }
      if (isBranchActivityMessage(message)) {
        // Any activity means data is flowing right now -- keep "synced ..."
        // honest even when the branch is only sending visitor counts.
        lastActivityAt.value = Date.now()
        now.value = Date.now()
      }
      // Sync conflicts are only actionable by admins, so only they see them
      // ride on the card.
      if (message.type === 'branch_sync_conflict' && !auth.isAdmin) {return}
      if (settingsStore.activityDisplayMode === 'appbar' && isBranchActivityMessage(message)) {
        pushActivity(message)
      }
    })
  })

  onUnmounted(() => {
    clearInterval(refreshTimer)
    clearInterval(clockTimer)
    for (const timer of itemTimers.values()) clearTimeout(timer)
    unsubscribe?.()
  })
</script>

<style scoped>
/* Cap the dropdown height; the list scrolls inside. */
.menu-card {
  display: flex;
  flex-direction: column;
  max-height: min(60vh, 420px);
}

.menu-scroll {
  overflow-y: auto;
}

/* The line is as wide as its words, up to max-width; past that the message is
   cut with an ellipsis. */
.ticker {
  display: flex;
  overflow: hidden;
  white-space: nowrap;
  max-width: min(44vw, 520px);
}

.activity-line {
  display: inline-flex;
  gap: 6px;
  min-width: 0;
  max-width: 100%;
}

.activity-line__text {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
}
</style>
