<script setup lang="ts">
import { computed } from 'vue'
import {
  blankStep,
  editable,
  evaluate,
  expressionNames,
  linesAt,
  names,
  pathOf,
  problemsAt,
  stateAt,
  stepKinds,
  toRow,
  toStep,
  type StepKind,
  type StepRow,
} from '../../state/exercise-edit'
import type { LineState } from '../../state/check'
import CheckIcon from './CheckIcon.vue'
import CheckProgress from './CheckProgress.vue'
import CheckReasons from './CheckReasons.vue'
import ExerciseExpressionHelp from './ExerciseExpressionHelp.vue'
import ExerciseHelp from './ExerciseHelp.vue'
import UiCheckbox from '../../ui/UiCheckbox.vue'
import ExpressionField from './ExpressionField.vue'
import { moveIn, useListOrder } from '../../ui/list'
import UiListRow from '../../ui/UiListRow.vue'
import UiMenu, { type MenuEntry } from '../../ui/UiMenu.vue'
import UiSegmented from '../../ui/UiSegmented.vue'
import UiSelect from '../../ui/UiSelect.vue'
import UiIconButton from '../../ui/UiIconButton.vue'
import IconAdd from '~icons/fluent/add-16-regular'
import IconBin from '~icons/fluent/delete-16-regular'
import IconCopy from '~icons/fluent/copy-20-regular'
import IconDrag from '~icons/fluent/re-order-dots-vertical-16-regular'
import IconEarlier from '~icons/fluent/arrow-left-20-regular'
import IconLater from '~icons/fluent/arrow-right-20-regular'

// The steps of an exercise's check, or those inside a repeat, as rows: each its kind and the
// fields of that kind, in order. A row is dragged by its grip to another place in the same list,
// or moved, copied and removed from its menu, which the keyboard reaches. Lines show how the last
// check went for them, and why one failed; problems show under the row they are about.
const props = defineProps<{ within?: string; inRepeat?: boolean }>()
const rows = defineModel<StepRow[]>({ required: true })

const kindOptions = stepKinds.filter((k) => !(props.inRepeat && k.value === 'repeat')).map((k) => ({ value: k.value, label: k.label, description: k.description }))
const placeOptions = computed(() => (names.value?.places ?? []).map((p) => ({ value: p.name, label: p.name, hint: p.detail })))
const kindsOf = computed(() => (names.value?.kinds ?? []).map((k) => ({ value: k.name, label: k.detail || k.name, hint: k.detail ? k.name : undefined })))
const workpieceOptions = computed(() => [...(props.inRepeat ? [{ value: '{kind}', label: "The round's kind", hint: '{kind}' }] : []), ...kindsOf.value])
const controlOptions = computed(() => (names.value?.controls ?? []).map((c) => ({ value: c, label: c })))
const exprNames = computed(() => expressionNames(!!props.inRepeat))

const path = (i: number) => pathOf(props.within ?? '', i)
const label = (kind: StepKind) => stepKinds.find((k) => k.value === kind)?.label ?? kind

function setKind(row: StepRow, kind: string | null) {
  if (!kind || kind === row.kind) return
  const next = blankStep(kind as StepKind, !!props.inRepeat, row.step.line ?? '')
  row.kind = next.kind
  row.step = next.step
  row.rows = []
}

function add(kind: StepKind) {
  rows.value.push(blankStep(kind, !!props.inRepeat))
}
const addMenu = computed<MenuEntry[]>(() => kindOptions.map((k) => ({ label: k.label, run: () => add(k.value) })))

const order = useListOrder((from, to) => moveIn(rows.value, from, to))
const duplicate = (i: number) => rows.value.splice(i + 1, 0, toRow(toStep(rows.value[i])))

// How the last check went for a row: its lines, the last one first if it failed.
const linesOf = (i: number) => linesAt(path(i)).filter((l) => l.state !== 'pending')
const stateOf = (i: number) => stateAt(path(i))
// How a row stands on the rail: as its lines went, and a step without a line, such as Press, as
// done once a step after it has been reached.
function railOf(i: number): LineState | null {
  const own = stateOf(i)
  if (own) return own
  for (let j = i + 1; j < rows.value.length; j++) {
    const later = stateOf(j)
    if (later && later !== 'pending') return 'passed'
  }
  return null
}
// What a step waits for before the next one starts, at the right of its row.
function waitsFor(row: StepRow): string {
  const s = row.step
  switch (row.kind) {
    case 'until':
      return `waits, up to ${numberOf(s.within)} s`
    case 'holds':
      return `watches for ${numberOf(s.for)} s`
    case 'wait':
      return `waits ${numberOf(s.wait)} s`
    case 'repeat':
      return `${s.repeat?.length ?? 0} × the steps inside`
    default:
      return 'at once'
  }
}

