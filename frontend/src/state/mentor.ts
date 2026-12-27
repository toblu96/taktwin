import { Events } from '@wailsio/runtime'
import { computed, nextTick, ref, shallowRef, watch } from 'vue'
import type { Part, Place as ProgramPlace } from '../../bindings/github.com/toblu96/taktwin/internal/lookback'
import { ProgramService, Service, SettingsService, type CheckState, type ProgramStatus } from '../../bindings/github.com/toblu96/taktwin/internal/simapp'
import type { Mood } from '../../../branding/mascot/mascot.js'
import { router } from '../router'
import { question } from './ask'
import { checkState, standsAsFailed, startCheck, unwatchCheck, useSheet, watchCheck, wentOn } from './check'
import { leave, moments, play, steps } from './laststeps'
import { panelOpen, panelTab } from './panel'
import { copyText } from '../utils/clipboard'
import { setEditing } from './project-view'
import { connectAsPlanned, openProgram, plcStates, programming, project, refreshPlcs, simulation } from './sim'

// The mentor: Takt and Twin help when a station does not do what it should. Their button is at the
// end of the bottom bar, in the app and in the programming tool, and opens a card above it. Asked,
// they look at the simple reasons first, one after the other: a check is running, the
// outputs are switched by hand, no PLC is connected, the station is paused, the program is stopped,
// it has mistakes,
// something fell or was hit, changes are not loaded, values are forced. Is it none of them,
// everything runs, and the program is where to look. They only say what the simulation knows, for
// any station, and say none of it for a fault a teacher switched on.
//
// A check brings their card by itself: they watch, and when a line fails, they offer to go through
// the last steps again (laststeps.ts). Then they ask which part should have moved, and go back
// from the part that was clicked to its output and the lines that switch it. They say what was
// measured, never what the mistake is, and give a hint only where one is certain.
//
// They also notice when someone does not get any further with an exercise: the app counts the work
// since a new line of its check passed, over all windows, and says when it is time for a word.

// Whether the settings have the mentor, kept in step by every window.
export const mentorOn = ref(false)
export function followMentor() {
  void SettingsService.Mentor().then((on) => (mentorOn.value = on))
  Events.On('mentor:changed', (event) => (mentorOn.value = event.data as boolean))
}
export async function setMentor(on: boolean) {
  mentorOn.value = on
  await SettingsService.SetMentor(on)
}

// Where the card is open: on the page, or in the programming tool, which covers the page or has a
// window of its own.
export type Place = 'page' | 'program'
export const openAt = ref<Place | null>(null)

// The panels at the right that take the card as their foot, by place. Without one it stands over
// the corner.
const feet = ref<Record<Place, number>>({ page: 0, program: 0 })
export const footArrived = (place: Place) => void feet.value[place]++
export const footLeft = (place: Place) => void feet.value[place]--
export const hasFoot = (place: Place) => feet.value[place] > 0

// What they say: a mood, what is so, what it means, and what to do about it.
type Action = { label: string; run: () => Promise<unknown> | unknown }
export type Advice = { mood: Mood; title: string; text: string; action?: Action; also?: Action }

// How the programs of the soft PLCs stand, by PLC, asked while the card is open: the simulation
// itself only knows that a PLC is connected.
type Program = ProgramStatus & { changed: boolean }
const programs = ref<Record<string, Program>>({})
let asking = false
async function askPrograms() {
  if (asking) return
  asking = true
  try {
    const soft = Object.keys(plcStates.value).filter((id) => plcStates.value[id].planned.mode === 'soft')
    const got = await Promise.all(
      soft.map(async (id) => {
        const st = await ProgramService.Status(id)
        return [id, { ...st, changed: st.loaded && (await ProgramService.Changed(id, st.version)) }] as const
      }),
    )
    programs.value = Object.fromEntries(got)
  } catch {
    // The station may be changing; the next round asks again.
  } finally {
    asking = false
  }
}

