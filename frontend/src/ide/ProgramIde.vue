<script setup lang="ts">
import { ask, choose } from '../ask'
import { computed, onMounted, onUnmounted, reactive, ref, watch } from 'vue'
import { ProgramService, Service } from '../../bindings/github.com/toblu96/taktwin/internal/simapp'
import type { EditorState, ProgramProject, ProgramStatus } from '../../bindings/github.com/toblu96/taktwin/internal/simapp/models'
import type { Diagnostic, WatchVar } from '../../bindings/github.com/toblu96/taktwin/st/models'
import { putBack } from '../original'
import { project as openProject } from '../sim'
import UiChoiceMenu from '../ui/UiChoiceMenu.vue'
import UiMenu, { type MenuEntry } from '../ui/UiMenu.vue'
import UiSash from '../ui/UiSash.vue'
import UiContextMenu from '../ui/UiContextMenu.vue'
import NewPou from './NewPou.vue'
import UiTabs from '../ui/UiTabs.vue'
import UiTree, { type TreeRow } from '../ui/UiTree.vue'
import { complete, parseUnit } from './complete'
import StEditor from './StEditor.vue'
import ProgramDiff from './ProgramDiff.vue'
import IoList from './IoList.vue'
import WatchTree from './WatchTree.vue'
import { declared, type Monitored } from './st'
import IconRun from '~icons/fluent/play-16-filled'
import IconStop from '~icons/fluent/stop-16-filled'
import IconReset from '~icons/fluent/arrow-counterclockwise-16-regular'
import IconFormat from '~icons/fluent/text-align-left-16-regular'
import IconCompare from '~icons/fluent/split-vertical-16-regular'
import IconTask from '~icons/fluent/timer-16-regular'
import IconWindow from '~icons/fluent/window-new-16-regular'
import IconClose from '~icons/fluent/dismiss-16-regular'
import IconAdd from '~icons/fluent/document-add-16-regular'
import IconAddList from '~icons/fluent/document-bullet-list-16-regular'
import IconCopy from '~icons/fluent/copy-16-regular'
import IconDuplicate from '~icons/fluent/document-copy-16-regular'
import IconOpen from '~icons/fluent/open-16-regular'
import IconProgram from '~icons/fluent/code-16-regular'
import IconBlock from '~icons/fluent/cube-16-regular'
import IconFunction from '~icons/fluent/math-formula-16-regular'
import IconGlobal from '~icons/fluent/globe-16-regular'
import IconType from '~icons/fluent/braces-16-regular'
import IconIO from '~icons/fluent/plug-connected-16-regular'
import IconRename from '~icons/fluent/rename-16-regular'
import IconDelete from '~icons/fluent/delete-16-regular'
import IconExample from '~icons/fluent/document-16-regular'
import IconUndo from '~icons/fluent/arrow-undo-16-regular'
import IconLink from '~icons/fluent/link-16-regular'
import IconMove from '~icons/fluent/arrow-swap-16-regular'
import { injectLayer, onLayerKey } from '../ui/modal'
import { stored } from '../ui/stored'
import { Clipboard } from '@wailsio/runtime'

let keysOff: (() => void) | undefined

// The programming tool of a PLC, laid out as VS Code is: a title bar with Run, Stop and Reset,
// the program's I/O list, task and POUs on the left, an editor for each in tabs, a panel with the
// problems and the variables watched online, and a status bar. Run saves, loads the program into
// the app's soft PLC when it changed, connects the simulation and runs it; Build (F11) and
// Download (Alt+F8) are still there as keys. It opens again as it was left in the
// project, with the same files open and the same one in front. It is a sheet over the page, or a
// window of its own.
//
// It is the one editor of every program. On an exercise, its author has two versions of each,
// the start that students get and the solution that stays with them; the title bar switches
// between them, and Compare shows both side by side. The solution has an amber edge, as the I/O
// test marks its mode, so that it is never taken for what students get.
const props = defineProps<{ plc: string; window?: boolean; version?: string; mode?: 'edit' | 'diff' }>()
const emit = defineEmits<{ close: [] }>()

const version = ref(props.version || 'start')
const mode = ref<'edit' | 'diff'>(props.mode ?? 'edit')
const other = computed(() => (version.value === 'solution' ? 'start' : 'solution'))
const diff = ref<InstanceType<typeof ProgramDiff> | null>(null)

interface Tab {
  name: string
  text: string
  saved: string
  readOnly: boolean
  goto: { line: number; col: number; n: number } | null
  place: { cursor: number; top: number } | null
}

// The task is a tab of its own, as the I/O list is, though it is no file.
const TASK = ':task'

const project = ref<ProgramProject | null>(null)
const status = ref<ProgramStatus | null>(null)
const tabs = ref<Tab[]>([])
const active = ref('')
const diagnostics = ref<Diagnostic[]>([])
const built = ref<'ok' | 'failed' | ''>('')
const message = ref('')
const busy = ref(false)
// The panel below the editor, its tab, whether it is open and how high, the same in every
// program and kept between starts.
const bottom = ref<'problems' | 'watch'>('problems')
const panelOpen = stored('program.panel', true)
const panelHeight = stored('program.panelHeight', 240)
// Whether the files have changed since the program running was loaded from them.
const stale = ref(false)
const vars = ref<WatchVar[]>([])
const open = reactive(new Set<string>())
const prepared = reactive<Record<string, string>>({})
// The New POU dialog, with the kind it starts with.
const adding = ref(false)
const addingKind = ref('PROGRAM')
// The file being renamed in the tree, and what is wrong with the name typed.
const renaming = ref<string | null>(null)
const renameProblem = ref('')
const task = reactive({ programs: '', cycle: '', step: '' })
const downloads = ref(0)
// The text of every file as saved, for completion across the project.
const sources = reactive<Record<string, string>>({})
// Whether the programs differ from the project's original, so that they can be put back.
const changedFromOriginal = ref(false)
// The text of every file of the other version, for the editor to mark the lines that differ.
const others = reactive<Record<string, string>>({})

const tab = computed(() => tabs.value.find((t) => t.name === active.value) ?? null)
// The I/O list is a table, not a file to type in, though the program sees it as one.
const IO_FILE = 'IO.st'
const isIO = (name: string) => name === IO_FILE && !!project.value?.usesIO
const tabLabel = (name: string) => (name === TASK ? 'Task' : isIO(name) ? 'I/O' : name.replace(/\.st$/, ''))
const ioList = ref<InstanceType<typeof IoList> | null>(null)
const dirty = (t: Tab) => t.text !== t.saved
const online = computed(() => !!status.value?.loaded)
const running = computed(() => status.value?.state === 'running')