// A repeat's rounds, in the order they run, each a kind of workpiece, the same one as often as
// it should come: a round is added at the end, and moved, copied and removed as a row is.
const kindLabel = (kind: string) => kindsOf.value.find((k) => k.value === kind)?.label ?? kind
const roundMenu = (row: StepRow): MenuEntry[] => kindsOf.value.map((k) => ({ label: k.label, run: () => (row.step.repeat = [...(row.step.repeat ?? []), k.value]) }))
const rounds = new WeakMap<StepRow, ReturnType<typeof useListOrder>>()
const roundEntries = (row: StepRow, r: number): MenuEntry[] => {
  const list = row.step.repeat!
  return [
    { label: 'Move earlier', icon: IconEarlier, disabled: r === 0, run: () => moveIn(list, r, r - 1) },
    { label: 'Move later', icon: IconLater, disabled: r === list.length - 1, run: () => moveIn(list, r, r + 1) },
    { label: 'Duplicate', icon: IconCopy, run: () => list.splice(r + 1, 0, list[r]) },
  ]
}
// Each repeat has an order of its own, so that a round is not dropped into another repeat.
function roundOrder(row: StepRow) {
  let o = rounds.get(row)
  if (!o) {
    o = useListOrder((from, to) => moveIn(row.step.repeat!, from, to))
    rounds.set(row, o)
  }
  return o
}
const numberOf = (v: unknown) => (typeof v === 'number' && !Number.isNaN(v) ? v : 0)
</script>

