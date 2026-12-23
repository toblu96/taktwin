<script setup lang="ts">
import { computed, toRaw } from 'vue'
import { editable, names, problemsAt, rules, type RuleRow } from '../../state/exercise-edit'
import ExerciseHelp from './ExerciseHelp.vue'
import { moveIn, useListOrder } from '../../ui/list'
import UiListRow from '../../ui/UiListRow.vue'
import UiSegmented from '../../ui/UiSegmented.vue'
import UiSelect from '../../ui/UiSelect.vue'
import UiButton from '../../ui/UiButton.vue'
import UiEmpty from '../../ui/UiEmpty.vue'
import IconAdd from '~icons/fluent/add-16-regular'

// Where each workpiece belongs, as rules in order: the first one a workpiece matches, by its
// kind or family and which way up it is, says where it ends, or where it waits to be taken
// away by hand. A rule's place names that place for {place} in a line.
const which = computed(() => [
  { value: '', label: 'Any workpiece' },
  ...(names.value?.kinds ?? []).map((k) => ({ value: `kind:${k.name}`, label: k.detail || k.name, hint: k.name })),
  ...(names.value?.families ?? []).map((f) => ({ value: `family:${f}`, label: `Any ${f}`, hint: 'family' })),
])
const ways = [
  { value: 'any', label: 'Either way up' },
  { value: 'up', label: 'Upright' },
  { value: 'down', label: 'Upside down' },
]
const transports = computed(() => (names.value?.transports ?? []).map((t) => ({ value: t, label: t })))

const whichOf = (r: RuleRow) => (r.rule.kind ? `kind:${r.rule.kind}` : r.rule.family ? `family:${r.rule.family}` : '')
function setWhich(r: RuleRow, v: string | null) {
  const [what, id] = (v ?? '').split(':')
  r.rule.kind = what === 'kind' ? id : undefined
  r.rule.family = what === 'family' ? id : undefined
}
const wayOf = (r: RuleRow) => (r.rule.upsideDown === true ? 'down' : r.rule.upsideDown === false ? 'up' : 'any')
const setWay = (r: RuleRow, v: string | null) => (r.rule.upsideDown = v === 'down' ? true : v === 'up' ? false : null)
const whereOf = (r: RuleRow) => (r.rule.waitsAt !== undefined ? 'waits' : 'ends')
function setWhere(r: RuleRow, v: string) {
  const transport = r.rule.endsOn || r.rule.waitsAt || ''
  r.rule.endsOn = v === 'ends' ? transport : undefined
  r.rule.waitsAt = v === 'waits' ? transport : undefined
}
function setTransport(r: RuleRow, t: string | null) {
  if (r.rule.waitsAt !== undefined) r.rule.waitsAt = t ?? ''
  else r.rule.endsOn = t ?? ''
}

let ids = -1
const add = () => rules.value.push({ id: ids--, rule: { endsOn: names.value?.transports?.[0] ?? '' } })
const order = useListOrder((from, to) => moveIn(rules.value, from, to))
const duplicate = (i: number) => rules.value.splice(i + 1, 0, { id: ids--, rule: structuredClone(toRaw(rules.value[i].rule)) })
</script>

