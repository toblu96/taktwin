<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import type { EntryRef, SceneTest } from '../../../bindings/github.com/toblu96/taktwin/internal/model'
import { collectionName, editable } from '../../state/collections'
import { current, entries, preview, reload, reset, rootInstance } from '../../state/library'
import { newProject } from '../../state/sim'
import ModuleHelp from '../help/ModuleHelp.vue'
import { useModuleHelp } from '../help/moduleHelp'
import ConnectorsSection from '../wiring/ConnectorsSection.vue'
import PlcSection from '../plc/PlcSection.vue'
import SettingsSection from '../station/SettingsSection.vue'
import WidgetList from '../station/WidgetList.vue'
import UiTree, { type TreeRow } from '../../ui/UiTree.vue'
import UiPanelHeader from '../../ui/UiPanelHeader.vue'
import UiIconButton from '../../ui/UiIconButton.vue'
import UiButton from '../../ui/UiButton.vue'
import IconModule from '~icons/fluent/cube-16-regular'
import IconAccessory from '~icons/fluent/toolbox-16-regular'
import IconPlc from '~icons/fluent/developer-board-16-regular'
import IconUp from '~icons/fluent/chevron-left-16-regular'
import IconAdd from '~icons/fluent/add-16-regular'
import IconOpen from '~icons/fluent/open-16-regular'
import IconReset from '~icons/fluent/arrow-counterclockwise-16-regular'
import IconReload from '~icons/fluent/arrow-sync-16-regular'
import IconDone from '~icons/fluent/checkmark-16-regular'
import UiMessage from '../../ui/UiMessage.vue'
import UiMore from '../../ui/UiMore.vue'

// What the library shows: the entry chosen, or a part of it clicked in the preview, with the help
// on its signals and how it behaves, what it holds as a tree, ways to try it and its settings.
defineEmits<{ open: [entry: EntryRef] }>()

const { actionMessage, runAction, scene, selected, selection } = preview

const LEVELS: { [level: string]: string } = { station: 'Station', module: 'Module', accessory: 'Accessory', part: 'Part' }

const entry = computed(() => entries.value.find((e) => e.ref === current.value?.ref && e.level === current.value?.level) ?? null)

// What the panel shows: a part clicked in the preview, or else the entry itself.
const shown = computed(() => selected.value ?? rootInstance.value)
const name = computed(() => shown.value?.name ?? entry.value?.name ?? '')
const description = computed(() => shown.value?.description || entry.value?.description || '')
const level = computed(() => shown.value?.level ?? current.value?.level ?? '')
const group = computed(() => {
  const ref = selected.value?.ref ?? current.value?.ref
  return entries.value.find((e) => e.ref === ref)?.group ?? ''
})
const collection = computed(() => {
  const ref = selected.value?.ref ?? current.value?.ref
  const e = entries.value.find((x) => x.ref === ref && (selected.value ? x.level !== 'station' : x.level === current.value?.level))
  return e ? collectionName(e.collection) : ''
})
// Whether the files of what is shown are ones its author can change here.
const own = computed(() => {
  const { ref, level } = selected.value ?? current.value ?? {}
  const entry = entries.value.find((e) => e.ref === ref && e.level === level)
  return !!entry && editable(entry.collection)
})
const parent = computed(() => (scene.value?.instances ?? []).find((i) => i.id === selected.value?.parent) ?? null)

