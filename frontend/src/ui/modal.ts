import { onUnmounted, ref, watch, type Ref } from 'vue'

// Whether a dialog is open over the page. While one is, the page behind it takes no keys: its
// own shortcuts, such as Delete for a workpiece or Esc for the settings, are not meant then.
const open = ref(0)

// Counts a dialog as open while it is, until it leaves the page.
export function countsAsModal(isOpen: Ref<boolean>) {
  let counted = false
  const count = (now: boolean) => {
    if (now !== counted) open.value += now ? 1 : -1
    counted = now
  }
  watch(isOpen, count, { immediate: true })
  onUnmounted(() => count(false))
}

// A key that closes a dialog still reaches the page once the dialog is gone, so whether one was
// open is kept as the key goes down, before anything answers it.
const behind = new WeakSet<Event>()
window.addEventListener('keydown', (e) => open.value > 0 && behind.add(e), true)

// Hears the keys pressed on the page, wherever its focus is, but not those for a dialog over
// it. It gives what stops it.
export function onPageKey(hear: (e: KeyboardEvent) => void): () => void {
  const listen = (e: KeyboardEvent) => {
    if (!behind.has(e)) hear(e)
  }
  window.addEventListener('keydown', listen)
  return () => window.removeEventListener('keydown', listen)
}