function fail(e: unknown) {
  message.value = (e as Error).message ?? String(e)
}

async function load() {
  try {
    project.value = await ProgramService.Open(props.plc, version.value)
    status.value = project.value.status
    task.programs = (project.value.meta.programs ?? []).join(', ')
    task.cycle = project.value.meta.cycle
    task.step = project.value.meta.step ?? ''
    if (!restored) await restore()
    await loadSources()
    await checkOriginal()
    await checkStale()
  } catch (e) {
    fail(e)
  }
}

// checkStale asks whether what the soft PLC runs is older than the files, after they changed.
async function checkStale() {
  try {
    stale.value = await ProgramService.Changed(props.plc, version.value)
  } catch {
    stale.value = false
  }
}

// restore opens the files that were open when the tool was last left in this project, with
// the one in front and the place in each; or the PLC's main program the first time. The tabs of
// another version, open before, give way to them at once, so that nothing jumps.
async function restore() {
  let state: EditorState | null = null
  try {
    state = await ProgramService.EditorState(props.plc, version.value)
  } catch {
    // Without one, it starts as new.
  }
  const names = new Set((project.value?.files ?? []).map((f) => f.name))
  names.add(TASK)
  const openNames = (state?.open ?? []).filter((n) => names.has(n))
  if (!openNames.length) openNames.push('PLC_PRG.st')
  const fresh: Tab[] = []
  for (const name of openNames) {
    const place = state?.places?.[name] ?? null
    if (name === TASK) {
      fresh.push({ name, text: '', saved: '', readOnly: true, goto: null, place: null })
      continue
    }
    try {
      const text = await ProgramService.ReadFile(props.plc, version.value, name)
      const file = project.value?.files?.find((f) => f.name === name)
      fresh.push({ name, text, saved: text, readOnly: !!file?.readOnly, goto: null, place })
    } catch (e) {
      fail(e)
    }
  }
  tabs.value = fresh
  active.value = state?.active && fresh.some((t) => t.name === state.active) ? state.active : (fresh[0]?.name ?? '')
  restored = true
}

// Where the tool is, kept for the next time, shortly after it changes.
let restored = false
let stateTimer = 0
watch(
  () => [tabs.value.map((t) => [t.name, t.place?.cursor, t.place?.top]), active.value],
  () => {
    if (!restored) return
    window.clearTimeout(stateTimer)
    stateTimer = window.setTimeout(() => {
      const places = Object.fromEntries(tabs.value.filter((t) => t.place).map((t) => [t.name, t.place!]))
      void ProgramService.SetEditorState(props.plc, version.value, { open: tabs.value.map((t) => t.name), active: active.value, places }).catch(() => undefined)
    }, 400)
  },
  { deep: true },
)

async function refreshFiles() {
  try {
    project.value = await ProgramService.Open(props.plc, version.value)
    await loadSources()
    await checkOriginal()
  } catch (e) {
    fail(e)
  }
}

async function loadSources() {
  const names = new Set((project.value?.files ?? []).map((f) => f.name))
  for (const k of Object.keys(sources)) if (!names.has(k)) delete sources[k]
  for (const name of names) sources[name] = await ProgramService.ReadFile(props.plc, version.value, name)
  for (const k of Object.keys(others)) delete others[k]
  if (project.value?.other) for (const name of names) others[name] = await ProgramService.ReadFile(props.plc, other.value, name).catch(() => '')
}

async function checkOriginal() {
  try {
    const o = await Service.Original()
    changedFromOriginal.value = !!o.at && (o.programs ?? []).includes(project.value?.plc ?? '')
  } catch {
    changedFromOriginal.value = false
  }
}

// suggestions lists what fits at the cursor of the open file, from what every file declares,
// open ones as they are typed.
function suggestions(text: string, offset: number) {
  const name = active.value
  const units = Object.keys(sources)
    .filter((f) => f !== name)
    .map((f) => parseUnit(f, tabs.value.find((t) => t.name === f)?.text ?? sources[f]))
  units.push(parseUnit(name, text))
  return complete(units, name, text, offset)
}

async function openFile(name: string, place: Tab['place'] = null) {
  if (name === TASK && !tabs.value.some((t) => t.name === name)) tabs.value.push({ name, text: '', saved: '', readOnly: true, goto: null, place: null })
  if (!tabs.value.some((t) => t.name === name)) {
    try {
      const text = await ProgramService.ReadFile(props.plc, version.value, name)
      const file = project.value?.files?.find((f) => f.name === name)
      tabs.value.push({ name, text, saved: text, readOnly: !!file?.readOnly, goto: null, place })
    } catch (e) {
      fail(e)
      return
    }
  }
  active.value = name
}

const closeTab = (name: string) => closeTabs([name])

// closeTabs closes some tabs, asking first whether to save those with changes. The one in front
// goes to its neighbour, as VS Code does.
async function closeTabs(names: string[]) {
  const unsaved = tabs.value.filter((t) => names.includes(t.name) && dirty(t))
  if (unsaved.length) {
    const which = unsaved.length === 1 ? tabLabel(unsaved[0].name) : `${unsaved.length} files`
    const answer = await choose({ title: `Save the changes to ${which}?`, text: 'They are lost if you close without saving.', actions: ['Save', "Don't save"] })
    if (answer === null) return
    if (answer === 'Save') for (const t of unsaved) await save(t)
  }
  const i = tabs.value.findIndex((x) => x.name === active.value)
  tabs.value = tabs.value.filter((x) => !names.includes(x.name))
  if (names.includes(active.value)) active.value = tabs.value[Math.min(Math.max(i, 0), tabs.value.length - 1)]?.name ?? ''
}

// The tab that was right-clicked, and its menu.
const tabTarget = ref('')
const tabMenu = computed<MenuEntry[]>(() => {
  const name = tabTarget.value
  const at = tabs.value.findIndex((t) => t.name === name)
  if (at < 0) return []
  const others = tabs.value.filter((t) => t.name !== name).map((t) => t.name)
  const right = tabs.value.slice(at + 1).map((t) => t.name)
  const saved = tabs.value.filter((t) => !dirty(t)).map((t) => t.name)
  return [
    { label: 'Close', shortcut: 'Middle click', run: () => void closeTabs([name]) },
    { label: 'Close others', disabled: !others.length, run: () => void closeTabs(others) },
    { label: 'Close to the right', disabled: !right.length, run: () => void closeTabs(right) },
    { label: 'Close saved', disabled: !saved.length, run: () => void closeTabs(saved) },
    { label: 'Close all', run: () => void closeTabs(tabs.value.map((t) => t.name)) },
  ]
})
const rowOf = (el: Element | null) => el?.closest<HTMLElement>('[data-row], [data-tab]')

