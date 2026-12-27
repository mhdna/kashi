import { readdirSync, readFileSync } from 'node:fs'
import path from 'node:path'
import { describe, expect, it } from 'vitest'
import { LOOK_COLORS, lookDefaults } from '@/plugins/look'

// The app looks like a spreadsheet: square corners everywhere but for these,
// which draw something that is round in real life (a chat bubble, a card, a
// till), the shoppers' public review page, and two unused old pages.
const ROUND = new Set([
  'WhatsAppConversation.vue', 'WhatsAppInbox.vue', 'PaymentReminderSettings.vue',
  'review.vue', 'dashboard.backup.vue', 'users copy.vue',
])
const read = file => readFileSync(path.resolve('src', file), 'utf8')
// The PHP retro look: its variables and its rules (styles/looks.scss).
const looks = read('styles/looks.scss')
const look = looks.slice(looks.indexOf("html[data-look='retro'] {"), looks.indexOf("html[data-look='navidrome']")) + read('styles/looks/retro.scss')

describe('PHP retro look', () => {
  it('has no rounded corners in any screen', () => {
    const files = readdirSync(path.resolve('src'), { recursive: true })
      .filter(f => f.endsWith('.vue') && !ROUND.has(path.basename(f)))
    expect(files.length).toBeGreaterThan(150)
    const rounded = files.filter(f => /border-radius: *[1-9]\d*px|\srounded="(?!0")/.test(read(f)))
    expect(rounded).toEqual([])
  })

  it('draws dropdowns as plain lists: a border, a hard shadow, no rounding', () => {
    const menu = look.slice(look.indexOf('.v-menu > .v-overlay__content {'))
    const [box] = menu.split('.v-list {')
    expect(box).toContain('border: 1px solid var(--sheet-navy)')
    expect(box).toContain('box-shadow: var(--sheet-drop)')
    expect(box.match(/border-radius: 0/g)).toHaveLength(2)
  })

  it('raises buttons and presses them in, in both themes', () => {
    const rule = /%raised \{([\s\S]*?)\n\}/.exec(look)[1]
    expect(rule).toContain('box-shadow: var(--sheet-raised)')
    expect(rule).toMatch(/&:active \{\s*box-shadow: var\(--sheet-pressed\)/)
    // Every button that is raised goes in: the plain ones and the top bar's.
    expect(look.match(/&:active \{\s*box-shadow: var\(--sheet-pressed\)/g)).toHaveLength(2)
    const dark = /\n\.v-theme--dark \{([^}]*)\}/.exec(look)[1]
    for (const name of ['sheen-light', 'raised', 'drop']) {
      expect(look).toContain(`--sheet-${name}: `)
      expect(dark).toContain(`--sheet-${name}: `)
    }
    expect(/\.nav-rail \.nav-rail-btn[^{]*\{([^{}]*)/.exec(look)[1]).toContain('background: var(--sheet-sheen-light)')
  })

  it('gives tables a navy header and borders, and the top bar the same navy', () => {
    expect(look).toContain('--sheet-navy: #20365c')
    expect(look).toContain('background: var(--sheet-sheen) var(--sheet-navy)')
    expect(look).toContain('border-inline-end: 1px solid var(--sheet-line)')
    expect(read('layouts/default.vue')).toMatch(/<v-app-bar[^>]*color="topbar"/)
    expect(LOOK_COLORS.retro.light.topbar).toBe('#20365C')
  })

  it('highlights in the report sheets\' yellow', () => {
    const yellow = /--rpt-yellow: (#\w+)/.exec(read('styles/report-sheet.css'))[1]
    expect(look).toContain(`--sheet-yellow: ${yellow}`)
    expect(look.match(/background: var\(--sheet-yellow\)/g).length).toBeGreaterThanOrEqual(4)
  })

  it('writes in DejaVu Sans, and Arabic in Noto Naskh, in the app, the sheets and the charts', () => {
    for (const text of [read('styles/report-sheet.css'), read('components/reports/reportKit.js')]) {
      expect(text).toMatch(/['"]Noto Naskh Arabic['"], ['"]DejaVu Sans['"], Arial/)
    }
    expect(read('main.js')).toContain('@/styles/looks.scss')
  })

  it('nothing moves: no animation or transition anywhere, and the rule that stops Vuetify\'s comes first', () => {
    // In index.html: in a build Vuetify's stylesheet loads before the app's.
    const html = readFileSync(path.resolve('index.html'), 'utf8')
    expect(html.slice(0, html.indexOf('</head>'))).toMatch(/@layer still \{\s*\[data-look="retro"\] \*,[^}]*animation: none !important;\s*transition: none !important;/)
    expect(lookDefaults('retro').VDialog).toEqual({ transition: false })
    expect(read('plugins/echarts.js').match(/animation: currentLook\(\) !== 'retro'/g)).toHaveLength(2)
    const moving = readdirSync(path.resolve('src'), { recursive: true })
      .filter(f => /\.(vue|scss)$/.test(f) && !ROUND.has(path.basename(f)))
      .filter(f => /@keyframes|<animate|<v-skeleton-loader|<TransitionGroup|<Transition\b/.test(read(f)))
    expect(moving).toEqual([])
  })

  it('lets the top bar\'s words turn red: its own rule sets no colour', () => {
    expect(/\.topbar-text \{([^}]*)\}/.exec(looks)[1]).not.toMatch(/(^|\s)color:/)
  })

  it('has no status circles, spinners with pictures or sliding switches', () => {
    const files = readdirSync(path.resolve('src'), { recursive: true })
      .filter(f => f.endsWith('.vue') && !ROUND.has(path.basename(f)))
    // The tap mark on a till's screen, and a poll option as WhatsApp draws it.
    const round = files.filter(f => /border-radius: 50%|icon="mdi-circle"/.test(read(f))).map(f => path.basename(f)).sort()
    expect(round).toEqual(['WhatsAppSending.vue', 'live-view.vue'])
    expect(files.filter(f => /<v-switch|<v-badge[^>]*\sinline/.test(read(f)))).toEqual([])
  })

  it('has no colour washes: nothing sits on a thin red, orange, green or primary', () => {
    for (const part of ['btn', 'chip', 'avatar', 'card', 'alert']) {
      expect(look).toMatch(new RegExp(`\\.v-${part}--variant-tonal > \\.v-${part}__underlay[^{}]*\\{\\s*display: none`))
    }
    const washed = readdirSync(path.resolve('src'), { recursive: true })
      .filter(f => f.endsWith('.vue') && !ROUND.has(path.basename(f)))
      .filter(f => /background(-color)?: (rgba\(var\(--v-theme-(error|warning|success|info|primary)\)|rgba\(255, (109|193))/.test(read(f)))
    expect(washed).toEqual([])
  })

  it('dark theme: red text reads on the page and on a grey button', () => {
    const lum = hex => [1, 3, 5].map(i => Number.parseInt(hex.slice(i, i + 2), 16) / 255)
      .map(c => (c <= 0.03928 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4))
      .reduce((sum, c, i) => sum + c * [0.2126, 0.7152, 0.0722][i], 0)
    const contrast = (a, b) => (Math.max(lum(a), lum(b)) + 0.05) / (Math.min(lum(a), lum(b)) + 0.05)
    const red = LOOK_COLORS.retro.dark.error
    const button = /\n\.v-theme--dark \{[\s\S]*?--sheet-button: (#\w{6})/.exec(look)[1]
    expect(contrast(red, '#212121')).toBeGreaterThan(4.5)
    expect(contrast(red, button)).toBeGreaterThan(4.5)
  })

  it('separates with commas, not dots or long dashes', () => {
    // Two labels quote what an email really says; two lines read stored text.
    const allowed = /Sales Report — …|Main · CT1|split\(' · '\)|kept\.join|'·'/
    const found = []
    for (const f of readdirSync(path.resolve('src'), { recursive: true })) {
      if (!f.endsWith('.vue') || ['dashboard.backup.vue', 'users copy.vue'].includes(path.basename(f))) continue
      const shown = read(f).replace(/<!--[\s\S]*?-->|\/\*[\s\S]*?\*\/|(^|\s)\/\/.*$/gm, '')
      for (const line of shown.split('\n')) {
        if (/[·—–−]|[a-z] -- [a-z]/.test(line) && !allowed.test(line)) found.push(`${f}: ${line.trim()}`)
      }
    }
    expect(found).toEqual([])
  })
})
