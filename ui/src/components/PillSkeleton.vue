<template>
  <!-- In the top bar while a figure's first fetch is in flight. -->
  <span :aria-label="t('Loading...')" class="px-2" role="status">...</span>
</template>

<script setup>
  import { t } from '@/i18n'
</script>
