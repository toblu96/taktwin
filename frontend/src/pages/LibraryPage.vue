<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, provide, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import type { Entry, EntryRef } from '../../bindings/github.com/toblu96/taktwin/internal/model'
import { grouped } from '../state/collections'
import { detailsWidth, treeWidth } from '../state/layout'
import { current, enter, entries, lastEntry, leave, open, openError, preview, rootInstance } from '../state/library'
import { simKey } from '../state/sim'
import UiPanel from '../ui/UiPanel.vue'
import UiPanelHeader from '../ui/UiPanelHeader.vue'
import UiTree, { type TreeHeading, type TreeRow, type TreeSection } from '../ui/UiTree.vue'
import UiMessage from '../ui/UiMessage.vue'
import UiEmpty from '../ui/UiEmpty.vue'
import UiSearch from '../ui/UiSearch.vue'
import TaktwinMascot from '../components/shell/TaktwinMascot.vue'
import StationViewer from '../components/station/StationViewer.vue'
import LibraryDetails from '../components/library/LibraryDetails.vue'
import StationDock from '../components/station/StationDock.vue'
import IconStation from '~icons/fluent/grid-16-regular'
import IconModule from '~icons/fluent/cube-16-regular'
import IconAccessory from '~icons/fluent/toolbox-16-regular'
import IconPart from '~icons/fluent/puzzle-piece-16-regular'
import IconWarning from '~icons/fluent/warning-16-regular'

// The library: the collections' stations, modules, accessories and parts in a tree on the left,
// the one chosen in a preview without a PLC in the middle, and what it is on the right, as an
// open project lays out its station. The address names the entry shown, such as
// #/library/module/pallet-conveyor; without one it shows the entry shown last.

// The components below show the preview here, not the running simulation.
provide(simKey, preview)
const { scene } = preview

const route = useRoute()
const router = useRouter()
const show = (e: EntryRef) => router.replace({ name: 'library', params: { level: e.level, id: e.ref } })

onMounted(async () => {
  await enter()
  if (!route.params.id) {
    const first = lastEntry()
    if (first) await show(first)
  }
})
onBeforeUnmount(leave)
watch(
  () => [route.params.level, route.params.id, entries.value.length] as const,
  ([level, id]) => {
    // A part of the address that is left out comes as "".
    if (typeof level !== 'string' || typeof id !== 'string' || !level || !id || !entries.value.length) return
    if (current.value?.level === level && current.value?.ref === id) return
    void open(entries.value.find((e) => e.level === level && e.ref === id) ?? ({ level, id, ref: id } as EntryRef))
  },
  { immediate: true },
)

const search = ref('')

const levels = [
  { level: 'station', title: 'Stations' },
  { level: 'module', title: 'Modules' },
  { level: 'accessory', title: 'Accessories' },
  { level: 'part', title: 'Parts' },
]

// Sensors and actuators first, then the rest.
const groupOrder = ['Sensors', 'Actuators', 'PLC and I/O', 'Mechanical', 'Pneumatics']

const key = (e: { level: string; ref: string }) => `${e.level}/${e.ref}`

// Each collection is a section of its own, which opens and closes, with its stations, modules,
// accessories and parts. What an entry is built from shows beside its preview, not here.
const collapsed = ref(new Set<string>())
function toggleCollection(id: string, open: boolean) {
  const next = new Set(collapsed.value)
  if (open) next.delete(id)
  else next.add(id)
  collapsed.value = next
}

const visible = computed(() => {
  const term = search.value.trim().toLowerCase()
  return grouped(entries.value)
    .map((c) => ({ ...c, levels: levelsOf(c.items, term) }))
    .map((c) => ({ ...c, count: c.levels.reduce((n, l) => n + l.count, 0) }))
    .filter((c) => c.count > 0)
})

