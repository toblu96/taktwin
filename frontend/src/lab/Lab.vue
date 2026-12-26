<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import LabColours from './LabColours.vue'
import LabMoods from './LabMoods.vue'
import UiAlert from '../ui/UiAlert.vue'
import UiDialog from '../ui/UiDialog.vue'
import UiSheet from '../ui/UiSheet.vue'
import UiChoiceMenu from '../ui/UiChoiceMenu.vue'
import { versionOptions } from '../components/editor/versions'
import UiChoiceCards from '../ui/UiChoiceCards.vue'
import UiContextMenu from '../ui/UiContextMenu.vue'
import UiMenu from '../ui/UiMenu.vue'
import UiSegmented from '../ui/UiSegmented.vue'
import UiSelect from '../ui/UiSelect.vue'
import UiSortHead, { type Sort } from '../ui/UiSortHead.vue'
import UiSwitch from '../ui/UiSwitch.vue'
import UiCheckbox from '../ui/UiCheckbox.vue'
import UiPictureChoice from '../ui/UiPictureChoice.vue'
import UiProgress from '../ui/UiProgress.vue'
import UiSlider from '../ui/UiSlider.vue'
import UiSettings from '../ui/UiSettings.vue'
import UiSettingsRow from '../ui/UiSettingsRow.vue'
import UiStateIcon from '../ui/UiStateIcon.vue'
import LockToggle from '../components/exercise/LockToggle.vue'
import UiListRow from '../ui/UiListRow.vue'
import { moveIn, useListOrder } from '../ui/list'
import UiField from '../ui/UiField.vue'
import ExpressionField, { type ExpressionName } from '../components/exercise/ExpressionField.vue'
import IconHand from '~icons/fluent/hand-point-16-filled'
import IconEdit from '~icons/fluent/edit-16-regular'
import IconEditFilled from '~icons/fluent/edit-16-filled'
import UiTabs from '../ui/UiTabs.vue'
import UiPanel from '../ui/UiPanel.vue'
import UiPanelHeader from '../ui/UiPanelHeader.vue'
import UiButton from '../ui/UiButton.vue'
import UiIconButton from '../ui/UiIconButton.vue'
import UiTooltip from '../ui/UiTooltip.vue'
import UiMessage from '../ui/UiMessage.vue'
import UiMore from '../ui/UiMore.vue'
import UiEmpty from '../ui/UiEmpty.vue'
import UiSearch from '../ui/UiSearch.vue'
import IconBox from '~icons/fluent/box-20-regular'
import IconAdd from '~icons/fluent/add-20-regular'
import UiTree, { type TreeHeading, type TreeRow } from '../ui/UiTree.vue'
import IconCube from '~icons/fluent/cube-16-regular'
import IconPlay from '~icons/fluent/play-20-regular'
import IconWrench from '~icons/fluent/wrench-20-regular'
import IconRename from '~icons/fluent/rename-20-regular'
import IconDelete from '~icons/fluent/delete-20-regular'
import IconClose from '~icons/fluent/dismiss-16-regular'

// The lab: the app's components from src/ui on their own, in dark and light, to see and try a
// control before and while it is used in the app. The query string picks the theme, such as
// ?theme=light, for screenshots.
const params = new URLSearchParams(location.search)
const unlocked = ref(true)
let nextRow = 4
const rows = ref([
  { id: 1, text: 'The conveyor starts', problem: '' },
  { id: 2, text: 'Parcel A goes onto the branch belt', problem: 'The PLC has no output M9' },
  { id: 3, text: 'Nothing is lost or hit', problem: '' },
])
const rowOrder = useListOrder((from, to) => moveIn(rows.value, from, to))
const theme = ref(params.get('theme') ?? 'system')
watch(
  theme,
  (t) => {
    document.documentElement.dataset.theme = t !== 'system' ? t : window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light'
  },
  { immediate: true },
)