// The wheel scrolls the tabs sideways, as VS Code's do.
function scrollTabs(e: WheelEvent) {
  const el = e.currentTarget as HTMLElement
  if (Math.abs(e.deltaX) > Math.abs(e.deltaY)) return
  el.scrollLeft += e.deltaY
  e.preventDefault()
}

async function save(t: Tab) {
  if (t.readOnly || !dirty(t)) return
  // Into the project the tab comes from, also if the simulation has changed station since.
  await ProgramService.SaveFile(project.value!.project, project.value!.plc, version.value, t.name, t.text)
  t.saved = t.text
  sources[t.name] = t.text
  void checkOriginal()
  void checkStale()
}

async function saveAll() {
  for (const t of tabs.value) await save(t)
}

// closeEditor closes the tool, asking first whether to save what is not saved yet.
async function closeEditor() {
  const unsaved = mode.value === 'diff' ? !!diff.value?.unsaved() : tabs.value.some(dirty)
  if (unsaved) {
    const answer = await choose({ title: 'Save the changes before closing?', text: 'Files of the program have changes that are not saved yet.', actions: ['Save', "Don't save"] })
    if (answer === null) return
    if (answer === 'Save') await (mode.value === 'diff' ? diff.value?.save() : saveAll())
  }
  emit('close')
}

// format lays out the file in front as CODESYS's Format Document does; a file with a syntax
// error stays as it is.
async function format() {
  const t = tab.value
  if (!t || t.readOnly) return
  try {
    t.text = await ProgramService.Format(t.name, t.text)
  } catch (e) {
    message.value = `Format Document needs code without syntax errors: ${(e as Error).message ?? e}`
  }
}

// run does one of the toolbar's actions, saving first where the project is compiled.
async function run(what: () => Promise<unknown>, saveFirst = false) {
  if (busy.value) return
  busy.value = true
  message.value = ''
  try {
    if (saveFirst) await saveAll()
    await what()
    status.value = await ProgramService.Status(props.plc)
  } catch (e) {
    fail(e)
  } finally {
    busy.value = false
  }
}

function showBuild(r: { ok: boolean; diagnostics: Diagnostic[] | null }) {
  diagnostics.value = r.diagnostics ?? []
  built.value = r.ok ? 'ok' : 'failed'
  if (!r.ok || diagnostics.value.length) showPanel('problems')
}

function showPanel(which: 'problems' | 'watch') {
  bottom.value = which
  panelOpen.value = true
}

// The project is checked as it is typed, without saving, so that mistakes are underlined.
let checkTimer = 0
async function checkNow() {
  const texts = Object.fromEntries(tabs.value.filter((t) => !t.readOnly).map((t) => [t.name, t.text]))
  try {
    const r = await ProgramService.Check(props.plc, version.value, texts)
    diagnostics.value = r.diagnostics ?? []
    built.value = r.ok ? 'ok' : 'failed'
  } catch {
    // A station that is changing is checked again with the next change.
  }
}
watch(
  () => tabs.value.map((t) => t.text),
  () => {
    window.clearTimeout(checkTimer)
    checkTimer = window.setTimeout(checkNow, 500)
  },
  { deep: true },
)

// A name changed in the I/O list is what the code sees next, and is checked against.
async function ioChanged() {
  try {
    const text = await ProgramService.ReadFile(props.plc, version.value, IO_FILE)
    sources[IO_FILE] = text
    const t = tabs.value.find((x) => x.name === IO_FILE)
    if (t) t.text = t.saved = text
  } catch (e) {
    fail(e)
  }
  void checkOriginal()
  void checkStale()
  await checkNow()
}

const build = () => run(async () => showBuild(await ProgramService.Build(props.plc, version.value)), true)

// Download builds, loads the program into the soft PLC, stopped, and connects the simulation to
// it: Alt+F8.
const download = () =>
  run(async () => {
    const r = await ProgramService.Download(props.plc, version.value)
    showBuild(r)
    if (!r.ok) return
    downloads.value++
    const s = await ProgramService.Status(props.plc)
    if (!s.connected) await ProgramService.Connect(props.plc)
    await checkStale()
  }, true)

// Run saves, loads the program if it changed since it was loaded, connects the simulation and
// runs: one step from any state (F5).
const start = () =>
  run(async () => {
    const r = await ProgramService.RunLatest(props.plc, version.value)
    showBuild(r)
    if (r.loaded) downloads.value++
    await checkStale()
  }, true)
const stop = () => run(() => ProgramService.Stop(props.plc))
const reset = () => run(() => ProgramService.Reset(props.plc, true))
const connect = () => run(() => ProgramService.Connect(props.plc))

async function jump(d: Diagnostic) {
  if (!d.pos.file || d.pos.file === 'task') {
    await openFile(TASK)
    return
  }
  await openFile(d.pos.file)
  const t = tabs.value.find((x) => x.name === d.pos.file)
  if (t) t.goto = { line: d.pos.line, col: d.pos.col, n: (t.goto?.n ?? 0) + 1 }
}

const marksOf = (name: string) =>
  diagnostics.value.filter((d) => d.pos.file === name).map((d) => ({ line: d.pos.line, col: d.pos.col, severity: d.severity as string, msg: d.msg }))

// The program's variables that have a value of their own, by their path, to show in the code.
const values = computed(() => {
  const m = new Map<string, WatchVar>()
  const walk = (list: WatchVar[] | null | undefined) => {
    for (const v of list ?? []) {
      if (v.value !== '' && !v.children?.length) m.set(v.path.toUpperCase(), v)
      walk(v.children)
    }
  }
  walk(vars.value)
  return m
})
const lists = computed(() => vars.value.filter((v) => v.type === 'GVL').map((v) => v.name))

// scope is whose variables the open file shows, as CODESYS shows a POU online: a program's
// own, or for a function block, those of its first instance.
const scope = computed(() => {
  const d = tab.value ? declared(tab.value.text) : null
  if (d?.kind === 'PROGRAM') return d.name
  if (d?.kind === 'FUNCTION_BLOCK') {
    const find = (list: WatchVar[] | null | undefined): string => {
      for (const v of list ?? []) {
        if (v.type.toUpperCase() === d.name.toUpperCase()) return v.path
        const inner = find(v.children)
        if (inner) return inner
      }
      return ''
    }
    return find(vars.value)
  }
  if (d?.kind === 'GVL') return tab.value!.name.replace(/\.st$/, '')
  return ''
})

