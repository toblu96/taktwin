import { Events } from '@wailsio/runtime'
import { computed, ref, shallowRef, watch } from 'vue'
import { LessonService, type LessonInfo, type LessonState } from '../../bindings/github.com/toblu96/taktwin/internal/simapp'
import type { Mood } from '../../../branding/mascot/mascot.js'
import { moduleOf, whereIs } from '../components/lesson/places'
import { ask } from './ask'
import { closeProject, newProject, project, simulation } from './sim'

// The lesson of the open project: its steps, how far it is, and what Takt and Twin say about the
// one it is at. A step ticks itself off, and the student goes on when they are ready. What is
// missing is said only after Run or when asked, never while someone writes. The program stands
// below the machine (LessonProgram), what to do beside it (LessonPanel), and what they say at the
// foot of that (LessonFoot).

export const inLesson = computed(() => !!project.value?.lessonSteps)
export const lesson = shallowRef<LessonState | null>(null)
export const step = computed(() => lesson.value?.steps?.[lesson.value.at] ?? null)
export const stepDone = computed(() => !!lesson.value && lesson.value.done > lesson.value.at)
export const atEnd = computed(() => !!lesson.value && stepDone.value && lesson.value.at === (lesson.value.steps?.length ?? 0) - 1)

// The tab in front beside the station, and the block whose help stands there in its place.
export const lessonSide = ref<'lesson' | 'io'>('lesson')
export const blockHelp = ref<string | null>(null)

// What the program below the machine does for the lesson, once it is there.
export type LessonTool = {
  text: () => string
  // Whether the program runs as it stands.
  current: () => boolean
  read: () => Promise<unknown>
  area: (place: string) => DOMRect | null
}
const tool = shallowRef<LessonTool | null>(null)
export const useLessonTool = (t: LessonTool | null) => (tool.value = t)

// What was said last about the step: what is missing, the question before the solution, or its
// lines. Null while there is nothing but the step itself.
type Said = { about: 'missing' | 'right' | 'shortcut'; text?: string } | { about: 'solution'; lines: string[] }
const said = shallowRef<Said | null>(null)
const tries = ref(0)
const judging = ref(false)

// The answer chosen to the step's question, from 1.
export const answer = ref(0)

// Whether the place of the step is framed.
export const showing = ref(false)
export const placeArea = () => {
  const place = step.value?.show
  if (!place) return null
  const id = moduleOf(place)
  if (id) return simulation.areaOf.value?.(id) ?? null
  return tool.value?.area(place) ?? document.querySelector(`[data-place="${place}"]`)?.getBoundingClientRect() ?? null
}
watch(showing, (on) => {
  if (on && step.value?.show) document.querySelector(`[data-place="${step.value.show}"]`)?.scrollIntoView({ block: 'nearest' })
})

// take puts what the app says of the lesson in place. At another step, everything said is over.
function take(now: LessonState) {
  const moved = now.at !== lesson.value?.at
  lesson.value = now
  if (now.done > now.at) {
    showing.value = false
    said.value = null
  }
  if (!moved) return
  said.value = null
  tries.value = 0
  answer.value = 0
  showing.value = false
  blockHelp.value = null
}

async function load() {
  if (!inLesson.value) return
  take(await LessonService.State())
  await already()
}

// Someone who wrote more than a step asked for has the next ones ticked as they come to them. If
// not, nothing is said.
async function already() {
  const current = !!tool.value?.current()
  if (!step.value || step.value.sees || stepDone.value || !tool.value || (!step.value.writes && !current)) return
  if ((await LessonService.Judge(tool.value.text(), current, false)).ok) take(await LessonService.State())
}

export function followLesson() {
  // Another project, or another station in place of this one, which has to be watched anew.
  watch(
    () => (inLesson.value ? [project.value?.path, simulation.scene.value] : null),
    (now, was) => {
      if (now && now[0] === was?.[0] && now[1] === was?.[1]) return
      if (!now || now[0] !== was?.[0]) {
        lesson.value = null
        lessonSide.value = 'lesson'
      }
      if (now?.[1]) void load().catch(() => undefined)
    },
    { immediate: true },
  )
  Events.On('lesson:seen', () => inLesson.value && void LessonService.State().then(take))
}

// The program changed: a step that waits for something written is done as soon as it stands there.
export async function typed(text: string) {
  if (said.value?.about === 'missing' || said.value?.about === 'right') said.value = null
  if (!step.value?.writes || stepDone.value) return
  if ((await LessonService.Judge(text, false, false)).ok) take(await LessonService.State())
}

