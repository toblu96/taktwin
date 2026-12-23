<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { ProgramService, Service } from '../../../bindings/github.com/toblu96/taktwin/internal/simapp'
import { ask } from '../../state/ask'
import { expert } from '../../state/expert'
import { changedSince, connectAsPlanned, disconnectPlc, openProgram, plcStates, project, refreshPlcs, refreshProject, simulation } from '../../state/sim'
import UiPanelHeader from '../../ui/UiPanelHeader.vue'
import UiChoiceMenu from '../../ui/UiChoiceMenu.vue'
import UiButton from '../../ui/UiButton.vue'
import UiMessage from '../../ui/UiMessage.vue'
import { versionOptions } from '../editor/versions'
import StationDock from '../station/StationDock.vue'
import IconCode from '~icons/fluent/code-16-regular'
import IconConnect from '~icons/fluent/plug-connected-16-regular'
import IconDisconnect from '~icons/fluent/plug-disconnected-16-regular'
import IconReconnect from '~icons/fluent/arrow-sync-16-regular'
import IconSetUp from '~icons/fluent/settings-16-regular'

// The side bar of the simulation as it runs: what the project is about, the station's PLCs, each
// with how it is connected, what it runs and its program, and the station's own controls, such as
// putting workpieces in. The I/O test, of all PLCs at once, is in the top bar. Clicking a PLC
// shows it on the right, where how it connects is chosen. Its card is the one place that connects
// it: Connect as the project means it to be, Reconnect after its connection changed, Disconnect,
// or Set up… while it has no mode yet, which shows its panel; and it opens the soft PLC's program.
// On an exercise, its author also chooses there which version of the program the soft PLC runs:
// the start, which students get, or the solution.
const { scene, snapshot, selection } = simulation

// The exercise the project is on, or else its station, with what it is about.
const exerciseText = ref('')
watch(
  () => [project.value?.exercise, scene.value?.id],
  async () => {
    const id = project.value?.exercise
    exerciseText.value = id ? (((await Service.Exercises()) ?? []).find((e) => e.id === id)?.description ?? '') : ''
  },
  { immediate: true },
)
const title = computed(() => project.value?.exerciseName || scene.value?.name || '')
const about = computed(() => exerciseText.value || scene.value?.description || '')

// The engine calls a PLC with nothing to run "No PLC".
const idle = 'No PLC'
const STATES: Record<string, string> = { connected: 'connected', connecting: 'connecting…', failed: 'not connected' }
const LAMPS: Record<string, string> = { connected: 'bg-ok', connecting: 'bg-accent', failed: 'bg-danger' }

const plcs = computed(() => {
  const list = scene.value?.plcs?.length ? scene.value.plcs : scene.value?.plc ? [scene.value.plc] : []
  return list.map((p, i) => {
    const view = snapshot.value?.plcs?.[i] ?? null
    const link = view?.link ?? null
    const runs = view?.plc && view.plc !== idle ? view.plc : ''
    const id = i > 0 ? (p.module ?? '') : ''
    const planned = plcStates.value[id]?.planned
    // What the PLC is, then how it is: one line, whatever it does.
    const what = planned?.mode === 'soft' ? 'Soft PLC' : planned?.mode === 'external' ? planned.external?.connection?.name || 'External PLC' : runs
    const state = snapshot.value?.ioTest ? 'I/O test, outputs by hand' : link ? (STATES[link.state] ?? link.state) : runs ? 'running' : what ? 'not connected' : 'Not set up'
    return {
      id,
      module: p.module ?? null,
      name: scene.value?.instances?.find((m) => m.id === p.module)?.name ?? 'PLC',
      line: what ? `${what} · ${state}` : state,
      lamp: link ? (LAMPS[link.state] ?? 'bg-faint') : runs ? 'bg-ok' : 'bg-faint',
      step: view?.step ?? null,
      planned: planned?.mode ?? 'none',
      version: plcStates.value[id]?.version ?? '',
      action: action(id, !!(link || runs)),
    }
  })
})

