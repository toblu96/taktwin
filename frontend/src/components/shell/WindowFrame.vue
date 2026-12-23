<script setup lang="ts">
import { ref } from 'vue'
import { Window } from '@wailsio/runtime'
import { modalOpen, staysOverModals } from '../../ui/modal'
import { frame, maximised, trackWindow } from '../../state/window'
import IconMinimise from '~icons/fluent/subtract-16-regular'
import IconMaximise from '~icons/fluent/maximize-16-regular'
import IconRestore from '~icons/fluent/square-multiple-16-regular'
import IconClose from '~icons/fluent/dismiss-16-regular'

// What belongs to the window rather than to the page, once in each window, and over everything:
// a dialog dims the page and the bar, but not the window's buttons, which stay as usable as the
// system's own. Those are drawn here on Windows only. While a dialog is open, the bar behind it
// still moves the window, through a strip over the dimmed bar, where a press closes nothing.
const over = ref<HTMLElement | null>(null)
staysOverModals(over)
trackWindow()

// Not reached with Tab, as in any window: Alt+Space and Alt+F4 do the same.
const button = 'flex w-11.5 cursor-default items-center justify-center border-0 bg-transparent p-0 text-fg'
</script>

<template>
  <div ref="over" popover="manual" class="pointer-events-none fixed inset-x-0 top-0 bottom-auto m-0 flex h-10 w-full justify-end border-0 bg-transparent p-0">
    <div v-if="modalOpen && frame !== 'none'" class="t-window-bar pointer-events-auto absolute inset-0" data-window-strip><span class="t-window-drag" /></div>
    <div v-if="frame === 'windows'" class="t-window-buttons pointer-events-auto relative flex" role="group" aria-label="Window">
      <button :class="[button, 'hover:bg-hover active:bg-press']" tabindex="-1" aria-label="Minimise" v-tip="'Minimise'" @click="Window.Minimise()"><IconMinimise /></button>
      <button
        :class="[button, 'hover:bg-hover active:bg-press']"
        tabindex="-1"
        :aria-label="maximised ? 'Restore' : 'Maximise'"
        v-tip="maximised ? 'Restore' : 'Maximise'"
        @click="Window.ToggleMaximise()"
      >
        <component :is="maximised ? IconRestore : IconMaximise" />
      </button>
      <button :class="[button, 'hover:bg-danger hover:text-on-danger']" tabindex="-1" aria-label="Close the window" v-tip="'Close'" @click="Window.Close()"><IconClose /></button>
    </div>
  </div>
</template>
