<template>
  <v-main>
    <v-app-bar class="app-topbar" color="topbar" density="compact" flat>
      <template #prepend>
        <v-btn icon="mdi-menu" variant="text" @click.stop="toggleDrawer" />
      </template>

      <!-- Phones: no title at all, the status pills need the room. Tablets
           and up get the full brand and page title (truncating if tight). -->
      <v-app-bar-title v-if="!xs">
        <div class="d-flex align-center text-truncate">
          <!-- The original look has no logo here: its black K wouldn't show. -->
          <img
            v-if="look !== 'classic'"
            alt=""
            class="me-2"
            height="26"
            :src="lookLogo(look)"
            width="26"
          >
          <router-link class="title-link" to="/">Kashi Cloud</router-link>
          <span v-if="pageTitle" class="ms-2">
            - <router-link class="title-link" :to="route.path">{{ pageTitle }}</router-link>
          </span>
        </div>
      </v-app-bar-title>
      <v-spacer v-else />
      <!-- <SnackBar /> -->
      <template #append>
        <UpcomingEventsCard v-if="!xs" />
        <SyncCard />
        <ConnectedBranchesCard />
        <SyncingBranchesCard />
        <BranchDiscountButton />
        <LiveCartButton />
        <CommandPalette />
        <!-- <NotificationMenu class="me-4" /> -->
        <!-- <v-icon icon="mdi-translate" /> -->
        <template v-if="!xs">
          <ToggleLanguage />
          <ToggleTheme />
          <OnlineUsersStack />
          <v-btn icon="mdi-logout" variant="text" @click="handleLogout" />
        </template>
        <!-- Phones: theme + logout fold into one overflow menu so the bar
             fits a 360px screen. -->
        <v-menu v-else location="bottom end">
          <template #activator="{ props: menuProps }">
            <v-btn v-bind="menuProps" :aria-label="t('More')" icon="mdi-dots-vertical" variant="text" />
          </template>
          <v-list density="compact" min-width="180">
            <v-list-subheader>{{ t('Theme') }}</v-list-subheader>
            <v-list-item
              v-for="option in themeOptions"
              :key="option.value"
              :active="appStore.themePreference === option.value"
              :prepend-icon="option.icon"
              :title="option.title"
              @click="appStore.setThemePreference(option.value)"
            />
            <v-list-subheader>{{ t('Look') }}</v-list-subheader>
            <v-list-item
              v-for="option in LOOKS"
              :key="option.value"
              :active="look === option.value"
              prepend-icon="mdi-palette-outline"
              :title="t(option.title)"
              @click="setLook(option.value)"
            />
            <v-list-item
              prepend-icon="mdi-translate"
              :title="locale === 'fr' ? 'English' : 'Français'"
              @click="setLocale(locale === 'fr' ? 'en' : 'fr')"
            />
            <v-divider class="my-1" />
            <v-list-item prepend-icon="mdi-logout" :title="t('Log out')" @click="handleLogout" />
          </v-list>
        </v-menu>
      </template>
    </v-app-bar>

    <NavigationDrawer v-model="showDrawer" v-model:rail="isRail" :mobile="mobile" />

    <!-- Kept outside <v-app-bar>: Vuetify transforms the app bar for its
         scroll behaviour, and a transformed ancestor would anchor this
         fixed reel to the bar (top, clipped) instead of the viewport. -->
    <BranchActivityToast />

    <div class="page-wrapper">
      <!-- Pages wait for the settings: a table reads its rows-per-page when it
           mounts, so it has to know the setting by then. -->
      <v-defaults-provider v-if="settingsStore.loaded" :defaults="tableDefaults">
        <Suspense>
          <template #default>
            <router-view />
          </template>

          <template #fallback>
            <PageSkeleton />
          </template>
        </Suspense>
      </v-defaults-provider>
      <PageSkeleton v-else />
    </div>
  </v-main>
  <!-- <AppFooter /> -->
  <AppNotifications />
