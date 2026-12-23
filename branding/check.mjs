/*
  Checks that the look holds, without a browser:

    node branding/check.mjs        # or `npm run check:look` in frontend/, with the brand's files

  1. Every pair of colours that people read or press has its contrast, in dark and in light.
  2. Pages and components use the theme's roles: no raw colours, no steps of the palette, no
     text sizes of their own.
  3. branding/README.md says of each role what the theme says, and windows open on its ground.
*/
import { readFileSync, readdirSync } from 'node:fs'
import { join, relative } from 'node:path'
import { fileURLToPath } from 'node:url'
import { colour, contrast, dark, light, over, palette, worn } from './theme.mjs'

const root = fileURLToPath(new URL('..', import.meta.url))
const wrong = []

// ---- 1. Contrast. A pair is what lies on top, what is under it (from the bottom up) and the least.
const TEXT = 4.5
const EDGE = 3
const grounds = ['ground', 's0', 's1', 's2']
const pairs = [
  ...['fg', 'muted', 'faint', 'accent-ink', 'focus', 'danger', 'ok'].flatMap((ink) => grounds.map((on) => [ink, [on], TEXT])),
  // On a selected or pointed-at row, and on a control under the pointer.
  ...['fg', 'muted'].flatMap((ink) => [[ink, ['highlight'], TEXT], [ink, ['s3'], TEXT], [ink, ['s1', 'hover'], TEXT], [ink, ['s1', 'press'], TEXT]]),
  // An option under the pointer, in a row of options.
  ['fg', ['s0', 'hover'], TEXT],
  // On fills and tints.
  ['on-accent', ['accent'], TEXT],
  ['on-danger', ['danger'], TEXT],
  ['s0', ['focus'], TEXT],
  ['on-neutral', ['neutral'], EDGE],
  ['accent-ink', ['s1', 'accent-soft'], TEXT],
  ['fg', ['s0', 'select'], TEXT],
  // Edges, marks and lamps.
  ...['control', 'focus', 'accent-ring', 'neutral', 'danger'].flatMap((edge) => grounds.map((on) => [edge, [on], EDGE])),
  ['focus', ['highlight'], EDGE],
  ['lamp-in', ['s1'], EDGE],
  ['lamp-out', ['s1'], EDGE],
  // Text on the 3D view's ground, as on About's stage.
  ['on-view', ['view'], TEXT],
  // Code, and values in it while online.
  ...['keyword', 'type', 'function', 'comment', 'string', 'number', 'address'].map((part) => [`code-${part}`, ['s0'], TEXT]),
  ['value-fg', ['value-bg'], TEXT],
  ['value-on-fg', ['value-on'], TEXT],
  ['value-on-fg', ['value-forced'], TEXT],
]
// What a control wears in each of its colours: its text on its tint, what lies on its fill, its edge.
const controls = ['neutral', 'teal', 'amber', 'red']
const wornPairs = grounds.flatMap((on) => [['fg', [on, 'c-soft'], TEXT], ['c-ink', [on, 'c-soft'], TEXT], ['c-edge', [on], EDGE]]).concat([['c-on', ['c-fill'], EDGE], ['c-mark', ['c-on'], TEXT]])
for (const [name, theme] of Object.entries({ dark, light })) {
  const measure = (tokens, who, [top, under, need]) => {
    const of = (t) => colour(tokens, t.startsWith('c-') ? `--${t}` : `--t-${t}`)
    const ground = under.map(of).reduce((below, c) => over(c, below))
    const has = contrast(over(of(top), ground), ground)
    if (has < need) wrong.push(`${who}: ${top} on ${under.join(' under ')} has a contrast of ${has.toFixed(2)}, and needs ${need}.`)
  }
  for (const pair of pairs) measure(theme, name, pair)
  for (const color of controls) for (const pair of wornPairs) measure(worn(theme, color), `${name}, a ${color} control`, pair)
}