function monitor(name: string): Monitored | null {
  const candidates: string[] = []
  if (scope.value) candidates.push(`${scope.value}.${name}`)
  for (const l of lists.value) candidates.push(`${l}.${name}`)
  candidates.push(name)
  for (const c of candidates) {
    const v = values.value.get(c.toUpperCase())
    if (v) return { path: v.path, value: v.value, type: v.type, forced: v.forced, writable: v.writable }
  }
  return null
}

function prepare(path: string, value: string | null) {
  if (value === null) delete prepared[path]
  else prepared[path] = value
}

// writeAll writes every prepared value once (Ctrl+F7), forceAll forces them (F7).
const writeAll = () => applyAll(ProgramService.Write)
const forceAll = () => applyAll(ProgramService.Force)
async function applyAll(how: (plc: string, path: string, value: string) => Promise<void>) {
  const list = Object.entries(prepared)
  if (!list.length) return
  await run(async () => {
    for (const [path, value] of list) {
      await how(props.plc, path, value)
      delete prepared[path]
    }
  })
}

async function write(path: string) {
  await run(() => ProgramService.Write(props.plc, path, prepared[path] ?? ''))
  delete prepared[path]
}

async function force(path: string) {
  await run(() => ProgramService.Force(props.plc, path, prepared[path] ?? ''))
  delete prepared[path]
}

const release = (path: string) => run(() => ProgramService.Release(props.plc, path))

function toggle(path: string) {
  if (open.has(path)) open.delete(path)
  else open.add(path)
}

const kindLabel: Record<string, string> = { PROGRAM: 'PRG', FUNCTION_BLOCK: 'FB', FUNCTION: 'FUN', GVL: 'GVL', TYPE: 'DUT', EMPTY: '—' }
const kindIcon: Record<string, typeof IconProgram> = { PROGRAM: IconProgram, FUNCTION_BLOCK: IconBlock, FUNCTION: IconFunction, GVL: IconGlobal, TYPE: IconType }

