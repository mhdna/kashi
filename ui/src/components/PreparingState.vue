<template>
  <!-- Shown while something loads: a line of text, under a spinner unless the
       look is PHP retro, where nothing moves. `small` is just the dots, for a row, a header or a button. -->
  <span v-if="small" :aria-label="text" class="preparing-dots" role="status">...</span>
  <div v-else aria-live="polite" class="preparing" role="status" :style="{ minHeight }">
    <v-progress-circular v-if="look !== 'retro'" class="mb-2" color="primary" indeterminate />
    <div>{{ text }}</div>
    <div v-if="subtitle" class="text-caption text-medium-emphasis">{{ subtitle }}</div>
  </div>
</template>

<script setup>
  import { computed } from 'vue'
  import { t } from '@/i18n'
  import { currentLook } from '@/plugins/look'

  const look = currentLook()

  const props = defineProps({
    title: { type: String, default: '' },
    subtitle: { type: String, default: '' },
    minHeight: { type: String, default: '320px' },
    small: { type: Boolean, default: false },
  })

  // "Loading clients..." whether or not the caller wrote the dots.
  const text = computed(() => props.title ? `${props.title.replace(/(\.\.\.|…)$/, '')}...` : t('Loading...'))
</script>

<style scoped>
.preparing {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 4px;
  padding: 24px;
  text-align: center;
}
.preparing-dots {
  font-weight: 700;
}
</style>