</template>

<script lang="ts" setup>
  import { computed, onMounted, ref } from "vue";
  import { useRoute, useRouter } from "vue-router";
  import { useDisplay } from "vuetify";
  import AppNotifications from "@/components/AppNotifications.vue";
  import BranchActivityToast from "@/components/BranchActivityToast.vue";
  import BranchDiscountButton from "@/components/BranchDiscountButton.vue";
  import ToggleLanguage from "@/components/Buttons/ToggleLanguage.vue";
  import ToggleTheme from "@/components/Buttons/ToggleTheme.vue";
  import CommandPalette from "@/components/CommandPalette.vue";
  import ConnectedBranchesCard from "@/components/ConnectedBranchesCard.vue";
  import LiveCartButton from "@/components/LiveCartButton.vue";
  import OnlineUsersStack from "@/components/OnlineUsersStack.vue";
  import PageSkeleton from "@/components/PageSkeleton.vue";
  import SyncingBranchesCard from "@/components/SyncingBranchesCard.vue";
  // import NotificationMenu from '@/components/Menus/NotificationMenu.vue'
  import { locale, setLocale, t } from "@/i18n";
  import { currentLook, lookLogo, LOOKS, setLook } from "@/plugins/look";
  import { useAppStore } from "@/stores/app";
  import { useAuthStore } from "@/stores/auth";
  import { useSettingsStore } from "@/stores/settings";

  const auth = useAuthStore();
  const appStore = useAppStore();
  const look = currentLook();

  // Same choices as ToggleTheme, for the phone overflow menu.
  const themeOptions = computed(() => [
    { value: "system", title: t("System"), icon: "mdi-theme-light-dark" },
    { value: "light", title: t("Light"), icon: "mdi-white-balance-sunny" },
    { value: "dark", title: t("Dark"), icon: "mdi-weather-night" },
  ]);
  const settingsStore = useSettingsStore();
  // Every table starts at the Rows per table setting (Settings > General).
  const tableDefaults = computed(() => ({
    VDataTable: { itemsPerPage: settingsStore.tablePageSize },
    VDataTableServer: { itemsPerPage: settingsStore.tablePageSize },
  }));
  // Loads the global app settings (activity display prefs, financials high
  // season months) once per session -- BranchActivityToast/SyncCard read
  // settingsStore's activity fields reactively, so this can resolve after
  // they mount without any special handling.
  onMounted(() => {
    settingsStore.init();
    auth.refreshAccess();
  });

  function handleLogout() {
    auth.logout();
    router.push("/login");
  }

  const showDrawer = ref(false);
  const isRail = ref(false);
  const { mobile, xs } = useDisplay();

  function toggleDrawer() {
    if (mobile.value) {
      showDrawer.value = !showDrawer.value;
      isRail.value = false;
    } else {
      isRail.value = !isRail.value;
    }
  }

  const router = useRouter();
  const route = useRoute();
  const pageTitle = ref(route.meta.title || "");

  router.beforeEach((to) => {
    pageTitle.value = to.meta.title || "";
  });

  router.afterEach(() => {
    // The mobile drawer is a temporary overlay -- close it once a link is
    // picked instead of leaving it covering the page just opened.
    if (mobile.value) {
      showDrawer.value = false;
    }
  });
</script>

<style scoped>
.title-link {
  color: inherit;
  text-decoration: none;
}
.title-link:hover {
  text-decoration: underline;
}

/*@import url("https://fonts.googleapis.com/css2?family=Google+Sans:ital,opsz,wght@0,17..18,400..700;1,17..18,400..700&display=swap");*/

.page-wrapper {
  display: flex;
  flex-direction: column;
  height: calc(100vh - 48px);
  /* dvh tracks mobile browsers' collapsing URL bar; 100vh alone leaves the
     bottom of every page hidden behind it. */
  height: calc(100dvh - 48px);
  overflow: auto;
  position: relative;
}
</style>
