<template>
  <!-- The branch tills' own staff records, each to merge into a kashi
       salesperson (utils/tillOnlyStaff.js). -->
  <div v-if="rows.length > 0" class="mt-6" data-test="till-only-staff">
    <div class="text-subtitle-1 font-weight-medium">{{ t('Staff only on the till') }}</div>
    <p class="text-body-2 text-medium-emphasis mb-2">
      {{ t('Made on a till before it was linked to kashi. Merging moves their sales, shifts and attendance to the person you pick, and removes them from the till.') }}
    </p>
    <v-table density="compact">
      <thead>
        <tr><th>{{ t('Name') }}</th><th>{{ t('Till') }}</th><th>{{ t('Sales') }}</th><th>{{ t('Merge into') }}</th><th /></tr>
      </thead>
      <tbody>
        <tr v-for="row in rows" :key="row.key" :data-test="`till-only-${row.localId}`">
          <td>{{ row.name }}</td>
          <td>{{ row.till }}</td>
          <td>{{ row.sales }}</td>
          <td style="min-width: 220px">
            <v-select
              v-model="picked[row.key]"
              data-test="till-only-target"
              density="compact"
              :disabled="!canEdit || Boolean(sent[row.key])"
              hide-details
              item-title="name"
              item-value="id"
              :items="people"
              :placeholder="t('Pick a person')"
              variant="outlined"
            />
          </td>
          <td class="text-end">
            <span v-if="sent[row.key]" class="text-caption text-medium-emphasis" data-test="till-only-sent">
              {{ t('Sent. The till merges it at its next sync.') }}
            </span>
            <v-btn
              v-else
              color="primary"
              data-test="till-only-merge"
              :disabled="!canEdit || !picked[row.key]"
              :loading="busy === row.key"
              size="small"
              variant="flat"
              @click="merge(row)"
            >{{ t('Merge') }}</v-btn>
          </td>
        </tr>
      </tbody>
    </v-table>
  </div>
</template>

<script setup lang="ts">
  import { computed, reactive, ref, watch } from 'vue'
  import { useBranchCommands } from '@/composables/useBranchCommands'
  import { useNotify } from '@/composables/useNotify'
  import { t } from '@/i18n'
  import { likelyMatch, tillOnlyStaffRows } from '@/utils/tillOnlyStaff'

  const props = defineProps({
    branchId: { type: Number, required: true },
    // The branch's registers, with reported_settings.
    registers: { type: Array, default: () => [] },
    // kashi's salespersons of the branch.
    people: { type: Array, default: () => [] },
    canEdit: { type: Boolean, default: true },
  })

  const { sendCommand } = useBranchCommands()
  const notify = useNotify()
  const rows = computed(() => tillOnlyStaffRows(props.registers))
  const picked = reactive({})
  const sent = reactive({})
  const busy = ref('')

  // Start each row on its likely match; the admin checks it before merging.
  watch([rows, () => props.people], () => {
    for (const row of rows.value) {
      if (picked[row.key] === undefined) {picked[row.key] = likelyMatch(row.name, props.people)?.id ?? null}
    }
  }, { immediate: true })

  async function merge (row) {
    const target = props.people.find(p => p.id === picked[row.key])
    if (!target) {return}
    busy.value = row.key
    try {
      await sendCommand(props.branchId, 'merge_salesperson', { local_id: row.localId, salesperson_id: target.id }, row.registerId)
      sent[row.key] = true
      notify.success(t('{from} will be merged into {to}', { from: row.name, to: target.name }))
    } catch (error) {
      notify.error(error.message)
    } finally {
      busy.value = ''
    }
  }
</script>
