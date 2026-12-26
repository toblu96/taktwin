/*
  Writes the brand's files from branding/mascot/mascot.js, with the amber and teal of the app's
  theme.

    node branding/build.mjs           # writes the files
    node branding/build.mjs --check   # only checks that they are up to date

  branding/check.mjs checks the colours themselves.

  The letters of the wordmark are outlines of Inter (SIL Open Font License), kept in letters.json,
  so that they look the same everywhere.
*/
import { mkdirSync, readFileSync, writeFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { COLOURS, MOODS, draw, markup, svg } from './mascot/mascot.js'
import { palette } from './theme.mjs'

const root = fileURLToPath(new URL('..', import.meta.url))
const letters = JSON.parse(readFileSync(root + 'branding/letters.json', 'utf8'))
const checking = process.argv.includes('--check')
const wrong = []

function write(path, content) {
  if (!checking) {
    mkdirSync(root + path.slice(0, path.lastIndexOf('/')), { recursive: true })
    writeFileSync(root + path, content)
    return
  }
  let now = ''
  try {
    now = readFileSync(root + path, 'utf8')
  } catch {}
  if (now !== content) wrong.push(`${path} is not what branding/build.mjs writes. Run it.`)
}

/** Takt's part of a word in one colour and Twin's in another. The t they share is half of each. */
function wordmark(id, takt, twin) {
  const shared = letters.Taktwin.letters[3]
  const middle = shared.x + shared.width / 2
  const parts = letters.Taktwin.letters.map((l, i) => `<path d="${l.d}" fill="${i < 3 ? takt : i > 3 ? twin : `url(#${id})`}"/>`).join('')
  return `<defs><linearGradient id="${id}" gradientUnits="userSpaceOnUse" x1="${middle}" y1="0" x2="${middle + 0.01}" y2="0"><stop offset="0" stop-color="${takt}"/><stop offset="1" stop-color="${twin}"/></linearGradient></defs>${parts}`
}
const word = (text, fill) => `<g fill="${fill}">${letters[text].letters.map((l) => `<path d="${l.d}"/>`).join('')}</g>`
const wordmarkFile = (takt, twin) =>
  `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 -76 ${letters.Taktwin.width} 80" role="img" aria-label="Taktwin">${wordmark('shared', takt, twin)}</svg>\n`

const AMBER = palette['amber-400']
const TEAL = palette['teal-400']
if (COLOURS.takt.front !== AMBER || COLOURS.twin.line !== TEAL) wrong.push('mascot.js draws Takt or Twin in another colour than the theme has: amber-400 and teal-400.')

/** How the name came to be: Takt and Twin, each with its signal, and both together. */
function namePicture() {
  const middles = [270, 760, 1290]
  const figure = (shapes, x, y, scale) => `<g transform="translate(${x} ${y}) scale(${scale})">${markup(shapes)}</g>`
  const centred = (content, width, x, y, size) => `<g transform="translate(${x - (width * size) / 200} ${y}) scale(${size / 100})">${content}</g>`
  // A signal of low, high, low, high. Twin's is Takt's, one beat later.
  const signal = (x, y, late, colour) => {
    const [beat, high] = [44, 26]
    const up = late ? [2, 4] : [1, 3]
    let d = `M${x - 3 * beat} ${y}`
    for (const at of up) d += `H${x + (at - 2.5) * beat}V${y - high}H${x + (at - 1.5) * beat}V${y}`
    return `<path d="${d}H${x + 3 * beat}" fill="none" stroke="${colour}" stroke-width="7"/>`
  }
  const sign = (d) => `<path d="${d}" fill="none" stroke="#858d94" stroke-width="10"/>`
  return (
    `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1600 790" role="img" aria-label="Takt, the beat, plus Twin, its digital copy, make Taktwin: one beat apart">` +
    `<rect width="1600" height="790" rx="32" fill="#121416"/><g stroke-linejoin="round" stroke-linecap="round">` +
    figure(draw('rest', 0, { only: 'takt' }), middles[0] - 178, 20, 1) +
    figure(draw('rest', 0, { only: 'twin' }), middles[1] - 342, 38, 1) +
    figure(draw('happy'), middles[2] - 256, 26, 1) +
    sign('M487 256h56M515 228v56') +
    sign('M968 242h56M968 270h56') +
    centred(word('Takt', AMBER), letters.Takt.width, middles[0], 556, 72) +
    centred(word('Twin', TEAL), letters.Twin.width, middles[1], 556, 72) +
    centred(wordmark('shared', AMBER, TEAL), letters.Taktwin.width, middles[2], 556, 72) +
    ['The beat', 'Its digital copy', 'One beat apart'].map((t, i) => centred(word(t, '#a0a8ae'), letters[t].width, middles[i], 602, 27)).join('') +
    signal(middles[0], 704, false, AMBER) +
    signal(middles[1], 704, true, TEAL) +
    signal(middles[2], 684, false, AMBER) +
    signal(middles[2], 734, true, TEAL) +
    `</g></svg>\n`
  )
}

/** One term of the name's sum, for the app: Takt, Twin or both, still, standing at the same height. */
function term(mood, only, middle, top) {
  const [width, height] = [440, 400]
  return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="${middle - width / 2} ${top} ${width} ${height}"><g stroke-linejoin="round" stroke-linecap="round">${markup(draw(mood, undefined, { only }))}</g></svg>\n`
}

/** The floor of a station, for Takt and Twin to stand on where the app shows them large. */
const stage = () =>
  `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 290 180"><g transform="translate(145 84)">` +
  `<path d="M0-79 137 0 0 79-137 0z" fill="#aeb8ba" stroke="${AMBER}" stroke-width="4" stroke-linejoin="round"/>` +
  `<path d="M-137 3 0 82 137 3v9L0 91-137 12z" fill="#8a9598"/>` +
  `<path d="M-91-26 46 53M-46-53 91 26M91-26-46 53M46-53-91 26" fill="none" stroke="#9aa5a8" stroke-width="1.5"/></g></svg>\n`

/** A mood on the logo's plate, smaller than the logo, so that there is room for what they hold. */
const moodPicture = (mood) =>
  svg(draw(mood), { label: `Takt and Twin, ${mood}` })
    .replace('<g stroke-linejoin', '<g transform="translate(66 52) scale(0.85)" stroke-linejoin')

const logo = svg(draw('rest'))
const small = svg(draw('rest', 0, { small: true }))
const tiny = svg(draw('rest', 0, { small: true, eyes: false }))
write('branding/logos/taktwin.svg', logo)
write('branding/logos/taktwin-small.svg', small)
write('branding/logos/taktwin-tiny.svg', tiny)
write('branding/logos/taktwin-mark.svg', svg(draw('rest'), { plate: false }))
write('branding/logos/wordmark.svg', wordmarkFile(AMBER, TEAL))
write('branding/logos/wordmark-on-light.svg', wordmarkFile(palette['amber-600'], palette['teal-700']))
write('branding/name.svg', namePicture())
for (const mood of Object.keys(MOODS)) write(`branding/moods/${mood}.svg`, moodPicture(mood))

// What the app and its icon use.
write('frontend/public/logo.svg', logo)
write('frontend/public/logo-small.svg', small)
write('frontend/public/logo-tiny.svg', tiny)
write('frontend/public/wordmark-on-light.svg', wordmarkFile(palette['amber-600'], palette['teal-700']))
write('frontend/public/stage.svg', stage())
// Where each stands is as in namePicture.
write('frontend/public/name-takt.svg', term('rest', 'takt', 178, 40))
write('frontend/public/name-twin.svg', term('rest', 'twin', 342, 22))
write('frontend/public/name-taktwin.svg', term('happy', undefined, 256, 34))
write('build/appicon.icon/Assets/taktwin_mark.svg', svg(draw('rest'), { plate: false }).replace('<svg ', '<svg width="1024" height="1024" '))

if (wrong.length) {
  console.error(wrong.join('\n'))
  process.exit(1)
}
console.log(checking ? "The brand's files are up to date." : "Wrote the brand's files.")