const seg = ref('simulate')
const tableSort = ref<Sort>({ by: 'name', down: false })
const tableRows = [
  ['B1', 'Pallet at the start', '1'],
  ['B2', 'Pallet at the stop', '0'],
]
const picture = ref('one')
const tab = ref('check')
const station = ref<string | null>(null)
const open = ref(false)
const sheet = ref(false)
const version = ref('start')
const alert = ref<'plain' | 'danger' | 'choice' | 'message' | null>(null)
const on = ref(true)
const editMode = ref(false)
const testing = ref(false)
// A value that changes ten times a second, as a live one does, for the field that keeps what is typed.
const tick = ref(0)
window.setInterval(() => tick.value++, 100)
const moment = ref(12)
const ticked = ref(true)
const treeOpen = ref(true)
const picked = ref('b2')
// The tree's names, which its menu, F2 or a double-click renames in place.
const names = ref<Record<string, string>>({ conveyor: 'Pallet conveyor', b1: 'B1 Pallet at start', b2: 'B2 Pallet at the stop' })
const renaming = ref<string | null>(null)
const renameProblem = ref('')
const treeTarget = ref('b2')
function rename(key: string, to: string) {
  if (!to.trim()) return void (renameProblem.value = 'A name is needed')
  names.value[key] = to.trim()
  renaming.value = null
  renameProblem.value = ''
}
const startRename = (key: string) => {
  renaming.value = key
  renameProblem.value = ''
}
const treeMenu = computed(() => [
  { label: 'Rename', icon: IconRename, shortcut: 'F2', run: () => startRename(treeTarget.value) },
  {},
  { label: 'Delete…', icon: IconDelete, danger: true },
])
const query = ref('')
const kind = ref('fb')
const tree = computed<(TreeRow | TreeHeading)[]>(() => [
  { key: 'h', heading: 'Modules' },
  ...['conveyor', ...(treeOpen.value ? ['b1', 'b2'] : [])].map((key) => ({
    key,
    label: names.value[key],
    ...(key === 'conveyor'
      ? {
          icon: IconCube,
          children: true,
          open: treeOpen.value,
          hint: 'module',
          // Buttons of its own, which show in place of its hint under the pointer.
          actions: [{ label: 'Edit the conveyor', icon: IconEdit, run: () => undefined }],
          menu: [{ label: 'Rename', icon: IconRename }, {}, { label: 'Delete…', icon: IconDelete, danger: true }],
        }
      : { depth: 1, parent: 'conveyor' }),
    selected: picked.value === key,
    editing: renaming.value === key,
    problem: renaming.value === key ? renameProblem.value : '',
  })),
  { key: 'broken', label: 'A module that does not load', icon: IconCube, danger: true, selected: picked.value === 'broken' },
])
const menu = [{ label: 'Rename', icon: IconRename, shortcut: 'F2' }, {}, { label: 'Delete…', icon: IconDelete, danger: true }]
// An expression field, with names to complete and a value that flips each second while it has focus.
const expr = ref('in.B1 && !out.M1')
const exprNames: ExpressionName[] = [
  { label: 'in.B1', type: 'signal', detail: 'Pallet at start' },
  { label: 'in.B2', type: 'signal', detail: 'Pallet at the stop' },
  { label: 'out.M1', type: 'signal', detail: 'Run the pallet conveyor' },
  { label: 'count', type: 'function', detail: 'count("transport", "kind")', apply: 'count("' },
  { label: 'conveyor.surface', type: 'transport', detail: 'transport' },
]
const evaluateLab = async (e: string) => (e.includes('nope') ? { value: 0, error: 'the PLC has no input nope' } : { value: Math.floor(Date.now() / 1000) % 2 })
const panelSize = ref(80)
const detailSize = ref(220)
</script>

