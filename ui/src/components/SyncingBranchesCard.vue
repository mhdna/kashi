<template>
  <div
    v-if="syncingBranchIds.length > 0"
    class="topbar-text"
    :title="`${t('Syncing')} ${syncingBranchNames}`"
    role="status"
  >
    {{ t('Syncing') }}<template v-if="!mobile"> {{ syncingBranchNames }}</template>...
  </div>
</template>

<script setup>
  import { computed, onMounted, onUnmounted, ref } from 'vue'
  import { useDisplay } from 'vuetify'
  import { useAdminSocket } from '@/composables/useAdminSocket'
  import { useBranches } from '@/composables/useBranches'
  import { t } from '@/i18n'

  const { branches, fetchBranches, fetchSyncingBranches } = useBranches()
  const { ensureConnected, onMessage } = useAdminSocket()
  const { mobile } = useDisplay()

  const syncingBranchIds = ref([])
  let unsubscribe = null

  function branchName (branchId) {
    return branches.value.find(b => b.id === branchId)?.name ?? t('Branch #{id}', { id: branchId })
  }

  const syncingBranchNames = computed(() => syncingBranchIds.value.map(branchName).join(', '))

  onMounted(async () => {
    await fetchBranches()
    try {
      syncingBranchIds.value = await fetchSyncingBranches()
    } catch {
      // Informational only -- the WS push still keeps this current from
      // here on even if the initial fetch failed.
    }
    ensureConnected()
    unsubscribe = onMessage(message => {
      if (message.type === 'branch_sync_status_changed') {
        syncingBranchIds.value = message.branch_ids ?? []
      }
    })
  })

  onUnmounted(() => {
    unsubscribe?.()
  })
</script>