let timer = 0
watch(openAt, async (now, was) => {
  if (now && !was) {
    void watchCheck()
    await refreshPlcs()
    await askPrograms()
    timer = window.setInterval(askPrograms, 700)
  } else if (!now && was) {
    unwatchCheck()
    window.clearInterval(timer)
  }
})

// Switched off, in the settings or by the exercise, it goes at once.
watch([mentorOn, () => project.value?.noMentor], ([on, off]) => {
  if (!on || off) {
    openAt.value = null
    talk.value = null
    nudge.value = null
    unread.value = false
  }
})

// On another page the card folds into its button, as what it says may not be about that page.
router.afterEach((to, from) => {
  if (to.name !== from.name && openAt.value === 'page') openAt.value = null
})

// Opens the program of a PLC, over the simulation, where it can be seen running, at a line of it.
async function toProgram(id: string, at: { file: string; line: number } | null = null) {
  await router.push({ name: 'simulate' })
  openProgram(id, programs.value[id]?.version ?? '', 'edit', 'simulation', at)
}
// Has the programming tool look a program over as it opens: the review, for a program that works, or
// whenever someone asks.
export const reviewAsked = ref(false)
async function lookOver(id: string) {
  reviewAsked.value = true
  await toProgram(id)
}
export const openPlace = (at: ProgramPlace) => toProgram(at.plc === simulation.scene.value?.plcs?.[0]?.module ? '' : at.plc, at)
async function toPlc(module: string | null) {
  await router.push({ name: 'simulate' })
  simulation.selection.value = module
}

const sheet = useSheet(() => project.value?.exercise)

// Where the talk about a check is: at its result, at the last steps, at the question which part
// should have moved, at a part that was clicked, or at a hint. Null while there is none: a failed
// check is over once the station goes on.
const talk = ref<'result' | 'steps' | 'question' | 'part' | 'hint' | null>(null)
const part = shallowRef<Part | null>(null)

// Whether they have something to say that nobody has seen yet, which their button shows.
export const unread = ref(false)
watch(openAt, (now) => {
  if (now) unread.value = false
})

// The card opens as a check starts, if it runs on a page of the station rather than in an exercise
// being written, and has the result at once. Folded meanwhile, it stays folded, and its button
// says that there is a result.
let folded = false
const mayCome = () => mentorOn.value && !!project.value && !project.value.noMentor
export function followChecks() {
  void watchCheck()
  watch(checkState, (st, was) => {
    if (!st || !mayCome() || router.currentRoute.value.meta.edit) return
    if (st.running && !was?.running) {
      talk.value = null
      nudge.value = null
      folded = false
      if (!question.value) openAt.value = 'page'
    } else if (!st.running && was?.running) checked(st)
  })
  watch(openAt, (now, was) => {
    if (was === 'page' && !now && checkState.value?.running) folded = true
  })
}
function checked(st: CheckState) {
  if (st.stopped || st.error || !st.lines?.length) {
    talk.value = null
    if (openAt.value === 'page') openAt.value = null
    return
  }
  talk.value = 'result'
  if (folded || question.value) unread.value = !st.lines.at(-1)!.ok
  else openAt.value = 'page'
  foldsAfterWork()
}

// A result that nobody turns to makes room after ten seconds of other work, and stays in the
// button; so does a word to someone who is stuck. What is done in the card itself is no other work.
let folds = 0
function foldsAfterWork() {
  window.clearTimeout(folds)
  const begins = (e: Event) => {
    if (e.target instanceof Element && e.target.closest('[data-mentor]')) return
    window.removeEventListener('pointerdown', begins, true)
    window.removeEventListener('keydown', begins, true)
    folds = window.setTimeout(() => {
      if (!openAt.value || (!nudge.value && (talk.value !== 'result' || openAt.value !== 'page'))) return
      openAt.value = null
      void nextTick(() => (unread.value = !!nudge.value || (!!checkState.value?.lines?.length && !checkState.value.lines.at(-1)!.ok)))
    }, 10000)
  }
  window.addEventListener('pointerdown', begins, true)
  window.addEventListener('keydown', begins, true)
}