// The POUs as a tree, the one in front selected; the I/O list written from the station shows
// as such.
const pous = computed<TreeRow[]>(() => {
  const rows: TreeRow[] = (project.value?.files ?? []).map((f) => ({
    key: f.name,
    label: tabLabel(f.name),
    icon: f.readOnly ? IconIO : (kindIcon[f.kind] ?? IconProgram),
    hint: f.kind === 'IO' ? '' : f.readOnly ? 'I/O' : (kindLabel[f.kind] ?? f.kind),
    selected: f.name === active.value,
    editing: renaming.value === f.name,
    problem: renaming.value === f.name ? renameProblem.value : '',
    title: f.kind === 'IO' ? "The PLC's inputs and outputs by address, and the names the program gives them" : f.readOnly ? "Written from the station's I/O table" : f.name,
  }))
  // The task after the I/O list, before the POUs.
  const at = rows.findIndex((r) => !(project.value?.files ?? []).find((f) => f.name === r.key)?.readOnly)
  const task = {
    key: TASK,
    label: 'Task',
    icon: IconTask,
    hint: project.value?.meta.cycle.replace(/^T#/i, '') ?? '',
    selected: active.value === TASK,
    title: 'What the PLC runs, and how often',
  }
  rows.splice(at < 0 ? rows.length : at, 0, task)
  return rows
})

// What can be done with a file of the tree, from its right-click menu, Shift+F10, or keys: F2
// renames and Delete deletes it, as in VS Code.
const fileTarget = ref('')
const editable = (name: string) => !!project.value?.files?.some((f) => f.name === name && !f.readOnly)
const fileMenu = computed<MenuEntry[]>(() => {
  const name = fileTarget.value
  if (!name) return []
  const open = { label: 'Open', icon: IconOpen, run: () => void openFile(name) }
  if (!editable(name)) return [open]
  const base = name.replace(/\.st$/, '')
  return [
    open,
    { label: 'Rename', icon: IconRename, shortcut: 'F2', run: () => startRename(name) },
    { label: 'Duplicate', icon: IconDuplicate, run: () => void duplicateFile(name) },
    { label: 'Copy name', icon: IconCopy, run: () => void copyName(base) },
    ...(project.value?.versions ? [{ label: `Compare with the ${other.value}`, icon: IconCompare, run: () => void compareFile(name) }] : []),
    {},
    { label: 'Delete…', icon: IconDelete, shortcut: 'Delete', danger: true, run: () => void removeFile(name) },
  ]
})

function treeKey(e: KeyboardEvent) {
  const name = rowOf(e.target as Element)?.dataset.row
  if (!name || renaming.value || !editable(name)) return
  if (e.key === 'F2') startRename(name)
  else if (e.key === 'Delete' || (e.key === 'Backspace' && (e.metaKey || e.ctrlKey))) void removeFile(name)
  else return
  e.preventDefault()
}

function startRename(name: string) {
  renameProblem.value = ''
  renaming.value = name
}

async function copyName(name: string) {
  try {
    await Clipboard.SetText(name)
  } catch {
    await navigator.clipboard?.writeText(name).catch(() => undefined)
  }
}

const pouMenu = computed<MenuEntry[]>(() => {
  return [
    ...(project.value && !project.value.usesIO ? [{ label: 'Use the I/O list…', icon: IconMove, run: () => void useIOList() }] : []),
    ...(project.value?.example?.length ? [{ label: 'Load the example program…', icon: IconExample, run: () => void loadExample() }] : []),
    // The original has the start, which a student goes back to; the solution has none.
    ...(version.value === 'solution'
      ? []
      : [
          {
            label: openProject.value?.exercise ? 'Put back the start…' : 'Put back the programs…',
            icon: IconUndo,
            disabled: !changedFromOriginal.value,
            run: () => void putBackPrograms(),
          },
        ]),
  ]
})

function newFile(kind: string) {
  addingKind.value = kind
  adding.value = true
}

async function added(name: string) {
  await refreshFiles()
  await openFile(name)
}

// duplicateFile copies a file under a name of its own, and lets it be renamed at once.
async function duplicateFile(name: string) {
  const t = tabs.value.find((x) => x.name === name)
  try {
    if (t) await save(t)
    const base = name.replace(/\.st$/, '')
    const taken = new Set((project.value?.files ?? []).map((f) => f.name.toLowerCase()))
    let to = `${base}Copy`
    for (let n = 2; taken.has(`${to.toLowerCase()}.st`); n++) to = `${base}Copy${n}`
    const file = await ProgramService.DuplicateFile(props.plc, version.value, name, to)
    await refreshFiles()
    await openFile(file)
    startRename(file)
  } catch (e) {
    fail(e)
  }
}

// compareFile shows a file beside the other version's.
async function compareFile(name: string) {
  compareWith.value = name
  await switchMode('diff')
}
const compareWith = ref('')

async function removeFile(name: string) {
  const label = name.replace(/\.st$/, '')
  if (!(await ask({ title: `Delete ${label}?`, text: 'Its file is deleted from the program.', action: 'Delete', danger: true }))) return
  try {
    await ProgramService.RemoveFile(props.plc, version.value, name)
    tabs.value = tabs.value.filter((t) => t.name !== name)
    if (active.value === name) active.value = tabs.value[0]?.name ?? ''
    await refreshFiles()
  } catch (e) {
    fail(e)
  }
}

// reread takes the open files as they are saved now, after something else wrote them.
async function reread() {
  await refreshFiles()
  const names = new Set((project.value?.files ?? []).map((f) => f.name))
  tabs.value = tabs.value.filter((t) => names.has(t.name))
  names.add(TASK)
  for (const t of tabs.value) {
    if (t.name === TASK) continue
    const text = await ProgramService.ReadFile(props.plc, version.value, t.name)
    t.text = text
    t.saved = text
  }
  if (!tabs.value.some((t) => t.name === active.value)) active.value = tabs.value[0]?.name ?? ''
  if (!tabs.value.length && names.has('PLC_PRG.st')) await openFile('PLC_PRG.st')
  await ioList.value?.load()
}

// loadExample puts the example program of the station's collection in place of the PLC's
// program, after asking.
async function loadExample() {
  const names = project.value?.example ?? []
  if (!names.length) return
  if (
    !(await ask({
      title: 'Load the example program of this station?',
      text: "It replaces this PLC's program: all its files and the names in its I/O list.",
      action: 'Load the example',
      danger: true,
    }))
  )
    return
  try {
    await ProgramService.LoadExample(props.plc, version.value)
    await reread()
    message.value = ''
  } catch (e) {
    fail(e)
  }
}

// useIOList moves a program made before the I/O list onto it, after asking.
async function useIOList() {
  if (
    !(await ask({
      title: 'Move this program onto the I/O list?',
      text: 'The names IO_Mapping gives the inputs and outputs go into the I/O list, and IO_Mapping and the Bits list are removed. The program then reads its inputs as they come, a cycle sooner than through IO_Mapping, so check that it still works.',
      action: 'Use the I/O list',
    }))
  )
    return
  try {
    await saveAll()
    await ProgramService.UseIOList(props.plc, version.value)
    await reread()
    message.value = ''
  } catch (e) {
    fail(e)
  }
}

// putBackPrograms puts the PLC's programs back as the project's original has them, after
// asking.
async function putBackPrograms() {
  try {
    await saveAll()
    await putBack('programs', project.value?.plc ?? props.plc, 'the programs of this PLC')
    await reread()
  } catch (e) {
    fail(e)
  }
}

// renameFile gives a file the name typed in the tree, and the POU in it with it. The same name
// leaves it as it is; a name that cannot be stays in the field, with why.
async function renameFile(from: string, typed: string) {
  const to = typed.trim().replace(/\.st$/, '')
  if (!to || to === from.replace(/\.st$/, '')) {
    renaming.value = null
    return
  }
  try {
    const t = tabs.value.find((x) => x.name === from)
    if (t) await save(t)
    const file = await ProgramService.RenameFile(props.plc, version.value, from, to)
    if (t) {
      t.name = file
      t.text = t.saved = await ProgramService.ReadFile(props.plc, version.value, file)
    }
    if (active.value === from) active.value = file
    renaming.value = null
    await refreshFiles()
    task.programs = (project.value?.meta.programs ?? []).join(', ')
    task.step = project.value?.meta.step ?? ''
    await checkNow()
  } catch (e) {
    renameProblem.value = (e as Error).message ?? String(e)
  }
}

async function saveTask() {
  await run(async () => {
    await ProgramService.SetTask(props.plc, version.value, {
      programs: task.programs
        .split(',')
        .map((s) => s.trim())
        .filter(Boolean),
      cycle: task.cycle.trim(),
      step: task.step.trim(),
    })
    project.value = await ProgramService.Open(props.plc, version.value)
    await checkStale()
  })
}

// The PLC's state and its variables come every moment, as a programming tool online shows.
let timer = 0
async function poll() {
  try {
    const was = status.value?.loadedAt
    status.value = await ProgramService.Status(props.plc)
    if (project.value && status.value.project !== project.value.project) return await follow()
    // Loaded from elsewhere, such as Run in simulation.
    if (status.value.loadedAt !== was) void checkStale()
    if (status.value.loaded && (bottom.value === 'watch' || tab.value)) vars.value = (await ProgramService.Variables(props.plc)) ?? []
  } catch {
    // The station may be changing; the next round tries again.
  }
}

// follow opens the project of the station the simulation changed to, after saving what was
// typed into the one it left.
let following = false
async function follow() {
  if (following) return
  following = true
  try {
    await saveAll()
    restored = false
    diagnostics.value = []
    vars.value = []
    message.value = 'The simulation changed to another project: this is the program of its PLC.'
    await load()
  } finally {
    following = false
  }
}

function onKey(e: KeyboardEvent) {
  const keys: Record<string, () => unknown> = { F11: build, F5: start }
  if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'j') {
    e.preventDefault()
    panelOpen.value = !panelOpen.value
    return
  }
  if (e.key === 'F7') {
    // As CODESYS: F7 forces the prepared values, Ctrl+F7 writes them, Alt+F7 releases all.
    e.preventDefault()
    if (!online.value) return
    if (e.altKey) void release('')
    else if (e.ctrlKey || e.metaKey) void writeAll()
    else void forceAll()
  } else if (e.key === 'F8' && e.altKey) {
    e.preventDefault()
    void download()
  } else if (e.key === 'F8' && e.shiftKey) {
    e.preventDefault()
    void stop()
  } else if (keys[e.key]) {
    e.preventDefault()
    void keys[e.key]()
  }
}