// ---- 2. Raw values. Each exception says why it is one.
const exceptions = {
  'frontend/src/ui/theme.css': 'where the values are',
  'frontend/src/viewer/': 'the 3D view has a palette of its own, the same in both looks',
  'frontend/src/components/station/WidgetList.vue': 'the buttons and lamps of a console, in the colours of the hardware',
  'frontend/src/components/editor/HelpDiagram.vue': 'text drawn inside a picture that scales',
}
const rules = [
  [/(?<![\w&])#(?:[0-9a-f]{8}|[0-9a-f]{6}|[0-9a-f]{3,4})(?![\w-])/gi, 'a raw colour: use a role of theme.css, such as bg-s1 or text-muted'],
  [/\b(?:rgba?|hsla?|oklch|oklab)\(/g, 'a raw colour: use a role of theme.css'],
  [/\b(?:bg|text|border|ring|outline|fill|stroke|shadow)-(?:black|white|(?:red|orange|amber|yellow|lime|green|emerald|teal|cyan|sky|blue|indigo|violet|purple|fuchsia|pink|rose|slate|gray|zinc|neutral|stone)-\d+)\b/g, "one of Tailwind's colours, which are switched off: use a role"],
  [new RegExp(`var\\(--(?:${[...new Set(Object.keys(palette).map((k) => k.split('-')[0]))].join('|')})-\\d+`, 'g'), 'a step of the palette: use the role that has it'],
  [/\btext-\[[\d.]+px\]/g, 'a text size of its own: use text-2xs, text-xs, text-body, text-title or text-page'],
  [/\btext-(?:sm|base|lg|xl|\dxl)\b/g, "one of Tailwind's text sizes, which are switched off: use text-body, text-title or text-page"],
]
const files = (folder) => readdirSync(folder, { withFileTypes: true }).flatMap((e) => (e.isDirectory() ? files(join(folder, e.name)) : /\.(vue|ts|css)$/.test(e.name) ? [join(folder, e.name)] : []))
// What a page does with a shared component instead of on its own. A <template> of the app's pages
// and parts is searched, not the shared components, which are where it is done.
const own = [
  [/<[a-z][\w-]*\s(?:[^>"]|"[^"]*")*?\s:?title="/g, 'a title attribute, whose tooltip is the system\'s: use v-tip'],
  [/\brounded(?:-[trbl]{1,2})?(?:-(?:xs|md|lg|\dxl|xl|\[[^\]]*\])|(?=[ "'`]))/g, 'a corner of its own: use rounded-sm, rounded-control, rounded-card or rounded-dialog'],
  [/<input\b(?:[^>"]|"[^"]*")*type="search"/g, 'a search field of its own: use UiSearch'],
  [/<p\b(?:[^>"]|"[^"]*")*role="alert"/g, 'a message of its own: use UiMessage'],
  [/<UiSash\b/g, 'an edge to drag of its own: give the section a size and an edge, as a UiPanel'],
  [/<table\b(?![^>]*\bt-table\b)/g, 'a table of its own: give it t-table'],
  [/<(?:aside|nav|main)\b[^>]*\bbg-s\d/g, 'a surface of its own: a section of a page is a UiPanel, which has it'],
  [/\bt-(?:icon-)?btn\b/g, 'a button of its own: use UiButton or UiIconButton'],
]
const ownExceptions = { 'frontend/src/components/editor/ProgramDiff.vue': 'the merge view asks for its button as an element' }
let read = 0
for (const file of files(join(root, 'frontend/src'))) {
  const path = relative(root, file).replaceAll('\\', '/')
  if (Object.keys(exceptions).some((e) => path === e || (e.endsWith('/') && path.startsWith(e)))) continue
  read++
  const whole = readFileSync(file, 'utf8')
  const lines = whole.split('\n')
  if (!path.startsWith('frontend/src/ui/') && !(path in ownExceptions))
    for (const [pattern, what] of own) for (const m of whole.matchAll(pattern)) wrong.push(`${path}:${whole.slice(0, m.index).split('\n').length} has ${what}.`)
  lines.forEach((line, i) => {
    // A slot's name, such as #add, can look like a colour.
    const text = line.replace(/<template\s+#[\w-]+/g, '<template')
    for (const [pattern, what] of rules) for (const [found] of text.matchAll(pattern)) wrong.push(`${path}:${i + 1} has ${found}, ${what}.`)
  })
}

// ---- 3. What is said elsewhere. The guide names each role with its step: | `--t-x` | grey 950 | grey 0 |
let rows = 0
const said = (theme, token) => theme[token]?.match(/^var\(--([\w-]+)\)$/)?.[1].replace(/-(\d+)$/, ' $1')
for (const [, token, d, l] of readFileSync(join(root, 'branding/README.md'), 'utf8').matchAll(/\| `(--t-[\w-]+)` \| (\w+ \d+) \| (\w+ \d+) \|/g)) {
  rows++
  if (said(dark, token) !== d || said(light, token) !== l) wrong.push(`branding/README.md gives ${token} as ${d} and ${l}, but theme.css has ${said(dark, token)} and ${said(light, token)}.`)
}
if (!rows) wrong.push('branding/README.md has no table of roles to check.')
const windows = 'internal/simapp/window.go'
for (const [name, theme] of Object.entries({ groundDark: dark, groundLight: light })) {
  const ground = colour(theme, '--t-ground').slice(0, 3).map((v) => Math.round(v * 255)).join(', ')
  if (!new RegExp(`${name}\\s*= application\\.NewRGB\\(${ground}\\)`).test(readFileSync(join(root, windows), 'utf8'))) wrong.push(`${windows} has another ${name} than the theme's ground, ${ground}.`)
}

if (wrong.length) {
  console.error(wrong.join('\n'))
  console.error(`\n${wrong.length} to put right. branding/README.md says which role is for what.`)
  process.exit(1)
}
console.log(`The look holds: ${pairs.length + controls.length * wornPairs.length} pairs in dark and in light, ${read} files without raw values, ${rows} roles as the guide says.`)