<template>
  <div>
    <ExerciseHelp>
      <p>
        Where each workpiece should end up, for workpieces that stay on the station, such as a full pallet that waits to be taken away. Most exercises need none: workpieces that
        leave the station, as down a chute, are counted in a line instead, such as <code>chute.taken.count == 2</code>.
      </p>
      <p>Rules do nothing on their own: a Check step with <code>rules()</code> tests them, and Take away takes away what waits where they say.</p>
      <template #more>
        <ul>
          <li>
            Rules have no names, and no step picks one out. Each workpiece follows the first rule it fits, so put the special ones first, such as red parts before any part. A rule
            after one that already takes all its workpieces shows as a problem.
          </li>
          <li><strong>Ends on</strong>: it comes to rest on that transport, as on a slide.</li>
          <li><strong>Waits at</strong>: it waits there, at its end or so many mm along it, to be taken away by hand.</li>
          <li>A Check line with <code>rules()</code> holds when every workpiece put in so far is where its rule wants it. The step Take away takes those that wait.</li>
          <li>The name of the place fills <code>{place}</code> in a line inside a Repeat, such as “The {kind} waits at {place}”.</li>
        </ul>
        <h4>Example, on a station that loads pallets</h4>
        <table class="t-table">
          <thead>
            <tr>
              <th>Which</th>
              <th>Where</th>
              <th>Name of the place</th>
            </tr>
          </thead>
          <tbody>
            <tr>
              <td>Any pallet, either way up</td>
              <td>Waits at <code>conveyor.surface</code>, at 4166 mm</td>
              <td>the end of the conveyor</td>
            </tr>
          </tbody>
        </table>
        <p>
          The steps then load the pallet and check “The full pallet runs to the end of the conveyor” with <code>rules()</code> within 40 s, and Take away takes it, so the next one
          can come.
        </p>
        <p>The exercise Sort parcels by rules, on the parcel sorting station, uses all three: <code>rules()</code>, Take away and <code>{place}</code>.</p>
      </template>
    </ExerciseHelp>
    <ol class="m-0 flex list-none flex-col gap-1.5 p-0" aria-label="Rules">
      <UiListRow
        v-for="(r, i) in rules"
        :id="`exercise-rules-${i + 1}`"
        :key="r.id"
        :index="i"
        :count="rules.length"
        :name="`rule ${i + 1}`"
        :editable="editable"
        :order="order"
        duplicable
        :problems="problemsAt('rules', String(i + 1)).map((p) => p.text)"
        @remove="rules.splice(i, 1)"
        @duplicate="duplicate(i)"
      >
        <UiSelect :model-value="whichOf(r)" :options="which" :label="`Which workpieces rule ${i + 1} is for`" hide-label class="w-44" @update:model-value="setWhich(r, $event)" />
        <UiSelect :model-value="wayOf(r)" :options="ways" :label="`Which way up for rule ${i + 1}`" hide-label class="w-36" @update:model-value="setWay(r, $event)" />
        <UiSegmented
          :model-value="whereOf(r)"
          :options="[
            { value: 'ends', label: 'Ends on', title: 'Comes to rest there, as on a slide' },
            { value: 'waits', label: 'Waits at', title: 'Waits there to be taken away by hand' },
          ]"
          :label="`Where rule ${i + 1} wants it`"
          @update:model-value="setWhere(r, $event)"
        />
        <UiSelect
          :model-value="r.rule.endsOn || r.rule.waitsAt || null"
          :options="transports"
          :label="`The transport of rule ${i + 1}`"
          hide-label
          placeholder="Transport"
          class="w-52"
          @update:model-value="setTransport(r, $event)"
        />
        <label v-if="r.rule.waitsAt !== undefined" class="flex items-center gap-1.5">
          <span class="text-muted">at</span>
          <input
            :value="r.rule.at ?? ''"
            type="number"
            step="1"
            class="t-input w-20"
            placeholder="its end"
            :aria-label="`mm along the transport where rule ${i + 1} wants it to wait, or empty for its end`"
            @input="r.rule.at = ($event.target as HTMLInputElement).value === '' ? null : Number(($event.target as HTMLInputElement).value)"
          />
          <span class="text-muted">mm</span>
        </label>
        <input v-model="r.rule.place" class="t-input w-36" placeholder="Name of the place" :aria-label="`What a line calls the place of rule ${i + 1}, for {place}`" />
      </UiListRow>
    </ol>
    <UiEmpty v-if="!rules.length" class="py-2">No rules yet: workpieces may end anywhere.</UiEmpty>
    <UiButton v-if="editable" class="mt-1.5" @click="add"><IconAdd />Add rule</UiButton>
  </div>
</template>
