/**
 * plugins/vuetify.js
 *
 * Framework documentation: https://vuetifyjs.com`
 */

// Composables
import { createVuetify } from 'vuetify'
import {
  VFileUpload,
  VFileUploadDropzone,
  VFileUploadItem,
  VFileUploadList,
  VIconBtn,
} from 'vuetify/components'
import { VCommandPalette } from 'vuetify/labs/VCommandPalette'
import { VHeatmap } from 'vuetify/labs/VHeatmap'

import { aliases, mdi } from './icons'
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

// https://vuetifyjs.com/en/introduction/why-vuetify/#feature-guides
export default createVuetify({
  theme: {
    defaultTheme: getInitialTheme(),
    themes: {
      light: {
        colors: {
          // Navy, as on the report sheets (styles/report-sheet.css). The rest of
          // the spreadsheet look is styles/sheet-look.scss.
          primary: '#20365C',
          'surface-light': '#E8EFF7',
        },
      },
      dark: {
        dark: true,
        colors: {
          error: '#F2776D', // red is text here, so light enough to read
          primary: '#5B82C4', // the same navy, light enough to read on black
          'surface-light': '#2B3546',
        },
      },
    },
  },
  // Kill native browser autofill/autocomplete app-wide. Vuetify's "suppress"
  // emits autocomplete="off" *and* randomises the input name on focus, which
  // is what actually stops Chrome/Brave from re-filling fields.
  // itemsPerPage here is only the fallback: layouts/default.vue overrides it
  // with Settings > General > Rows per table once the settings load.
  // Nothing moves (see index.html); these ones animate from JavaScript.
  defaults: {
    global: { ripple: false },
    VDialog: { transition: false },
    VMenu: { transition: false },
    VTooltip: { transition: false },
    VSnackbar: { transition: false },
    VWindow: { transition: false, reverseTransition: false },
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
  },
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