<template>
  <div>
    <ExerciseHelp v-if="!within">
      <p>
        The marking sheet, in order. Check goes through it from the top, one step after the other, as a teacher at the station would: a step starts when the one before has
        finished. The steps that do something put workpieces in and press buttons, and each Check step is a line that is ticked off. The first line that fails ends the check.
      </p>
      <template #more>
        <h4>One after the other</h4>
        <p>
          Each step starts when the one before has finished, as the right of each row says. Put in, Press, Switch and Take away are done at once. Wait waits its seconds. A Check
          waits until its line holds, at most its seconds; one that keeps holding watches its line for all of them. While a check runs, the circles on the left fill in: green for
          done, teal for the step being checked, red for the line that failed, and grey for the one at which it was cancelled.
        </p>
        <h4>Kinds of step</h4>
        <ul>
          <li><strong>Put in</strong> puts a workpiece in at one of the station's places, as students do by hand.</li>
          <li><strong>Press</strong> presses a button for a moment; <strong>Switch</strong> turns a switch or key on or off.</li>
          <li><strong>Wait</strong> lets time pass, such as to space workpieces out.</li>
          <li><strong>Take away</strong> takes away by hand what waits where its rule says.</li>
          <li><strong>Check: happens</strong> must come true within its seconds, or the line fails. Most lines are this one.</li>
          <li><strong>Check: keeps holding</strong> must stay true all through its seconds, such as a belt that must not stop.</li>
          <li>
            <strong>Repeat</strong> goes through the steps inside once for each kind it lists. In them, <code>{kind}</code> is that round's kind, and <code>{place}</code> the place
            its rule names.
          </li>
        </ul>
        <h4>Example, on a sorting station</h4>
        <table class="t-table">
          <thead>
            <tr>
              <th></th>
              <th>Kind</th>
              <th>Line or what</th>
              <th>Expression</th>
            </tr>
          </thead>
          <tbody>
            <tr>
              <td>1</td>
              <td>Check: happens</td>
              <td>The start lamp asks for Start</td>
              <td><code>out.P1</code> within 3 s</td>
            </tr>
            <tr>
              <td>2</td>
              <td>Press</td>
              <td><code>console.start</code></td>
              <td></td>
            </tr>
            <tr>
              <td>3</td>
              <td>Check: happens</td>
              <td>Both belts run</td>
              <td><code>out.M1 &amp;&amp; out.M2</code> within 2 s</td>
            </tr>
            <tr>
              <td>4</td>
              <td>Put in</td>
              <td><code>infeed.put</code>, parcel A</td>
              <td></td>
            </tr>
            <tr>
              <td>5</td>
              <td>Check: happens</td>
              <td>Parcel A goes onto the branch belt</td>
              <td><code>branch.taken.count == 1</code> within 30 s</td>
            </tr>
            <tr>
              <td>6</td>
              <td>Check: keeps holding</td>
              <td>With no parcels, the belts keep running</td>
              <td><code>out.M1 &amp;&amp; out.M2</code> for 5 s</td>
            </tr>
            <tr>
              <td>7</td>
              <td>Check: happens</td>
              <td>Nothing is lost or hit</td>
              <td><code>lost == 0 &amp;&amp; hits == 0</code> within 1 s</td>
            </tr>
          </tbody>
        </table>
        <p>
          A good way to write them: run the station with a program that does the task, watch what it does, and write each thing a teacher would tick off as a line, with the signal
          or count that shows it. Then press Check: each step shows whether it passed, and a failed line why.
        </p>
        <ExerciseExpressionHelp />
      </template>
    </ExerciseHelp>
    <ol class="m-0 flex list-none flex-col gap-1.5 p-0" :aria-label="within ? `Steps inside step ${within}` : 'Steps'">
      <UiListRow
        v-for="(row, i) in rows"
        :id="`exercise-steps-${path(i)}`"
        :key="row.id"
        :index="i"
        :count="rows.length"
        :number="path(i)"
        :name="`step ${path(i)}, ${label(row.kind)}`"
        :editable="editable"
        :order="order"
        duplicable
        :problems="problemsAt('steps', path(i)).map((p) => p.text)"
        rail
        :state="railOf(i)"
        @remove="rows.splice(i, 1)"
        @duplicate="duplicate(i)"
      >
        <UiSelect :model-value="row.kind" :options="kindOptions" :label="`Kind of step ${path(i)}`" hide-label class="w-44 shrink-0" @update:model-value="setKind(row, $event)" />

        <template v-if="row.kind === 'place'">
          <UiSelect
            :model-value="row.step.place ?? null"
            @update:model-value="row.step.place = $event ?? ''"
            :options="placeOptions"
            :label="`Where step ${path(i)} puts it in`"
            hide-label
            placeholder="Place"
            class="w-52"
          />
          <UiSelect
            :model-value="row.step.kind ?? null"
            @update:model-value="row.step.kind = $event ?? ''"
            :options="workpieceOptions"
            :label="`What step ${path(i)} puts in`"
            hide-label
            placeholder="Workpiece"
            class="w-44"
          />
          <UiCheckbox :model-value="!!row.step.upsideDown" label="Upside down" @update:model-value="row.step.upsideDown = $event" />
        </template>
        <template v-else-if="row.kind === 'press'">
          <UiSelect
            :model-value="row.step.press ?? null"
            @update:model-value="row.step.press = $event ?? ''"
            :options="controlOptions"
            :label="`What step ${path(i)} presses`"
            hide-label
            placeholder="Button"
            class="w-52"
          />
        </template>
        <template v-else-if="row.kind === 'set'">
          <UiSelect
            :model-value="row.step.set ?? null"
            @update:model-value="row.step.set = $event ?? ''"
            :options="controlOptions"
            :label="`What step ${path(i)} switches`"
            hide-label
            placeholder="Switch"
            class="w-52"
          />
          <UiSegmented
            :model-value="row.step.on ? 'on' : 'off'"
            :options="[
              { value: 'on', label: 'On' },
              { value: 'off', label: 'Off' },
            ]"
            :label="`Step ${path(i)} turns it`"
            @update:model-value="row.step.on = $event === 'on'"
          />
        </template>
        <template v-else-if="row.kind === 'wait'">
          <label class="flex items-center gap-1.5">
            <input v-model.number="row.step.wait" type="number" min="0" step="0.1" class="t-input w-20" :aria-label="`Seconds step ${path(i)} waits`" />
            <span class="text-muted">s</span>
          </label>
        </template>
        <span v-else-if="row.kind === 'take'" class="text-muted">What waits where its rule says is taken away by hand</span>
        <template v-else-if="row.kind === 'repeat'">
          <span class="text-muted">rounds</span>
          <ol v-if="row.step.repeat?.length" class="m-0 flex list-none flex-wrap items-center gap-1 p-0" :aria-label="`Rounds of step ${path(i)}, in order`">
            <li
              v-for="(k, r) in row.step.repeat"
              :key="r"
              class="flex h-7 items-center gap-1 rounded-control border border-solid bg-s2 pl-2"
              :class="[
                editable ? 'pr-0.5' : 'pr-2',
                roundOrder(row).over.value === r && roundOrder(row).dragged.value !== r ? 'border-focus' : 'border-line',
                roundOrder(row).dragged.value === r ? 'opacity-50' : '',
              ]"
              :draggable="editable && roundOrder(row).grabbed.value === r"
              @dragstart="roundOrder(row).start(r, $event)"
              @dragover="roundOrder(row).enter(r, $event)"
              @dragleave="roundOrder(row).over.value = null"
              @drop="roundOrder(row).drop(r, $event)"
              @dragend="roundOrder(row).end()"
            >
              <span
                v-if="editable"
                class="-ml-1 flex h-6 w-3.5 shrink-0 cursor-grab items-center text-faint hover:text-muted"
                v-tip="'Drag to move it'"
                aria-hidden="true"
                @pointerdown="roundOrder(row).grabbed.value = r"
                @pointerup="roundOrder(row).grabbed.value = null"
              >
                <IconDrag class="size-3.5" />
              </span>
              <span class="font-mono text-xs text-muted">{{ r + 1 }}</span>
              <span class="mr-1">{{ kindLabel(k) }}</span>
              <template v-if="editable">
                <UiIconButton size="sm" :label="`Remove: round ${r + 1} of step ${path(i)}, ${kindLabel(k)}`" tip="Remove" @click="row.step.repeat!.splice(r, 1)">
                  <IconBin />
                </UiIconButton>
                <UiMenu :items="roundEntries(row, r)" :label="`More for round ${r + 1} of step ${path(i)}, ${kindLabel(k)}`" size="sm" />
              </template>
            </li>
          </ol>
          <UiMenu v-if="editable" :items="roundMenu(row)" :label="`Add a round to step ${path(i)}`" button><IconAdd class="size-4" />Add round</UiMenu>
        </template>

        <template #end>
          <span class="text-xs whitespace-nowrap text-muted">{{ waitsFor(row) }}</span>
        </template>

        <template v-if="row.kind === 'until' || row.kind === 'holds' || row.kind === 'place' || row.kind === 'repeat'" #below>
          <div v-if="row.kind !== 'repeat'" class="flex flex-col gap-1.5">
            <input
              v-model="row.step.line"
              class="t-input"
              :placeholder="row.kind === 'place' ? 'Line on the sheet, to check that it went in (optional)' : 'Line on the sheet, such as: The conveyor starts'"
              :aria-label="`Line of step ${path(i)}`"
            />
            <div v-if="row.kind !== 'place'" class="flex items-start gap-2">
              <ExpressionField
                v-if="row.kind === 'until'"
                v-model="row.step.until!"
                class="flex-1"
                :label="`What step ${path(i)} waits for`"
                placeholder="Holds once it has happened, such as in.B1 && !out.M1"
                :names="exprNames"
                :evaluate="evaluate"
                :disabled="!editable"
              />
              <ExpressionField
                v-else
                v-model="row.step.holds!"
                class="flex-1"
                :label="`What step ${path(i)} expects to keep holding`"
                placeholder="Keeps holding, such as !out.M1"
                :names="exprNames"
                :evaluate="evaluate"
                :disabled="!editable"
              />
              <label class="flex h-7 shrink-0 items-center gap-1.5">
                <span class="text-muted">{{ row.kind === 'until' ? 'within' : 'for' }}</span>
                <input
                  :value="numberOf(row.kind === 'until' ? row.step.within : row.step.for)"
                  type="number"
                  min="0"
                  step="0.5"
                  class="t-input w-20"
                  :aria-label="row.kind === 'until' ? `Seconds step ${path(i)} waits at most` : `Seconds step ${path(i)} keeps holding`"
                  @input="row.step[row.kind === 'until' ? 'within' : 'for'] = Number(($event.target as HTMLInputElement).value)"
                />
                <span class="text-muted">s</span>
              </label>
            </div>
          </div>
          <ExerciseSteps v-else v-model="row.rows" :within="path(i)" in-repeat />
        </template>

        <template v-if="row.kind !== 'repeat' && linesOf(i).length" #after>
          <ul class="m-0 flex list-none flex-col gap-0.5 p-0 text-xs">
            <li v-for="(l, j) in linesOf(i)" :key="j" class="flex items-start gap-1.5">
              <CheckIcon :state="l.state" small class="mt-px" />
              <span class="min-w-0 flex-1">
                <span :class="l.state === 'running' || l.state === 'failed' ? 'text-fg' : 'text-muted'"
                  >{{ l.round ? `${l.round}: ` : '' }}{{ l.line }}{{ l.state === 'cancelled' ? ' · cancelled here' : '' }}</span
                >
                <CheckProgress v-if="l.timing" :timing="l.timing" />
                <CheckReasons v-if="l.state === 'failed' && (l.why || l.reasons?.length)" :line="l" />
              </span>
            </li>
          </ul>
        </template>
      </UiListRow>
    </ol>

    <p v-if="!rows.length" class="m-0 py-2 text-muted">
      {{ within ? 'No steps inside yet.' : 'No steps yet. Put workpieces in, press buttons, and write the lines the check goes through.' }}
    </p>
    <div v-if="editable" class="mt-1.5">
      <UiMenu :items="addMenu" :label="within ? `Add a step inside step ${within}` : 'Add step'" button>
        <IconAdd class="size-4" />{{ within ? 'Add a step inside' : 'Add step' }}
      </UiMenu>
    </div>
  </div>
</template>