// A failed check is talked about while the station stands where its line failed, and one that
// passed until the card is folded.
watch(wentOn, (on) => {
  if (!on) return
  talk.value = null
  unread.value = false
})
watch(openAt, (now) => {
  if (!now && talk.value === 'result' && checkState.value?.lines?.at(-1)?.ok) talk.value = null
})

// What they say to someone who does not get any further: to take one thing at a time, at the line
// the last check failed at, or to ask someone. It stays until the next check.
export const nudge = ref<{ stage: 'one' | 'ask'; line: string } | null>(null)
watch(
  () => project.value?.name,
  () => (nudge.value = null),
)

// Tells the app of the work done in this window, every ten seconds at most, and says what it has to
// say in the window where the work is: never while someone types, a question is open, a check runs
// or they are talked with already. Writing an exercise or a station is no such work.
export function followWork(ownWindow = false) {
  void watchCheck()
  let told = 0
  let typed = 0
  let waits = 0
  const mayNot = () => !mayCome() || !project.value?.exercise || !!router.currentRoute.value.meta.edit
  const speak = async (due: { stage: string; line: string }) => {
    if (mayNot()) return window.clearInterval(waits)
    if (Date.now() - typed < 20000 || question.value || checkState.value?.running || (openAt.value && talk.value)) return
    window.clearInterval(waits)
    // Another window may have said it by now.
    if (!(await Service.Nudge(due.stage))) return
    nudge.value = { stage: due.stage as 'one' | 'ask', line: due.line }
    talk.value = null
    openAt.value = ownWindow || programming.value !== null ? 'program' : 'page'
    foldsAfterWork()
  }
  const works = async (e: Event) => {
    if (e instanceof PointerEvent && e.type === 'pointermove' && !e.buttons) return
    const now = Date.now()
    if (e.type === 'keydown') typed = now
    if (now - told < 10000 || mayNot()) return
    told = now
    const due = await Service.Worked().catch(() => null)
    window.clearInterval(waits)
    if (due?.stage) waits = window.setInterval(() => void speak(due), 1000)
  }
  for (const kind of ['pointerdown', 'pointermove', 'wheel', 'keydown']) window.addEventListener(kind, (e) => void works(e), { capture: true, passive: true })
}

// Time to ask someone: with a text to send, which says what was measured.
const copied = ref(false)
const toAsk = (line: string): Advice => ({
  mood: 'calling',
  title: 'Time to ask someone',
  text: line ? `Show your teacher the line “${line}”, or send them the question.` : 'Show your teacher how far you are, or send them the question.',
  action: {
    label: copied.value ? 'Copied' : 'Copy the question',
    run: async () => {
      await copyText(await Service.Question())
      copied.value = true
      window.setTimeout(() => (copied.value = false), 1500)
    },
  },
})
function oneThing(line: string, tool?: Tool): Advice {
  const check = async () => {
    await startCheck(project.value!.exercise!)
    // A window of its own stays: the check shows in the app's.
    if (tool && !tool.leave) return
    await tool?.leave?.()
    if (!['simulate', 'exercise'].includes(String(router.currentRoute.value.name))) await toStation()
  }
  if (!line)
    return {
      mood: 'thinking',
      title: 'How far are you?',
      text: 'A check shows which line is next, even if the program is not finished.',
      action: { label: 'Check it', run: check },
    }
  const again = async () => {
    await tool?.leave?.()
    await showSteps()
  }
  const stands = standsAsFailed.value && moments.value.length && (!tool || tool.leave)
  return {
    mood: 'showing',
    title: 'One thing at a time',
    text: `Only this line now: “${line}”. The rest can wait.`,
    action: stands ? { label: 'Show the last steps', run: again } : { label: 'Check again', run: check },
  }
}

async function showSteps() {
  await toStation()
  nudge.value = null
  openAt.value = 'page'
  panelOpen.value = true
  panelTab.value = 'steps'
  talk.value = 'steps'
  play()
}
async function toStation() {
  if (router.currentRoute.value.name === 'simulate') return
  await router.push({ name: 'simulate' })
  openAt.value = 'page'
}
async function ask() {
  await toStation()
  leave()
  simulation.selection.value = null
  talk.value = 'question'
}

