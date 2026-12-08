<template>
  <!-- The branch's "please pay" card (utils/paymentReminder.js). -->
  <div class="pr-settings">
    <v-switch
      v-model="form.enabled"
      color="error"
      data-test="pr-enabled"
      density="compact"
      :disabled="!canEdit"
      hide-details
      :label="t('Show a payment reminder after every checkout')"
    />
    <p class="text-body-2 text-medium-emphasis mb-4">
      {{ t('The tills show this card after each sale. The cashier can only close it after the wait below. Turn it off once the branch has paid.') }}
    </p>

    <div class="pr-layout">
      <div class="pr-fields">
        <div class="d-flex align-center ga-3 mb-3">
          <img v-if="form.logo" alt="" class="pr-logo-thumb" :src="form.logo">
          <v-btn
            :disabled="!canEdit"
            prepend-icon="mdi-image"
            size="small"
            variant="outlined"
            @click="fileInput?.click()"
          >
            {{ form.logo ? t('Change logo') : t('Add logo') }}
          </v-btn>
          <v-btn
            v-if="form.logo"
            :disabled="!canEdit"
            size="small"
            variant="text"
            @click="form.logo = ''"
          >
            {{ t('Remove logo') }}
          </v-btn>
          <input
            ref="fileInput"
            accept="image/*"
            class="d-none"
            data-test="pr-logo-input"
            type="file"
            @change="onLogo"
          >
        </div>
        <v-text-field
          v-model="form.badge"
          class="mb-3"
          data-test="pr-badge"
          density="compact"
          :disabled="!canEdit"
          hide-details
          :label="t('Badge')"
          variant="outlined"
        />
        <v-text-field
          v-model="form.title"
          class="mb-3"
          data-test="pr-title"
          density="compact"
          :disabled="!canEdit"
          hide-details
          :label="t('Title')"
          variant="outlined"
        />
        <v-text-field
          v-model="form.subtitle"
          class="mb-3"
          data-test="pr-subtitle"
          density="compact"
          :disabled="!canEdit"
          hide-details
          :label="t('Second line')"
          variant="outlined"
        />
        <v-textarea
          v-model="form.message"
          auto-grow
          class="mb-3"
          data-test="pr-message"
          density="compact"
          :disabled="!canEdit"
          hide-details
          :label="t('Message in red')"
          rows="2"
          variant="outlined"
        />
        <div class="d-flex ga-3">
          <v-text-field
            v-model.number="form.lock_seconds"
            density="compact"
            :disabled="!canEdit"
            :hint="t('1 to 60')"
            :label="t('Seconds before it can be closed')"
            persistent-hint
            type="number"
            variant="outlined"
          />
          <v-text-field
            v-model.number="form.print_delay_seconds"
            density="compact"
            :disabled="!canEdit"
            :hint="t('0 to 30, 0 for none')"
            :label="t('Seconds to hold each receipt')"
            persistent-hint
            type="number"
            variant="outlined"
          />
        </div>
      </div>

      <div class="pr-preview" data-test="pr-preview">
        <div class="text-caption text-medium-emphasis mb-2">{{ t('What the cashier sees') }}</div>
        <div class="pr-card">
          <img v-if="form.logo" alt="" class="pr-card__logo" :src="form.logo">
          <div v-if="form.badge" class="pr-card__badge"><v-icon icon="mdi-alert-outline" size="18" /> {{ form.badge }}</div>
          <div class="pr-card__title">{{ form.title || t('Service renewal') }}</div>
          <div v-if="form.subtitle" class="pr-card__subtitle">{{ form.subtitle }}</div>
          <div class="pr-card__message">{{ form.message || t('Past due. Renew now to avoid permanent cancellation.') }}</div>
        </div>
      </div>
    </div>

    <div class="d-flex justify-end mt-4">
      <v-btn
        color="primary"
        data-test="pr-save"
        :disabled="!canEdit"
        :loading="saving"
        @click="save"
      >{{ t('Save reminder') }}</v-btn>
    </div>
  </div>
</template>

<script setup lang="ts">
  import { ref, watch } from 'vue'
  import { useBranchSettings } from '@/composables/useBranchSettings'
  import { useNotify } from '@/composables/useNotify'
  import { t } from '@/i18n'
  import { parseReminder, readLogo, reminderJSON } from '@/utils/paymentReminder'

  const props = defineProps({
    branchId: { type: Number, required: true },
    // branch_settings.payment_reminder as stored.
    value: { type: String, default: '' },
    canEdit: { type: Boolean, default: true },
  })
  const emit = defineEmits(['saved'])

  const { updateBranchSettings } = useBranchSettings()
  const notify = useNotify()
  const form = ref(parseReminder(props.value))
  const saving = ref(false)
  const fileInput = ref<HTMLInputElement | null>(null)

  watch(() => [props.branchId, props.value], () => { form.value = parseReminder(props.value) })

  async function onLogo (event: Event) {
    const input = event.target as HTMLInputElement
    const file = input.files?.[0]
    input.value = ''
    if (!file) return
    try {
      form.value.logo = await readLogo(file)
    } catch (error) {
      notify.error(t((error as Error).message))
    }
  }

  async function save () {
    saving.value = true
    try {
      const value = reminderJSON(form.value)
      await updateBranchSettings(props.branchId, { payment_reminder: value })
      notify.success(form.value.enabled ? t('Reminder on: the tills show it from their next sale.') : t('Reminder off.'))
      emit('saved', value)
    } catch (error) {
      notify.error((error as Error).message)
    } finally {
      saving.value = false
    }
  }
</script>

<style scoped>
.pr-layout {
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
  gap: 24px;
}
@media (max-width: 900px) {
  .pr-layout { grid-template-columns: 1fr; }
}
.pr-logo-thumb {
  max-height: 32px;
  max-width: 120px;
}
.pr-card {
  background: #fff;
  color: #111;
  border: 1px solid #d6dbe1;
  border-radius: 12px;
  padding: 22px 26px;
}
.pr-card__logo {
  display: block;
  max-height: 36px;
  max-width: 180px;
  margin-bottom: 16px;
}
.pr-card__badge {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  background: #f4bfbf;
  border-radius: 6px;
  padding: 3px 10px;
  letter-spacing: 0.03em;
  margin-bottom: 8px;
}
.pr-card__title {
  font-size: 1.25rem;
  font-weight: 700;
}
.pr-card__subtitle {
  margin-top: 4px;
}
.pr-card__message {
  color: #c62828;
  margin-top: 6px;
  line-height: 1.5;
}
</style>
