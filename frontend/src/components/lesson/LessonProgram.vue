<script setup lang="ts">
import { computed, onActivated, onBeforeUnmount, onDeactivated, onMounted, reactive, ref, watch } from 'vue'
import { ProgramService } from '../../../bindings/github.com/toblu96/taktwin/internal/simapp'
import type { ProgramProject, ProgramStatus } from '../../../bindings/github.com/toblu96/taktwin/internal/simapp/models'
import type { Diagnostic, WatchVar } from '../../../bindings/github.com/toblu96/taktwin/st/models'
import { blockHelp, ran, typed, useLessonTool } from '../../state/lesson'
import { programming } from '../../state/sim'
import { onPageKey } from '../../ui/modal'
import UiButton from '../../ui/UiButton.vue'
import UiIconButton from '../../ui/UiIconButton.vue'
import UiMessage from '../../ui/UiMessage.vue'
import { complete, parseUnit } from '../editor/complete'
import { loadLibrary, topicAt } from '../editor/library'
import StEditor from '../editor/StEditor.vue'
import { useValues } from '../editor/values'
import { linesOf } from './places'
import IconRun from '~icons/fluent/play-16-filled'
import IconStop from '~icons/fluent/stop-16-filled'
import IconFormat from '~icons/fluent/text-align-left-16-regular'

// The program of a lesson, below the machine: one file to type in, and Run. The lesson says the
// rest. What is typed is saved at once, mistakes are underlined as it is typed, and the values
// stand beside the names while it runs. The whole programming tool still opens from the PLC.
const FILE = 'PLC_PRG.st'
const project = ref<ProgramProject | null>(null)
const status = ref<ProgramStatus | null>(null)
const file = reactive({ name: FILE, text: '', saved: '' })
const sources = ref<Record<string, string>>({})
const diagnostics = ref<Diagnostic[]>([])
const vars = ref<WatchVar[]>([])
const stale = ref(true)
const downloads = ref(0)
const busy = ref(false)
const problem = ref('')
const editor = ref<InstanceType<typeof StEditor> | null>(null)

const running = computed(() => status.value?.state === 'running')
const { scope, monitor } = useValues(
  computed(() => file),
  vars,
)
const marks = computed(() =>
  diagnostics.value.filter((d) => d.pos.file === FILE).map((d) => ({ line: d.pos.line, col: d.pos.col, severity: d.severity as string, msg: d.msg, fix: d.fix ?? undefined })),
)
const fail = (e: unknown) => (problem.value = (e as Error).message ?? String(e))

async function read() {
  try {
    const p = await ProgramService.Open('', '')
    const names = (p.files ?? []).map((f) => f.name)
    sources.value = Object.fromEntries(await Promise.all(names.map(async (n) => [n, await ProgramService.ReadFile('', '', n)] as const)))
    file.text = file.saved = sources.value[FILE] ?? ''
    project.value = p
    status.value = p.status
    await check()
  } catch (e) {
    fail(e)
  }
}

// Saved as it is typed, so that a lesson can be left at any time.
async function save() {
  if (!project.value || file.text === file.saved) return
  const text = file.text
  await ProgramService.SaveFile(project.value.project, project.value.plc, '', FILE, text)
  file.saved = text
}
async function check() {
  const text = file.text
  try {
    const r = await ProgramService.Check('', '', { [FILE]: text })
    if (text !== file.text) return
    diagnostics.value = r.diagnostics ?? []
    stale.value = await ProgramService.Changed('', '')
  } catch {
    // A station that is changing is checked again with the next change.
  }
}
let timer = 0
watch(
  () => file.text,
  (text) => {
    window.clearTimeout(timer)
    if (text === file.saved) return
    problem.value = ''
    timer = window.setTimeout(async () => {
      try {
        await save()
        await check()
        if (text === file.text) await typed(text)
      } catch (e) {
        fail(e)
      }
    }, 300)
  },
)

async function act(what: () => Promise<unknown>) {
  if (busy.value) return
  busy.value = true
  problem.value = ''
  try {
    await what()
    status.value = await ProgramService.Status('')
  } catch (e) {
    fail(e)
  } finally {
    busy.value = false
  }
}
const run = () =>
  act(async () => {
    window.clearTimeout(timer)
    await save()
    const r = await ProgramService.RunLatest('', '')
    diagnostics.value = r.diagnostics ?? []
    if (r.loaded) downloads.value++
    stale.value = !r.ok
    if (r.ok) status.value = await ProgramService.Status('')
    await ran()
  })
