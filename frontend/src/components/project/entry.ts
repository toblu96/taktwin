import type { Component } from 'vue'
import type { ProjectInfo } from '../../../bindings/github.com/toblu96/taktwin/internal/simapp/models'
import IconPassed from '~icons/fluent/checkmark-circle-16-filled'
import IconFailed from '~icons/fluent/dismiss-circle-16-filled'
import IconLesson from '~icons/fluent/hat-graduation-16-regular'
import IconCancelled from '~icons/fluent/subtract-circle-16-filled'

// What a project says about itself on the projects page, the same on its card and in the list.

// What it is made from, as far as its name does not say it already: the project Pallet loading 2
// need not say that its station is Pallet loading.
export function madeFrom(p: ProjectInfo) {
  const name = p.name.toLowerCase()
  return [p.exerciseName, p.stationName].filter((n) => n && !name.includes(n.toLowerCase())).join(' · ')
}

// The folder a file opened from elsewhere is in, by its name.
export const folderOf = (p: ProjectInfo) => (p.inFolder ? '' : (p.path.split(/[\\/]/).slice(-2, -1)[0] ?? ''))

const rtf = new Intl.RelativeTimeFormat('en', { numeric: 'auto' })
const units: [Intl.RelativeTimeFormatUnit, number][] = [
  ['year', 31536000],
  ['month', 2592000],
  ['week', 604800],
  ['day', 86400],
  ['hour', 3600],
  ['minute', 60],
]
export function ago(iso?: string) {
  if (!iso) return ''
  const seconds = (Date.parse(iso) - Date.now()) / 1000
  for (const [unit, size] of units) if (Math.abs(seconds) >= size) return rtf.format(Math.round(seconds / size), unit)
  return 'just now'
}
export const exact = (iso?: string) => (iso ? new Date(iso).toLocaleString() : '')

// How the last check went, or how far a lesson is. One that was stopped since says nothing about the program, so the one
// before it stays in the tooltip. order puts what needs a look first.
export type Checked = { icon: Component; text: string; class: string; tip: string; order: number }
export function checked(p: ProjectInfo): Checked | null {
  if (p.lessonSteps) {
    const done = p.lesson?.done ?? 0
    if (done >= p.lessonSteps) return { icon: IconPassed, text: 'Finished', class: 'text-ok', tip: 'Every step of the lesson is done', order: 2 }
    return done ? { icon: IconLesson, text: `${done} of ${p.lessonSteps} steps`, class: 'text-muted', tip: '', order: 1 } : null
  }
  const last = p.lastCheck
  const before = last ? `The last full check ${last.passed ? 'passed' : 'failed'}, ${exact(last.at)}` : ''
  if (p.stoppedCheck) return { icon: IconCancelled, text: 'Cancelled', class: 'text-muted', tip: before || `Cancelled ${exact(p.stoppedCheck)}`, order: 1 }
  if (!last) return null
  const tip = `Checked ${exact(last.at)}`
  return last.passed ? { icon: IconPassed, text: 'Passed', class: 'text-ok', tip, order: 2 } : { icon: IconFailed, text: 'Failed', class: 'text-danger', tip, order: 0 }
}
