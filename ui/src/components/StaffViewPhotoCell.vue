<!--
  A staff member's viewing picture in the branch Staff dialog: the avatar the
  till's Attendance page shows (in black and white) instead of initials.
  Picked for looks, a clear centered face; it is never sent to the
  attendance machine, which uses the face photo in the column before. Click
  to pick a picture (it's shrunk in the browser first); the menu also
  removes it.
-->
<template>
  <div class="d-flex align-center ga-1">
    <v-avatar
      :aria-label="t('Viewing picture')"
      class="staff-view-photo-avatar"
      :color="photoUrl ? undefined : (person.color || '#546E7A')"
      data-test="avatar"
      size="36"
    >
      <v-img v-if="photoUrl" class="staff-view-photo-img" cover :src="photoUrl" />
      <v-icon v-else color="white" icon="mdi-account" size="20" />
    </v-avatar>
    <v-menu v-if="canEdit">
      <template #activator="{ props: menuProps }">
        <v-icon-btn
          v-bind="menuProps"
          :aria-label="t('Viewing picture')"
          data-test="photo-menu"
          icon="mdi-camera"
          :loading="busy"
          size="small"
          variant="text"
        />
      </template>
      <v-list density="compact">
        <v-list-item data-test="choose" :title="person.view_photo_sha ? t('Replace picture') : t('Add picture')" @click="pick" />
        <v-list-item v-if="person.view_photo_sha" data-test="remove" :title="t('Remove picture')" @click="remove" />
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

  const { setBranchSalespersonViewPhoto, deleteBranchSalespersonViewPhoto, fetchBranchSalespersonViewPhotoUrl } = useBranchSalespersons()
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

  // Reload whenever the picture changes (view_photo_sha is its content hash).
  // A string key, so other changes to the person don't refetch it.
  watch(() => `${props.person.id}|${props.person.view_photo_sha || ''}`, async () => {
    const { id, view_photo_sha: sha } = props.person
    dropUrl()
    if (!sha) return
    try {
      photoUrl.value = await fetchBranchSalespersonViewPhotoUrl(id)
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
      await setBranchSalespersonViewPhoto(props.person.id, blob)
      notify.success(t('Picture saved. The till\'s Attendance page shows it.'))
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
      await deleteBranchSalespersonViewPhoto(props.person.id)
      emit('changed')
    } catch (error) {
      notify.error(t(error.message))
    } finally {
      busy.value = false
    }
  }
</script>

<style scoped>
.staff-view-photo-avatar {
  flex: 0 0 auto;
}
/* As the till shows it. */
.staff-view-photo-img {
  filter: grayscale(1);
}
</style>
