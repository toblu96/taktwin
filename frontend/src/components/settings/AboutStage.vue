<script setup lang="ts">
import TaktwinMascot from '../shell/TaktwinMascot.vue'

// The top of About: Takt and Twin on the floor of a station, on the ground of the 3D view, which
// is the same in dark and light, and beside them the name and what Taktwin is.
</script>

<template>
  <div class="flex h-58 items-center overflow-hidden rounded-card bg-view text-on-view">
    <div class="relative h-full w-72 shrink-0">
      <img src="/stage.svg" alt="" class="absolute top-[62px] left-2 w-70" />
      <TaktwinMascot class="absolute -top-1.5 left-8.5 w-54" />
    </div>
    <div class="min-w-0 pr-8 pl-6">
      <img src="/wordmark-on-light.svg" alt="Taktwin" class="mb-3 block h-9" />
      <p class="m-0 max-w-80">A PLC training simulator with a 3D digital twin of production stations.</p>
    </div>
  </div>
</template>