// In a sheet, its keys are the sheet's; in a window, the page's.
const layer = injectLayer()
onMounted(() => {
  void load()
  timer = window.setInterval(poll, 300)
  keysOff = onLayerKey(layer, onKey)
})
onUnmounted(() => {
  window.clearInterval(timer)
  window.clearTimeout(checkTimer)
  window.clearTimeout(stateTimer)
  keysOff?.()
})
watch(
  () => props.plc,
  () => {
    restored = false
    void load()
  },
)

// Another version opens with its own files, as they were left; what was typed in the one before
// is saved first, as a build does.
async function switchVersion(to: string) {
  if (to === version.value) return
  try {
    if (mode.value === 'diff') await diff.value?.save()
    else await saveAll()
  } catch (e) {
    fail(e)
    return
  }
  version.value = to
  restored = false
  await load()
}

// Compare shows the other version beside this one, and again goes back to editing.
function compare() {
  compareWith.value = active.value
  void switchMode(mode.value === 'diff' ? 'edit' : 'diff')
}

// Comparing shows both versions as saved, and editing again takes what was changed there.
async function switchMode(to: string) {
  if (to === mode.value) return
  try {
    if (to === 'diff') await saveAll()
    else await diff.value?.save()
  } catch (e) {
    fail(e)
    return
  }
  mode.value = to as 'edit' | 'diff'
  if (to === 'edit') await reread()
}
watch(
  () => props.version,
  (v) => v && void switchVersion(v),
)
watch(
  () => props.mode,
  (m) => m && void switchMode(m),
)
const versionOptions = [
  { value: 'start', label: 'Start', description: 'What students get' },
  { value: 'solution', label: 'Solution', description: 'Only you see it: it is never handed out' },
]
const solution = computed(() => !!project.value?.versions && version.value === 'solution')

const stateLabel = computed(() => {
  const s = status.value
  if (!s?.loaded) return 'No program loaded'
  return { running: 'Running', stopped: 'Stopped', failed: 'Stopped on an error' }[s.state] ?? s.state
})
// Which version runs, where there are two.
const runningVersion = computed(() => (online.value && project.value?.versions ? (status.value?.version === 'solution' ? 'the solution' : 'the start') : ''))
const runTitle = computed(() =>
  !online.value
    ? 'Run (F5): load the program into the soft PLC, connect the simulation and run it'
    : stale.value
      ? 'Run (F5): load the changes and run them; every variable starts again'
      : running.value
        ? 'Running (F5)'
        : 'Run (F5): go on from where the program was held',
)

// Where the cursor is in the file in front.
const lineCol = computed(() => {
  const t = tab.value
  if (!t?.place || t.name === TASK || isIO(t.name)) return ''
  const before = t.text.slice(0, t.place.cursor)
  return `Ln ${before.split('\n').length}, Col ${before.length - before.lastIndexOf('\n')}`
})
const errors = computed(() => diagnostics.value.filter((d) => d.severity === 'error').length)
const warnings = computed(() => diagnostics.value.length - errors.value)
const lamp = computed(() => (status.value?.state === 'running' ? 'bg-ok' : status.value?.state === 'failed' ? 'bg-danger' : status.value?.loaded ? 'bg-accent' : 'bg-faint'))

const bottomTabs = computed(() => [
  { value: 'problems', label: 'Problems', count: diagnostics.value.length },
  { value: 'watch', label: 'Watch' },
])
const btn = 't-btn h-7 gap-1.5 px-2'
// As the app's status bar has them.
const statusBtn =
  'flex h-6 shrink-0 cursor-default items-center gap-1.5 rounded-sm border-0 bg-transparent px-1.5 text-xs text-muted hover:bg-hover hover:text-fg focus-visible:-outline-offset-2'

defineExpose({ closeEditor, title: computed(() => project.value?.title ?? 'PLC'), solution })
</script>