// While they ask which part should have moved, the one that is clicked is gone back from.
watch(simulation.selection, async (id) => {
  if (!id || (talk.value !== 'question' && talk.value !== 'part')) return
  const got = await Service.LastPart(id).catch(() => null)
  if (!got || simulation.selection.value !== id) return
  part.value = got
  talk.value = 'part'
})

// What they say about a check that ran to its end.
function result(): Advice | null {
  const st = checkState.value
  const last = st?.lines?.at(-1)
  if (!talk.value || !st || !last || st.running || st.exercise !== project.value?.exercise) return null
  const n = st.lines!.length
  if (last.ok) {
    const own = Object.keys(programs.value)
    return {
      mood: st.failedBefore ? 'party' : 'happy',
      title: `${n === 1 ? 'It passes' : `All ${n} lines`}${st.failedBefore ? ', at last' : ''}!`,
      text: own.length ? 'It works. Want to make the program good, too?' : 'It works.',
      action: own.length ? { label: 'Look it over', run: () => lookOver(own[0]) } : undefined,
    }
  }

  const list = moments.value
  const show = list.length ? { label: 'Show the last steps', run: showSteps } : undefined
  const moved = (last.instances ?? []).map((id) => simulation.scene.value?.instances?.find((m) => m.id === id)).filter((m) => !!m)
  switch (talk.value) {
    case 'steps': {
      const m = list.findLast((m) => m.open)
      const one = !steps.value?.signals && m && !list.some((m) => m.chain || m.plc)
      const where = one ? (m.to - m.from >= 2 ? `It hangs in step ${m.number}. ` : `It was in step ${m.number}. `) : ''
      return {
        mood: 'looking',
        title: 'The last steps again',
        text: `${where}Click a ${steps.value?.signals ? 'moment' : 'step'} to see it in the station.`,
        action: { label: 'And now?', run: ask },
      }
    }
    case 'question':
      return { mood: 'thinking', title: 'Which part should have moved?', text: 'Click it in the 3D view.', action: { label: 'Give me a hint', run: () => (talk.value = 'hint') } }
    case 'part': {
      const p = part.value!
      return {
        mood: p.at ? 'showing' : 'thinking',
        title: p.title,
        text: p.text,
        action: p.at ? { label: 'Show it in the program', run: () => openPlace(p.at!) } : { label: 'Give me a hint', run: () => (talk.value = 'hint') },
      }
    }
    case 'hint': {
      const h = steps.value?.hint
      if (h) return { mood: 'idea', title: 'A hint', text: h.text, action: { label: 'Show it in the program', run: () => openPlace(h.at) } }
      const it = moved.find((m) => m.connectors?.some((c) => c.pins?.some((p) => p.output && !p.source)))
      return {
        mood: 'idea',
        title: 'A hint',
        text: it ? `Which output switches “${it.name}”? Look for it in “Inputs and outputs”.` : 'Look at what the last step still waited for. Which part brings that about?',
        action: { label: 'Got it', run: () => (openAt.value = null) },
      }
    }
  }

  const now = simulation.live.value
  const soft = Object.keys(programs.value)
  if (st.unchanged)
    return {
      mood: 'confused',
      title: 'The same as last time',
      text: 'Nothing in your program has changed since then.',
      action: soft.length ? { label: 'Open the program', run: () => toProgram(soft[0]) } : show,
    }
  if (st.fails === 3) return toAsk(last.line)
  const text = now?.fellOff
    ? 'A workpiece fell off on the way.'
    : now?.hits?.length
      ? `On the way, something was hit: ${now.hits.at(-1)}.`
      : moved[0]
        ? `At “${moved[0].name}”, the program and the machine do different things.`
        : 'The program and the machine do different things.'
  return { mood: 'apart', title: 'Not in step yet', text, action: show }
}

