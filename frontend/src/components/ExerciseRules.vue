<script setup lang="ts">
import { computed } from 'vue'
import { editable, names, problemsAt, rules, type RuleRow } from '../exercise-edit'
import UiMenu, { type MenuEntry } from '../ui/UiMenu.vue'
import UiSegmented from '../ui/UiSegmented.vue'
import UiSelect from '../ui/UiSelect.vue'
import IconAdd from '~icons/fluent/add-16-regular'
import IconUp from '~icons/fluent/arrow-up-20-regular'
import IconDown from '~icons/fluent/arrow-down-20-regular'
import IconDelete from '~icons/fluent/delete-20-regular'
import IconWarning from '~icons/fluent/warning-16-regular'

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
function move(from: number, to: number) {
  if (to < 0 || to >= rules.value.length) return
  const [r] = rules.value.splice(from, 1)
  rules.value.splice(to, 0, r)
}
const menu = (i: number): MenuEntry[] => [
  { label: 'Move up', icon: IconUp, disabled: i === 0, run: () => move(i, i - 1) },
  { label: 'Move down', icon: IconDown, disabled: i === rules.value.length - 1, run: () => move(i, i + 1) },
  {},
  { label: 'Remove', icon: IconDelete, danger: true, run: () => rules.value.splice(i, 1) },
]
</script>

<template>
  <div>
    <p class="m-0 mb-3 max-w-[70ch] text-muted">
      The first rule a workpiece matches says where it belongs. <code class="rounded-sm bg-s3 px-1 font-mono text-xs">rules()</code> in a line holds when every workpiece put in so
      far is where its rule wants it, and Take away takes those that wait.
    </p>
    <ol class="m-0 flex list-none flex-col gap-1.5 p-0" aria-label="Rules">
      <li v-for="(r, i) in rules" :id="`exercise-rules-${i + 1}`" :key="r.id" class="rounded-card border border-solid border-line bg-s1 px-2 py-1.5">
        <div class="flex flex-wrap items-center gap-2">
          <span class="w-5 shrink-0 font-mono text-xs text-muted">{{ i + 1 }}</span>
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
          <span class="flex-1" />
          <UiMenu v-if="editable" :items="menu(i)" :label="`More for rule ${i + 1}`" class="size-7 shrink-0" />
        </div>
        <ul v-if="problemsAt('rules', String(i + 1)).length" class="m-0 mt-1.5 list-none pl-7">
          <li v-for="(p, j) in problemsAt('rules', String(i + 1))" :key="j" class="flex items-start gap-1.5 text-xs text-danger">
            <IconWarning class="mt-px size-3.5 shrink-0" />{{ p.text }}
          </li>
        </ul>
      </li>
    </ol>
    <p v-if="!rules.length" class="m-0 py-2 text-muted">No rules: workpieces may end anywhere.</p>
    <button v-if="editable" class="t-btn mt-1.5" @click="add"><IconAdd class="size-4" />Add rule</button>
  </div>
</template>