// The program was run, or could not be: whether the step is done, or else what is missing.
export const ran = () => judge(true)
export const whatsMissing = () => judge(false)
async function judge(run: boolean) {
  if (!step.value || stepDone.value || judging.value) return
  const at = lesson.value?.at
  showing.value = false
  if (step.value.sees) {
    if (!run) said.value = { about: 'missing', text: waiting() }
    return
  }
  judging.value = true
  try {
    const v = await LessonService.Judge(tool.value?.text() ?? '', run, !run)
    if (lesson.value?.at !== at) return
    if (v.ok && run) return take(await LessonService.State())
    if (v.ok) {
      said.value = { about: 'right' }
      return
    }
    tries.value++
    said.value = { about: 'missing', text: v.say }
  } finally {
    judging.value = false
  }
}

// What keeps the station from doing what the step waits for, or else what that is.
function waiting() {
  if (simulation.live.value?.paused) return 'The simulation is paused. Go on with it at the top.'
  if (step.value?.drives && !tool.value?.current()) return 'The program does not run as it stands. Press Run above it.'
  return 'It has not happened on the station yet. “Show me where” helps to find it.'
}

export async function goTo(at: number) {
  take(await LessonService.GoTo(at))
  lessonSide.value = 'lesson'
  simulation.selection.value = null
  await already()
}

export async function startAgain() {
  const sure = await ask({
    title: 'Start this step again?',
    text: 'Your program becomes the one this step begins with. What you have written is lost.',
    action: 'Start again',
    danger: true,
  })
  if (!sure) return
  await LessonService.StartStep()
  await tool.value?.read()
  said.value = null
}

// The solution is asked for twice before the step is done. Afterwards it is there to compare.
export async function solution() {
  showing.value = false
  if (stepDone.value) await lines()
  else said.value = { about: 'shortcut' }
}
async function lines() {
  said.value = { about: 'solution', lines: (await LessonService.Solution()) ?? [] }
}

// The lesson after this one, for its end.
const next = shallowRef<LessonInfo | null>(null)
watch(atEnd, async (end) => {
  if (!end) return
  const all = (await LessonService.Lessons()) ?? []
  next.value = all[all.findIndex((l) => l.id === project.value?.exercise) + 1] ?? null
})
async function toNext(id: string) {
  await closeProject()
  await newProject({ station: '', exercise: id })
}

// What Takt and Twin say at the foot of the lesson: the last word, or what they wait for.
export type Word = { mood: Mood; title: string; text: string; lines?: string[]; actions?: { label: string; main?: boolean; run: () => unknown }[] }
export const word = computed<Word | null>(() => {
  const s = step.value
  if (!s || !lesson.value) return null
  const at = lesson.value.at
  if (judging.value) return { mood: 'watching', title: 'One moment', text: 'We’re trying your program.' }
  const last = said.value
  if (last?.about === 'solution')
    return {
      mood: 'showing',
      title: stepDone.value ? 'This is how we did it' : 'These lines are new or different',
      text: stepDone.value ? 'Yours can look different and be just as right.' : 'Type them yourself. That is how they stick.',
      lines: last.lines,
      actions: [{ label: 'Close', run: () => (said.value = null) }],
    }
  if (stepDone.value) {
    if (!atEnd.value) return { mood: 'happy', title: 'Done', text: s.done, actions: [{ label: 'Go on', main: true, run: () => goTo(at + 1) }] }
    const then = next.value
    return {
      mood: 'happy',
      title: 'That was the whole lesson',
      text: s.done,
      actions: [...(then ? [{ label: `Next: ${then.name}`, main: true, run: () => toNext(then.id) }] : []), { label: 'Back to the projects', run: closeProject }],
    }
  }
  if (last?.about === 'shortcut')
    return {
      mood: 'tempted',
      title: 'Really take the shortcut?',
      text: '“What’s missing?” may be all you need.',
      actions: [
        { label: 'I’ll try again', run: () => (said.value = null) },
        { label: 'Show the solution', run: lines },
      ],
    }
  if (last?.about === 'right') return { mood: 'showing', title: 'Nothing is missing', text: 'Press Run above the program.' }
  if (last?.about === 'missing')
    return {
      mood: 'confused',
      title: 'Not yet',
      text: last.text ?? '',
      actions: tries.value > 1 ? [{ label: 'It works for me, go on', run: async () => (take(await LessonService.Skip()), atEnd.value || (await goTo(at + 1))) }] : [],
    }
  if (showing.value) return { mood: 'showing', title: 'Here', text: whereIs(s.show ?? '') }
  if (s.ask && !answer.value) return { mood: 'thinking', title: 'What do you think?', text: 'Choose an answer first. We don’t mark it.' }
  if (s.sees) return { mood: 'idle', title: 'Your turn', text: 'We notice when you do it.' }
  if (s.writes) return { mood: 'idle', title: 'Your turn', text: 'We notice when it stands there.' }
  return { mood: 'idle', title: 'Your turn', text: 'We look at it when you press Run.' }
})
