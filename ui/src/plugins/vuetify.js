/**
 * plugins/vuetify.js
 *
 * Framework documentation: https://vuetifyjs.com`
 */

// Composables
import { createVuetify } from 'vuetify'
import {
  VCheckbox,
  VFileUpload,
  VFileUploadDropzone,
  VFileUploadItem,
  VFileUploadList,
  VIconBtn,
  VSwitch,
} from 'vuetify/components'
import { VCommandPalette } from 'vuetify/labs/VCommandPalette'
import { VHeatmap } from 'vuetify/labs/VHeatmap'

import { aliases, mdi } from './icons'
import { currentLook, LOOK_COLORS, lookDefaults } from './look'
// Styles
import 'vuetify/styles'

// Mirror stores/app.js: 'themePreference' is the current key ('system' |
// 'light' | 'dark'), 'theme' is the legacy resolved value we still honour.
// Vuetify takes 'system' directly as defaultTheme.
function getInitialTheme () {
  const pref = localStorage.getItem('themePreference')
  if (pref === 'system' || pref === 'light' || pref === 'dark') {
    return pref
  }
  const legacy = localStorage.getItem('theme')
  if (legacy === 'light' || legacy === 'dark') {
    return legacy
  }
  return 'system'
}

const look = currentLook()

// Two sets of component defaults, prop by prop.
function mergeDeep (a, b) {
  const merged = { ...a }
  for (const [name, props] of Object.entries(b)) {merged[name] = { ...merged[name], ...props }}
  return merged
}

// https://vuetifyjs.com/en/introduction/why-vuetify/#feature-guides
export default createVuetify({
  theme: {
    defaultTheme: getInitialTheme(),
    themes: {
      light: { colors: LOOK_COLORS[look].light },
      dark: { dark: true, colors: LOOK_COLORS[look].dark },
    },
  },
  // Kill native browser autofill/autocomplete app-wide. Vuetify's "suppress"
  // emits autocomplete="off" *and* randomises the input name on focus, which
  // is what actually stops Chrome/Brave from re-filling fields.
  // itemsPerPage here is only the fallback: layouts/default.vue overrides it
  // with Settings > General > Rows per table once the settings load.
  defaults: mergeDeep(lookDefaults(look), {
    VDataTable: { disableSort: true, itemsPerPage: 15 },
    VDataTableServer: { disableSort: true, itemsPerPage: 15 },
    VDataTableVirtual: { disableSort: true },
    VTextField: { autocomplete: 'suppress' },
    VTextarea: { autocomplete: 'suppress' },
    VAutocomplete: { autocomplete: 'suppress' },
    VCombobox: { autocomplete: 'suppress' },
    VSelect: { autocomplete: 'suppress' },
    VNumberInput: { autocomplete: 'suppress' },
    VOtpInput: { autocomplete: 'suppress' },
    VFileInput: { autocomplete: 'suppress' },
  }),
  // <app-switch>: a sliding switch, or a checkbox in the PHP retro look.
  aliases: { AppSwitch: look === 'retro' ? VCheckbox : VSwitch },
  icons: {
    defaultSet: 'mdi',
    aliases,
    sets: {
      mdi,
    },
  },
  components: {
    VIconBtn,
    VCommandPalette,
    VHeatmap,
    VFileUpload,
    VFileUploadDropzone,
    VFileUploadItem,
    VFileUploadList,
  },
})
