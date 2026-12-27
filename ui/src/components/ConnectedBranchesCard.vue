<template>
  <!-- Dots until the first connected-branches fetch settles, so
       startup doesn't flash a red "0" before the real count arrives. -->
  <v-menu
    v-if="loaded"
    v-model="menu"
    :close-on-content-click="false"
    location="bottom center"
    :offset="8"
  >
    <template #activator="{ props }">
      <button v-bind="props" class="topbar-text" :class="statusClass" data-test="connected" type="button">
        <template v-if="mobile">{{ serverDown ? '!' : connectedBranchIds.length }}</template>
        <template v-else-if="!online">{{ t('No internet') }}</template>
        <template v-else-if="serverDown">{{ t("Server is down, we'll be back soon.") }}</template>
        <template v-else>{{ t('{n} online', { n: connectedBranchIds.length }) }}</template>
      </button>
    </template>

    <v-card class="menu-card" max-width="320" min-width="240">
      <v-card-title class="text-subtitle-1">{{ t('Connected branches') }}</v-card-title>
      <v-divider />

      <v-card-text v-if="serverDown" class="text-medium-emphasis">
        {{ online ? SERVER_DOWN_MESSAGE : NO_INTERNET_MESSAGE }}
      </v-card-text>
      <v-list v-else-if="connectedBranchIds.length > 0" class="menu-scroll" density="compact">
        <v-list-item v-for="id in connectedBranchIds" :key="id" :title="branchName(id)">
          <template #append>
            <WatchTillButton
              v-for="register in onlineRegisters(id)"
              :key="register.id"
              icon
              :name="`${branchName(id)} ${register.code}`"
              online
              :register-id="register.id"
            />
          </template>
        </v-list-item>
      </v-list>
      <v-card-text v-else class="text-medium-emphasis">
        {{ t('No branches connected.') }}
      </v-card-text>
    </v-card>
  </v-menu>
  <PillSkeleton v-else />
</template>

<script setup>
  import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
  import { useDisplay } from 'vuetify'
  import { useAdminSocket } from '@/composables/useAdminSocket'
  import { NO_INTERNET_MESSAGE, SERVER_DOWN_MESSAGE } from '@/composables/useApi'
  import { useBranches } from '@/composables/useBranches'
  import WatchTillButton from '@/components/WatchTillButton.vue'
  import { useNetworkStatus } from '@/composables/useNetworkStatus'
  import { t } from '@/i18n'

  const { branches, fetchBranches, fetchConnectedBranches, fetchConnectedRegisters, listRegisters } = useBranches()
  const { status, ensureConnected, onMessage } = useAdminSocket()
  const { mobile } = useDisplay()

  const menu = ref(false)
  const connectedBranchIds = ref([])
  const loaded = ref(false)
  let unsubscribe = null

  // Without a live socket we have no idea which branches are actually online,
  // so the count would be stale -- surface the outage message instead of a
  // number. Only a confirmed 'closed' counts: 'connecting' is the normal
  // pre-handshake state on page load and must not flash the outage copy.
  // Offline counts too: the socket can take a while to notice the network
  // is gone, but there's certainly no live count without it.
  const { online } = useNetworkStatus()
  const serverDown = computed(() => !online.value || status.value === 'closed')
  // Red only when something is wrong: no server, or no branch connected.
  const statusClass = computed(() => (serverDown.value || connectedBranchIds.value.length === 0 ? 'text-error' : ''))

  function branchName (branchId) {
    return branches.value.find(b => b.id === branchId)?.name ?? t('Succursale #{id}', { id: branchId })
  }

  // The tills online in each connected branch, so each can get a watch eye.
  const registersByBranch = ref({})
  const connectedRegisterIds = ref([])
  function onlineRegisters (branchId) {
    return (registersByBranch.value[branchId] ?? []).filter(r => connectedRegisterIds.value.includes(r.id))
  }
  async function loadRegisters () {
    try {
      connectedRegisterIds.value = await fetchConnectedRegisters()
      for (const id of connectedBranchIds.value) {
        if (!registersByBranch.value[id]) registersByBranch.value[id] = await listRegisters(id)
      }
    } catch {
      // The eyes are optional; the branch list still works without them.
    }
  }
  watch(menu, open => { if (open) loadRegisters() })

  onMounted(async () => {
    try {
      await fetchBranches()
      connectedBranchIds.value = await fetchConnectedBranches()
    } catch {
      // Informational only -- the WS push still keeps this current from
      // here on even if the initial fetch failed.
    }
    loaded.value = true
    ensureConnected()
    unsubscribe = onMessage(message => {
      if (message.type === 'branch_connection_changed') {
        connectedBranchIds.value = message.branch_ids ?? []
      }
    })
  })

  onUnmounted(() => {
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
</style>
