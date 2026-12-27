import { readdirSync, readFileSync } from 'node:fs'
import { mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import ToggleTheme from '@/components/Buttons/ToggleTheme.vue'
import { vuetify } from '@/test/vuetify'
import { currentLook, DEFAULT_LOOK, LOOK_COLORS, lookDefaults, lookLogo, LOOKS, setLook } from './look'

globalThis.visualViewport ??= { width: 1024, height: 768, offsetTop: 0, offsetLeft: 0, scale: 1, addEventListener () {}, removeEventListener () {} }
globalThis.ResizeObserver ??= class { observe () {} unobserve () {} disconnect () {} }

const html = readFileSync('index.html', 'utf8')
const boot = /<script>\s*(\(function \(\) \{[\s\S]*?\}\)\(\))\s*<\/script>/.exec(html)[1]
const names = LOOKS.map(l => l.value)
document.head.innerHTML = '<link rel="icon" href="/app-icon.ico">'
let reload
let saved
beforeEach(() => {
  saved = new Map()
  vi.stubGlobal('localStorage', { getItem: k => saved.get(k) ?? null, setItem: (k, v) => saved.set(k, v), removeItem: k => saved.delete(k) })
  delete document.documentElement.dataset.look
  reload = vi.spyOn(location, 'reload').mockImplementation(() => {})
})
afterEach(() => { vi.restoreAllMocks(); vi.unstubAllGlobals(); document.body.innerHTML = '' })

describe('the look', () => {
  it('is Navidrome until someone picks another', () => {
    expect(DEFAULT_LOOK).toBe('navidrome')
    new Function(boot)()
    expect(document.documentElement.dataset.look).toBe('navidrome')
    expect(currentLook()).toBe('navidrome')
  })

  it('a picked look is there from the first paint after a reload', () => {
    for (const name of names) {
      localStorage.setItem('look', name)
      new Function(boot)()
      expect(currentLook()).toBe(name)
    }
    expect(html.indexOf('dataset.look')).toBeLessThan(html.indexOf('/src/main.js'))
  })

  it('a look nobody knows, or a browser that blocks storage, gives the default', () => {
    localStorage.setItem('look', 'windows95')
    new Function(boot)()
    expect(currentLook()).toBe('navidrome')
    vi.spyOn(localStorage, 'getItem').mockImplementation(() => { throw new Error('blocked') })
    new Function(boot)()
    expect(currentLook()).toBe('navidrome')
  })

  it('picking one saves it and reloads; the same one or a wrong one does nothing', () => {
    setLook('navidrome')
    setLook('nope')
    expect(reload).not.toHaveBeenCalled()
    setLook('retro')
    expect(localStorage.getItem('look')).toBe('retro')
    expect(reload).toHaveBeenCalledOnce()
  })

  it('the theme menu offers all three, the current one marked, and a click picks', async () => {
    const wrapper = mount(ToggleTheme, { global: { plugins: [vuetify(), createPinia()] }, attachTo: document.body })
    await wrapper.find('button').trigger('click')
    const items = names.map(name => document.querySelector(`[data-test="look-${name}"]`))
    expect(items.map(i => i.textContent.trim())).toEqual(['Navidrome', 'PHP retro', 'Original'])
    expect(items.map(i => i.classList.contains('v-list-item--active'))).toEqual([true, false, false])
    items[2].click()
    expect(localStorage.getItem('look')).toBe('classic')
    wrapper.unmount()
  })
})

describe('every look is whole', () => {
  it('has its own logo, a file that ships, and the tab shows the same one', () => {
    expect(new Set(LOOKS.map(l => l.logo)).size).toBe(3)
    for (const name of names) {
      expect(readFileSync(`public${lookLogo(name)}`).length).toBeGreaterThan(300)
      localStorage.setItem('look', name)
      new Function(boot)()
      expect(document.querySelector('link[rel=icon]').getAttribute('href')).toBe(lookLogo(name))
      expect(lookLogo()).toBe(lookLogo(name))
    }
  })

  it('the reported case: Navidrome puts nothing behind a chip, an icon or a quiet button', () => {
    const css = readFileSync('src/styles/looks/navidrome.scss', 'utf8')
    const rule = /((?:\.v-[\w-]+ > \.v-\w+__underlay,?\s*)+)\{\s*display: none/.exec(css.slice(css.indexOf('// ---- Buttons')))[1]
    for (const part of ['btn', 'chip', 'avatar']) {expect(rule).toContain(`.v-${part}--variant-tonal > .v-${part}__underlay`)}
  })

  const lum = hex => [1, 3, 5].map(i => Number.parseInt(hex.slice(i, i + 2), 16) / 255).map(c => (c <= 0.039_28 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4)).reduce((sum, c, i) => sum + c * [0.2126, 0.7152, 0.0722][i], 0)
  const contrast = (a, b) => (Math.max(lum(a), lum(b)) + 0.05) / (Math.min(lum(a), lum(b)) + 0.05)

  it('has its colours, light and dark, its variables and its stylesheet', () => {
    const css = readFileSync('src/styles/looks.scss', 'utf8')
    for (const name of names) {
      for (const mode of ['light', 'dark']) {
        expect(LOOK_COLORS[name][mode].topbar).toMatch(/^#/)
        expect(LOOK_COLORS[name][mode].primary).toMatch(/^#/)
      }
      expect(css).toContain(`:where(html[data-look='${name}']) {\n  @include meta.load-css('looks/${name}');`)
    }
    for (const v of ['navy', 'line', 'pale', 'yellow']) {expect(css.match(new RegExp(`--sheet-${v}:`, 'g')).length).toBeGreaterThanOrEqual(2)}
  })

  it('no rule of a look can reach another', () => {
    const css = readFileSync('src/styles/looks.scss', 'utf8')
    for (const name of names) {
      expect(readFileSync(`src/styles/looks/${name}.scss`, 'utf8')).not.toMatch(/data-look|:root|(^|\n)html/)
    }
    expect(css.match(/load-css/g)).toHaveLength(3)
  })

  it('white words read on the bar, and Navidrome\'s red on its surfaces', () => {
    for (const name of ['retro', 'classic', 'navidrome']) {expect(contrast('#ffffff', LOOK_COLORS[name].light.topbar)).toBeGreaterThan(4.5)}
    const { light, dark } = LOOK_COLORS.navidrome
    expect(contrast(light.error, light.surface)).toBeGreaterThan(4.5)
    expect(contrast(dark.error, dark.surface)).toBeGreaterThan(4.5)
    expect(contrast(dark.primary, dark.surface)).toBeGreaterThan(4.5)
  })

  it('fields are filled in Navidrome, outlined in the others, and no field says outlined itself', () => {
    expect(lookDefaults('navidrome').VTextField).toEqual({ variant: 'filled' })
    expect(lookDefaults('retro').VSelect).toEqual({ variant: 'outlined' })
    expect(lookDefaults('classic').VSelect).toEqual({ variant: 'outlined' })
    expect(lookDefaults('classic').VDialog).toBeUndefined()
    const said = readdirSync('src', { recursive: true }).filter(f => f.endsWith('.vue')).filter(f => /<v-(text-field|select|autocomplete|combobox|textarea|number-input|file-input|date-input)\b(?:"[^"]*"|[^">])*\svariant="outlined"/.test(readFileSync(`src/${f}`, 'utf8')))
    expect(said).toEqual([])
  })
})