// The card's one button, by what the PLC does and what the project means it to do.
type Action = 'connect' | 'reconnect' | 'disconnect' | 'setup'
function action(id: string, running: boolean): Action {
  const state = plcStates.value[id]
  if (running) return changedSince(state) ? 'reconnect' : 'disconnect'
  return (state?.planned.mode ?? 'none') === 'none' ? 'setup' : 'connect'
}
const ACTIONS = {
  connect: { label: 'Connect', icon: IconConnect, primary: true, title: 'Connect as chosen in its panel, and restart the station' },
  reconnect: { label: 'Reconnect', icon: IconReconnect, primary: true, title: 'Its connection changed: connect again with it, and restart the station' },
  disconnect: { label: 'Disconnect', icon: IconDisconnect, primary: false, title: 'Let go of the PLC, keeping how it connects' },
  setup: { label: 'Set up…', icon: IconSetUp, primary: false, title: 'Choose how the PLC connects' },
}

// What the card's button does, with what went wrong under it.
const busy = ref<string | null>(null)
const cardProblem = ref<Record<string, string>>({})
async function act(id: string, module: string | null, what: Action) {
  if (what === 'setup') {
    selection.value = module
    return
  }
  busy.value = id
  cardProblem.value = { ...cardProblem.value, [id]: '' }
  try {
    if (what === 'disconnect') await disconnectPlc(id)
    else await connectAsPlanned(id)
  } catch (e) {
    cardProblem.value = { ...cardProblem.value, [id]: (e as Error).message ?? String(e) }
  } finally {
    busy.value = null
  }
}

// Newer versions of the collections the project carries, installed here, which it takes only
// when asked: its station follows them unless the project changed it.
const updates = computed(() => project.value?.updates ?? [])
const updateText = computed(() => updates.value.map((u) => `${u.name || u.collection} ${u.installed}`).join(', '))
const updating = ref(false)
const updateProblem = ref('')
async function update() {
  const was = updates.value.map((u) => `${u.name || u.collection} ${u.version}`).join(', ')
  const older = updates.value.some((u) => u.raises) ? ' Older versions of Taktwin that open the project now cannot open it after the update.' : ''
  const ok = await ask({
    title: `Update this project to ${updateText.value}?`,
    text: `It has ${was} now. The station follows the new version unless you changed it in this project; what you changed stays.${older}`,
    action: 'Update',
  })
  if (!ok) return
  updating.value = true
  updateProblem.value = ''
  try {
    simulation.scene.value = await Service.UpdateCollections()
    await refreshProject()
  } catch (e) {
    updateProblem.value = (e as Error).message ?? String(e)
  } finally {
    updating.value = false
  }
}

// An exercise's author runs either version of a soft PLC's program on the station.
const versions = computed(() => expert.value && !!project.value?.exercise)

async function runVersion(id: string, version: string) {
  busy.value = id
  cardProblem.value = { ...cardProblem.value, [id]: '' }
  try {
    const r = await ProgramService.Run(id, version)
    if (!r.ok) throw new Error(`The ${version} does not build: open it with Program to see why`)
  } catch (e) {
    cardProblem.value = { ...cardProblem.value, [id]: (e as Error).message ?? String(e) }
  } finally {
    busy.value = null
    await refreshPlcs()
  }
}

const hasControls = computed(() => (scene.value?.docks ?? []).some((d) => d.widgets?.length))
</script>

