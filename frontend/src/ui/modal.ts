import { computed, inject, onMounted, onUnmounted, provide, ref, watch, type InjectionKey, type Ref } from 'vue'
import { bindPersistentLayer } from '@ui-sdk/core'

// Whether a dialog is open over the page. While one is, the page behind it takes no keys: its
// own shortcuts, such as Delete for a workpiece or Esc for the settings, are not meant then.
const open = ref(0)
export const modalOpen = computed(() => open.value > 0)

// Counts a dialog as open while it is, until it leaves the page. It gives the dialog's layer:
// how many are open with it, which a sheet's own shortcuts listen at.
export function countsAsModal(isOpen: Ref<boolean>): number {
  let counted = false
  const count = (now: boolean) => {
    if (now !== counted) open.value += now ? 1 : -1
    counted = now
  }
  watch(isOpen, count, { immediate: true })
  onUnmounted(() => count(false))
  return open.value
}

// How many dialogs were open as a key went down, before anything answered it: a key that closes
// a dialog still reaches what is behind it once the dialog is gone.
const layerOf = new WeakMap<Event, number>()
window.addEventListener('keydown', (e) => layerOf.set(e, open.value), true)

// Hears the keys pressed at a layer, wherever its focus is, but not those for a dialog over it:
// the page is layer 0, a sheet over it 1. It gives what stops it.
export function onLayerKey(layer: number, hear: (e: KeyboardEvent) => void): () => void {
  const listen = (e: KeyboardEvent) => {
    if ((layerOf.get(e) ?? open.value) === layer) hear(e)
  }
  window.addEventListener('keydown', listen)
  return () => window.removeEventListener('keydown', listen)
}

// Hears the keys pressed on the page, wherever its focus is, but not those for a dialog over it.
export function onPageKey(hear: (e: KeyboardEvent) => void): () => void {
  return onLayerKey(0, hear)
}

// Keeps an element over every dialog and its dimmed page, and usable: the buttons of the window.
// A press on it closes no dialog. It is a popover="manual", which is what puts it there, as a
// dialog is over any z-index.
export function staysOverModals(el: Ref<HTMLElement | null>) {
  let undo: (() => void) | undefined
  onMounted(() => {
    if (!el.value) return
    undo = bindPersistentLayer(el.value)
    el.value.showPopover()
  })
  onUnmounted(() => undo?.())
}

// A sheet tells what it holds which layer it is, so that the tool inside listens there; outside
// a sheet, that is the page.
const layerKey: InjectionKey<number> = Symbol('layer')
export const provideLayer = (layer: number) => provide(layerKey, layer)
export const injectLayer = () => inject(layerKey, 0)
