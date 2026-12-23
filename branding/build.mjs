/*
  Writes the brand's files from branding/mascot/mascot.js, and checks that the colours in
  branding/README.md are those of the app's theme.

    node branding/build.mjs           # writes the files, then checks
    node branding/build.mjs --check   # only checks, and changes nothing

  The letters of the wordmark are outlines of Inter (SIL Open Font License), kept in letters.json,
  so that they look the same everywhere.
*/
import { mkdirSync, readFileSync, writeFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { MOODS, draw, markup, svg } from './mascot/mascot.js'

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

const AMBER = '#f5b83d'
const TEAL = '#4ec5b2'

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

const logo = svg(draw('rest'))
const small = svg(draw('rest', 0, { small: true }))
write('branding/logos/taktwin.svg', logo)
write('branding/logos/taktwin-small.svg', small)
write('branding/logos/taktwin-mark.svg', svg(draw('rest'), { plate: false }))
write('branding/logos/wordmark.svg', wordmarkFile(AMBER, TEAL))
write('branding/logos/wordmark-on-light.svg', wordmarkFile('#a87400', '#0b7f6f'))
write('branding/name.svg', namePicture())
for (const mood of Object.keys(MOODS)) write(`branding/moods/${mood}.svg`, svg(draw(mood), { label: `Takt and Twin, ${mood}` }))

// What the app and its icon use.
write('frontend/public/logo.svg', logo)
write('frontend/public/logo-small.svg', small)
write('build/appicon.icon/Assets/taktwin_mark.svg', svg(draw('rest'), { plate: false }).replace('<svg ', '<svg width="1024" height="1024" '))

// The guide's tables name each token with its dark and its light value: | `--t-x` | `#dark` | `#light` |
const theme = readFileSync(root + 'frontend/src/ui/theme.css', 'utf8')
const [dark, light] = [":root[data-theme='dark'] {", ":root[data-theme='light'] {"].map((start) => {
  const from = theme.indexOf(start)
  return Object.fromEntries([...theme.slice(from, theme.indexOf('\n}', from)).matchAll(/(--t-[\w-]+): (#\w+);/g)].map((m) => [m[1], m[2]]))
})
let rows = 0
for (const [, token, d, l] of readFileSync(root + 'branding/README.md', 'utf8').matchAll(/\| `(--t-[\w-]+)` \| `(#\w+)` \| `(#\w+)` \|/g)) {
  rows++
  if (dark[token] !== d || light[token] !== l) wrong.push(`branding/README.md gives ${token} as ${d} and ${l}, but theme.css has ${dark[token]} and ${light[token]}.`)
}
if (!rows) wrong.push('branding/README.md has no colour table to check.')

if (wrong.length) {
  console.error(wrong.join('\n'))
  process.exit(1)
}
console.log(`${checking ? 'Checked' : 'Wrote'} the brand's files, and ${rows} colours match the theme.`)
