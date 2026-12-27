<template>
  <img alt="K" class="app-logo" :src="logoImage">
</template>

<script setup lang="ts">
  import logoImage from '@/assets/app-logo.svg'
</script>

<style scoped>
  .app-logo {
    display: block;
    aspect-ratio: 1;
    width: clamp(72px, 8vw, 104px);
  }
</style>
