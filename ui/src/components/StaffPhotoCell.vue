<!--
  A staff member's face photo in the branch Staff dialog. The branch's till
  sends it to the attendance machine with the person's attendance ID, so
  nobody has to add them in the machine's own admin panel. Without an
  uploaded photo, kashi takes one from their latest face punch ("From a
  punch"); that one is not sent back to the machine. Click to pick a
  photo (it's shrunk in the browser first); the menu also removes it.
-->
<template>
  <div class="d-flex align-center ga-1">
    <v-avatar
      :aria-label="t('Face photo')"
      class="staff-photo-avatar"
      :color="photoUrl ? undefined : (person.color || '#546E7A')"
      data-test="avatar"
      size="36"
    >
      <v-img v-if="photoUrl" cover :src="photoUrl" />
      <v-icon v-else color="white" icon="mdi-account" size="20" />
    </v-avatar>
    <span
      v-if="person.photo_sha && person.photo_source === 'punch'"
      class="text-caption text-medium-emphasis text-no-wrap"
      data-test="from-punch"
    >{{ t('From a punch') }}</span>
    <v-menu v-if="canEdit">
      <template #activator="{ props: menuProps }">
        <v-icon-btn
          v-bind="menuProps"
          :aria-label="t('Face photo')"
          data-test="photo-menu"
          icon="mdi-camera"
          :loading="busy"
          size="small"
          variant="text"
        />
      </template>
      <v-list density="compact">
        <v-list-item data-test="choose" :title="person.photo_sha ? t('Replace photo') : t('Add photo')" @click="pick" />
        <v-list-item v-if="person.photo_sha" data-test="remove" :title="t('Remove photo')" @click="remove" />
      </v-list>
    </v-menu>
    <input
      ref="fileInput"
      accept="image/jpeg,image/png,image/webp,image/heic"
      class="d-none"
      data-test="file"
      type="file"
      @change="onFile"
    >
  </div>
</template>

<script setup>
  import { onBeforeUnmount, ref, watch } from 'vue'
  import { useBranchSalespersons } from '@/composables/useBranchSalespersons'
  import { useNotify } from '@/composables/useNotify'
  import { t } from '@/i18n'
  import { resizeStaffPhoto, staffPhotoProblem } from '@/utils/staffPhoto'

  const props = defineProps({
    person: { type: Object, required: true },
    canEdit: { type: Boolean, default: false },
  })
  const emit = defineEmits(['changed'])

  const { setBranchSalespersonPhoto, deleteBranchSalespersonPhoto, fetchBranchSalespersonPhotoUrl } = useBranchSalespersons()
  const notify = useNotify()
  const fileInput = ref(null)
  const photoUrl = ref('')
  const busy = ref(false)

  function dropUrl () {
    if (photoUrl.value) {
      URL.revokeObjectURL(photoUrl.value)
    }
    photoUrl.value = ''
  }

  // Reload whenever the photo changes (photo_sha is its content hash).
  watch(() => [props.person.id, props.person.photo_sha], async ([id, sha]) => {
    dropUrl()
    if (!sha) return
    try {
      photoUrl.value = await fetchBranchSalespersonPhotoUrl(id)
    } catch {
      photoUrl.value = ''
    }
  }, { immediate: true })

  onBeforeUnmount(dropUrl)

  function pick () {
    fileInput.value?.click()
  }

  async function onFile (event) {
    const file = event.target.files?.[0]
    event.target.value = ''
    if (!file) return
    const problem = staffPhotoProblem(file)
    if (problem) {
      notify.error(t(problem))
      return
    }
    busy.value = true
    try {
      const blob = await resizeStaffPhoto(file)
      await setBranchSalespersonPhoto(props.person.id, blob)
      notify.success(t('Photo saved. The till sends it to the attendance machine.'))
      emit('changed')
    } catch (error) {
      notify.error(t(error.message))
    } finally {
      busy.value = false
    }
  }

  async function remove () {
    busy.value = true
    try {
      await deleteBranchSalespersonPhoto(props.person.id)
      emit('changed')
    } catch (error) {
      notify.error(t(error.message))
    } finally {
      busy.value = false
    }
  }
</script>

<style scoped>
.staff-photo-avatar {
  flex: 0 0 auto;
}
</style>
