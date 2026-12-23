import IconStart from '~icons/fluent/flag-16-regular'
import IconSolution from '~icons/fluent/lightbulb-16-regular'
import type { ChoiceOption } from '../../ui/UiChoiceMenu.vue'

// The icon of each version, wherever one is shown: a flag where students start, a light for the answer.
export const versionIcons = { start: IconStart, solution: IconSolution }

// The two versions of an exercise's programs, as the program editor and a PLC's card offer them.
export const versionOptions: ChoiceOption[] = [
  { value: 'start', label: 'Start', description: 'What students get', icon: IconStart },
  { value: 'solution', label: 'Solution', description: 'Only you see it: it is never handed out', icon: IconSolution },
]
