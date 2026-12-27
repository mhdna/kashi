// The faces of the report sheets: DejaVu Sans for Latin text and Noto Naskh
// Arabic for Arabic, each only its own letters (licenses beside the files in
// assets/fonts). DejaVu is wide for its size, so it is drawn at 92%, as in
// styles/sheet-look.scss. The same @font-face rules go into
// the page and into the print frame the PDF is made from.

import latinBold from '@/assets/fonts/dejavu-sans/latin-700.woff2?url'
import latin from '@/assets/fonts/dejavu-sans/latin-400.woff2?url'
import regular from '@/assets/fonts/noto-naskh-arabic/arabic-400.woff2?url'
import medium from '@/assets/fonts/noto-naskh-arabic/arabic-500.woff2?url'
import bold from '@/assets/fonts/noto-naskh-arabic/arabic-700.woff2?url'

const ARABIC_RANGE = 'U+0600-06FF, U+0750-077F, U+0870-088E, U+0890-0891, U+0897-08E1, U+08E3-08FF, U+200C-200E, U+2010-2011, U+204F, U+2E41, U+FB50-FDFF, U+FE70-FE74, U+FE76-FEFC, U+102E0-102FB, U+10E60-10E7E, U+10EC2-10EC4, U+10EFC-10EFF, U+1EE00-1EEF1'

const LATIN_RANGE = 'U+20-7E, U+A0-FF, U+131, U+152-153, U+2BB-2BC, U+2C6, U+2DA, U+2DC, U+300-301, U+303-304, U+308-309, U+323, U+329, U+2002, U+2009, U+200B, U+2013-2014, U+2018-201A, U+201C-201E, U+2022, U+2026, U+2032-2033, U+2039-203A, U+2044, U+20AC, U+2122, U+2191, U+2193, U+2212, U+2215, U+FEFF, U+FFFD'

export const ARABIC_FONT = 'Noto Naskh Arabic'
export const LATIN_FONT = 'DejaVu Sans'

const face = (family, url, weight, range, extra = '') =>
  `@font-face { font-family: "${family}"; font-style: normal; font-display: block; font-weight: ${weight}; ${extra}src: url("${new URL(url, location.href).href}") format("woff2"); unicode-range: ${range}; }`

export const reportFontCss = [
  ...[[latin, 400], [latinBold, 700]].map(([url, weight]) => face(LATIN_FONT, url, weight, LATIN_RANGE, 'size-adjust: 92%; ')),
  ...[[regular, 400], [medium, 500], [bold, 700]].map(([url, weight]) => face(ARABIC_FONT, url, weight, ARABIC_RANGE)),
].join('\n')

// Loads the faces a sheet needs before it is drawn: a chart is a canvas and
// keeps whatever font it had when it was painted.
export async function loadReportFonts (lang) {
  installReportFonts()
  const wanted = [400, 700].map(w => [w, LATIN_FONT, 'a'])
  if (lang === 'ar') {wanted.push(...[400, 500, 700].map(w => [w, ARABIC_FONT, 'ع']))}
  await Promise.all(wanted.map(([w, family, text]) => document.fonts.load(`${w} 16px "${family}"`, text).catch(() => {})))
}

// Adds the faces to the page once.
export function installReportFonts () {
  if (document.querySelector('style[data-report-fonts]')) {return}
  const style = document.createElement('style')
  style.dataset.reportFonts = ''
  style.textContent = reportFontCss
  document.head.append(style)
}