function levelsOf(all: Entry[], term: string) {
  return levels
    .map((level) => {
      const inLevel = all.filter((e) => e.level === level.level)
      const matching = term ? inLevel.filter((e) => `${e.name} ${e.id} ${e.group ?? ''} ${e.description ?? ''}`.toLowerCase().includes(term)) : inLevel
      const names = [...new Set(matching.map((e) => e.group ?? ''))].sort((a, b) => (groupOrder.indexOf(a) + 1 || 99) - (groupOrder.indexOf(b) + 1 || 99))
      return { ...level, count: matching.length, groups: names.map((name) => ({ name, entries: matching.filter((e) => (e.group ?? '') === name) })) }
    })
    .filter((level) => level.count > 0)
}

// The tree's rows: a section for each collection, open while searching, with its levels and
// groups as headings and its entries below them.
const icons: Record<string, typeof IconStation> = { station: IconStation, module: IconModule, accessory: IconAccessory, part: IconPart }
const byKey = new Map<string, Entry>()
const items = computed<(TreeRow | TreeHeading | TreeSection)[]>(() => {
  byKey.clear()
  const term = search.value.trim()
  return visible.value.flatMap((c) => {
    const open = !collapsed.value.has(c.id) || !!term
    const head: TreeSection = { key: `c:${c.id}`, section: c.name, open, count: c.count }
    if (!open) return [head]
    return [
      head,
      ...c.levels.flatMap((level) => [
        { key: `l:${c.id}:${level.level}`, heading: level.title, count: level.count } as TreeHeading,
        ...level.groups.flatMap((group) => [
          ...(group.name ? [{ key: `g:${c.id}:${level.level}:${group.name}`, heading: group.name, depth: 1 } as TreeHeading] : []),
          ...group.entries.map((entry): TreeRow => {
            const k = `e:${c.id}:${key(entry)}`
            byKey.set(k, entry)
            return {
              key: k,
              label: entry.name,
              depth: group.name ? 1 : 0,
              icon: entry.error ? IconWarning : icons[entry.level],
              selected: !!current.value && key(current.value) === key(entry),
              parent: `c:${c.id}`,
              title: entry.error,
              danger: !!entry.error,
            }
          }),
        ]),
      ]),
    ]
  })
})

function select(k: string) {
  const entry = byKey.get(k)
  if (entry) void show(entry)
}
function toggle(k: string, open: boolean) {
  if (k.startsWith('c:')) toggleCollection(k.slice(2), open)
}

const hint = computed(() =>
  current.value?.level === 'station'
    ? 'No PLC runs here: switch signals on the right or use the console · drag to orbit'
    : 'Click a part to inspect it · switch its signals on the right · drag to orbit',
)
</script>

<template>
  <main class="flex h-full min-h-0 gap-1.5">
    <UiPanel v-model:size="treeWidth" joined="left" edge="left" :min="180" :max="480" size-label="Width of the library's tree">
      <aside class="flex h-full min-w-0 flex-col" aria-label="Catalog">
        <UiPanelHeader title="Library" />
        <UiSearch v-model="search" label="Search the library" class="mx-2 mb-2 shrink-0" />
        <UiTree v-if="visible.length" :items="items" label="Library" class="min-h-0 flex-1 overflow-auto px-1.5 pb-2" @select="select" @toggle="toggle" />
        <div v-else class="flex flex-col items-center px-3 pt-4">
          <TaktwinMascot mood="search" ground class="mb-2 w-32" />
          <UiEmpty>Nothing matches “{{ search }}”.</UiEmpty>
        </div>
      </aside>
    </UiPanel>

    <div class="flex min-w-0 flex-1 flex-col gap-1.5">
      <UiMessage v-if="openError" class="m-auto max-w-md">Could not open this entry: {{ openError }}</UiMessage>
      <UiPanel v-else-if="scene"
        ><div class="relative grid min-h-0 flex-1">
          <StationViewer preview :root="rootInstance?.id ?? null" :hint="hint" /></div
      ></UiPanel>
      <StationDock v-if="scene && !openError" place="bottom" />
    </div>

    <UiPanel v-model:size="detailsWidth" edge="right" :min="260" :max="560" size-label="Width of the details">
      <LibraryDetails @open="show" />
    </UiPanel>
  </main>
</template>
