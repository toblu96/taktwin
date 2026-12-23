<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue'
import { createTooltipController, Tooltip, TooltipContent } from '@ui-sdk/vue/tooltip'
import { tipOf, type Tip } from './tip'

// The one tooltip of a window, for everything with v-tip. It opens where the pointer rests, or
// where Tab brings the focus, and at once while going from one to the next. A press, a key or
// scrolling closes it. What is under the pointer is asked from the page rather than from each
// control's own events, as some browsers send a disabled button none, and there the tooltip is
// what says why it is disabled. It opens below, or on the side that data-tip-side names on what it
// belongs to or around that, as along a bar at the window's edge.
const DELAY = 450
const NEXT = 300

const controller = createTooltipController<Tip>()
const Content = TooltipContent<Tip>
const side = ref<'top' | 'right' | 'bottom' | 'left'>('bottom')
let shown: Element | null = null
let hiddenAt = 0
let tabbed = false
let timer: number | undefined

const under = () => Array.from(document.querySelectorAll('[data-tip]:hover')).at(-1) ?? null
function show(el: Element) {
  const tip = tipOf(el)
  if (!tip || shown === el) return
  shown = el
  side.value = (el.closest<HTMLElement>('[data-tip-side]')?.dataset.tipSide as typeof side.value) ?? 'bottom'
  void controller.open({ anchor: el, payload: tip })
}
function hide() {
  window.clearTimeout(timer)
  if (!shown) return
  shown = null
  hiddenAt = performance.now()
  controller.close()
}

function moved(e: PointerEvent) {
  if (e.pointerType === 'touch') return
  if (shown && under() !== shown) hide()
  window.clearTimeout(timer)
  timer = window.setTimeout(
    () => {
      const el = under()
      if (el) show(el)
    },
    performance.now() - hiddenAt < NEXT ? 30 : DELAY,
  )
}
function pressed(e: KeyboardEvent) {
  tabbed = e.key === 'Tab'
  hide()
}
function focused(e: FocusEvent) {
  const el = (e.target as Element).closest?.('[data-tip]')
  if (tabbed && el) show(el)
}

const events: [string, EventListener][] = [
  ['pointerover', moved as EventListener],
  ['pointerout', moved as EventListener],
  ['pointerdown', hide],
  ['keydown', pressed as EventListener],
  ['focusin', focused as EventListener],
  ['focusout', hide],
  ['wheel', hide],
  ['blur', hide],
]
onMounted(() => events.forEach(([name, run]) => window.addEventListener(name, run, { capture: true, passive: true })))
onBeforeUnmount(() => {
  events.forEach(([name, run]) => window.removeEventListener(name, run, { capture: true }))
  window.clearTimeout(timer)
})
</script>

<template>
  <Tooltip :controller="controller">
    <Content v-slot="{ state }" class="pointer-events-none z-70 max-w-72 rounded-control border border-control bg-s2 px-2 py-1 text-xs text-fg shadow-pop" :side="side">
      <template v-if="state.payload">
        <span class="flex items-center gap-1.5">
          <span class="min-w-0 wrap-anywhere">{{ state.payload.name }}</span>
          <kbd v-for="k in state.payload.keys" :key="k" class="shrink-0 rounded-sm border border-line bg-s0 px-1 font-sans text-2xs text-muted">{{ k }}</kbd>
        </span>
        <span v-if="state.payload.detail" class="block text-muted">{{ state.payload.detail }}</span>
      </template>
    </Content>
  </Tooltip>
</template>