<template>
  <div class="flex h-full flex-col">
    <div class="flex h-9 shrink-0 items-center gap-3 border-b border-line bg-s2 px-3 text-xs">
      <strong class="text-body">UI lab</strong>
      <select v-model="theme" class="t-input t-input-sm w-auto" aria-label="Theme">
        <option value="system">System</option>
        <option value="dark">Dark</option>
        <option value="light">Light</option>
      </select>
    </div>

    <div class="min-h-0 flex-1">
      <div class="flex h-full flex-col gap-7 overflow-auto p-6">
        <LabColours />
        <LabMoods />
        <section class="flex flex-col gap-3" aria-label="Buttons">
          <div v-for="size in ['md', 'sm'] as const" :key="size" class="flex flex-wrap items-center gap-2">
            <span class="t-label w-24">{{ size === 'md' ? '28 pixels' : '24 pixels' }}</span>
            <UiButton :size="size">Save a copy</UiButton>
            <UiButton :size="size" color="amber" tip="Connect as chosen in its panel, and restart the station"><IconPlay />Connect</UiButton>
            <UiButton :size="size" color="red">Delete</UiButton>
            <UiButton :size="size" color="red" variant="outline"><IconDelete />Delete…</UiButton>
            <UiButton :size="size" variant="ghost">Cancel</UiButton>
            <UiButton :size="size" disabled tip="Connect: choose how the PLC connects first">Connect</UiButton>
            <UiButton :size="size" color="amber" disabled>Connect</UiButton>
            <UiIconButton :size="size" label="Run" tip="Run (F8): load the program into the soft PLC and start it"><IconPlay /></UiIconButton>
            <UiIconButton :size="size" label="Rename (F2)"><IconRename /></UiIconButton>
            <UiIconButton :size="size" label="Edit" pressed><IconEdit /></UiIconButton>
            <UiIconButton :size="size" label="Delete" disabled><IconDelete /></UiIconButton>
            <UiMenu :size="size" :items="menu" label="More" />
          </div>
          <p v-tip="'A name that is cut off where there is little room shows in full'" class="m-0 w-48 truncate">A name that is cut off where there is little room shows in full</p>
        </section>
        <section class="grid max-w-4xl gap-6 lg:grid-cols-2" aria-label="Messages and empty states">
          <div class="flex flex-col gap-2">
            <UiMessage dismissable>
              <b>The project could not be opened.</b> Its file was moved or deleted.
              <template #action><UiButton size="sm">Find it…</UiButton></template>
            </UiMessage>
            <UiMessage color="amber"><b>The exercise was changed.</b> A check may give another result.</UiMessage>
            <UiMessage color="neutral">Changes to the station show once it runs again.</UiMessage>
            <div class="rounded-dialog bg-view p-4"><UiMessage floating>The pusher runs into a pallet.</UiMessage></div>
            <div class="overflow-hidden rounded-card border border-line bg-s1">
              <UiMessage shape="strip">This pin is locked by the exercise.</UiMessage>
              <UiEmpty class="p-3"
                >No conditions yet.<template #action><UiButton size="sm">Add one</UiButton></template></UiEmpty
              >
            </div>
            <UiMessage shape="line">A name starts with a letter.</UiMessage>
          </div>
          <div class="flex flex-col gap-3">
            <UiSearch v-model="query" label="Search the library" />
            <UiMore
              text="Carries parts from station to station on a dial with eight nests. Each nest is a pair of jaws on a tool plate. A gear motor turns the dial on, and a sensor under it says when it is in position. A bolt locks it there while the machines around it work."
            />
            <UiEmpty title="No projects yet" :icon="IconBox">
              A project holds a station, its PLC programs and your work on it.
              <template #action
                ><UiButton><IconAdd />New project</UiButton></template
              >
            </UiEmpty>
          </div>
        </section>
        <section class="flex flex-wrap items-center gap-3">
          <UiSegmented
            v-model="seg"
            label="View"
            :options="[
              { value: 'simulate', label: 'Simulate', icon: IconPlay },
              { value: 'build', label: 'Build', icon: IconWrench },
            ]"
          />
          <UiSegmented
            v-model="seg"
            label="View, icons only"
            hide-labels
            :options="[
              { value: 'simulate', label: 'Simulate', icon: IconPlay },
              { value: 'build', label: 'Build', icon: IconWrench },
            ]"
          />
          <UiMenu :items="menu" label="More" />
          <UiChoiceMenu v-model="version" label="Version" :color="version === 'solution' ? 'amber' : 'neutral'" :options="versionOptions" />
          <UiChoiceMenu v-model="version" label="Version, icon only" :color="version === 'solution' ? 'amber' : 'neutral'" :options="versionOptions" icon-only />
          <UiButton @click="open = true">Open dialog</UiButton>
          <UiButton @click="sheet = true">Open sheet</UiButton>
          <UiButton @click="alert = 'plain'">Question</UiButton>
          <UiButton @click="alert = 'danger'">Dangerous question</UiButton>
          <UiButton @click="alert = 'choice'">Choice</UiButton>
          <UiButton @click="alert = 'message'">Message</UiButton>
          <input class="t-input w-56" placeholder="An input" aria-label="An input" />
          <input class="t-input w-56 font-mono text-xs select-text" value="opc.tcp://127.0.0.1:62555" aria-label="A disabled input" disabled />
          <UiField class="t-input w-32 font-mono text-xs select-text" :value="tick" aria-label="A field over a changing value" />
          <UiSwitch v-model="on" label="A switch" />
          <UiSwitch v-model="testing" label="A switch with an icon" :icon="IconHand" hide-label />
          <UiSwitch v-model="testing" label="An amber switch with an icon" :icon="IconHand" hide-label color="amber" />
          <UiCheckbox v-model="ticked" label="A checkbox" />
          <UiProgress class="w-40" :value="tick % 100" :max="100" label="Progress" />
          <UiSlider v-model="moment" class="w-40" :max="20" :step="0.1" label="A slider" />
          <UiSlider v-model="moment" class="w-40" :max="20" label="A slider that is off" disabled />
          <UiSwitch v-model="editMode" label="Edit" :icon="IconEditFilled" />
          <LockToggle v-model="unlocked" label="Pin I5" />
          <LockToggle :model-value="false" label="A locked toggle that cannot change" disabled />
        </section>
        <section class="w-72">
          <UiSelect
            v-model="station"
            label="Station"
            placeholder="Choose a station"
            :options="[
              { value: 'a', label: 'Pallet loading', hint: 'Taktwin' },
              { value: 'b', label: 'Two magazines', hint: 'Your own' },
            ]"
          />
        </section>
        <section class="w-72">
          <UiSelect model-value="a" label="A disabled select" disabled :options="[{ value: 'a', label: 'Pallet loading' }]" />
        </section>
        <section class="w-72 rounded-card border border-line bg-s1 p-1.5">
          <UiContextMenu :items="treeMenu" @target="(el) => (treeTarget = el.closest<HTMLElement>('[data-row]')?.dataset.row ?? picked)">
            <UiTree
              :items="tree"
              label="A tree: right-click a row, or press F2 or double-click to rename it"
              @select="(k) => (picked = k)"
              @toggle="(_, to) => (treeOpen = to)"
              @dblclick="startRename"
              @rename="rename"
              @cancel="renaming = null"
              @keydown="(e: KeyboardEvent) => e.key === 'F2' && startRename(picked)"
            />
          </UiContextMenu>
        </section>
        <section class="max-w-md">
          <UiChoiceCards
            v-model="kind"
            label="Kind"
            :options="[
              { value: 'prg', label: 'Program', icon: IconPlay, description: 'Runs when the task calls it.' },
              { value: 'fb', label: 'Function block', icon: IconCube, description: 'A part to use several times, each copy with variables of its own.' },
              { value: 'fun', label: 'Function', icon: IconWrench, description: 'Gives a value from its inputs.' },
            ]"
          />
        </section>
        <section class="h-48 overflow-hidden rounded-card border border-line">
          <UiTabs
            v-model="tab"
            label="Panel"
            :tabs="[
              { value: 'check', label: 'Check', count: 5 },
              { value: 'io', label: 'Inputs' },
              { value: 'output', label: 'Output' },
            ]"
          >
            <template #check><p class="text-muted">The check's lines.</p></template>
            <template #io><p class="text-muted">The inputs.</p></template>
            <template #output><p class="text-muted">The output.</p></template>
          </UiTabs>
        </section>
        <section class="h-36 overflow-hidden rounded-card border border-line">
          <UiPanelHeader thing title="Sorting belt" />
          <UiTabs
            v-model="tab"
            label="Below a heading"
            below
            :tabs="[
              { value: 'check', label: 'Signals' },
              { value: 'io', label: 'Help' },
            ]"
          >
            <template #check><p class="text-muted">Its signals.</p></template>
            <template #io><p class="text-muted">Its help.</p></template>
          </UiTabs>
        </section>
        <section aria-label="Sections of a page">
          <h3 class="t-label mb-2">Sections: the menu and the side bar are one, the gaps drag</h3>
          <div class="flex h-64 max-w-4xl gap-1.5 bg-ground p-1.5">
            <div class="flex w-48 shrink-0">
              <div class="w-10 shrink-0 rounded-l-card border border-solid border-line bg-s0" />
              <UiPanel joined="left"><UiPanelHeader as="h4" title="Side bar" /></UiPanel>
            </div>
            <div class="flex min-w-0 flex-1 flex-col gap-1.5">
              <UiPanel>
                <UiPanelHeader as="h4" title="A table" />
                <div class="px-1.5">
                  <table class="t-table">
                    <thead>
                      <tr>
                        <UiSortHead v-model="tableSort" by="name">Name</UiSortHead>
                        <th>What it is for</th>
                        <th>Value</th>
                      </tr>
                    </thead>
                    <tbody>
                      <tr v-for="r in tableSort.down ? [...tableRows].reverse() : tableRows" :key="r[0]">
                        <td class="font-semibold">{{ r[0] }}</td>
                        <td class="w-full text-muted">{{ r[1] }}</td>
                        <td class="font-mono text-xs">{{ r[2] }}</td>
                      </tr>
                    </tbody>
                  </table>
                </div>
              </UiPanel>
              <UiPanel v-model:size="panelSize" edge="bottom" :min="60" :max="140" size-label="Height of the lower section"
                ><p class="m-0 p-3 text-muted">A section with a size.</p></UiPanel
              >
            </div>
            <UiPanel v-model:size="detailSize" edge="right" :max="300" size-label="Width of the details">
              <UiPanelHeader as="h4" thing title="Control cabinet">
                <template #before
                  ><UiIconButton label="Back"><IconClose /></UiIconButton
                ></template>
                <template #note>PLC, the thing selected</template>
              </UiPanelHeader>
            </UiPanel>
          </div>
        </section>
        <section class="flex max-w-2xl flex-col gap-3">
          <ExpressionField v-model="expr" label="An expression" placeholder="Such as in.B1 && !out.M1" :names="exprNames" :evaluate="evaluateLab" />
          <ExpressionField :model-value="'in.nope'" label="An expression with a problem" problem="The PLC has no input nope" :names="exprNames" />
          <ExpressionField :model-value="'out.M1'" label="A disabled expression" disabled />
        </section>
        <section class="max-w-xl">
          <UiPictureChoice
            v-model="picture"
            label="Pictures to choose from"
            :options="[
              { value: 'one', label: 'One' },
              { value: 'two', label: 'Two' },
              { value: 'three', label: 'Three' },
            ]"
            ><span class="block h-20 rounded-sm bg-s3" />
          </UiPictureChoice>
        </section>
        <section class="max-w-2xl">
          <UiSettings title="A group of settings" note="A line about the whole group, whose place is kept">
            <UiSettingsRow title="A setting" hint="A short hint that says what it does"><UiSwitch v-model="on" label="A setting" hide-label tip="" /></UiSettingsRow>
            <UiSettingsRow title="Something to do"><UiButton>Do it…</UiButton></UiSettingsRow>
            <UiSettingsRow title="A collection" hint="With a version, a tag and a problem">
              <template #title><span class="font-mono text-xs font-normal text-muted">1.2.0</span><UiTag>Imported</UiTag></template>
              <UiButton>Open</UiButton>
              <template #below><UiMessage shape="line">It does not load</UiMessage></template>
            </UiSettingsRow>
          </UiSettings>
          <p class="mt-4 mb-0 flex items-center gap-2">
            <UiStateIcon v-for="s in ['pending', 'running', 'passed', 'failed', 'cancelled'] as const" :key="s" :state="s" :label="s" /> The steps of something that runs
          </p>
        </section>
        <section class="max-w-2xl">
          <h3 class="t-label mb-2">List rows: drag one by its grip, or use the bin and the ⋯ menu</h3>
          <ol class="m-0 flex list-none flex-col gap-1.5 p-0" aria-label="Rows">
            <UiListRow
              v-for="(r, i) in rows"
              :key="r.id"
              :index="i"
              :count="rows.length"
              :name="`row ${i + 1}`"
              editable
              :order="rowOrder"
              duplicable
              :problems="r.problem ? [r.problem] : []"
              @remove="rows.splice(i, 1)"
              @duplicate="rows.splice(i + 1, 0, { ...r, id: nextRow++ })"
            >
              <input v-model="r.text" class="t-input w-64" :aria-label="`Text of row ${i + 1}`" />
            </UiListRow>
            <UiListRow :index="0" :count="1" name="a row that cannot change" :editable="false" :number="false">
              <span class="text-muted">A row of a list that cannot be changed</span>
            </UiListRow>
          </ol>
          <h3 class="t-label mt-4 mb-2">On a rail, for rows that run one after another: done, being checked, failed, cancelled, not reached</h3>
          <ol class="m-0 flex list-none flex-col gap-1.5 p-0" aria-label="Rows on a rail">
            <UiListRow
              v-for="(state, i) in ['passed', 'running', 'failed', 'cancelled', null] as const"
              :key="i"
              :index="i"
              :count="5"
              :name="`step ${i + 1}`"
              :number="i === 4 ? '5.1' : undefined"
              editable
              rail
              :state="state"
            >
              <span>{{ state ?? 'not reached' }}</span>
              <template #end><span class="text-xs text-muted">at once</span></template>
            </UiListRow>
          </ol>
        </section>
        <UiAlert
          v-if="alert"
          open
          :title="
            { plain: 'Update this project to Base 1.5?', danger: 'Delete the project Sorting?', choice: 'Sorting was changed from elsewhere', message: 'That did not work' }[alert]
          "
          text="What it means, in a sentence or two, for whoever has to choose."
          :answers="{ plain: ['Update'], danger: ['Delete'], choice: ['Keep mine', 'Open theirs', 'Save mine as a copy…'], message: [] }[alert]"
          :cancel="alert === 'message' ? 'Close' : 'Cancel'"
          :danger="alert === 'danger'"
          @answer="alert = null"
        />
        <UiSheet v-model:open="sheet" label="A sheet">
          <header class="flex h-11 shrink-0 items-center gap-2 border-b border-line bg-s1 pr-2 pl-3.5">
            <h2 class="m-0 flex-1 text-title font-semibold">A sheet</h2>
            <UiIconButton label="Close (Esc)" @click="sheet = false"><IconClose /></UiIconButton>
          </header>
          <p class="m-0 p-5">A tool of its own over the page, with its own title bar. Esc closes it, and focus returns to the button that opened it.</p>
        </UiSheet>
        <UiTooltip />
        <UiDialog v-model:open="open" title="A dialog" description="With a title, a description and buttons.">
          <p>Esc closes it, and focus returns to the button that opened it.</p>
          <template #footer>
            <UiButton @click="open = false">Cancel</UiButton>
            <UiButton color="amber" @click="open = false">OK</UiButton>
          </template>
        </UiDialog>
      </div>
    </div>
  </div>
</template>

<style>
html,
body,
#lab {
  height: 100%;
  margin: 0;
}
</style>
