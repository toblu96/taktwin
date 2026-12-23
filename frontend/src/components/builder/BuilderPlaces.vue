<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import type { PlacingDef } from '../../../bindings/github.com/toblu96/taktwin/internal/model'
import type { BuilderPlaceable } from '../../../bindings/github.com/toblu96/taktwin/internal/simapp'
import { busy, setPlaces, state } from '../../state/builder'
import UiCheckbox from '../../ui/UiCheckbox.vue'
import UiButton from '../../ui/UiButton.vue'
import UiIconButton from '../../ui/UiIconButton.vue'
import UiEmpty from '../../ui/UiEmpty.vue'
import { picture } from '../../viewer/pictures'
import IconUp from '~icons/fluent/arrow-up-20-regular'
import IconDown from '~icons/fluent/arrow-down-20-regular'

// Where workpieces are put in while the station runs: each place a module or the station
// offers, with the workpieces it shows a button for, the right way up or upside down, the
// name it has at the bottom of the simulation and whether a button empties it. The places in
// use come first, in the order they are shown; the rest follow.

const places = computed(() => state.value?.placing ?? [])
const placeable = computed(() => state.value?.placeable ?? [])
const kinds = computed(() => state.value?.scene.workpieces.kinds ?? [])
const set = computed(() => state.value?.scene.workpieces.id ?? '')

const indexOf = (p: BuilderPlaceable) => places.value.findIndex((q) => q.action === p.action)
const placeOf = (p: BuilderPlaceable): PlacingDef | null => places.value[indexOf(p)] ?? null
const shown = (p: BuilderPlaceable) => (placeOf(p)?.offer?.length ?? 0) > 0
const kindName = (id: string) => kinds.value.find((k) => k.id === id)?.label ?? id

// Every change sends the whole list, changed by edit for the place of p, which a place not in
// the list yet joins at its end.
function change(p: BuilderPlaceable, edit: (place: PlacingDef) => void) {
  const list = places.value.map((q) => ({ ...q, offer: [...(q.offer ?? [])] }))
  let place = list.find((q) => q.action === p.action)
  if (!place) {
    place = { action: p.action, label: p.name, offer: [], empty: '' }
    list.push(place)
  }
  edit(place)
  void setPlaces(list)
}

const offers = (p: BuilderPlaceable, kind: string, down: boolean) => placeOf(p)?.offer?.some((o) => o.kind === kind && !!o.upsideDown === down) ?? false
function toggle(p: BuilderPlaceable, kind: string, down: boolean) {
  const on = !offers(p, kind, down)
  change(p, (place) => {
    place.offer = (place.offer ?? []).filter((o) => !(o.kind === kind && !!o.upsideDown === down))
    // In the order of the set, the right way up first.
    if (on) {
      place.offer.push({ kind, upsideDown: down })
      const order = (o: { kind: string; upsideDown?: boolean }) => (o.upsideDown ? 1000 : 0) + (p.kinds ?? []).indexOf(o.kind)
      place.offer.sort((a, b) => order(a) - order(b))
    }
  })
}

const empties = (p: BuilderPlaceable) => !!placeOf(p)?.empty
const setEmpties = (p: BuilderPlaceable, on: boolean) => change(p, (place) => (place.empty = on ? p.empty : ''))

// The name is kept as it is left.
const labels = ref<Record<string, string>>({})
watch(
  places,
  (list) => {
    labels.value = Object.fromEntries(list.map((q) => [q.action, q.label ?? '']))
  },
  { immediate: true },
)
function rename(p: BuilderPlaceable) {
  const label = (labels.value[p.action] ?? '').trim()
  if (label !== (placeOf(p)?.label ?? '')) change(p, (place) => (place.label = label))
}

function shift(p: BuilderPlaceable, by: number) {
  const list = [...places.value]
  const i = indexOf(p)
  const j = i + by
  if (i < 0 || j < 0 || j >= list.length) return
  ;[list[i], list[j]] = [list[j], list[i]]
  void setPlaces(list)
}
</script>

<template>
  <div class="flex flex-col">
    <p class="m-0 px-3 pt-3 text-xs text-muted">
      Pick the workpieces each place shows a button for at the bottom of the simulation. A place without any is not shown. An exercise can offer others.
    </p>
    <UiEmpty v-if="!placeable.length" class="px-3 py-3">Nothing in the station takes workpieces put in by hand.</UiEmpty>
    <section v-for="p in placeable" :key="p.action" class="t-section flex flex-col gap-2" :aria-label="p.name">
      <div class="flex items-center gap-1">
        <h3 class="m-0 min-w-0 flex-1 truncate text-body font-semibold" :class="shown(p) ? '' : 'text-muted'" v-tip="p.action">{{ p.name }}</h3>
        <template v-if="indexOf(p) >= 0">
          <UiIconButton :label="`Show ${p.name} earlier`" tip="Earlier" :disabled="busy || indexOf(p) === 0" @click="shift(p, -1)">
            <IconUp />
          </UiIconButton>
          <UiIconButton :label="`Show ${p.name} later`" tip="Later" :disabled="busy || indexOf(p) === places.length - 1" @click="shift(p, 1)">
            <IconDown />
          </UiIconButton>
        </template>
      </div>
      <label v-if="shown(p)" class="flex flex-col gap-1">
        <span class="t-label">Name at the bottom</span>
        <input v-model="labels[p.action]" class="t-input" :placeholder="p.name" @change="rename(p)" @keydown.enter="rename(p)" />
      </label>
      <div v-for="down in [false, true]" :key="String(down)" class="flex flex-col gap-1">
        <span class="t-label">{{ down ? 'Upside down' : 'The right way up' }}</span>
        <div class="flex flex-wrap gap-1">
          <UiButton
            v-for="kind in p.kinds ?? []"
            :key="kind"
            class="size-11 justify-center p-0"
            :aria-pressed="offers(p, kind, down)"
            :aria-label="`${kindName(kind)}${down ? ', upside down' : ''}`"
            :tip="`${kindName(kind)}${down ? ', upside down' : ''}`"
            :disabled="busy"
            @click="toggle(p, kind, down)"
          >
            <img v-if="picture(set, kind, down)" :src="picture(set, kind, down)" alt="" class="t-piece pointer-events-none size-9" draggable="false" />
            <span v-else class="text-2xs">{{ kindName(kind) }}</span>
          </UiButton>
        </div>
      </div>
      <UiCheckbox v-if="p.empty && shown(p)" :model-value="empties(p)" label="A button that empties it" :disabled="busy" @update:model-value="(on: boolean) => setEmpties(p, on)" />
    </section>
  </div>
</template>