// What it holds, as a tree: a module's parts, or a station's modules with theirs. A row opens
// to what it holds in turn; choosing one shows it here, with the way back above.
const listed = computed(() => (scene.value?.instances ?? []).filter((i) => !i.selectAs))
const open = ref(new Set<string>())
watch(current, () => (open.value = new Set()))
function toggle(id: string, to: boolean) {
  const next = new Set(open.value)
  if (to) next.add(id)
  else next.delete(id)
  open.value = next
}
function rows(parent: string, depth: number): TreeRow[] {
  return listed.value
    .filter((i) => (i.parent ?? '') === parent)
    .flatMap((i) => {
      const children = listed.value.some((c) => c.parent === i.id)
      const row: TreeRow = {
        key: i.id,
        label: i.name,
        depth,
        icon: i.isPlc ? IconPlc : i.level === 'module' ? IconModule : IconAccessory,
        children,
        open: open.value.has(i.id),
        parent: depth > 0 ? parent : undefined,
      }
      return [row, ...(children && row.open ? rows(i.id, depth + 1) : [])]
    })
}
const inside = computed(() => rows(shown.value?.id ?? '', 0))

// What it does by its signals, and how it moves.
const { help, loaded } = useModuleHelp(preview, () => (shown.value && !shown.value.isPlc ? shown.value.id : null))
const helped = computed(() => !!shown.value && loaded.value === shown.value.id && !!(help.value?.parts?.length || help.value?.also?.length))

// What the module's author got wrong in its help. Only the library says so: in a station it is
// left out, as nobody there can do anything about it.
const mistakes = computed(() => (shown.value && loaded.value === shown.value.id ? (help.value?.problems ?? []) : []))

// What the file has that this version does not know: something newer, or misspelt.
const unknown = computed(() => entry.value?.unknown ?? [])

// Its author changes the files and looks at them here again. A tick says that they were read, as
// nothing else shows it where nothing changed.
const reloaded = ref(false)
let ticked = 0
async function readAgain() {
  await reload()
  reloaded.value = true
  window.clearTimeout(ticked)
  ticked = window.setTimeout(() => (reloaded.value = false), 1500)
}
onBeforeUnmount(() => window.clearTimeout(ticked))

const parameters = computed(() => {
  const all = scene.value?.parameters ?? []
  return shown.value ? all.filter((p) => p.module === shown.value?.id) : all
})

// The entry a clicked part comes from, to open it on its own.
const shownEntry = computed(() => {
  const instance = selected.value
  if (!instance) return null
  return entries.value.find((e) => e.ref === instance.ref && e.level === instance.level) ?? null
})

const kinds = computed(() => scene.value?.workpieces.kinds ?? [])
const tests = computed(() => shown.value?.tests ?? [])
const controls = computed(() => shown.value?.controls ?? [])
// The kinds of workpiece a test takes, as the module says, or all of them.
const kindsFor = (test: SceneTest) => (test.kinds?.length ? kinds.value.filter((k) => test.kinds?.includes(k.id)) : kinds.value)

const hasConnectors = computed(() => (shown.value?.connectors ?? []).length > 0)

// A workpiece held at a sensor is swapped; on a transport they queue up.
async function tryWorkpiece(test: SceneTest, kind: string) {
  if (test.holds) await runAction(test.clear)
  await runAction(test.place, { kind })
}

// Only the name of what is shown stays in place, and the rest scrolls. Something else starts at
// its top again, while reading the files of the same thing again keeps the place.
const page = ref<HTMLElement>()
const subject = computed(() => `${current.value?.level} ${current.value?.ref} ${selected.value?.id ?? ''}`)
watch(subject, () => page.value?.scrollTo(0, 0), { flush: 'post' })

// Makes a project on the station, and opens it.
const starts = computed(() => current.value?.level === 'station' && !selected.value)
const startProject = () => current.value && newProject({ station: current.value.id, exercise: '' })
</script>

