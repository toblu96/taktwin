<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import WidgetList from './WidgetList.vue'
import UiIconButton from '../../ui/UiIconButton.vue'
import IconClose from '~icons/fluent/dismiss-16-regular'
import { thumbnails, useSim } from '../../state/sim'
import type { SceneInstance, SceneWidget } from '../../../bindings/github.com/toblu96/taktwin/internal/model'
import type { GhostPose, Handle, Overlay, SiteLine } from '../../viewer/build'
import { StationScene, type CameraView } from '../../viewer/scene'
import { borrowRenderer, giveBack } from '../../viewer/renderers'
import type { WebGLRenderer } from 'three'

const props = withDefaults(
  defineProps<{
    active?: boolean
    preview?: boolean
    root?: string | null
    hint?: string
    // The builder: no controls, but handles, a ghost to place and what modules line up with.
    building?: boolean
    overlay?: Overlay | null
    placing?: SiteLine[] | null
    ghost?: SceneInstance[] | null
    ghostPose?: GhostPose | null
    handle?: Handle | null
  }>(),
  {
    active: true,
    preview: false,
    root: null,
    hint: 'Click a module · press buttons on the console · double-click to focus · drag to orbit',
    building: false,
    overlay: null,
    placing: null,
    ghost: null,
    ghostPose: null,
    handle: null,
  },
)
const emit = defineEmits<{
  hover: [key: string, along: number]
  place: [key: string, along: number, touch: boolean]
  handle: [key: string, along: number, done: boolean]
  nudge: [axis: 'along' | 'across', sign: number]
  addBeside: [side: number]
}>()

const { actionMessage, highlight, operate, pickWorkpiece, scene: sceneData, selected, selection, service, snapshot, workpiece } = useSim()

const host = ref<HTMLDivElement>()
const failed = ref(false)
const popup = ref<HTMLDivElement>()

// What a widget does or shows, so that two widgets for the same thing compare equal.
function widgetKey(w: SceneWidget): string {
  if (w.type === 'button') return `action ${w.action} ${JSON.stringify(w.args ?? {})}`
  if (w.type === 'fill') return `fill ${w.fill}`
  if (w.type === 'switch' || w.type === 'push') return `control ${w.control}`
  return `state ${w.state}`
}

// What the station shows elsewhere while it runs: the widgets in its side bar, and the states of
// the clicked module's pins, which the panel on the right shows live.
const shownElsewhere = computed(() => {
  const keys = new Set<string>()
  const add = (w: SceneWidget) => {
    if (w.type !== 'group') keys.add(widgetKey(w))
    w.widgets?.forEach(add)
  }
  for (const d of sceneData.value?.docks ?? []) d.widgets?.forEach(add)
  for (const c of selected.value?.connectors ?? []) for (const p of c.pins ?? []) if (p.function) keys.add(`state ${p.state}`)
  return keys
})

// A module's popup holds only what is not shown elsewhere, and opens only when something is left.
// The builder shows no controls: they are for running the station.
function unshown(widgets: SceneWidget[]): SceneWidget[] {
  return widgets.flatMap((w) => {
    if (w.type !== 'group') return shownElsewhere.value.has(widgetKey(w)) ? [] : [w]
    const inner = unshown(w.widgets ?? [])
    return inner.length ? [{ ...w, widgets: inner }] : []
  })
}
const popupWidgets = computed(() => (props.building ? [] : unshown((selected.value?.controls ?? []).filter((w) => w.show !== 'panel'))))

let scene: StationScene | undefined
let observer: ResizeObserver | undefined
let view: CameraView | undefined
let builtFrom = ''
// The view keeps one renderer from mounting to unmounting, whatever scene it shows.
let renderer: WebGLRenderer | undefined
// The hint sits on the view in a quiet label, light as the view, that stays readable over the
// station without drawing the eye.
const chip = 'pointer-events-none absolute top-2 m-0 rounded-sm bg-view-note px-1.5 py-0.5 text-2xs text-on-view'

function start() {
  if (scene || !sceneData.value || !host.value || failed.value) return
  try {
    if (!renderer) {
      renderer = borrowRenderer()
      host.value.prepend(renderer.domElement)
    }
    scene = new StationScene(
      renderer,
      sceneData.value,
      {
        select: (id) => {
          selection.value = id === props.root ? null : id
        },
        pickWorkpiece: (id) => pickWorkpiece(id),
        control: (name, down, toggle) => operate(name, down, toggle),
        rendered: placePopup,
        build: {
          hover: (key, along) => emit('hover', key, along),
          place: (key, along, touch) => emit('place', key, along, touch),
          handle: (key, along, done) => emit('handle', key, along, done),
          nudge: (axis, sign) => emit('nudge', axis, sign),
          addBeside: (side) => emit('addBeside', side),
        },
      },
      // Workpieces are picked where they can be taken off, as in a running station.
      { fit: props.preview, view, building: props.building, workpieces: !props.building && !!service.TakeWorkpiece },
    )
  } catch (error) {
    console.error(error)
    failed.value = true
    return
  }
  if (import.meta.env.MODE === 'development') (window as any)[props.preview ? '__preview' : '__station'] = scene
  observer?.disconnect()
  observer = new ResizeObserver(([entry]) => {
    const { width, height } = entry.contentRect
    if (width > 0 && height > 0) scene?.resize(width, height)
  })
  observer.observe(host.value!)
  scene.setActive(props.active)
  if (scene.build) {
    if (props.overlay) scene.build.setOverlay(props.overlay)
    scene.build.setPlacing(props.placing)
    scene.build.setGhost(props.ghost)
    scene.build.poseGhost(props.ghostPose)
    scene.build.setHandle(props.handle)
  }
  scene.highlight(highlight.value?.instances ?? [], highlight.value?.at ?? null)
  if (snapshot.value) scene.update(snapshot.value)
  scene.select(selection.value)
  scene.pickWorkpiece(workpiece.value)
}

