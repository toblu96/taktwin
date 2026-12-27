import { simulation } from '../../state/sim'

// The places "Show me where" can frame, by the name a lesson gives them (LessonPlaces in Go): what
// is said of each, and how it is found. One that is in the program is found by the lines there;
// any other has its name as data-place. A test in internal/lesson looks for each of them, so that
// a lesson never points at what is gone. A module of the station is marked in the 3D view.
export const places: Record<string, string> = {
  run: 'Run is above the program.',
  variables: 'Between `VAR` and `END_VAR`.',
  program: 'Between `END_VAR` and `END_PROGRAM`.',
  placing: 'What goes onto the station is at the left.',
  io: 'The tab beside the lesson.',
}

export const moduleOf = (place: string) => (place.startsWith('module:') ? place.slice('module:'.length) : null)

export function whereIs(place: string) {
  const id = moduleOf(place)
  const module = id && simulation.scene.value?.instances?.find((m) => m.id === id)
  return module ? `${module.name}, in the 3D view.` : (places[place] ?? '')
}

// linesOf gives the lines of a program that a place in it is, from 1.
export function linesOf(place: string, text: string): [number, number] | null {
  const lines = text.split('\n')
  const find = (re: RegExp, last = false) => (last ? lines.findLastIndex((l) => re.test(l)) : lines.findIndex((l) => re.test(l)))
  const start = find(/^\s*VAR\b/i)
  const end = find(/^\s*END_VAR\b/i, true)
  if (place === 'variables') return start < 0 || end < start ? null : [start + 1, end + 1]
  if (place !== 'program') return null
  const stop = find(/^\s*END_PROGRAM\b/i, true)
  return [end + 2, Math.max(stop < 0 ? lines.length : stop, end + 2)]
}