const stop = () => act(() => ProgramService.Stop(''))
const format = () =>
  act(async () => {
    file.text = await ProgramService.Format(FILE, file.text).catch(() => {
      throw new Error('Format needs a program without mistakes: they are underlined.')
    })
  })
const fixAll = () => act(async () => (file.text = (await ProgramService.FixAll(FILE, file.text)).text))

const suggestions = (text: string, offset: number) =>
  complete(
    [
      ...Object.keys(sources.value)
        .filter((f) => f !== FILE)
        .map((f) => parseUnit(f, sources.value[f])),
      parseUnit(FILE, text),
    ],
    FILE,
    text,
    offset,
  )
// F1 opens the help on a block or function beside the program.
function helpAt(offset: number) {
  const { entry } = topicAt(file.text, offset, suggestions, 'PLC_PRG')
  if (entry) blockHelp.value = entry
}

let polls = 0
let asking = false
async function poll() {
  if (asking || !project.value) return
  asking = true
  try {
    status.value = await ProgramService.Status('')
    if (running.value) vars.value = (await ProgramService.Variables('')) ?? []
  } catch {
    // The station may be changing; the next round asks again.
  } finally {
    asking = false
  }
}
let keysOff: (() => void) | undefined
function arrive() {
  if (polls) return
  polls = window.setInterval(poll, 300)
  keysOff = onPageKey((e) => {
    if (e.key !== 'F5') return
    e.preventDefault()
    void (e.shiftKey ? stop() : run())
  })
}
function leave() {
  window.clearInterval(polls)
  polls = 0
  keysOff?.()
}
onMounted(async () => {
  arrive()
  void loadLibrary()
  await read()
  useLessonTool({
    text: () => file.text,
    current: () => running.value && !stale.value && file.text === file.saved,
    read,
    area: (place) => {
      const lines = linesOf(place, file.text)
      return lines && (editor.value?.area(...lines) ?? null)
    },
  })
})
onActivated(arrive)
onDeactivated(leave)
onBeforeUnmount(() => {
  leave()
  window.clearTimeout(timer)
  useLessonTool(null)
  void save().catch(() => undefined)
})
// The whole tool may have changed the program meanwhile.
watch(programming, (open, was) => {
  if (open === null && was !== null) void read()
})
</script>

<template>
  <section class="flex min-h-0 flex-1 flex-col" aria-label="Program">
    <header class="flex h-10 shrink-0 items-center gap-1.5 border-0 border-b border-solid border-line px-3">
      <h2 class="t-section-title m-0 mr-2">Program</h2>
      <UiButton size="sm" data-place="run" :disabled="busy || !project" tip="Run (F5): saves the program, loads it into the PLC and runs it" @click="run"><IconRun />Run</UiButton>
      <UiButton size="sm" :disabled="busy || !running" @click="stop"><IconStop />Stop</UiButton>
      <span class="ml-1 flex min-w-0 items-center gap-1.5 truncate text-xs text-muted">
        <span class="size-1.5 shrink-0 rounded-full" :class="running ? 'bg-ok' : status?.state === 'failed' ? 'bg-danger' : 'bg-faint'" />
        {{ running ? (stale ? 'Running, without your changes' : 'Running') : status?.state === 'failed' ? 'Stopped by a mistake' : 'Stopped' }}
      </span>
      <span class="flex-1" />
      <UiIconButton size="sm" label="Format (Shift+Alt+F)" :disabled="busy" @click="format"><IconFormat /></UiIconButton>
    </header>
    <UiMessage v-if="problem" shape="strip" dismissable @dismiss="problem = ''">{{ problem }}</UiMessage>
    <StEditor
      v-if="project"
      ref="editor"
      v-model="file.text"
      class="min-h-0 flex-1"
      :marks="marks"
      :monitor="running ? monitor : undefined"
      :scope="scope"
      :downloads="downloads"
      :complete="suggestions"
      @save="save().catch(fail)"
      @format="format"
      @fix="fixAll"
      @help="helpAt"
    />
  </section>
</template>
