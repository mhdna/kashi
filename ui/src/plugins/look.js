// The app has three looks, picked per browser in the theme menu:
//   navidrome  Material Design as Navidrome has it (the default)
//   retro      a spreadsheet and a PHP admin site of the 2000s
//   classic    kashi as it was before December 2026
// index.html puts the look on <html data-look> before anything is drawn. Its
// colours and defaults are here, its CSS in styles/looks/<look>.scss.
export const DEFAULT_LOOK = 'navidrome'
export const LOOKS = [
  { value: 'navidrome', title: 'Navidrome', logo: '/logos/navidrome.svg' },
  { value: 'retro', title: 'PHP retro', logo: '/logos/retro.svg' },
  { value: 'classic', title: 'Original', logo: '/logos/classic.png' },
]

export function currentLook () {
  const look = document.documentElement.dataset.look
  return LOOKS.some(l => l.value === look) ? look : DEFAULT_LOOK
}

// Each look has its own logo; index.html makes the same one the tab's icon.
export function lookLogo (look = currentLook()) {
  return LOOKS.find(l => l.value === look).logo
}

// Colours, defaults and charts are read once at start, so a new look reloads.
export function setLook (look) {
  if (look === currentLook() || !LOOKS.some(l => l.value === look)) {return}
  localStorage.setItem('look', look)
  location.reload()
}

// `topbar` paints the bar at the top; words on it are always white.
export const LOOK_COLORS = {
  navidrome: {
    light: {
      background: '#FAFAFA', surface: '#FFFFFF', topbar: '#3F51B5',
      primary: '#3F51B5', secondary: '#3F51B5', error: '#D32F2F',
    },
    dark: {
      background: '#303030', surface: '#424242', topbar: '#2979FF',
      // Navidrome's #F44336 is too dark to read as words on #424242.
      primary: '#90CAF9', secondary: '#2979FF', error: '#FF9E95',
    },
  },
  retro: {
    // Navy, as on the report sheets (styles/report-sheet.css).
    light: { topbar: '#20365C', primary: '#20365C', 'surface-light': '#E8EFF7' },
    dark: {
      topbar: '#20365C',
      error: '#F2776D', // red is text here, so light enough to read
      primary: '#5B82C4', // the same navy, light enough to read on black
      'surface-light': '#2B3546',
    },
  },
  classic: {
    light: { topbar: '#424242', primary: '#3F51B5' },
    dark: { topbar: '#424242', primary: '#5C6BC0', error: '#B71C1C' },
  },
}

const FIELDS = ['VTextField', 'VTextarea', 'VAutocomplete', 'VCombobox', 'VSelect', 'VNumberInput', 'VFileInput', 'VDateInput']

export function lookDefaults (look) {
  const variant = look === 'navidrome' ? 'filled' : 'outlined'
  const defaults = Object.fromEntries(FIELDS.map(name => [name, { variant }]))
  if (look === 'navidrome') {
    for (const name of ['VTable', 'VDataTable', 'VDataTableServer', 'VDataTableVirtual']) {
      defaults[name] = { density: 'compact' }
    }
  }
  if (look === 'retro') {
    // Nothing moves (see index.html); these ones animate from JavaScript.
    defaults.global = { ripple: false }
    for (const name of ['VDialog', 'VMenu', 'VTooltip', 'VSnackbar']) {defaults[name] = { transition: false }}
    defaults.VWindow = { transition: false, reverseTransition: false }
  }
  return defaults
}