// What the programming tool knows that the simulation does not: whether it shows changes that are not
// saved yet, how many mistakes are in the programs, how it saves, loads and runs the one in front,
// how it goes to the first mistake, and how it makes room for the station,
// which it covers unless it has a window of its own. lookOver starts a review of the program, and
// review is what they say while one is open.
export type Tool = {
  leave?: () => unknown
  unsaved: () => boolean
  mistakes: () => number
  run: () => unknown
  show: () => unknown
  lookOver: () => unknown
  review: () => Advice | null
}

// Loads and runs a program; one with mistakes opens, as they are marked there.
const runs = (id: string, tool?: Tool) => async () => {
  if (tool) return tool.run()
  const result = await ProgramService.Run(id, programs.value[id]?.version ?? '')
  if (!result.ok) await toProgram(id)
}

// Mistakes that keep the program from being built.
function mistaken(tool: Tool): Advice | null {
  const n = tool.mistakes()
  if (!n) return null
  return {
    mood: 'showing',
    title: n === 1 ? 'There is a mistake' : `There are ${n} mistakes`,
    text: `The program can’t run until ${n === 1 ? 'it is' : 'they are'} put right.`,
    action: { label: 'Show me where', run: tool.show },
  }
}

// A program that does not run: stopped by a mistake, or not started.
function halt(soft: { id: string; program?: Program }[], tool?: Tool): Advice | null {
  const failed = soft.find((p) => p.program!.state === 'failed')
  if (failed) {
    const e = failed.program!.error
    return {
      mood: 'asleep',
      title: 'Stopped by a mistake',
      text: e ? `${e.pos.file}, line ${e.pos.line}: ${e.msg}.` : 'It could not go on.',
      action: tool ? undefined : { label: 'Open the program', run: () => toProgram(failed.id, e ? { file: e.pos.file, line: e.pos.line } : null) },
    }
  }
  const stopped = soft.find((p) => p.program!.state !== 'running')
  if (!stopped) return null
  return { mood: 'asleep', title: 'The program is stopped', text: 'Without it, nothing controls the station.', action: { label: 'Run it', run: runs(stopped.id, tool) } }
}

