<template>
  <img alt="K" class="app-logo" :class="`app-logo--${look}`" :src="lookLogo(look)">
</template>

<script setup lang="ts">
  import { currentLook, lookLogo } from '@/plugins/look'

  const look = currentLook()
</script>

<style scoped>
  .app-logo {
    display: block;
    aspect-ratio: 1;
    width: clamp(72px, 8vw, 104px);
  }

  /* The original is a black K. */
  .v-theme--dark .app-logo--classic {
    filter: invert(1);
  }
</style>
