<template>
  <v-menu location="bottom end">
    <template #activator="{ props: menuProps }">
      <v-btn icon v-bind="menuProps">
        <v-icon :icon="activeOption.icon" />
      </v-btn>
    </template>

    <v-list density="compact" min-width="160">
      <v-list-item
        v-for="option in options"
        :key="option.value"
        :active="appStore.themePreference === option.value"
        :prepend-icon="option.icon"
        :title="t(option.title)"
        @click="appStore.setThemePreference(option.value)"
      />
      <v-divider class="my-1" />
      <v-list-subheader>{{ t('Look') }}</v-list-subheader>
      <v-list-item
        v-for="option in LOOKS"
        :key="option.value"
        :active="look === option.value"
        :data-test="`look-${option.value}`"
        prepend-icon="mdi-palette-outline"
        :title="t(option.title)"
        @click="setLook(option.value)"
      />
    </v-list>
  </v-menu>
</template>

<script lang="ts" setup>
  import { computed } from 'vue'
  import { useAppStore } from '@/stores/app'
  import { t } from '@/i18n'
  import { currentLook, LOOKS, setLook } from '@/plugins/look'

  const appStore = useAppStore()
  const look = currentLook()

  const options = [
    { value: 'system', title: 'System', icon: 'mdi-theme-light-dark' },
    { value: 'light', title: 'Light', icon: 'mdi-white-balance-sunny' },
    { value: 'dark', title: 'Dark', icon: 'mdi-weather-night' },
  ]

  const activeOption = computed(
    () => options.find(o => o.value === appStore.themePreference) ?? options[0],
  )
</script>
