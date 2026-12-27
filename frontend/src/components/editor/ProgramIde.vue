<script setup lang="ts">
import { ask, choose } from '../../state/ask'
import { computed, nextTick, onMounted, onUnmounted, reactive, ref, watch } from 'vue'
import { ProgramService, Service } from '../../../bindings/github.com/toblu96/taktwin/internal/simapp'
import type { EditorState, ProgramProject, ProgramStation, ProgramStatus } from '../../../bindings/github.com/toblu96/taktwin/internal/simapp/models'
import type { Diagnostic, WatchVar } from '../../../bindings/github.com/toblu96/taktwin/st/models'
import { router } from '../../router'
import { putBack } from '../../state/original'
import { followStation, programmingAt, project as openProject } from '../../state/sim'
import SaveStatus from '../shell/SaveStatus.vue'
import MentorButton from '../mentor/MentorButton.vue'
import MentorCorner from '../mentor/MentorCorner.vue'
import MentorFoot from '../mentor/MentorFoot.vue'
import { openAt, reviewAsked, type Tool } from '../../state/mentor'
import { checkState, startCheck } from '../../state/check'
import TitleBar from '../shell/TitleBar.vue'
import UiChoiceMenu from '../../ui/UiChoiceMenu.vue'
import { versionIcons, versionOptions } from './versions'
import UiMenu, { type MenuEntry } from '../../ui/UiMenu.vue'
import UiPanel from '../../ui/UiPanel.vue'
import UiPanelHeader from '../../ui/UiPanelHeader.vue'
import UiContextMenu from '../../ui/UiContextMenu.vue'
import NewPou from './NewPou.vue'
import UiTabs from '../../ui/UiTabs.vue'
import UiTree, { type TreeRow } from '../../ui/UiTree.vue'
import UiButton from '../../ui/UiButton.vue'
import UiIconButton from '../../ui/UiIconButton.vue'
import UiMessage from '../../ui/UiMessage.vue'
import ExpressionField, { type ExpressionName } from '../exercise/ExpressionField.vue'
import { complete, parseUnit } from './complete'
import StEditor from './StEditor.vue'
import ProgramDiff from './ProgramDiff.vue'
import IoList from './IoList.vue'
import WatchTree from './WatchTree.vue'
import HelpPanel from './HelpPanel.vue'
import ReviewPanel from './ReviewPanel.vue'
import { useReview } from './review'
import type { Finding } from '../../../bindings/github.com/toblu96/taktwin/internal/review'
import { loadLibrary, topicAt, type Topic } from './library'
import { useValues } from './values'
import IconRun from '~icons/fluent/play-16-filled'
import IconStop from '~icons/fluent/stop-16-filled'
import IconReset from '~icons/fluent/arrow-counterclockwise-16-regular'
import IconFormat from '~icons/fluent/text-align-left-16-regular'
import IconFix from '~icons/fluent/wand-16-regular'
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
import IconPanel from '~icons/fluent/panel-bottom-20-regular'
import IconRunAll from '~icons/fluent/play-multiple-16-regular'
import IconCollapse from '~icons/fluent/arrow-collapse-all-16-regular'
import IconExpand from '~icons/fluent/arrow-expand-all-16-regular'
import IconSave from '~icons/fluent/save-16-regular'
import IconHelp from '~icons/fluent/question-circle-16-regular'
import { injectLayer, onLayerKey } from '../../ui/modal'
import { stored } from '../../ui/stored'
import { Clipboard } from '@wailsio/runtime'

let keysOff: (() => void) | undefined

// The programming tool of a station's PLCs, laid out as VS Code is: a title bar with Run, Stop
// and Reset, the station's PLCs on the left, each as a root as a folder is in VS Code, with its
// I/O list, its task and the programs the task calls, and its POUs, an editor for each open one
// in tabs, a panel with the problems and the variables watched online, and a status bar. Its
// parts are sections on the ground, apart by gaps, as VS Code's are. Run, Stop and Reset are
// for the PLC of the tab in front. Run saves, loads the program into the app's soft PLC when it
// changed, connects the simulation and runs it; Build (F11) and Download (Alt+F8) are still there
// as keys. It opens again as it was left in the project, with the same files open and the same
// one in front. It is a sheet over the page, or a window of its own.
//
// It is the one editor of every program. On an exercise, its author has two versions of each,
// the start that students get and the solution that stays with them; the title bar switches
// between them, and Compare opens a tab with both side by side. The solution has an amber edge,
// as the I/O test marks its mode, so that it is never taken for what students get.
const props = defineProps<{ plc: string; window?: boolean; version?: string; mode?: 'edit' | 'diff' }>()
const emit = defineEmits<{ close: [] }>()

const version = ref(props.version || 'start')
const other = computed(() => (version.value === 'solution' ? 'start' : 'solution'))
const diff = ref<InstanceType<typeof ProgramDiff> | null>(null)

// An open tab: a file of a PLC's program, its task, or, with diff, a file of both versions
// side by side.
interface Tab {
  plc: string
  name: string
  diff?: boolean
  text: string
  saved: string
  readOnly: boolean
  goto: { line: number; col: number; n: number } | null
  place: { cursor: number; top: number } | null
}

// The program of one PLC, with what the editor knows of it.
interface Prog {
  id: string
  name: string
  project: ProgramProject | null
  status: ProgramStatus | null
  diagnostics: Diagnostic[]
  built: 'ok' | 'failed' | ''
  // Whether the files have changed since the program running was loaded from them.
  stale: boolean
  vars: WatchVar[]
  prepared: Record<string, string>
  task: { programs: string; cycle: string; step: string }
  downloads: number
  // The text of every file as saved, for completion across the program, and of the other
  // version, for the editor to mark the lines that differ.
  sources: Record<string, string>
  others: Record<string, string>
  // Whether the programs differ from the project's original, so that they can be put back.
  changedFromOriginal: boolean
  // Whether its root, and its task, are open in the tree.
  open: boolean
  taskOpen: boolean
}

// The task is a tab of its own, as the I/O list is, though it is no file.
const TASK = ':task'
// The I/O list is a table, not a file to type in, though the program sees it as one.
const IO_FILE = 'IO.st'
const SOFT = 'soft'

const station = ref<ProgramStation | null>(null)
const progs = reactive<Record<string, Prog>>({})
const tabs = ref<Tab[]>([])
const active = ref('')
const message = ref('')
// editMessage is set while the message is about the file being edited, as Format Document's
// is: changing the file clears it.
const editMessage = ref(false)
watch(message, () => (editMessage.value = false), { flush: 'sync' })
const busy = ref(false)
// The PLC chosen in the tree when no tab of it is in front.
const focusPlc = ref('')
// The panel below the editor, its tab, whether it is open and how high, the same in every
// program and kept between starts.
const bottom = ref<'problems' | 'watch'>('problems')
const panelOpen = stored('program.panel', true)
const panelHeight = stored('program.panelHeight', 240)
const treeWidth = stored('program.treeWidth', 240)
// The help on the right, whether it is open and how wide, the same in every program.
const helpOpen = stored('program.help', false)
const helpWidth = stored('program.helpWidth', 400)
const help = ref<InstanceType<typeof HelpPanel> | null>(null)
const editor = ref<InstanceType<typeof StEditor> | null>(null)
const open = reactive(new Set<string>())
// The New POU dialog, the PLC it is for and the kind it starts with.
const adding = ref(false)
const addingPlc = ref('')
const addingKind = ref('PROGRAM')
// The row being renamed in the tree, and what is wrong with the name typed.
const renaming = ref<string | null>(null)
const renameProblem = ref('')

