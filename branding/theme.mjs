/*
  Reads the app's colours out of frontend/src/ui/theme.css, for the scripts beside it. Colours are
  [red, green, blue, opacity] from 0 to 1 once resolved.

    palette['amber-400']            # '#f5b83d'
    dark['--t-accent']              # 'var(--amber-400)', as the theme says it
    colour(dark, '--t-accent')      # what that is
*/
import { readFileSync } from 'node:fs'

const css = readFileSync(new URL('../frontend/src/ui/theme.css', import.meta.url), 'utf8').replace(/\/\*[\s\S]*?\*\//g, '')

function block(selector) {
  const from = css.indexOf(selector)
  if (from < 0) throw new Error(`theme.css has no ${selector}`)
  return Object.fromEntries([...css.slice(from, css.indexOf('}', from)).matchAll(/(--[\w-]+):\s*([^;]+);/g)].map((m) => [m[1], m[2].trim()]))
}

const steps = block(':root {')
/** Every step of the palette by its name, such as grey-950. */
export const palette = Object.fromEntries(Object.entries(steps).map(([name, value]) => [name.slice(2), value]))
export const dark = { ...steps, ...block(":root[data-theme='dark'] {") }
export const light = { ...dark, ...block(":root[data-theme='light'] {") }

/** What a control of a colour wears in a theme (t-color-teal and the others), beside its roles. */
export const worn = (theme, color) => ({ ...theme, ...block(`.t-color-${color} {`) })

function parse(theme, value) {
  let m
  if ((m = value.match(/^var\((--[\w-]+)\)$/))) return colour(theme, m[1])
  if ((m = value.match(/^#([0-9a-f]{6})([0-9a-f]{2})?$/i))) return [0, 2, 4].map((i) => parseInt(m[1].slice(i, i + 2), 16) / 255).concat(m[2] ? parseInt(m[2], 16) / 255 : 1)
  // A tint: mixing with transparent keeps the colour and takes its opacity down.
  if ((m = value.match(/^color-mix\(in oklab, (.+) ([\d.]+)%, transparent\)$/))) {
    const [r, g, b, a] = parse(theme, m[1])
    return [r, g, b, (a * m[2]) / 100]
  }
  throw new Error(`theme.mjs cannot read the colour ${value}`)
}

/** What a token is in a theme, through the tokens it names. */
export function colour(theme, token) {
  if (!(token in theme)) throw new Error(`theme.css has no ${token}`)
  return parse(theme, theme[token])
}

/** A colour that lets some through, over the one under it. */
export const over = ([r, g, b, a], under) => [r, g, b].map((v, i) => v * a + under[i] * (1 - a)).concat(1)

const luminance = (c) => {
  const [r, g, b] = c.slice(0, 3).map((v) => (v <= 0.04045 ? v / 12.92 : ((v + 0.055) / 1.055) ** 2.4))
  return 0.2126 * r + 0.7152 * g + 0.0722 * b
}
/** The contrast of two solid colours, as WCAG 2.2 measures it. */
export function contrast(a, b) {
  const [high, low] = [luminance(a), luminance(b)].sort((x, y) => y - x)
  return (high + 0.05) / (low + 0.05)
}
