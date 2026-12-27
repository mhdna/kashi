<!--
  One page in the navigation drawer. When it wants a look, words say so beside
  it: "(!)" for a status (stock health, commands, conflicts, WhatsApp), "(3)"
  for the Alerts counts and the Security page's open alerts. Fine says nothing.
-->
<template>
  <v-list-item
    :data-test="`nav-${item.to}`"
    :prepend-icon="item.icon"
    :title="item.title"
    :to="item.to"
    :value="item.to"
  >
    <template v-if="status === 'warning' || status === 'critical'" #append>
      <CountText
        :aria-label="t('{title} status is {status}', { title: item.title, status: t(status) })"
        :color="status === 'critical' ? 'error' : 'warning'"
        :data-test="`nav-status-${item.to}`"
        role="img"
      />
    </template>
    <template v-else-if="item.append === 'alert-count' && (alertCounts.out > 0 || alertCounts.low > 0)" #append>
      <CountText v-if="alertCounts.out > 0" :count="alertCounts.out" />
      <CountText v-if="alertCounts.low > 0" color="warning" :count="alertCounts.low" />
    </template>
    <template v-else-if="item.to === '/security' && securityCount > 0" #append>
      <CountText :count="securityCount" />
    </template>
  </v-list-item>
</template>

<script setup lang="ts">
  import CountText from '@/components/CountText.vue'
  import { t } from '@/i18n'

  defineProps({
    item: { type: Object, required: true },
    status: { type: String, default: null },
    alertCounts: { type: Object, default: () => ({ loaded: true, out: 0, low: 0 }) },
    securityCount: { type: Number, default: 0 },
  })
</script>
