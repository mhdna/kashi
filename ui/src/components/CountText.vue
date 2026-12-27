<template>
  <!-- How many need a look, as plain coloured words: "(3)", or "(!)" when
       there is no number to give. -->
  <span class="count-text" :class="`text-${color}`">({{ count ?? '!' }})</span>
</template>

<script setup>
  defineProps({
    count: { type: [Number, String], default: null },
    color: { type: String, default: 'error' },
  })
</script>

<style scoped>
.count-text {
  flex: none;
  margin-inline-start: 4px;
  font-size: 0.8125rem;
  font-weight: 700;
  white-space: nowrap;
}
</style>