const keyOf = (t: { plc: string; name: string; diff?: boolean }) => `${t.plc}/${t.name}${t.diff ? '#diff' : ''}`
// A row of the tree: "plc:<id>" for a PLC, "<id>/<file>" for a file, "<id>/:call:<program>" for
// a program the task calls.
function parseKey(key: string) {
  const at = key.indexOf('/')
  const name = key.slice(at + 1).replace(/#diff$/, '')
  return { plc: key.slice(0, at), name, diff: key.endsWith('#diff') }
}

// The PLC the editor was opened for, the station's first for "".
const home = computed(() => props.plc || station.value?.plcs?.[0]?.id || '')
const tab = computed(() => tabs.value.find((t) => keyOf(t) === active.value) ?? null)
// An edit clears a message about the file in front, which no longer holds.
watch(
  () => tab.value?.text,
  () => {
    if (editMessage.value) message.value = ''
  },
)
// The PLC whose program is in front: Run, Stop, the status bar and Watch are its.
const cur = computed(() => tab.value?.plc ?? (focusPlc.value || home.value))
const prog = computed<Prog | null>(() => progs[cur.value] ?? null)
const project = computed(() => prog.value?.project ?? null)
const status = computed(() => prog.value?.status ?? null)
const plcList = computed(() => station.value?.plcs ?? [])
const many = computed(() => plcList.value.length > 1)
const nameOf = (plc: string) => plcList.value.find((p) => p.id === plc)?.name ?? plc
const isIO = (plc: string, name: string) => name === IO_FILE && !!progs[plc]?.project?.usesIO
const baseLabel = (plc: string, name: string) => (name === TASK ? 'Task' : isIO(plc, name) ? 'I/O' : name.replace(/\.st$/, ''))
// A tab says which PLC it is of where another PLC has a tab of the same name, as VS Code says
// which folder.
const tabLabel = (t: Tab) => {
  const base = baseLabel(t.plc, t.name)
  const twin = tabs.value.some((o) => o.plc !== t.plc && baseLabel(o.plc, o.name) === base)
  return { base, where: twin ? nameOf(t.plc) : '', compare: t.diff ? 'Start ↔ Solution' : '' }
}
const tabTitle = (t: Tab) => {
  const l = tabLabel(t)
  return [l.base, l.compare, many.value ? nameOf(t.plc) : ''].filter(Boolean).join(' · ')
}
const ioList = ref<InstanceType<typeof IoList> | null>(null)
const dirty = (t: Tab) => !t.diff && t.text !== t.saved
const online = computed(() => !!status.value?.loaded)
// The code shows its variables' values only while the program runs, so that stopped, to change
// it, the code is as it is written.
const running = computed(() => status.value?.state === 'running')

function fail(e: unknown) {
  message.value = (e as Error).message ?? String(e)
}

function blank(id: string, name: string): Prog {
  return {
    id,
    name,
    project: null,
    status: null,
    diagnostics: [],
    built: '',
    stale: false,
    vars: [],
    prepared: {},
    task: { programs: '', cycle: '', step: '' },
    downloads: 0,
    sources: {},
    others: {},
    changedFromOriginal: false,
    open: true,
    taskOpen: false,
  }
}

// The PLCs with a program here: those that run in the soft PLC, and the one it was opened for.
const programmed = () => plcList.value.filter((p) => p.mode === SOFT || p.id === home.value)

async function load() {
  try {
    station.value = await ProgramService.Station()
    const list = programmed()
    for (const k of Object.keys(progs)) if (!list.some((p) => p.id === k)) delete progs[k]
    for (const p of list) {
      progs[p.id] ??= blank(p.id, p.name)
      progs[p.id].name = p.name
      await loadProg(progs[p.id])
    }
    if (!restored) await restore()
  } catch (e) {
    fail(e)
  }
}

async function loadProg(g: Prog) {
  g.project = await ProgramService.Open(g.id, version.value)
  g.status = g.project.status
  g.task.programs = (g.project.meta.programs ?? []).join(', ')
  g.task.cycle = g.project.meta.cycle
  g.task.step = g.project.meta.step ?? ''
  await loadSources(g)
  await checkOriginal(g)
  await checkStale(g)
}

// checkStale asks whether what the soft PLC runs is older than the files, after they changed.
async function checkStale(g: Prog) {
  try {
    g.stale = await ProgramService.Changed(g.id, version.value)
  } catch {
    g.stale = false
  }
}

async function makeTab(g: Prog, name: string, place: Tab['place'] = null): Promise<Tab | null> {
  if (name === TASK) return { plc: g.id, name, text: '', saved: '', readOnly: true, goto: null, place: null }
  try {
    const text = await ProgramService.ReadFile(g.id, version.value, name)
    const file = g.project?.files?.find((f) => f.name === name)
    return { plc: g.id, name, text, saved: text, readOnly: !!file?.readOnly, goto: null, place }
  } catch (e) {
    fail(e)
    return null
  }
}

// restore opens the files that were open when the tool was last left in this project, each
// PLC's as it left them, with the one in front and the place in each; or the main program of the
// PLC it was opened for, the first time. The tabs of another version, open before, give way to
// them at once, so that nothing jumps.
async function restore() {
  const fresh: Tab[] = []
  let front = ''
  for (const g of Object.values(progs)) {
    let state: EditorState | null = null
    try {
      state = await ProgramService.EditorState(g.id, version.value)
    } catch {
      // Without one, it starts as new.
    }
    const names = new Set((g.project?.files ?? []).map((f) => f.name))
    names.add(TASK)
    const openNames = (state?.open ?? []).filter((n) => names.has(n))
    if (!openNames.length && g.id === home.value) openNames.push('PLC_PRG.st')
    for (const name of openNames) {
      const t = await makeTab(g, name, state?.places?.[name] ?? null)
      if (t) fresh.push(t)
    }
    if (g.id === home.value && state?.active) front = keyOf({ plc: g.id, name: state.active })
  }
  tabs.value = fresh
  const first = fresh.find((t) => t.plc === home.value) ?? fresh[0]
  active.value = fresh.some((t) => keyOf(t) === front) ? front : first ? keyOf(first) : ''
  restored = true
}

// Where the tool is, kept for each PLC for the next time, shortly after it changes.
let restored = false
let stateTimer = 0
watch(
  () => [tabs.value.map((t) => [keyOf(t), t.place?.cursor, t.place?.top]), active.value],
  () => {
    if (!restored) return
    window.clearTimeout(stateTimer)
    stateTimer = window.setTimeout(() => {
      for (const g of Object.values(progs)) {
        const own = tabs.value.filter((t) => t.plc === g.id && !t.diff)
        const front = tab.value?.plc === g.id && !tab.value.diff ? tab.value.name : (own[own.length - 1]?.name ?? '')
        const places = Object.fromEntries(own.filter((t) => t.place).map((t) => [t.name, t.place!]))
        void ProgramService.SetEditorState(g.id, version.value, { open: own.map((t) => t.name), active: front, places }).catch(() => undefined)
      }
    }, 400)
  },
  { deep: true },
)

async function refreshFiles(g: Prog) {
  try {
    g.project = await ProgramService.Open(g.id, version.value)
    await loadSources(g)
    await checkOriginal(g)
  } catch (e) {
    fail(e)
  }
}

async function loadSources(g: Prog) {
  const names = new Set((g.project?.files ?? []).map((f) => f.name))
  for (const k of Object.keys(g.sources)) if (!names.has(k)) delete g.sources[k]
  for (const name of names) g.sources[name] = await ProgramService.ReadFile(g.id, version.value, name)
  for (const k of Object.keys(g.others)) delete g.others[k]
  if (g.project?.other) for (const name of names) g.others[name] = await ProgramService.ReadFile(g.id, other.value, name).catch(() => '')
}

async function checkOriginal(g: Prog) {
  try {
    const o = await Service.Original()
    g.changedFromOriginal = !!o.at && (o.programs ?? []).includes(g.project?.plc ?? '')
  } catch {
    g.changedFromOriginal = false
  }
}

// suggestions lists what fits at the cursor of the open file, from what every file of its PLC
// declares, open ones as they are typed.
function suggestions(text: string, offset: number) {
  const t = tab.value
  const g = t ? progs[t.plc] : null
  if (!t || !g) return null
  const units = Object.keys(g.sources)
    .filter((f) => f !== t.name)
    .map((f) => parseUnit(f, tabs.value.find((x) => x.plc === t.plc && x.name === f && !x.diff)?.text ?? g.sources[f]))
  units.push(parseUnit(t.name, text))
  return complete(units, t.name, text, offset)
}

// activate brings a tab to the front. Leaving a comparison saves what was typed there, and the
// file's own tab takes it.
async function activate(key: string) {
  if (key === active.value) return
  const was = tab.value
  if (was?.diff) await leaveDiff(was)
  active.value = key
}

async function leaveDiff(t: Tab) {
  try {
    await diff.value?.save()
  } catch (e) {
    fail(e)
  }
  const own = tabs.value.find((x) => x.plc === t.plc && x.name === t.name && !x.diff)
  if (own && !dirty(own)) own.text = own.saved = await ProgramService.ReadFile(t.plc, version.value, t.name).catch(() => own.saved)
}

async function openFile(plc: string, name: string, place: Tab['place'] = null) {
  const g = progs[plc]
  if (!g) return
  if (!tabs.value.some((t) => t.plc === plc && t.name === name && !t.diff)) {
    const t = await makeTab(g, name, place)
    if (!t) return
    tabs.value.push(t)
  }
  await activate(keyOf({ plc, name }))
}

// openDiff opens a file of both versions side by side, in a tab of its own, saving its own tab
// first.
async function openDiff(plc: string, name: string) {
  const own = tabs.value.find((t) => t.plc === plc && t.name === name && !t.diff)
  try {
    if (own) await save(own)
  } catch (e) {
    fail(e)
    return
  }
  if (!tabs.value.some((t) => t.plc === plc && t.name === name && t.diff)) {
    const at = own ? tabs.value.indexOf(own) + 1 : tabs.value.length
    tabs.value.splice(at, 0, { plc, name, diff: true, text: '', saved: '', readOnly: true, goto: null, place: null })
  }
  await activate(keyOf({ plc, name, diff: true }))
}

const closeTab = (key: string) => closeTabs([key])

// closeTabs closes some tabs, asking first whether to save those with changes. The one in front
// goes to its neighbour, as VS Code does.
async function closeTabs(keys: string[]) {
  const unsaved = tabs.value.filter((t) => keys.includes(keyOf(t)) && dirty(t))
  if (unsaved.length) {
    const which = unsaved.length === 1 ? tabLabel(unsaved[0]).base : `${unsaved.length} files`
    const answer = await choose({ title: `Save the changes to ${which}?`, text: 'They are lost if you close without saving.', actions: ['Save', "Don't save"] })
    if (answer === null) return
    if (answer === 'Save') for (const t of unsaved) await save(t)
  }
  if (tab.value?.diff && keys.includes(active.value)) await leaveDiff(tab.value)
  const i = tabs.value.findIndex((x) => keyOf(x) === active.value)
  tabs.value = tabs.value.filter((x) => !keys.includes(keyOf(x)))
  if (keys.includes(active.value)) {
    const next = tabs.value[Math.min(Math.max(i, 0), tabs.value.length - 1)]
    active.value = next ? keyOf(next) : ''
  }
}

// The menu of the tab that was right-clicked.
function tabMenu(el: Element): MenuEntry[] {
  const key = rowOf(el)?.dataset.tab ?? ''
  const at = tabs.value.findIndex((t) => keyOf(t) === key)
  if (at < 0) return []
  const all = tabs.value.map(keyOf)
  const others = all.filter((k) => k !== key)
  const right = all.slice(at + 1)
  const saved = tabs.value.filter((t) => !dirty(t)).map(keyOf)
  return [
    { label: 'Close', shortcut: 'Middle click', run: () => void closeTabs([key]) },
    { label: 'Close others', disabled: !others.length, run: () => void closeTabs(others) },
    { label: 'Close to the right', disabled: !right.length, run: () => void closeTabs(right) },
    { label: 'Close saved', disabled: !saved.length, run: () => void closeTabs(saved) },
    { label: 'Close all', run: () => void closeTabs(all) },
  ]
}
const rowOf = (el: Element | null) => el?.closest<HTMLElement>('[data-row], [data-tab]')

// The wheel scrolls the tabs sideways, as VS Code's do.
function scrollTabs(e: WheelEvent) {
  const el = e.currentTarget as HTMLElement
  if (Math.abs(e.deltaX) > Math.abs(e.deltaY)) return
  el.scrollLeft += e.deltaY
  e.preventDefault()
}

async function save(t: Tab) {
  const g = progs[t.plc]
  if (t.readOnly || !dirty(t) || !g?.project) return
  // Into the project the tab comes from, also if the simulation has changed station since.
  await ProgramService.SaveFile(g.project.project, g.project.plc, version.value, t.name, t.text)
  t.saved = t.text
  g.sources[t.name] = t.text
  void checkOriginal(g)
  void checkStale(g)
}

// Whether anything open here is not in the project yet.
const unsaved = computed(() => tabs.value.some(dirty) || (!!tab.value?.diff && !!diff.value?.unsaved()))

async function saveAll() {
  for (const t of tabs.value) await save(t)
  if (tab.value?.diff) await diff.value?.save()
}

// closeEditor closes the tool, asking first whether to save what is not saved yet.
async function closeEditor() {
  if (unsaved.value) {
    const answer = await choose({ title: 'Save the changes before closing?', text: 'Files of the program have changes that are not saved yet.', actions: ['Save', "Don't save"] })
    if (answer === null) return
    if (answer === 'Save') await saveAll()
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
    if (editMessage.value) message.value = ''
  } catch {
    message.value = 'Format Document needs code without syntax errors: Problems lists them.'
    editMessage.value = true
    showPanel('problems')
  }
}

// fixAll mends the mistakes of the file in front that the compiler knows how to mend, such as
// a ; missing at the end of a line, as one change that Undo takes back.
async function fixAll() {
  const t = tab.value
  if (!t || t.readOnly) return
  try {
    const r = await ProgramService.FixAll(t.name, t.text)
    if (r.fixed) t.text = r.text
  } catch (e) {
    fail(e)
  }
}

// run does one of the toolbar's actions for a PLC, saving first where the program is compiled.
async function run(g: Prog | null, what: (g: Prog) => Promise<unknown>, saveFirst = false) {
  if (busy.value || !g) return
  busy.value = true
  message.value = ''
  try {
    if (saveFirst) await saveAll()
    await what(g)
    g.status = await ProgramService.Status(g.id)
  } catch (e) {
    fail(e)
  } finally {
    busy.value = false
  }
}

function showBuild(g: Prog, r: { ok: boolean; diagnostics: Diagnostic[] | null }) {
  g.diagnostics = r.diagnostics ?? []
  g.built = r.ok ? 'ok' : 'failed'
  if (!r.ok || g.diagnostics.length) showPanel('problems')
}

function showPanel(which: 'problems' | 'watch') {
  bottom.value = which
  panelOpen.value = true
}

// Each program is checked as it is typed, without saving, so that mistakes are underlined.
const checkTimers: Record<string, number> = {}
async function checkNow(g: Prog) {
  const texts = Object.fromEntries(tabs.value.filter((t) => t.plc === g.id && !t.readOnly && !t.diff).map((t) => [t.name, t.text]))
  try {
    const r = await ProgramService.Check(g.id, version.value, texts)
    g.diagnostics = r.diagnostics ?? []
    g.built = r.ok ? 'ok' : 'failed'
  } catch {
    // A station that is changing is checked again with the next change.
  }
}
watch(
  () => tabs.value.map((t) => `${t.plc}\n${t.text}`),
  (now, before) => {
    const changed = new Set(now.filter((x) => !before?.includes(x)).map((x) => x.slice(0, x.indexOf('\n'))))
    for (const id of changed) {
      const g = progs[id]
      if (!g) continue
      window.clearTimeout(checkTimers[id])
      checkTimers[id] = window.setTimeout(() => void checkNow(g), 500)
    }
  },
)

// A name changed in the I/O list is what the code sees next, and is checked against.
async function ioChanged(g: Prog) {
  try {
    const text = await ProgramService.ReadFile(g.id, version.value, IO_FILE)
    g.sources[IO_FILE] = text
    const t = tabs.value.find((x) => x.plc === g.id && x.name === IO_FILE && !x.diff)
    if (t) t.text = t.saved = text
  } catch (e) {
    fail(e)
  }
  void checkOriginal(g)
  void checkStale(g)
  await checkNow(g)
}

const build = () => run(prog.value, async (g) => showBuild(g, await ProgramService.Build(g.id, version.value)), true)

// Download builds, loads the program into the soft PLC, stopped, and connects the simulation to
// it: Alt+F8.
const download = () =>
  run(
    prog.value,
    async (g) => {
      const r = await ProgramService.Download(g.id, version.value)
      showBuild(g, r)
      if (!r.ok) return
      g.downloads++
      const s = await ProgramService.Status(g.id)
      if (!s.connected) await ProgramService.Connect(g.id)
      await checkStale(g)
    },
    true,
  )

// Run saves, loads the program if it changed since it was loaded, connects the simulation and
// runs: one step from any state (F5).
const runPlc = (g: Prog | null) =>
  run(
    g,
    async (g) => {
      const r = await ProgramService.RunLatest(g.id, version.value)
      showBuild(g, r)
      if (r.loaded) g.downloads++
      await checkStale(g)
    },
    true,
  )
const start = () => runPlc(prog.value)
// Run all and Stop all, at the top of the tree, act on every PLC the station runs in the soft PLC.
const softPlcs = () => Object.values(progs).filter((g) => plcList.value.some((p) => p.id === g.id && p.mode === SOFT))
async function runAll() {
  for (const g of softPlcs()) if (g.status?.state !== 'running' || g.stale) await runPlc(g)
}
async function stopAll() {
  for (const g of softPlcs()) if (g.status?.state === 'running') await stopPlc(g)
}
const anyRuns = computed(() => softPlcs().some((g) => g.status?.state === 'running'))
const allRun = computed(() => softPlcs().every((g) => g.status?.state === 'running' && !g.stale))
const stationMenu = computed<MenuEntry[]>(() => [
  { label: 'Run all', icon: IconRunAll, disabled: busy.value || !softPlcs().length || allRun.value, run: () => void runAll() },
  { label: 'Stop all', icon: IconStop, disabled: busy.value || !anyRuns.value, run: () => void stopAll() },
  {},
  { label: 'Save all', icon: IconSave, disabled: !tabs.value.some(dirty), run: () => void saveAll() },
  { label: anyOpen.value ? 'Collapse all' : 'Expand all', icon: anyOpen.value ? IconCollapse : IconExpand, run: foldAll },
])
// Collapse all closes every PLC and task while any is open; with all closed, it becomes Expand
// all, which opens every PLC and its task.
const anyOpen = computed(() => Object.values(progs).some((g) => g.open))
function foldAll() {
  const open = !anyOpen.value
  for (const g of Object.values(progs)) {
    g.open = open
    g.taskOpen = open
  }
}
const stopPlc = (g: Prog | null) => run(g, (g) => ProgramService.Stop(g.id))
const stop = () => stopPlc(prog.value)
const reset = () => run(prog.value, (g) => ProgramService.Reset(g.id, true))
const connect = () => run(prog.value, (g) => ProgramService.Connect(g.id))

async function jump(plc: string, d: Diagnostic) {
  if (!d.pos.file || d.pos.file === 'task') {
    await openFile(plc, TASK)
    return
  }
  await goTo(plc, d.pos.file, d.pos.line, d.pos.col)
}
async function goTo(plc: string, file: string, line: number, col = 1) {
  await openFile(plc, file)
  const t = tabs.value.find((x) => x.plc === plc && x.name === file && !x.diff)
  if (t) t.goto = { line, col, n: (t.goto?.n ?? 0) + 1 }
}

const marksOf = (t: Tab) =>
  (progs[t.plc]?.diagnostics ?? [])
    .filter((d) => d.pos.file === t.name)
    .map((d) => ({ line: d.pos.line, col: d.pos.col, severity: d.severity as string, msg: d.msg, fix: d.fix ?? undefined }))

// fixable counts the mistakes of the file in front that the compiler knows how to mend.
const fixable = computed(() => (tab.value && !tab.value.readOnly ? marksOf(tab.value).filter((m) => m.fix).length : 0))

// Every PLC's problems, each with its PLC.
const problems = computed(() => Object.values(progs).flatMap((g) => g.diagnostics.map((d) => ({ plc: g.id, d }))))
const anyBuilt = computed(() => Object.values(progs).some((g) => g.built))
const allOk = computed(() => Object.values(progs).every((g) => g.built !== 'failed'))

// The variables of the PLC in front that have a value of their own, by their path, to show in
// the code.
const vars = computed(() => prog.value?.vars ?? [])
const { scope, monitor } = useValues(tab, vars)

const prepared = computed(() => prog.value?.prepared ?? {})
function prepare(path: string, value: string | null) {
  const p = prog.value?.prepared
  if (!p) return
  if (value === null) delete p[path]
  else p[path] = value
}

// writeAll writes every prepared value once (Ctrl+F7), forceAll forces them (F7).
const writeAll = () => applyAll(ProgramService.Write)
const forceAll = () => applyAll(ProgramService.Force)
async function applyAll(how: (plc: string, path: string, value: string) => Promise<void>) {
  const list = Object.entries(prepared.value)
  if (!list.length) return
  await run(prog.value, async (g) => {
    for (const [path, value] of list) {
      await how(g.id, path, value)
      delete g.prepared[path]
    }
  })
}

async function write(path: string) {
  await run(prog.value, (g) => ProgramService.Write(g.id, path, g.prepared[path] ?? ''))
  delete prog.value?.prepared[path]
}

async function force(path: string) {
  await run(prog.value, (g) => ProgramService.Force(g.id, path, g.prepared[path] ?? ''))
  delete prog.value?.prepared[path]
}

const release = (path: string) => run(prog.value, (g) => ProgramService.Release(g.id, path))

function toggle(path: string) {
  if (open.has(path)) open.delete(path)
  else open.add(path)
}

const kindLabel: Record<string, string> = { PROGRAM: 'PRG', FUNCTION_BLOCK: 'FB', FUNCTION: 'FUN', GVL: 'GVL', TYPE: 'DUT', EMPTY: '—' }
const kindIcon: Record<string, typeof IconProgram> = { PROGRAM: IconProgram, FUNCTION_BLOCK: IconBlock, FUNCTION: IconFunction, GVL: IconGlobal, TYPE: IconType }

const lampOf = (s: ProgramStatus | null | undefined) => (s?.state === 'running' ? 'bg-ok' : s?.state === 'failed' ? 'bg-danger' : s?.loaded ? 'bg-accent' : 'bg-faint')
const stateOf = (s: ProgramStatus | null | undefined) => {
  if (!s?.loaded) return 'No program loaded'
  return { running: 'Running', stopped: 'Stopped', failed: 'Stopped on an error' }[s.state] ?? s.state
}

// The station's PLCs as roots, as VS Code shows the folders of a workspace: each with its I/O
// list, its task and the programs the task calls, as CODESYS shows a task, and its POUs. A PLC
// whose program is elsewhere, on a real PLC, is greyed.
const tree = computed<TreeRow[]>(() => {
  const rows: TreeRow[] = []
  for (const p of plcList.value) {
    const g = progs[p.id]
    const root = `plc:${p.id}`
    rows.push({
      key: root,
      label: p.name,
      strong: true,
      lamp: g ? lampOf(g.status) : 'bg-faint',
      children: !!g,
      open: !!g?.open,
      quiet: !g,
      // What is done with this PLC alone, at its row; what is done with all is at the top.
      actions: g
        ? [
            { label: `New POU in ${p.name}`, icon: IconAdd, run: () => newFile(p.id, 'PROGRAM') },
            { label: `New global variable list in ${p.name}`, icon: IconAddList, run: () => newFile(p.id, 'GVL') },
          ]
        : undefined,
      menu: g ? plcMenu(g) : undefined,
      menuLabel: `More for ${p.name}`,
      // The lamp says whether it runs, and the title says it in words.
      hint: g ? '' : p.mode === 'none' ? 'not set up' : 'real PLC',
      title: g
        ? `${p.name}: its program, run in the soft PLC (${g.status?.state === 'running' ? 'running' : g.status?.loaded ? 'stopped' : 'not loaded'})`
        : p.mode === 'none'
          ? `${p.name} is not set up yet: choose the soft PLC in its panel to write its program here`
          : `${p.name} is a real PLC: its program is written where it runs`,
    })
    if (!g?.open) continue
    const files = g.project?.files ?? []
    const fileRow = (f: (typeof files)[number]): TreeRow => {
      const key = `${p.id}/${f.name}`
      return {
        key,
        label: baseLabel(p.id, f.name),
        depth: 1,
        parent: root,
        icon: f.readOnly ? IconIO : (kindIcon[f.kind] ?? IconProgram),
        hint: f.kind === 'IO' ? '' : f.readOnly ? 'I/O' : (kindLabel[f.kind] ?? f.kind),
        selected: !!tab.value && tab.value.plc === p.id && tab.value.name === f.name,
        editing: renaming.value === key,
        problem: renaming.value === key ? renameProblem.value : '',
      }
    }
    // The I/O list first, then the task, then the POUs.
    for (const f of files.filter((f) => f.readOnly)) rows.push(fileRow(f))
    const calls = g.project?.meta.programs ?? []
    rows.push({
      key: `${p.id}/${TASK}`,
      label: 'Task',
      depth: 1,
      parent: root,
      icon: IconTask,
      children: calls.length > 0,
      open: g.taskOpen,
      hint: g.project?.meta.cycle.replace(/^T#/i, '') ?? '',
      selected: tab.value?.plc === p.id && tab.value.name === TASK,
    })
    if (g.taskOpen) calls.forEach((c, i) => rows.push({ key: `${p.id}/:call:${c}`, label: `${i + 1} · ${c}`, depth: 2, parent: `${p.id}/${TASK}`, quiet: true }))
    for (const f of files.filter((f) => !f.readOnly)) rows.push(fileRow(f))
  }
  return rows
})
const ordinal = (n: number) => (n === 1 ? 'first' : n === 2 ? 'second' : n === 3 ? 'third' : `${n}th`)

function selectRow(key: string) {
  if (key.startsWith('plc:')) {
    const id = key.slice(4)
    const g = progs[id]
    if (!g) return
    focusPlc.value = id
    g.open = !g.open
    return
  }
  const { plc, name } = parseKey(key)
  if (name.startsWith(':call:')) {
    const file = callFile(plc, name.slice(6))
    if (file) void openFile(plc, file)
    return
  }
  void openFile(plc, name)
}

// The file of a program the task calls, by its name.
const callFile = (plc: string, program: string) => progs[plc]?.project?.files?.find((f) => f.name.replace(/\.st$/, '').toLowerCase() === program.toLowerCase())?.name

function toggleRow(key: string, to: boolean) {
  if (key.startsWith('plc:')) {
    const g = progs[key.slice(4)]
    if (g) g.open = to
    return
  }
  const { plc, name } = parseKey(key)
  if (name === TASK && progs[plc]) progs[plc].taskOpen = to
}

// What can be done with a row of the tree, from its right-click menu, Shift+F10, or keys: F2
// renames and Delete deletes a file, as in VS Code. A PLC's menu has what is done with its
// program as a whole.
const editable = (plc: string, name: string) => !!progs[plc]?.project?.files?.some((f) => f.name === name && !f.readOnly)
function fileMenu(el: Element): MenuEntry[] {
  const key = rowOf(el)?.dataset.row ?? ''
  if (!key) return []
  if (key.startsWith('plc:')) return plcMenu(progs[key.slice(4)] ?? null)
  const { plc, name } = parseKey(key)
  if (name.startsWith(':call:')) {
    const file = callFile(plc, name.slice(6))
    return file ? [{ label: `Open ${name.slice(6)}`, icon: IconOpen, run: () => void openFile(plc, file) }] : []
  }
  const openIt = { label: 'Open', icon: IconOpen, run: () => void openFile(plc, name) }
  if (!editable(plc, name)) return [openIt]
  const base = name.replace(/\.st$/, '')
  return [
    openIt,
    { label: 'Rename', icon: IconRename, shortcut: 'F2', run: () => startRename(key) },
    { label: 'Duplicate', icon: IconDuplicate, run: () => void duplicateFile(plc, name) },
    { label: 'Copy name', icon: IconCopy, run: () => void copyName(base) },
    ...(progs[plc]?.project?.versions ? [{ label: `Compare with the ${other.value}`, icon: IconCompare, run: () => void openDiff(plc, name) }] : []),
    {},
    { label: 'Delete…', icon: IconDelete, shortcut: 'Delete', danger: true, run: () => void removeFile(plc, name) },
  ]
}

// What is done with a PLC's program as a whole: running it, new files, and loading or putting
// back its programs.
function plcMenu(g: Prog | null): MenuEntry[] {
  if (!g) return []
  const runs = g.status?.state === 'running'
  return [
    { label: 'Run', icon: IconRun, shortcut: g.id === cur.value ? 'F5' : undefined, disabled: busy.value || (runs && !g.stale), run: () => void runPlc(g) },
    { label: 'Stop', icon: IconStop, disabled: busy.value || !runs, run: () => void stopPlc(g) },
    {},
    { label: 'New POU…', icon: IconAdd, run: () => newFile(g.id, 'PROGRAM') },
    { label: 'New global variable list…', icon: IconAddList, run: () => newFile(g.id, 'GVL') },
    {},
    ...(g.project && !g.project.usesIO ? [{ label: 'Use the I/O list…', icon: IconMove, run: () => void useIOList(g) }] : []),
    ...(g.project?.example?.length ? [{ label: 'Load the example program…', icon: IconExample, run: () => void loadExample(g) }] : []),
    // The original has the start, which a student goes back to; the solution has none.
    ...(version.value === 'solution'
      ? []
      : [
          {
            label: openProject.value?.exercise ? 'Put back the start…' : 'Put back the programs…',
            icon: IconUndo,
            disabled: !g.changedFromOriginal,
            run: () => void putBackPrograms(g),
          },
        ]),
  ]
}

function treeKey(e: KeyboardEvent) {
  const key = rowOf(e.target as Element)?.dataset.row
  if (!key || renaming.value || key.startsWith('plc:')) return
  const { plc, name } = parseKey(key)
  if (!editable(plc, name)) return
  if (e.key === 'F2') startRename(key)
  else if (e.key === 'Delete' || (e.key === 'Backspace' && (e.metaKey || e.ctrlKey))) void removeFile(plc, name)
  else return
  e.preventDefault()
}

function startRename(key: string) {
  renameProblem.value = ''
  renaming.value = key
}

function rowDblclick(key: string) {
  if (key.startsWith('plc:')) return
  const { plc, name } = parseKey(key)
  if (editable(plc, name)) startRename(key)
}

async function copyName(name: string) {
  try {
    await Clipboard.SetText(name)
  } catch {
    await navigator.clipboard?.writeText(name).catch(() => undefined)
  }
}

function newFile(plc: string, kind: string) {
  addingPlc.value = plc
  addingKind.value = kind
  adding.value = true
}

async function added(name: string) {
  const g = progs[addingPlc.value]
  if (!g) return
  g.open = true
  await refreshFiles(g)
  await openFile(g.id, name)
}

// duplicateFile copies a file under a name of its own, and lets it be renamed at once.
async function duplicateFile(plc: string, name: string) {
  const g = progs[plc]
  if (!g) return
  const t = tabs.value.find((x) => x.plc === plc && x.name === name && !x.diff)
  try {
    if (t) await save(t)
    const base = name.replace(/\.st$/, '')
    const taken = new Set((g.project?.files ?? []).map((f) => f.name.toLowerCase()))
    let to = `${base}Copy`
    for (let n = 2; taken.has(`${to.toLowerCase()}.st`); n++) to = `${base}Copy${n}`
    const file = await ProgramService.DuplicateFile(plc, version.value, name, to)
    await refreshFiles(g)
    await openFile(plc, file)
    startRename(`${plc}/${file}`)
  } catch (e) {
    fail(e)
  }
}

async function removeFile(plc: string, name: string) {
  const g = progs[plc]
  if (!g) return
  const label = name.replace(/\.st$/, '')
  if (!(await ask({ title: `Delete ${label}?`, text: 'Its file is deleted from the program.', action: 'Delete', danger: true }))) return
  try {
    await ProgramService.RemoveFile(plc, version.value, name)
    const gone = tabs.value.filter((t) => t.plc === plc && t.name === name).map(keyOf)
    tabs.value = tabs.value.filter((t) => !gone.includes(keyOf(t)))
    if (gone.includes(active.value)) active.value = tabs.value[0] ? keyOf(tabs.value[0]) : ''
    await refreshFiles(g)
  } catch (e) {
    fail(e)
  }
}

// reread takes the open files of a PLC as they are saved now, after something else wrote them.
async function reread(g: Prog) {
  await refreshFiles(g)
  const names = new Set((g.project?.files ?? []).map((f) => f.name))
  names.add(TASK)
  tabs.value = tabs.value.filter((t) => t.plc !== g.id || names.has(t.name))
  for (const t of tabs.value) {
    if (t.plc !== g.id || t.name === TASK || t.diff) continue
    const text = await ProgramService.ReadFile(g.id, version.value, t.name)
    t.text = text
    t.saved = text
  }
  if (!tabs.value.some((t) => keyOf(t) === active.value)) active.value = tabs.value[0] ? keyOf(tabs.value[0]) : ''
  if (!tabs.value.some((t) => t.plc === g.id) && names.has('PLC_PRG.st')) await openFile(g.id, 'PLC_PRG.st')
  await ioList.value?.load()
}

// loadExample puts the example program of the station's collection in place of a PLC's
// program, after asking.
async function loadExample(g: Prog) {
  if (!g.project?.example?.length) return
  if (
    !(await ask({
      title: 'Load the example program of this station?',
      text: `It replaces the program of ${g.name}: all its files and the names in its I/O list.`,
      action: 'Load the example',
      danger: true,
    }))
  )
    return
  try {
    await ProgramService.LoadExample(g.id, version.value)
    await reread(g)
    message.value = ''
  } catch (e) {
    fail(e)
  }
}

// useIOList moves a program made before the I/O list onto it, after asking.
async function useIOList(g: Prog) {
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
    await ProgramService.UseIOList(g.id, version.value)
    await reread(g)
    message.value = ''
  } catch (e) {
    fail(e)
  }
}

// putBackPrograms puts a PLC's programs back as the project's original has them, after asking.
async function putBackPrograms(g: Prog) {
  try {
    await saveAll()
    await putBack('programs', g.project?.plc ?? g.id, `the programs of ${g.name}`)
    await reread(g)
  } catch (e) {
    fail(e)
  }
}

// renameFile gives a file the name typed in the tree, and the POU in it with it. The same name
// leaves it as it is; a name that cannot be stays in the field, with why.
async function renameFile(key: string, typed: string) {
  const { plc, name: from } = parseKey(key)
  const g = progs[plc]
  const to = typed.trim().replace(/\.st$/, '')
  if (!g || !to || to === from.replace(/\.st$/, '')) {
    renaming.value = null
    return
  }
  try {
    const own = tabs.value.filter((x) => x.plc === plc && x.name === from)
    const t = own.find((x) => !x.diff)
    if (t) await save(t)
    const file = await ProgramService.RenameFile(plc, version.value, from, to)
    const wasActive = own.some((x) => keyOf(x) === active.value)
    const frontDiff = !!tab.value?.diff
    for (const x of own) x.name = file
    if (t) t.text = t.saved = await ProgramService.ReadFile(plc, version.value, file)
    if (wasActive) active.value = keyOf({ plc, name: file, diff: frontDiff })
    renaming.value = null
    await refreshFiles(g)
    g.task.programs = (g.project?.meta.programs ?? []).join(', ')
    g.task.step = g.project?.meta.step ?? ''
    await checkNow(g)
  } catch (e) {
    renameProblem.value = (e as Error).message ?? String(e)
  }
}

// What the task can name, from what the PLC's files declare, open ones as they are typed: its
// programs, and for the step, the whole-number variables of the programs and of the lists of
// global variables, as PLC_PRG.currentStep. A name that is not one says so under its field.
const WHOLE = /^(U?[SDL]?INT|BYTE|L?D?WORD)$/i
const taskNames = computed(() => {
  const t = tab.value
  const g = t?.name === TASK ? progs[t.plc] : null
  const none = { programs: [] as ExpressionName[], steps: [] as ExpressionName[], known: new Map<string, string>(), enums: new Set<string>() }
  if (!g) return none
  const io = new Set((g.project?.files ?? []).filter((f) => f.kind === 'IO' || f.readOnly).map((f) => f.name))
  const units = Object.keys(g.sources)
    .filter((f) => !io.has(f))
    .map((f) => parseUnit(f, tabs.value.find((x) => x.plc === g.id && x.name === f && !x.diff)?.text ?? g.sources[f]))
  const enums = new Set(units.flatMap((u) => u.types.filter((ty) => ty.kind === 'ENUM').map((ty) => ty.name.toUpperCase())))
  const known = new Map<string, string>()
  for (const u of units) {
    for (const p of u.pous.filter((p) => p.kind === 'PROGRAM')) for (const v of p.vars.filter((v) => !v.section.includes('TEMP'))) known.set(`${p.name}.${v.name}`, v.type)
    for (const v of u.globals) known.set(`${u.file.replace(/\.st$/, '')}.${v.name}`, v.type)
  }
  const whole = (type: string) => WHOLE.test(type) || enums.has(type.toUpperCase())
  return {
    programs: units.flatMap((u) => u.pous.filter((p) => p.kind === 'PROGRAM').map((p) => ({ label: p.name, type: 'program', detail: 'PROGRAM' }))),
    steps: [...known].filter(([, type]) => whole(type)).map(([label, type]) => ({ label, type: 'variable', detail: type })),
    known,
    enums,
  }
})
const taskProblems = computed(() => {
  const g = tab.value?.name === TASK ? progs[tab.value.plc] : null
  if (!g) return { incomplete: false, programs: '', step: '' }
  const names = taskNames.value
  const programs = new Set(names.programs.map((p) => p.label.toUpperCase()))
  const wrong = g.task.programs
    .split(',')
    .map((x) => x.trim())
    .filter((x) => x && !programs.has(x.toUpperCase()))
  const step = g.task.step.trim()
  const type = step ? [...names.known].find(([k]) => k.toUpperCase() === step.toUpperCase())?.[1] : ''
  // A name being typed, the start of one that is there, is not wrong yet; it only cannot be saved.
  const begun = (typed: string, all: string[]) => all.some((n) => n.toUpperCase().startsWith(typed.toUpperCase()))
  const last = wrong.at(-1) ?? ''
  const typing = !!last && wrong.length === 1 && g.task.programs.trimEnd().endsWith(last) && begun(last, [...programs])
  const stepTyping = type === undefined && begun(step, [...names.known.keys()])
  return {
    incomplete: typing || stepTyping,
    programs: wrong.length && !typing ? `${wrong.join(', ')} ${wrong.length === 1 ? 'is not a program' : 'are not programs'} of ${g.name}` : '',
    step:
      type === undefined && stepTyping
        ? ''
        : type === undefined
          ? `${g.name} has no variable ${step}: a program's, such as PLC_PRG.currentStep, or a global one, such as GVL.step`
          : type && !names.steps.some((x) => x.label.toUpperCase() === step.toUpperCase())
            ? `${step} is a ${type}: the step is a whole number, such as an INT`
            : '',
  }
})

async function saveTask(g: Prog) {
  await run(g, async (g) => {
    await ProgramService.SetTask(g.id, version.value, {
      programs: g.task.programs
        .split(',')
        .map((s) => s.trim())
        .filter(Boolean),
      cycle: g.task.cycle.trim(),
      step: g.task.step.trim(),
    })
    g.project = await ProgramService.Open(g.id, version.value)
    await checkStale(g)
  })
}

// The PLCs' states, and the variables of the one in front, come every moment, as a programming
// tool online shows.
let timer = 0
let polling = false
async function poll() {
  if (polling) return
  polling = true
  try {
    for (const g of Object.values(progs)) {
      const was = g.status?.loadedAt
      g.status = await ProgramService.Status(g.id)
      if (g.project && g.status.project !== g.project.project) return await follow()
      // Loaded from elsewhere, such as Run in simulation.
      if (g.status.loadedAt !== was) void checkStale(g)
    }
    const g = prog.value
    if (g?.status?.loaded && (bottom.value === 'watch' || tab.value)) g.vars = (await ProgramService.Variables(g.id)) ?? []
  } catch {
    // The station may be changing; the next round tries again.
  } finally {
    polling = false
  }
}

// follow opens the programs of the station the simulation changed to, after saving what was
// typed into the one it left.
let following = false
async function follow() {
  if (following) return
  following = true
  try {
    await saveAll()
    restored = false
    for (const k of Object.keys(progs)) delete progs[k]
    message.value = 'The simulation changed to another project: these are the programs of its PLCs.'
    await load()
    if (props.window) await followStation()
  } finally {
    following = false
  }
}

// openHelp shows the help at a topic, or its list and search without one.
async function openHelp(t: Topic = {}) {
  review.close()
  helpOpen.value = true
  await nextTick()
  await help.value?.show(t)
}

// helpAt opens the help at what is at an offset of the file in front: F1 in the editor.
function helpAt(offset: number) {
  const t = tab.value
  if (!t) return void openHelp()
  const pou =
    parseUnit(t.name, t.text)
      .pous.filter((p) => p.start <= offset)
      .pop()?.name ?? ''
  void openHelp(topicAt(t.text, offset, suggestions, pou))
}

function closeHelp() {
  helpOpen.value = false
  editor.value?.focus()
}

// The review looks the program of a PLC over, as it is being typed, and stands where the help
// does. It is about the version that was in front when it began.
const reviewed = ref('')
const review = useReview(() => {
  const own = tabs.value.filter((t) => t.plc === reviewed.value && !t.diff && !t.readOnly)
  return ProgramService.Review(reviewed.value, version.value, Object.fromEntries(own.map((t) => [t.name, t.text])))
})
const { ideas, picked, more } = review
async function lookOver() {
  reviewed.value = cur.value
  try {
    if (!(await review.start())) return showPanel('problems')
    openAt.value = 'program'
  } catch (e) {
    fail(e)
  }
}
watch(reviewAsked, (asked) => {
  if (!asked || !restored) return
  reviewAsked.value = false
  void lookOver()
})
let reviewTimer = 0
watch(
  () => [...tabs.value.map((t) => (t.plc === reviewed.value && !t.diff ? t.text : '')), progs[reviewed.value]?.project?.files?.length],
  () => {
    window.clearTimeout(reviewTimer)
    if (ideas.value) reviewTimer = window.setTimeout(() => void review.follow().catch(fail), 500)
  },
)
watch(version, () => review.close())
// The layout of the files is put right in their tabs, where Undo takes it back.
async function tidy(f: Finding) {
  for (const file of new Set((f.places ?? []).map((p) => p.file))) {
    await openFile(reviewed.value, file)
    await format()
  }
}
// The review stands over the help, which comes back once it is closed.
const helpShown = computed(() => helpOpen.value && !ideas.value?.length)
// Where there was nothing to say, folding the card ends it.
watch(openAt, (now) => {
  if (!now && !ideas.value?.length) review.close()
})
function closeReview() {
  review.close()
  editor.value?.focus()
}
// Whether it still does its work is for the check of its exercise, which shows on the page.
const checkAgain = async () => {
  await saveAll()
  // A check runs what the PLC has, so it gets the program as it is now.
  for (const g of softPlcs()) await checkStale(g)
  await runAll()
  if (softPlcs().some((g) => g.built === 'failed')) return
  if (!props.window) {
    if (!['simulate', 'exercise'].includes(String(router.currentRoute.value.name))) await router.push({ name: 'simulate' })
    emit('close')
    // The card here folds as the tool closes, and the check then opens the one on the page.
    await nextTick()
  }
  await startCheck(openProject.value!.exercise!)
}

function onKey(e: KeyboardEvent) {
  const keys: Record<string, () => unknown> = { F11: build, F5: start }
  if (e.key === 'F1') {
    // In the editor, F1 opens the help at what the cursor is on; the editor has taken it then.
    if (!e.defaultPrevented) void openHelp()
    e.preventDefault()
    return
  }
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
// The mentor's card on the page is behind the program, and the one here goes with it.
onMounted(() => (openAt.value = null))
onUnmounted(() => {
  if (openAt.value === 'program') openAt.value = null
})
onMounted(async () => {
  timer = window.setInterval(poll, 300)
  keysOff = onLayerKey(layer, onKey)
  void loadLibrary()
  await load()
  if (props.mode === 'diff') await compare()
  // Opened for one line of the program, it goes there.
  const at = props.window ? null : programmingAt.value
  programmingAt.value = null
  if (at) await goTo(home.value, at.file, at.line)
  if (reviewAsked.value && !props.window) {
    reviewAsked.value = false
    await lookOver()
  }
})
onUnmounted(() => {
  window.clearInterval(timer)
  for (const t of Object.values(checkTimers)) window.clearTimeout(t)
  window.clearTimeout(reviewTimer)
  window.clearTimeout(stateTimer)
  keysOff?.()
})
// Opened again for another PLC, it shows that PLC's program in front.
watch(
  () => props.plc,
  async () => {
    if (!progs[home.value]) await load()
    focusPlc.value = home.value
    const first = tabs.value.find((t) => t.plc === home.value)
    if (first) await activate(keyOf(first))
    else await openFile(home.value, 'PLC_PRG.st')
  },
)

// Another version opens with its own files, as they were left; what was typed in the one before
// is saved first, as a build does.
async function switchVersion(to: string) {
  if (to === version.value) return
  try {
    await saveAll()
  } catch (e) {
    fail(e)
    return
  }
  version.value = to
  restored = false
  await load()
}

// Compare opens the file in front beside the other version's, in a tab of its own, and from
// there goes back to the file's own tab.
async function compare() {
  const t = tab.value
  if (t?.diff) return openFile(t.plc, t.name)
  const plc = t?.plc ?? home.value
  const name = t && t.name !== TASK ? t.name : 'PLC_PRG.st'
  await openDiff(plc, name)
}
watch(
  () => props.version,
  (v) => v && void switchVersion(v),
)
watch(
  () => props.mode,
  (m) => m === 'diff' && void compare(),
)
const versions = computed(() => Object.values(progs).some((g) => g.project?.versions))
const solution = computed(() => versions.value && version.value === 'solution')

const stateLabel = computed(() => stateOf(status.value))
// Which version runs, where there are two.
const runningVersion = computed(() => (online.value && project.value?.versions ? (status.value?.version === 'solution' ? 'the solution' : 'the start') : ''))
const stale = computed(() => !!prog.value?.stale)
const runTitle = computed(() =>
  !online.value
    ? `Run ${prog.value?.name ?? ''} (F5): load the program into the soft PLC, connect the simulation and run it`
    : stale.value
      ? 'Run (F5): load the changes and run them; every variable starts again'
      : running.value
        ? 'Running (F5)'
        : 'Run (F5): go on from where the program was held',
)

// Where the cursor is in the file in front.
const lineCol = computed(() => {
  const t = tab.value
  if (!t?.place || t.diff || t.name === TASK || isIO(t.plc, t.name)) return ''
  const before = t.text.slice(0, t.place.cursor)
  return `Ln ${before.split('\n').length}, Col ${before.length - before.lastIndexOf('\n')}`
})
const errors = computed(() => problems.value.filter((x) => x.d.severity === 'error').length)
const warnings = computed(() => problems.value.length - errors.value)
// What the mentor's card asks this tool, and has it do.
const forMentor: Tool = {
  leave: props.window ? undefined : closeEditor,
  unsaved: () => unsaved.value,
  mistakes: () => errors.value,
  run: start,
  show: () => {
    const first = problems.value.find((x) => x.d.severity === 'error')
    if (first) return jump(first.plc, first.d)
  },
  lookOver,
  review: () => {
    const exercise = openProject.value?.exercise
    const st = checkState.value
    const passed = !!exercise && st?.exercise === exercise && !st.running && !!st.lines?.at(-1)?.ok
    return review.advice(
      (at) => goTo(reviewed.value, at.file, at.line),
      passed && !solution.value,
      exercise && !solution.value && !openProject.value?.lesson ? checkAgain : undefined,
    )
  },
}
const lamp = computed(() => lampOf(status.value))

const bottomTabs = computed(() => [
  { value: 'problems', label: 'Problems', count: problems.value.length },
  { value: 'watch', label: 'Watch', fill: true },
])
// As the app's status bar has them.
const statusBtn =
  'flex h-6 shrink-0 cursor-default items-center gap-1.5 rounded-sm border-0 bg-transparent px-1.5 text-xs text-muted hover:bg-hover hover:text-fg focus-visible:-outline-offset-2'

const title = computed(() => station.value?.name ?? 'PLC')
defineExpose({ closeEditor, title, solution })
</script>

<template>
  <div
    class="flex min-h-0 flex-1 flex-col bg-ground"
    :class="[
      window ? 'fixed inset-0 z-20' : 'relative h-full',
      window && solution ? 'after:pointer-events-none after:absolute after:inset-0 after:z-30 after:border-2 after:border-solid after:border-accent after:content-[\'\']' : '',
    ]"
  >
    <component :is="window ? TitleBar : 'header'" class="gap-1" :class="window ? '' : 'flex h-11 shrink-0 items-center pr-2 pl-3.5'">
      <h2 class="m-0 truncate font-semibold" :class="window ? 'pl-1.5 text-body' : 'text-title'">{{ title }}</h2>
      <span class="mr-2 ml-1.5 text-body text-muted">Program</span>
      <UiChoiceMenu
        v-if="versions"
        :model-value="version"
        :options="versionOptions"
        :color="solution ? 'amber' : 'neutral'"
        label="Version of the programs"
        @update:model-value="switchVersion"
      />
      <span class="mx-2 h-4.5 w-px bg-line" />
      <UiIconButton :label="runTitle" :disabled="busy || !prog || (running && !stale)" @click="start">
        <IconRun :class="busy || !prog || (running && !stale) ? '' : 'text-ok'" />
      </UiIconButton>
      <UiIconButton label="Stop (Shift+F8)" tip="Stop (Shift+F8): hold the program where it is" :disabled="busy || !running" @click="stop">
        <IconStop />
      </UiIconButton>
      <UiIconButton label="Reset" tip="Reset: every variable to its start value, stopped" :disabled="busy || !online" @click="reset">
        <IconReset />
      </UiIconButton>
      <span class="ml-2 flex min-w-0 items-center gap-1.5 truncate text-xs text-muted" role="status">
        <span class="size-2 shrink-0 rounded-full" :class="lamp" /><template v-if="many && prog">{{ prog.name }}: </template>{{ stateLabel
        }}<template v-if="runningVersion"> · {{ runningVersion }}</template>
        <template v-if="online && stale"> · <span class="text-accent-ink">changes not loaded</span></template>
      </span>
      <span class="flex-1" />
      <UiIconButton
        :label="helpShown ? 'Close the help (Esc)' : 'Help (F1)'"
        :tip="helpShown ? 'Close the help (Esc)' : 'Help (F1): the function blocks and functions of the PLC. F1 in the code opens it at what the cursor is on'"
        :pressed="helpShown"
        @click="helpShown ? closeHelp() : openHelp()"
      >
        <IconHelp />
      </UiIconButton>
      <UiIconButton
        v-if="versions"
        :label="`Compare with the ${other}`"
        :tip="tab?.diff ? 'Back to the file' : `Compare with the ${other}: both side by side, in a tab`"
        :pressed="!!tab?.diff"
        @click="compare"
      >
        <IconCompare />
      </UiIconButton>
      <UiIconButton
        v-if="!window"
        label="Open in a window of its own"
        tip="Open in a window of its own, beside the simulation"
        @click="ProgramService.OpenWindow(cur, version).catch(fail)"
      >
        <IconWindow />
      </UiIconButton>
      <UiIconButton v-if="!window" label="Close (Esc)" @click="closeEditor"><IconClose /></UiIconButton>
    </component>
    <UiMessage v-if="message" class="mx-1.5 mb-1.5 shrink-0" dismissable @dismiss="message = ''">{{ message }}</UiMessage>
    <UiMessage v-if="status?.error" class="mx-1.5 mt-0 mb-1.5">
      The program stopped at {{ status.error.pos.file }}:{{ status.error.pos.line }}: {{ status.error.msg }}. Run loads it again, or Reset puts it back.
    </UiMessage>
    <div class="flex min-h-0 flex-1 gap-1.5 px-1.5">
      <UiPanel v-model:size="treeWidth" as="aside" edge="left" :max="480" size-label="Width of the programs" aria-label="Programs">
        <UiPanelHeader as="h3" class="group relative" :title="title" :tip="title"
          ><template #actions>
            <!-- As VS Code's, the explorer's buttons show while the pointer or the focus is there, over
               the end of the title rather than taking its room: here what is done with every PLC,
               and at each PLC's row what is done with it alone. -->
            <span
              class="absolute inset-y-0 right-1.5 flex items-center gap-0.5 bg-s0 pl-1 opacity-0 group-hover:opacity-100 group-has-focus-visible:opacity-100 has-data-open:opacity-100"
            >
              <UiIconButton label="Run all" tip="Run all: every PLC in the soft PLC" :disabled="stationMenu[0].disabled" @click="runAll">
                <IconRunAll />
              </UiIconButton>
              <UiIconButton label="Stop all" :disabled="stationMenu[1].disabled" @click="stopAll">
                <IconStop />
              </UiIconButton>
              <UiIconButton :label="stationMenu[4].label ?? ''" @click="foldAll">
                <component :is="anyOpen ? IconCollapse : IconExpand" />
              </UiIconButton>
              <UiMenu :items="stationMenu" :label="`More for ${title}`" />
            </span> </template
        ></UiPanelHeader>
        <UiContextMenu :items="fileMenu">
          <div class="min-h-0 flex-1 overflow-auto px-1 pb-2" @keydown="treeKey">
            <UiTree :items="tree" label="Programs of the station" @select="selectRow" @toggle="toggleRow" @dblclick="rowDblclick" @rename="renameFile" @cancel="renaming = null" />
          </div>
        </UiContextMenu>
      </UiPanel>
      <div class="flex min-w-0 flex-1 flex-col gap-1.5">
        <UiPanel as="section" aria-label="Open files">
          <div class="t-tabs">
            <UiContextMenu :items="tabMenu">
              <nav class="flex min-w-0 flex-1 scrollbar-none items-stretch overflow-x-auto overflow-y-hidden hover:scrollbar-thin" aria-label="Tabs" @wheel="scrollTabs">
                <div
                  v-for="t in tabs"
                  :key="keyOf(t)"
                  :data-tab="keyOf(t)"
                  class="t-tab group px-0"
                  :class="{ 't-tab-on': keyOf(t) === active }"
                  v-tip="tabTitle(t)"
                  @mousedown.middle.prevent
                  @auxclick="(e: MouseEvent) => e.button === 1 && closeTab(keyOf(t))"
                >
                  <button
                    class="flex h-full cursor-default items-center gap-1.5 rounded-t-control border-0 bg-transparent py-0 pr-1 pl-3 text-inherit focus-visible:-outline-offset-2"
                    :aria-current="keyOf(t) === active ? 'page' : undefined"
                    @click="activate(keyOf(t))"
                  >
                    <component :is="t.diff ? IconCompare : t.name === TASK ? IconTask : t.readOnly ? IconIO : IconProgram" class="size-3.5 text-muted" />{{ tabLabel(t).base }}
                    <span v-if="tabLabel(t).compare" class="text-xs text-muted">{{ tabLabel(t).compare }}</span>
                    <span v-if="tabLabel(t).where" class="text-xs text-muted">{{ tabLabel(t).where }}</span>
                  </button>
                  <!-- A dot while it is not saved, which turns into the close button under the pointer. -->
                  <UiIconButton
                    class="mr-1 focus-visible:-outline-offset-2"
                    size="sm"
                    :label="`Close ${tabLabel(t).base}${dirty(t) ? ', not saved' : ''}`"
                    :tip="dirty(t) ? 'Not saved yet (Ctrl+S or ⌘S): close' : `Close ${tabLabel(t).base}`"
                    :class="dirty(t) ? '' : keyOf(t) === active ? '' : 'opacity-0 group-hover:opacity-100 focus-visible:opacity-100'"
                    @click="closeTab(keyOf(t))"
                  >
                    <span v-if="dirty(t)" class="size-2 rounded-full bg-fg group-hover:hidden" />
                    <IconClose :class="dirty(t) ? 'hidden group-hover:block' : ''" />
                  </UiIconButton>
                </div>
              </nav>
            </UiContextMenu>
            <div class="flex h-full shrink-0 items-center gap-0.5 px-1.5">
              <UiIconButton
                :label="fixable ? `Fix ${fixable === 1 ? 'the mistake' : `${fixable} mistakes`} the compiler can mend (Shift+Alt+.)` : 'Fix mistakes (Shift+Alt+.)'"
                :tip="
                  fixable
                    ? `Fix ${fixable === 1 ? 'the mistake' : `${fixable} mistakes`} the compiler can mend (Shift+Alt+.): a missing ; THEN, DO or OF at the end of a line, and = for :=`
                    : 'Fix mistakes (Shift+Alt+.): nothing here that the compiler can mend'
                "
                :disabled="!fixable"
                @click="fixAll"
              >
                <IconFix />
              </UiIconButton>
              <UiIconButton
                label="Format Document (Shift+Alt+F)"
                tip="Format Document (Shift+Alt+F): keywords in capitals, spaces and indentation"
                :disabled="!tab || tab.readOnly"
                @click="format"
              >
                <IconFormat />
              </UiIconButton>
            </div>
          </div>
          <div class="flex min-h-0 flex-1 flex-col">
            <ProgramDiff
              v-if="tab?.diff && progs[tab.plc]?.project"
              ref="diff"
              :key="keyOf(tab)"
              :plc="tab.plc"
              :project="progs[tab.plc].project!.project"
              :file="tab.name"
              @error="(m: string) => (message = m)"
            />
            <form v-else-if="tab?.name === TASK && progs[tab.plc]" class="flex max-w-lg flex-col gap-3 p-5" @submit.prevent="saveTask(progs[tab.plc])">
              <p class="m-0 text-muted">The task calls its programs in order, once every interval. The step it shows is the variable the simulation shows as the station's step.</p>
              <div class="flex flex-col gap-1">
                <span class="t-label">Programs the task calls, in order</span>
                <ExpressionField
                  v-model="progs[tab.plc].task.programs"
                  label="Programs the task calls, in order"
                  placeholder="PLC_PRG"
                  :names="taskNames.programs"
                  :problem="taskProblems.programs"
                />
              </div>
              <label class="flex flex-col gap-1">
                <span class="t-label">Interval</span>
                <input v-model="progs[tab.plc].task.cycle" class="t-input font-mono" placeholder="T#20ms" spellcheck="false" />
              </label>
              <div class="flex flex-col gap-1">
                <span class="t-label">Step shown in the simulation</span>
                <ExpressionField
                  v-model="progs[tab.plc].task.step"
                  label="Step shown in the simulation"
                  placeholder="PLC_PRG.currentStep"
                  :names="taskNames.steps"
                  :problem="taskProblems.step"
                />
              </div>
              <UiButton class="self-start" type="submit" :disabled="busy || taskProblems.incomplete || !!taskProblems.programs || !!taskProblems.step">Save task</UiButton>
            </form>
            <IoList
              v-else-if="tab && isIO(tab.plc, tab.name) && progs[tab.plc]"
              ref="ioList"
              :key="keyOf(tab)"
              :plc="tab.plc"
              :version="version"
              :vars="progs[tab.plc].vars"
              :online="!!progs[tab.plc].status?.loaded"
              :prepared="progs[tab.plc].prepared"
              @changed="ioChanged(progs[tab.plc])"
              @write="write"
              @force="force"
              @release="release"
              @error="(m: string) => (message = m)"
            />
            <StEditor
              v-else-if="tab && progs[tab.plc]"
              ref="editor"
              :key="`${version}:${keyOf(tab)}`"
              v-model="tab.text"
              :read-only="tab.readOnly"
              :marks="marksOf(tab)"
              :monitor="running ? monitor : undefined"
              :prepared="prepared"
              :scope="scope"
              :downloads="progs[tab.plc].downloads"
              :goto="tab.goto"
              :complete="suggestions"
              :place="tab.place"
              :other="progs[tab.plc].project?.other ? (progs[tab.plc].others[tab.name] ?? '') : null"
              :other-label="other === 'solution' ? 'The solution' : 'The start'"
              @save="save(tab)"
              @format="format"
              @fix="fixAll"
              @help="helpAt"
              @prepare="prepare"
              @place="(p) => (tab!.place = p)"
            />
            <p v-else class="m-0 p-6 text-muted">Open the I/O list, the task or a POU on the left.</p>
          </div>
        </UiPanel>
        <UiPanel
          v-if="panelOpen"
          v-model:size="panelHeight"
          as="section"
          class="max-h-[70%]"
          edge="bottom"
          :min="100"
          :max="640"
          size-label="Height of the panel"
          aria-label="Panel"
        >
          <UiTabs v-model="bottom" :tabs="bottomTabs" label="Problems and watch" class="h-full">
            <template #actions>
              <UiIconButton size="sm" label="Close the panel (⌘J or Ctrl+J)" @click="panelOpen = false">
                <IconClose />
              </UiIconButton>
            </template>
            <template #problems>
              <p v-if="anyBuilt && allOk && !problems.length" class="m-0 text-ok">No problems in the {{ many ? 'programs' : 'program' }}.</p>
              <p v-else-if="!anyBuilt" class="m-0 text-muted">The program is checked as you type.</p>
              <ul class="m-0 flex list-none flex-col p-0">
                <li v-for="(x, i) in problems" :key="i">
                  <button
                    class="flex w-full cursor-default items-baseline gap-2 rounded-sm border-0 bg-transparent px-1.5 py-1 text-left text-fg hover:bg-hover focus-visible:-outline-offset-2"
                    @click="jump(x.plc, x.d)"
                  >
                    <span class="w-14 shrink-0 text-xs font-semibold" :class="x.d.severity === 'error' ? 'text-danger' : 'text-accent-ink'">{{ x.d.severity }}</span>
                    <span class="shrink-0 font-mono text-xs text-muted"
                      ><template v-if="many">{{ nameOf(x.plc) }} › </template>{{ x.d.pos.file }}{{ x.d.pos.line ? `:${x.d.pos.line}:${x.d.pos.col}` : '' }}</span
                    >
                    <span>{{ x.d.msg }}</span>
                  </button>
                </li>
              </ul>
            </template>
            <template #watch>
              <p v-if="!online" class="m-0 p-3 text-muted">Run the program to watch its variables.</p>
              <template v-else>
                <div class="flex shrink-0 flex-wrap items-center gap-2 px-3 py-2">
                  <span class="flex-1 text-xs text-muted"
                    >Click a value to prepare a new one, here or in the code, then write it once (Ctrl+F7) or force it (F7). Alt+F7 releases all.</span
                  >
                  <UiButton :disabled="busy || !Object.keys(prepared).length" @click="writeAll">Write all</UiButton>
                  <UiButton :disabled="busy || !Object.keys(prepared).length" @click="forceAll">Force all</UiButton>
                  <UiButton :disabled="busy || !status?.forced?.length" @click="release('')">Release all ({{ status?.forced?.length ?? 0 }})</UiButton>
                </div>
                <!-- The heading of the columns stands above the list, as the I/O list's does, with
                       the same room for a scrollbar; the list has it too, for screen readers. -->
                <div class="shrink-0 [scrollbar-gutter:stable] overflow-y-hidden px-1.5 shadow-[inset_0_-1px_0_var(--t-line)]">
                  <table class="t-table table-fixed" aria-hidden="true">
                    <colgroup>
                      <col />
                      <col class="w-36" />
                      <col class="w-72" />
                    </colgroup>
                    <thead>
                      <tr>
                        <th>Expression</th>
                        <th>Type</th>
                        <th>Value</th>
                      </tr>
                    </thead>
                  </table>
                </div>
                <div class="min-h-0 flex-1 [scrollbar-gutter:stable] overflow-auto px-1.5 pb-2">
                  <table class="t-table table-fixed" aria-label="Watched variables">
                    <colgroup>
                      <col />
                      <col class="w-36" />
                      <col class="w-72" />
                    </colgroup>
                    <thead class="sr-only">
                      <tr>
                        <th>Expression</th>
                        <th>Type</th>
                        <th>Value</th>
                      </tr>
                    </thead>
                    <tbody>
                      <WatchTree :vars="vars" :depth="0" :open="open" :prepared="prepared" @toggle="toggle" @write="write" @force="force" @release="release" />
                    </tbody>
                  </table>
                </div>
              </template>
            </template>
          </UiTabs>
        </UiPanel>
      </div>
      <UiPanel
        v-if="ideas?.length || helpOpen"
        v-model:size="helpWidth"
        edge="right"
        :min="300"
        :max="720"
        :size-label="ideas?.length ? 'Width of the review' : 'Width of the help'"
      >
        <ReviewPanel
          v-if="ideas?.length"
          v-model:picked="picked"
          class="min-h-0 flex-1"
          :ideas="ideas"
          :more="more"
          :read-only="busy"
          :plc="many ? nameOf(reviewed) : undefined"
          @go="(at) => goTo(reviewed, at.file, at.line)"
          @tidy="tidy"
          @close="closeReview"
        />
        <HelpPanel v-else ref="help" class="min-h-0 flex-1" @close="closeHelp" />
        <MentorFoot place="program" :tool="forMentor" />
      </UiPanel>
    </div>
    <NewPou v-model:open="adding" :plc="addingPlc" :version="version" :kind="addingKind" :where="many ? nameOf(addingPlc) : ''" @added="added" />
    <footer class="flex h-7 shrink-0 items-center gap-1 px-1.5 text-xs text-muted">
      <span class="flex items-center gap-1.5 px-1.5" v-tip="status?.endpoint ? `OPC UA ${status.endpoint}` : ''">
        <span class="size-1.5 rounded-full" :class="lamp" /><template v-if="many && prog">{{ prog.name }}: </template>{{ stateLabel }}
      </span>
      <button v-if="online && !status?.connected" :class="statusBtn" :disabled="busy" @click="connect"><IconLink class="size-3.5" />Connect the simulation</button>
      <span v-else-if="status?.connected" class="px-1.5">Simulation connected</span>
      <span v-if="solution" class="flex items-center gap-1 px-1.5 text-accent-ink"><component :is="versionIcons.solution" class="size-3.5" />Solution</span>
      <span class="flex-1" />
      <button
        :class="statusBtn"
        :aria-pressed="panelOpen && bottom === 'problems'"
        v-tip="panelOpen && bottom === 'problems' ? 'Hide the panel (⌘J or Ctrl+J)' : 'Show the problems in the panel (⌘J or Ctrl+J)'"
        @click="panelOpen && bottom === 'problems' ? (panelOpen = false) : showPanel('problems')"
      >
        <IconPanel class="size-3.5" />
        <template v-if="!problems.length">No problems</template>
        <template v-else>
          <span v-if="errors" class="text-danger">{{ errors }} {{ errors === 1 ? 'error' : 'errors' }}</span>
          <template v-if="errors && warnings">, </template>
          <span v-if="warnings">{{ warnings }} {{ warnings === 1 ? 'warning' : 'warnings' }}</span>
        </template>
      </button>
      <span v-if="lineCol" class="px-1.5">{{ lineCol }}</span>
      <SaveStatus :unsaved="unsaved ? 'Not saved yet (Ctrl+S or ⌘S): the program has changes' : undefined" />
      <MentorButton place="program" />
    </footer>
    <MentorCorner place="program" :tool="forMentor" />
  </div>
</template>
