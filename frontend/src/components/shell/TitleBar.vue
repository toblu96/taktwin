<script setup lang="ts">
import { frame, fullscreen } from '../../state/window'

// The bar along the top of a window, instead of the system's title bar: it moves the window, and
// a double click makes it large, wherever it has no control. It leaves the room that the window's
// buttons take, the Mac's own at its start and those of WindowFrame at its end on Windows, which
// also shows the app's icon there. Its content is the window's: an open project, or a program.
</script>

<template>
  <header class="t-window-bar relative flex h-10 shrink-0 items-center" :class="[frame === 'mac' && !fullscreen ? 'pl-21' : 'pl-2', frame === 'windows' ? 'pr-39' : 'pr-3.5']">
    <span class="t-window-drag" />
    <img v-if="frame === 'windows'" src="/logo-tiny.svg" alt="" class="mr-2 ml-3 size-4 shrink-0" draggable="false" />
    <slot />
  </header>
</template>