<template>
  <aside class="flex h-full min-w-0 flex-col" aria-label="Station">
    <UiPanelHeader as="p" :title="project?.exercise ? 'Exercise' : 'Station'" />
    <div class="min-h-0 flex-1 overflow-auto">
      <section class="t-section pt-0">
        <h2 class="m-0 text-title leading-snug font-semibold">{{ title }}</h2>
        <p v-if="about" class="m-0 mt-1.5 line-clamp-4 text-muted" v-tip="about">{{ about }}</p>
        <div v-if="updates.length" class="mt-3 rounded-card border border-line bg-s0 px-2.5 py-2">
          <p class="m-0 text-xs text-muted">A newer version is installed: {{ updateText }}. This project keeps the one it was made with until you update it.</p>
          <UiButton class="mt-2" size="sm" :disabled="updating" @click="update">Update…</UiButton>
          <UiMessage v-if="updateProblem" class="mt-2" shape="line">{{ updateProblem }}</UiMessage>
        </div>
      </section>
      <section v-if="plcs.length" class="t-section">
        <h3 class="t-section-title">{{ plcs.length > 1 ? 'PLCs' : 'PLC' }}</h3>
        <div class="flex flex-col gap-2">
          <!-- The whole card shows the PLC: its button reaches over all of it (after), and the card's other controls lie above that. -->
          <div
            v-for="p in plcs"
            :key="p.id"
            class="relative rounded-card border"
            :class="[p.module && selection === p.module ? 'border-focus' : 'border-line', p.module ? 'hover:bg-hover' : '']"
          >
            <!-- Always three lines, so that connecting, running or a step changes no height. -->
            <div>
              <button
                class="flex w-full min-w-0 cursor-default items-start gap-2.5 rounded-t-card border-0 bg-transparent px-2.5 pt-2 pb-1.5 text-left text-fg after:absolute after:inset-0 after:content-[''] focus-visible:-outline-offset-2"
                :disabled="!p.module"
                v-tip="p.module ? `Show how ${p.name} is connected, and its program` : undefined"
                @click="selection = p.module"
              >
                <span class="mt-2 size-2 shrink-0 rounded-full" :class="p.lamp" />
                <span class="min-w-0 flex-1">
                  <span class="block truncate leading-6 font-medium" :class="{ 'pr-14': versions && p.planned === 'soft' }">{{ p.name }}</span>
                  <span class="block truncate text-xs leading-[18px] text-muted">{{ p.line }}</span>
                  <span v-if="p.step" class="block truncate font-mono text-xs leading-[18px]"
                    ><b class="font-semibold text-accent-ink">S{{ p.step.number }}</b> {{ p.step.label }}</span
                  >
                  <span v-else class="block truncate text-xs leading-[18px] text-muted">No step</span>
                </span>
              </button>
              <span v-if="versions && p.planned === 'soft'" class="absolute top-2 right-2.5 z-10">
                <!-- Beside the name alone, so that the lines below keep the card's width. -->
                <UiChoiceMenu
                  :model-value="p.version || 'start'"
                  :options="versionOptions"
                  :color="p.version === 'solution' ? 'amber' : 'neutral'"
                  icon-only
                  :label="`Which program ${p.name} runs`"
                  @choose="(v: string) => runVersion(p.id, v)"
                />
              </span>
            </div>
            <!-- The buttons share the width, and wrap one under the other where the card is narrow. The first is as
                 wide as its longest label, Disconnect, so that it keeps one width whatever it says. -->
            <div class="flex flex-wrap gap-1.5 border-0 border-t border-solid border-line px-2.5 py-2">
              <UiButton
                class="relative z-10 min-w-25 flex-[1_1_0] justify-center"
                size="sm"
                :color="ACTIONS[p.action].primary ? 'amber' : 'neutral'"
                :disabled="busy === p.id || (p.action === 'setup' && !p.module)"
                :tip="ACTIONS[p.action].title"
                @click="act(p.id, p.module, p.action)"
              >
                <component :is="ACTIONS[p.action].icon" />{{ ACTIONS[p.action].label }}
              </UiButton>
              <UiButton
                v-if="p.planned === 'soft'"
                class="relative z-10 flex-[1_1_0] justify-center"
                size="sm"
                :tip="`Write the program of ${p.name}`"
                @click="openProgram(p.id, p.version || '')"
              >
                <IconCode />Program
              </UiButton>
            </div>
            <UiMessage v-if="cardProblem[p.id]" shape="line">{{ cardProblem[p.id] }}</UiMessage>
          </div>
        </div>
      </section>
      <section v-if="hasControls" class="t-section">
        <StationDock />
      </section>
    </div>
  </aside>
</template>