// Keeps the popup on its module as the camera moves, without a Vue update.
function placePopup() {
  const element = popup.value
  const id = selection.value
  if (!element || !id || !host.value) return
  const at = scene?.anchor(id)
  if (!at) return
  const margin = 8
  const gap = 40
  const width = element.offsetWidth
  const height = element.offsetHeight
  const room = host.value.clientWidth
  let x = at.x - width / 2
  let y = at.y - height - 12
  // With no room above its module, sit beside it instead of covering it.
  if (y < margin) {
    x = at.x < room / 2 ? at.x - width - gap : at.x + gap
    y = at.y
  }
  x = Math.min(Math.max(x, margin), room - width - margin)
  y = Math.min(Math.max(y, margin), host.value.clientHeight - height - margin)
  element.style.transform = `translate(${x}px, ${y}px)`
}

onMounted(start)

// The simulation's own view takes the picture a project keeps of its station.
const takeThumbnail = () => scene?.thumbnail() ?? null
if (!props.preview && !props.building) thumbnails.take = takeThumbnail

// A new scene in a preview: a parameter can change the shape, and the camera stays
// where it is unless it is another entry.
async function rebuild() {
  const sameEntry = scene && sceneData.value && builtFrom === sceneData.value.id
  view = sameEntry ? scene?.view() : undefined
  scene?.dispose()
  scene = undefined
  await nextTick()
  builtFrom = sceneData.value?.id ?? ''
  start()
}
watch(sceneData, rebuild)
watch(highlight, (h) => scene?.highlight(h?.instances ?? [], h?.at ?? null))
watch(
  () => props.overlay,
  (overlay) => overlay && scene?.build?.setOverlay(overlay),
)
watch(
  () => props.placing,
  (placing) => scene?.build?.setPlacing(placing),
)
watch(
  () => props.ghost,
  (ghost) => scene?.build?.setGhost(ghost),
)
watch(
  () => props.ghostPose,
  (pose) => scene?.build?.poseGhost(pose),
)
watch(
  () => props.handle,
  (handle) => scene?.build?.setHandle(handle),
)
watch(
  () => props.active,
  (active) => scene?.setActive(active),
)
watch(snapshot, (value) => {
  if (value) scene?.update(value)
})
watch(workpiece, (id) => scene?.pickWorkpiece(id))
watch(selection, (id) => {
  scene?.select(id)
  void nextTick(placePopup)
})

onBeforeUnmount(() => {
  if (thumbnails.take === takeThumbnail) thumbnails.take = null
  observer?.disconnect()
  scene?.dispose()
  if (renderer) giveBack(renderer)
})
</script>

<template>
  <!-- The 3D view keeps its own colours in a light and a dark look, as the station does. -->
  <div ref="host" class="relative min-h-0 bg-view">
    <p v-if="failed" class="absolute top-1/2 left-1/2 m-0 -translate-1/2 rounded-card bg-s1 px-4 py-3 text-danger shadow-pop" role="alert">
      3D view unavailable: this machine could not start WebGL.
    </p>
    <p v-else-if="hint" :class="chip" class="left-2 max-w-[calc(100%-1rem)]">{{ hint }}</p>
    <div v-if="popupWidgets.length" ref="popup" class="t-popup absolute top-0 left-0 min-w-44 p-3" role="dialog" :aria-label="selected?.name">
      <header class="mb-2 flex items-center justify-between gap-3">
        <strong class="font-semibold">{{ selected?.name }}</strong>
        <UiIconButton size="sm" label="Close" @click="selection = null"><IconClose /></UiIconButton>
      </header>
      <WidgetList :widgets="popupWidgets" />
    </div>
    <!-- Over the I/O test's frame, and above the bar in its corner while it runs. -->
    <p
      v-if="actionMessage"
      class="absolute left-1/2 z-20 m-0 max-w-[calc(100%-2rem)] -translate-x-1/2 rounded-card border border-danger/40 bg-s2 px-3 py-1.5 text-danger shadow-pop first-letter:uppercase"
      :class="snapshot?.ioTest ? 'bottom-11' : 'bottom-3'"
      role="status"
    >
      {{ actionMessage }}
    </p>
  </div>
</template>
