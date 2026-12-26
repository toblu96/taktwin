import { Events } from '@wailsio/runtime'
import { computed, ref, watch } from 'vue'
import { ProgramService, Service, SettingsService, type ProgramStatus } from '../../bindings/github.com/toblu96/taktwin/internal/simapp'
import type { Mood } from '../../../branding/mascot/mascot.js'
import { router } from '../router'
import { checkState, unwatchCheck, useSheet, watchCheck } from './check'
import { setEditing } from './project-view'
import { connectAsPlanned, openProgram, plcStates, project, refreshPlcs, simulation } from './sim'

// The mentor: Takt and Twin help when a station does not do what it should. Their button is at the
// end of the bottom bar, in the app and in the programming tool, and opens a card above it. Asked,
// they look at the simple reasons first, one after the other: a check is running, the
// outputs are switched by hand, no PLC is connected, the station is paused, the program is stopped,
// it has mistakes,
// something fell or was hit, changes are not loaded, values are forced. Is it none of them,
// everything runs, and the program is where to look. They only say what the simulation knows, for
// any station, and say none of it for a fault a teacher switched on.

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
export type Advice = { mood: Mood; title: string; text: string; action?: { label: string; run: () => Promise<unknown> | unknown } }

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
  if (!on || off) openAt.value = null
})

// On another page the card folds into its button, as what it says may not be about that page.
router.afterEach((to, from) => {
  if (to.name !== from.name && openAt.value === 'page') openAt.value = null
})

// Opens the program of a PLC, over the simulation, where it can be seen running.
async function toProgram(id: string) {
  await router.push({ name: 'simulate' })
  openProgram(id, programs.value[id]?.version ?? '')
}
async function toPlc(module: string | null) {
  await router.push({ name: 'simulate' })
  simulation.selection.value = module
}

const sheet = useSheet(() => project.value?.exercise)

// What the programming tool knows that the simulation does not: whether it shows changes that are not
// saved yet, how many mistakes are in the programs, how it saves, loads and runs the one in front,
// and how it goes to the first mistake.
export type Tool = { unsaved: () => boolean; mistakes: () => number; run: () => unknown; show: () => unknown }

// What they say at a place, or null until the station is known.
export function useAdvice(place: Place, tool?: Tool) {
  const { scene, snapshot } = simulation

  // Loads and runs a program; one with mistakes opens, as they are marked there.
  const runs = (id: string) => async () => {
    if (tool) return tool.run()
    const result = await ProgramService.Run(id, programs.value[id]?.version ?? '')
    if (!result.ok) await toProgram(id)
  }

  return computed<Advice | null>(() => {
    const s = snapshot.value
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

    if (s.paused)
      return {
        mood: 'asleep',
        title: 'The station is paused',
        text: check?.paused ? 'It stopped where the line failed.' : 'Nothing moves until it goes on.',
        action: { label: 'Resume', run: () => Service.SetPaused(false) },
      }

    const soft = plcs.filter((p) => p.program)
    const mistakes = tool?.mistakes() ?? 0
    if (mistakes)
      return {
        mood: 'showing',
        title: mistakes === 1 ? 'There is a mistake' : `There are ${mistakes} mistakes`,
        text: `The program can’t run until ${mistakes === 1 ? 'it is' : 'they are'} put right.`,
        action: { label: 'Show me where', run: tool!.show },
      }
    const failed = soft.find((p) => p.program!.state === 'failed')
    if (failed) {
      const e = failed.program!.error
      return {
        mood: 'asleep',
        title: 'Stopped by a mistake',
        text: e ? `${e.pos.file}, line ${e.pos.line}: ${e.msg}.` : 'It could not go on.',
        action: tool ? undefined : { label: 'Open the program', run: () => toProgram(failed.id) },
      }
    }
    const stopped = soft.find((p) => p.program!.state !== 'running')
    if (stopped) return { mood: 'asleep', title: 'The program is stopped', text: 'Without it, nothing controls the station.', action: { label: 'Run it', run: runs(stopped.id) } }

    if (s.fellOff || s.hits?.length)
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
        action: { label: 'Run them', run: runs(changed?.id ?? soft[0]?.id ?? '') },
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

    const at = plcs.find((p) => p.step)?.step
    const where = at ? `The program is in step ${at.number}.` : 'The PLC is connected and its program runs.'
    return {
      mood: 'running',
      title: 'Everything runs',
      text: `${where} What is missing is in the program.`,
      action: soft.length && !tool ? { label: 'Open the program', run: () => toProgram(soft[0].id) } : undefined,
    }
  })
}