<template>
  <aside class="flex h-full min-h-0 flex-col" aria-label="Details">
    <div v-if="current" class="shrink-0 border-0 border-b border-solid border-line">
      <UiPanelHeader thing :title="name">
        <template v-if="selected" #before>
          <UiIconButton :label="`Back to ${parent?.name ?? entry?.name}`" @click="selection = parent && parent.id !== rootInstance?.id ? parent.id : null"><IconUp /></UiIconButton>
        </template>
        <template #note
          >{{ LEVELS[level] ?? level }}<template v-if="group"> · {{ group }}</template><template v-if="collection"> · {{ collection }}</template> ·
          <span class="font-mono">{{ shown?.module ?? current.id }}</span><template v-if="shown?.version"> · v{{ shown.version }}</template></template
        >
        <template #actions>
          <UiIconButton v-if="own" label="Reload" tip="Reload: reads the files again, after you changed them" @click="readAgain"
            ><component :is="reloaded ? IconDone : IconReload"
          /></UiIconButton>
          <UiIconButton v-if="!selected" label="Reset" tip="Reset: puts everything back to its start" @click="reset()"><IconReset /></UiIconButton>
        </template>
      </UiPanelHeader>
    </div>

    <div v-if="current" ref="page" class="min-h-0 flex-1 overflow-y-auto">
      <UiMessage v-if="entry?.error" shape="strip">{{ entry.error }}</UiMessage>
      <UiMessage v-if="unknown.length" shape="strip" color="neutral"
        ><b class="block font-semibold">{{ unknown.length === 1 ? 'A field is left out' : `${unknown.length} fields are left out` }}</b>This version of Taktwin does not know
        <template v-for="(f, i) in unknown.slice(0, 5)" :key="f">{{ i ? ', ' : '' }}<code>{{ f }}</code></template
        >{{ unknown.length > 5 ? ' and more' : '' }}. Either a newer one added {{ unknown.length === 1 ? 'it, or it is' : 'them, or they are' }} misspelt.</UiMessage
      >
      <UiMessage v-if="actionMessage" shape="strip"><span class="inline-block first-letter:uppercase">{{ actionMessage }}</span></UiMessage>

      <UiMessage v-for="(m, i) in mistakes" :key="i" shape="strip" :color="m.settings ? 'neutral' : 'red'"><b class="block font-semibold">{{ m.title }}</b>{{ m.text }}</UiMessage>

      <section v-if="description || starts || shownEntry" class="t-section flex flex-col gap-3">
        <UiMore v-if="description" :key="subject" :text="description" />
        <div v-if="starts || shownEntry" class="flex flex-wrap gap-2">
          <UiButton v-if="starts" color="amber" @click="startProject"><IconAdd />New project</UiButton>
          <UiButton v-if="shownEntry" @click="$emit('open', shownEntry)"><IconOpen />Open on its own</UiButton>
        </div>
      </section>

      <section v-if="helped" class="t-section"><ModuleHelp :key="shown!.id" :help="help!" :instance="shown!.id" own /></section>

      <section v-if="inside.length" class="t-section">
        <h3 class="t-section-title">Contains</h3>
        <UiTree :items="inside" :label="`What ${name} holds`" class="-mx-1.5" @select="(id) => (selection = id)" @toggle="toggle" />
      </section>

      <section v-if="tests.length || controls.length" class="t-section">
        <h3 class="t-section-title">Try it</h3>
        <div v-for="test in tests" :key="test.place" class="mb-3 last:mb-0">
          <p class="m-0 mb-1.5 text-muted">{{ test.label }}</p>
          <div class="flex flex-wrap gap-1.5">
            <UiButton v-for="kind in kindsFor(test)" :key="kind.id" size="sm" @click="tryWorkpiece(test, kind.id)">
              <span class="size-3 rounded-full shadow-[0_0_0_1px_var(--t-piece-edge)]" :style="{ background: kind.material.color }" />{{ kind.label }}
            </UiButton>
            <UiButton variant="ghost" size="sm" @click="runAction(test.clear)">Remove</UiButton>
          </div>
        </div>
        <WidgetList v-if="controls.length" :widgets="controls" />
      </section>

      <SettingsSection :parameters="parameters" :faults="shown?.faults ?? []" :values="[]" :named="!shown" />

      <PlcSection v-if="shown?.isPlc" />
      <ConnectorsSection v-else-if="hasConnectors && loaded === shown?.id && !help?.parts?.length" :connectors="shown?.connectors ?? []" />
    </div>
  </aside>
</template>