<template>
  <div
    class="flex min-h-0 flex-1 flex-col bg-s0"
    :class="[
      window ? 'fixed inset-0 z-20' : 'h-full',
      window && solution ? 'after:pointer-events-none after:absolute after:inset-0 after:z-30 after:border-2 after:border-solid after:border-accent after:content-[\'\']' : '',
    ]"
  >
    <header class="flex h-11 shrink-0 items-center gap-1 border-0 border-b border-solid border-line bg-s1 pr-2 pl-3.5">
      <h2 class="m-0 truncate text-sm font-semibold">{{ project?.title ?? 'PLC' }}</h2>
      <span class="mr-2 ml-1.5 text-[13px] text-muted">Program</span>
      <UiChoiceMenu
        v-if="project?.versions"
        :model-value="version"
        :options="versionOptions"
        :accent="solution"
        :label="`Version of the program: ${solution ? 'the solution' : 'the start'}`"
        @update:model-value="switchVersion"
      >
        <span class="size-2 rounded-full" :class="solution ? 'bg-accent' : 'bg-muted'" />{{ solution ? 'Solution' : 'Start' }}
      </UiChoiceMenu>
      <span class="mx-2 h-4.5 w-px bg-line" />
      <button class="t-icon-btn" :disabled="busy || mode === 'diff' || (running && !stale)" :aria-label="runTitle" :title="runTitle" @click="start">
        <IconRun class="size-4" :class="busy || mode === 'diff' || (running && !stale) ? '' : 'text-ok'" />
      </button>
      <button class="t-icon-btn" :disabled="busy || !running" aria-label="Stop (Shift+F8)" title="Stop (Shift+F8): hold the program where it is" @click="stop">
        <IconStop class="size-4" />
      </button>
      <button class="t-icon-btn" :disabled="busy || !online" aria-label="Reset" title="Reset: every variable to its start value, stopped" @click="reset">
        <IconReset class="size-4" />
      </button>
      <span class="ml-2 flex min-w-0 items-center gap-1.5 truncate text-xs text-muted" role="status">
        <span class="size-2 shrink-0 rounded-full" :class="lamp" />{{ stateLabel }}<template v-if="runningVersion"> · {{ runningVersion }}</template>
        <template v-if="online && stale"> · <span class="text-accent-ink">changes not loaded</span></template>
      </span>
      <span class="flex-1" />
      <button
        v-if="project?.versions"
        class="t-icon-btn"
        :class="mode === 'diff' ? 'bg-press text-fg' : ''"
        :aria-pressed="mode === 'diff'"
        :aria-label="`Compare with the ${other}`"
        :title="mode === 'diff' ? 'Back to editing' : `Compare with the ${other}: both side by side`"
        @click="compare"
      >
        <IconCompare class="size-4" />
      </button>
      <button
        v-if="!window"
        class="t-icon-btn"
        aria-label="Open in a window of its own"
        title="Open in a window of its own, beside the simulation"
        @click="ProgramService.OpenWindow(plc, version).catch(fail)"
      >
        <IconWindow class="size-4" />
      </button>
      <button v-if="!window" class="t-icon-btn" aria-label="Close (Esc)" title="Close (Esc)" @click="closeEditor"><IconClose class="size-4" /></button>
    </header>
    <p v-if="message" class="m-0 shrink-0 border-0 border-b border-solid border-line bg-s1 px-3 py-1.5 text-danger" role="alert">{{ message }}</p>
    <p v-if="status?.error" class="m-0 shrink-0 border-0 border-b border-solid border-line bg-s1 px-3 py-1.5 text-danger" role="alert">
      The program stopped at {{ status.error.pos.file }}:{{ status.error.pos.line }}: {{ status.error.msg }}. Run loads it again, or Reset puts it back.
    </p>
    <ProgramDiff v-if="mode === 'diff' && project" ref="diff" :plc="project.plc" :project="project.project" :file="compareWith" @error="(m: string) => (message = m)" />
    <div v-else class="flex min-h-0 flex-1">
      <aside class="flex w-56 shrink-0 flex-col border-0 border-r border-solid border-line bg-s1" aria-label="Program">
        <div class="group flex h-9 shrink-0 items-center gap-0.5 pr-1.5 pl-3">
          <h3 class="t-section-title m-0 flex-1">Program</h3>
          <!-- As VS Code's, the explorer's buttons show while the pointer or the focus is there. -->
          <span class="flex items-center gap-0.5 opacity-0 group-focus-within:opacity-100 group-hover:opacity-100">
            <button class="t-icon-btn size-7" title="New POU" aria-label="New POU" @click="newFile('PROGRAM')"><IconAdd class="size-4" /></button>
            <button class="t-icon-btn size-7" title="New global variable list" aria-label="New global variable list" @click="newFile('GVL')">
              <IconAddList class="size-4" />
            </button>
          </span>
          <UiMenu :items="pouMenu" label="More for the program" class="size-7" />
        </div>
        <UiContextMenu :items="fileMenu" @target="(el: Element) => (fileTarget = rowOf(el)?.dataset.row ?? '')">
          <div class="min-h-0 flex-1 overflow-auto px-1 pb-2" @keydown="treeKey">
            <UiTree
              :items="pous"
              label="Program"
              @select="(name: string) => openFile(name)"
              @dblclick="(name: string) => editable(name) && startRename(name)"
              @rename="renameFile"
              @cancel="renaming = null"
            />
          </div>
        </UiContextMenu>
      </aside>
      <section class="flex min-w-0 flex-1 flex-col">
        <!-- The line under the tabs lies below them, so that the one in front covers it. -->
        <div class="relative flex h-9 shrink-0 items-stretch bg-s1 after:absolute after:inset-x-0 after:bottom-0 after:h-px after:bg-line after:content-['']">
          <UiContextMenu :items="tabMenu" @target="(el: Element) => (tabTarget = rowOf(el)?.dataset.tab ?? '')">
            <nav
              class="flex min-w-0 flex-1 [scrollbar-width:none] items-stretch overflow-x-auto overflow-y-hidden hover:[scrollbar-width:thin]"
              aria-label="Open files"
              @wheel="scrollTabs"
            >
              <div
                v-for="t in tabs"
                :key="t.name"
                :data-tab="t.name"
                class="group relative flex shrink-0 items-center border-0 border-r border-solid border-line"
                :class="
                  t.name === active
                    ? 'z-10 bg-s0 text-fg before:absolute before:inset-x-0 before:top-0 before:h-0.5 before:bg-focus'
                    : 'bg-s1 text-muted hover:bg-hover hover:text-fg'
                "
                @mousedown.middle.prevent
                @auxclick="(e: MouseEvent) => e.button === 1 && closeTab(t.name)"
              >
                <button
                  class="flex h-full cursor-default items-center gap-1.5 border-0 bg-transparent py-0 pr-1 pl-3 text-inherit focus-visible:-outline-offset-2"
                  :aria-current="t.name === active ? 'page' : undefined"
                  @click="active = t.name"
                >
                  <component :is="t.name === TASK ? IconTask : t.readOnly ? IconIO : IconProgram" class="size-3.5 text-muted" />{{ tabLabel(t.name) }}
                </button>
                <!-- A dot while it is not saved, which turns into the close button under the pointer. -->
                <button
                  class="t-icon-btn mr-1 size-6 focus-visible:-outline-offset-2"
                  :class="dirty(t) ? '' : t.name === active ? '' : 'opacity-0 group-hover:opacity-100 focus-visible:opacity-100'"
                  :aria-label="`Close ${tabLabel(t.name)}${dirty(t) ? ', not saved' : ''}`"
                  :title="dirty(t) ? 'Not saved yet (Ctrl+S or ⌘S): close' : `Close ${tabLabel(t.name)}`"
                  @click="closeTab(t.name)"
                >
                  <span v-if="dirty(t)" class="size-2 rounded-full bg-fg group-hover:hidden" />
                  <IconClose class="size-3.5" :class="dirty(t) ? 'hidden group-hover:block' : ''" />
                </button>
              </div>
            </nav>
          </UiContextMenu>
          <div class="flex shrink-0 items-center px-1.5">
            <button
              class="t-icon-btn size-7"
              :disabled="!tab || tab.readOnly"
              aria-label="Format Document (Shift+Alt+F)"
              title="Format Document (Shift+Alt+F): keywords in capitals, spaces and indentation"
              @click="format"
            >
              <IconFormat class="size-4" />
            </button>
          </div>
        </div>
        <div class="min-h-0 flex-1">
          <form v-if="tab?.name === TASK" class="flex max-w-lg flex-col gap-3 p-5" @submit.prevent="saveTask">
            <p class="m-0 text-muted">The task calls its programs in order, once every interval. The step it shows is the variable the simulation shows as the station's step.</p>
            <label class="flex flex-col gap-1">
              <span class="t-label">Programs the task calls, in order</span>
              <input v-model="task.programs" class="t-input font-mono" placeholder="PLC_PRG" spellcheck="false" />
            </label>
            <label class="flex flex-col gap-1">
              <span class="t-label">Interval</span>
              <input v-model="task.cycle" class="t-input font-mono" placeholder="T#20ms" spellcheck="false" />
            </label>
            <label class="flex flex-col gap-1">
              <span class="t-label">Step shown in the simulation</span>
              <input v-model="task.step" class="t-input font-mono" placeholder="PLC_PRG.currentStep" spellcheck="false" />
            </label>
            <button class="t-btn self-start" type="submit" :disabled="busy">Save task</button>
          </form>
          <IoList
            v-else-if="tab && isIO(tab.name)"
            ref="ioList"
            :plc="plc"
            :version="version"
            :vars="vars"
            :online="online"
            :prepared="prepared"
            @changed="ioChanged"
            @error="(m: string) => (message = m)"
          />
          <StEditor
            v-else-if="tab"
            :key="`${version}:${tab.name}`"
            v-model="tab.text"
            :read-only="tab.readOnly"
            :marks="marksOf(tab.name)"
            :monitor="online ? monitor : undefined"
            :prepared="prepared"
            :scope="scope"
            :downloads="downloads"
            :goto="tab.goto"
            :complete="suggestions"
            :place="tab.place"
            :other="project?.other ? (others[tab.name] ?? '') : null"
            :other-label="other === 'solution' ? 'The solution' : 'The start'"
            @save="save(tab)"
            @format="format"
            @prepare="prepare"
            @place="(p) => (tab!.place = p)"
          />
          <p v-else class="m-0 p-6 text-muted">Open the I/O list, the task or a POU on the left.</p>
        </div>
        <div v-if="panelOpen" class="relative max-h-[70%] shrink-0 border-0 border-t border-solid border-line" :style="{ height: `${panelHeight}px` }">
          <UiSash v-model="panelHeight" side="bottom" :min="100" :max="640" label="Height of the panel" />
          <UiTabs v-model="bottom" :tabs="bottomTabs" label="Problems and watch" class="h-full">
            <template #actions>
              <button class="t-icon-btn size-6" aria-label="Close the panel (⌘J or Ctrl+J)" title="Close the panel (⌘J or Ctrl+J)" @click="panelOpen = false">
                <IconClose class="size-4" />
              </button>
            </template>
            <template #problems>
              <p v-if="built === 'ok' && !diagnostics.length" class="m-0 text-ok">No problems in the program.</p>
              <p v-else-if="!built" class="m-0 text-muted">The program is checked as you type.</p>
              <ul class="m-0 flex list-none flex-col p-0">
                <li v-for="(d, i) in diagnostics" :key="i">
                  <button
                    class="flex w-full cursor-default items-baseline gap-2 rounded-sm border-0 bg-transparent px-1.5 py-1 text-left text-fg hover:bg-hover focus-visible:-outline-offset-2"
                    @click="jump(d)"
                  >
                    <span class="w-14 shrink-0 text-xs font-semibold" :class="d.severity === 'error' ? 'text-danger' : 'text-accent-ink'">{{ d.severity }}</span>
                    <span class="shrink-0 font-mono text-xs text-muted">{{ d.pos.file }}{{ d.pos.line ? `:${d.pos.line}:${d.pos.col}` : '' }}</span>
                    <span>{{ d.msg }}</span>
                  </button>
                </li>
              </ul>
            </template>
            <template #watch>
              <p v-if="!online" class="m-0 text-muted">Run the program to watch its variables.</p>
              <template v-else>
                <div class="mb-2 flex flex-wrap items-center gap-2">
                  <span class="flex-1 text-xs text-muted"
                    >Prepare a value here or by clicking it in the code, then write it once (Ctrl+F7) or force it (F7). Alt+F7 releases all.</span
                  >
                  <button :class="btn" :disabled="busy || !Object.keys(prepared).length" @click="writeAll">Write all</button>
                  <button :class="btn" :disabled="busy || !Object.keys(prepared).length" @click="forceAll">Force all</button>
                  <button v-if="status?.forced?.length" :class="btn" @click="release('')">Release all ({{ status.forced.length }})</button>
                </div>
                <table class="w-full border-collapse text-[13px]">
                  <thead>
                    <tr class="text-left text-xs text-muted">
                      <th class="px-1.5 py-1 font-medium">Expression</th>
                      <th class="px-1.5 py-1 font-medium">Type</th>
                      <th class="px-1.5 py-1 font-medium">Value</th>
                      <th class="px-1.5 py-1 font-medium">Prepared value</th>
                      <th class="px-1.5 py-1"><span class="sr-only">Actions</span></th>
                    </tr>
                  </thead>
                  <tbody>
                    <WatchTree :vars="vars" :depth="0" :open="open" :prepared="prepared" @toggle="toggle" @write="write" @force="force" @release="release" />
                  </tbody>
                </table>
              </template>
            </template>
          </UiTabs>
        </div>
      </section>
    </div>
    <NewPou v-model:open="adding" :plc="plc" :version="version" :kind="addingKind" @added="added" />
    <footer class="flex h-6 shrink-0 items-center gap-1 border-0 border-t border-solid border-line bg-s1 px-1.5 text-xs text-muted">
      <span class="flex items-center gap-1.5 px-1.5" :title="status?.endpoint ? `OPC UA ${status.endpoint}` : ''">
        <span class="size-1.5 rounded-full" :class="lamp" />{{ stateLabel }}<template v-if="online"> · {{ status?.cycles }} cycles</template>
      </span>
      <button v-if="online && !status?.connected" :class="statusBtn" :disabled="busy" title="Connect the simulation to this PLC over OPC UA" @click="connect">
        <IconLink class="size-3.5" />Connect the simulation
      </button>
      <span v-else-if="status?.connected" class="px-1.5">Simulation connected</span>
      <span v-if="solution" class="px-1.5 text-accent-ink">Solution</span>
      <span class="flex-1" />
      <button
        :class="statusBtn"
        :title="panelOpen && bottom === 'problems' ? 'Hide the panel (⌘J or Ctrl+J)' : 'Show the problems'"
        @click="panelOpen && bottom === 'problems' ? (panelOpen = false) : showPanel('problems')"
      >
        <template v-if="!diagnostics.length">No problems</template>
        <template v-else>
          <span v-if="errors" class="text-danger">{{ errors }} {{ errors === 1 ? 'error' : 'errors' }}</span>
          <template v-if="errors && warnings">, </template>
          <span v-if="warnings">{{ warnings }} {{ warnings === 1 ? 'warning' : 'warnings' }}</span>
        </template>
      </button>
      <span v-if="lineCol" class="px-1.5">{{ lineCol }}</span>
      <span class="truncate px-1.5" :title="project?.folder">Saved in the project file</span>
    </footer>
  </div>
</template>
