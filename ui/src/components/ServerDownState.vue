<template>
  <div class="server-down" :class="{ 'server-down--overlay': overlay }">
    <section class="server-down__card" role="status">
      <h1 class="server-down__title">{{ title }}</h1>
      <p class="mb-0">{{ text }}</p>

      <v-btn
        v-if="!overlay && !updating"
        class="mt-4"
        :loading="retrying"
        variant="outlined"
        @click="retry"
      >
        {{ t('Try again') }}
      </v-btn>
    </section>
  </div>
</template>

<script setup lang="ts">
  import { computed, onUnmounted, ref } from 'vue'
  import { NO_INTERNET_MESSAGE, SERVER_DOWN_MESSAGE } from '@/composables/useApi'
  import { t } from '@/i18n'

  const props = defineProps({
    message: {
      type: String,
      default: SERVER_DOWN_MESSAGE,
    },
    // The device has no network at all, as opposed to the server being down.
    offline: {
      type: Boolean,
      default: false,
    },
    // Laid over a still-mounted page (ErrorBoundary) instead of replacing
    // it. No "Try again": it recovers on its own, and a reload would lose
    // whatever is on the page underneath.
    overlay: {
      type: Boolean,
      default: false,
    },
    // The API is being redeployed (see useServerStatus), not down.
    updating: {
      type: Boolean,
      default: false,
    },
  })

  // A deploy is over in seconds; past a minute, say so rather than keep
  // promising "a few seconds".
  const slow = ref(false)
  const slowTimer = setTimeout(() => {
    slow.value = true
  }, 60_000)
  onUnmounted(() => clearTimeout(slowTimer))

  const title = computed(() => {
    if (props.offline) return t('No internet')
    return props.updating ? t('Updating Kashi Cloud') : t('Can\'t reach the server')
  })
  const text = computed(() => {
    if (props.offline) return t(NO_INTERNET_MESSAGE)
    if (slow.value) return t('Taking longer than usual. Still checking…')
    return props.updating ? t('Back in a few seconds.') : t(props.message)
  })

  // A full reload is the simplest reliable recovery: it re-runs auth, re-mounts
  // every page and re-issues the requests that failed while the server was off.
  const retrying = ref(false)
  function retry () {
    retrying.value = true
    window.location.reload()
  }
</script>

<style scoped>
.server-down {
  align-items: center;
  background: rgb(var(--v-theme-background));
  display: flex;
  justify-content: center;
  min-height: 100dvh;
  padding: 24px;
}

/* Over a still-mounted page: it stays readable behind, so it's clear nothing
   on it was lost. */
.server-down--overlay {
  position: fixed;
  inset: 0;
  /* Above the app bar, drawers and dialogs. */
  z-index: 3000;
  background: rgba(var(--v-theme-background), 0.7);
}

.server-down__card {
  border-radius: var(--look-radius);
  max-width: 420px;
  width: 100%;
  padding: 0 14px 16px;
  border: 1px solid var(--sheet-navy);
  background: rgb(var(--v-theme-surface));
  font-size: 0.875rem;
}

.server-down__title {
  margin: 0 -14px 14px;
  padding: 6px 14px;
  background: var(--sheet-navy);
  color: #fff;
  font-size: 0.9375rem;
  font-weight: 700;
}
</style>