// What they say at a place, or null until the station is known.
export function useAdvice(place: Place, tool?: Tool) {
  const { scene, live } = simulation

  return computed<Advice | null>(() => {
    const s = live.value
    if (!s || !scene.value) return null
    // Writing an exercise leaves the station running.
    if (place === 'page' && router.currentRoute.value.meta.edit && router.currentRoute.value.name !== 'write')
      return {
        mood: 'asleep',
        title: 'You are editing',
        text: 'Switch Edit off, and the station runs as you left it.',
        action: { label: 'Switch Edit off', run: () => setEditing(false) },
      }

    const check = checkState.value
    if (check?.running) {
      const done = sheet.lines.value.filter((l) => l.state === 'passed').length
      return { mood: 'watching', title: 'We’re watching, too', text: `${done} of ${sheet.lines.value.length} lines so far.` }
    }

    if (nudge.value?.stage === 'ask') return toAsk(nudge.value.line)

    const look = tool?.review()
    if (look) return mistaken(tool!) ?? look

    if (s.ioTest)
      return {
        mood: 'confused',
        title: 'The I/O test is on',
        text: 'The outputs are switched by hand, so the program moves nothing.',
        action: { label: 'End the I/O test', run: () => Service.SetIOTest(false) },
      }

    const list = scene.value.plcs?.length ? scene.value.plcs : scene.value.plc ? [scene.value.plc] : []
    if (!list.length) return { mood: 'idle', title: 'This station has no PLC', text: 'There is no program that could move it.' }
    const plcs = list.map((p, i) => {
      const id = i > 0 ? (p.module ?? '') : ''
      const view = s.plcs?.[i]
      return {
        id,
        module: p.module ?? null,
        // Its name, where there are several to tell apart.
        name: list.length > 1 ? (scene.value?.instances?.find((m) => m.id === p.module)?.name ?? 'A PLC') : 'The PLC',
        planned: plcStates.value[id]?.planned.mode ?? 'none',
        link: view?.link ?? null,
        runs: !!view?.link || (!!view?.plc && view.plc !== 'No PLC'),
        step: view?.step ?? null,
        program: programs.value[id] as Program | undefined,
      }
    })

    const off = plcs.filter((p) => !p.runs)
    const why = off.length === plcs.length ? 'That’s why nothing moves.' : 'That’s why its part of the station does nothing.'
    const noSetup = off.find((p) => p.planned === 'none')
    if (noSetup)
      return {
        mood: 'plugging',
        title: plcs.length > 1 ? `${noSetup.name} is not set up` : 'No PLC is set up',
        text: `${why} Choose how it connects first.`,
        action: tool ? undefined : { label: 'Set up…', run: () => toPlc(noSetup.module) },
      }
    if (off.length)
      return {
        mood: 'plugging',
        title: off.length === plcs.length ? 'No PLC is connected' : `${off[0].name} is not connected`,
        text: why,
        action: {
          label: 'Connect',
          run: async () => {
            for (const p of off) await connectAsPlanned(p.id)
          },
        },
      }
    const lost = plcs.find((p) => p.link && p.link.state !== 'connected')
    if (lost)
      return lost.link!.state === 'connecting'
        ? { mood: 'plugging', title: `${lost.name} is connecting`, text: 'That can take a moment.' }
        : {
            mood: 'plugging',
            title: `${lost.name} does not answer`,
            text: 'Is the controller running, and is its address right?',
            action: tool ? undefined : { label: 'Show the connection', run: () => toPlc(lost.module) },
          }

    // A program that did not run is why the line failed, not what it did.
    const soft = plcs.filter((p) => p.program)
    const halted = halt(soft, tool)
    const about = place === 'page' ? result() : null
    if (about) return (talk.value === 'result' && check?.lines?.at(-1)?.ok === false && halted) || about

    // A check starts the station afresh, so to someone who is stuck it does not matter that it stands.
    if (s.paused && !nudge.value)
      return {
        mood: 'asleep',
        title: 'The station is paused',
        text: standsAsFailed.value ? 'It stopped where the line failed.' : 'Nothing moves until it goes on.',
        action: { label: 'Resume', run: () => Service.SetPaused(false) },
      }

    const wrong = tool && mistaken(tool)
    if (wrong) return wrong
    if (halted) return halted

    if ((s.fellOff || s.hits?.length) && !nudge.value)
      return {
        mood: 'startled',
        title: s.fellOff ? (s.fellOff === 1 ? 'A workpiece fell off' : `${s.fellOff} workpieces fell off`) : 'Something was hit',
        text: s.fellOff ? 'The program may wait for one that is gone. Start again from the beginning.' : `${s.hits!.at(-1)}. Start again from the beginning.`,
        action: { label: 'Restart the station', run: () => Service.Reset() },
      }

    const changed = soft.find((p) => p.program!.changed)
    if (changed || tool?.unsaved())
      return {
        mood: 'confused',
        title: 'Not running yet',
        text: 'The PLC still has the program from before your changes.',
        action: { label: 'Run them', run: runs(changed?.id ?? soft[0]?.id ?? '', tool) },
      }
    const forced = soft.find((p) => p.program!.forced?.length)
    if (forced) {
      const n = forced.program!.forced!.length
      return {
        mood: 'confused',
        title: n === 1 ? 'A value is forced' : `${n} values are forced`,
        text: `The program can’t change ${n === 1 ? 'it' : 'them'}.`,
        action: { label: n === 1 ? 'Release it' : 'Release them', run: () => ProgramService.Release(forced.id, '') },
      }
    }

    if (nudge.value) return oneThing(nudge.value.line, tool)

    const at = plcs.find((p) => p.step)?.step
    const where = at ? `The program is in step ${at.number}.` : 'The PLC is connected and its program runs.'
    return {
      mood: 'running',
      title: 'Everything runs',
      text: `${where} What is missing is in the program.`,
      action: soft.length ? { label: 'Look it over', run: () => (tool ? tool.lookOver() : lookOver(soft[0].id)) } : undefined,
      also: soft.length && !tool ? { label: 'Open the program', run: () => toProgram(soft[0].id) } : undefined,
    }
  })
}
