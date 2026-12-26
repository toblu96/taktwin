<script setup lang="ts">
import type { Mood } from '../../../../branding/mascot/mascot.js'
import TaktwinMascot from './TaktwinMascot.vue'

// Takt and Twin on the floor of a station, on the ground of the 3D view, which is the same in dark
// and light. Give it a height: it keeps its shape, and the ground around it is the parent's bg-view.
defineProps<{ mood?: Mood; sign?: string[] }>()
</script>

<template>
  <div class="relative aspect-288/232 shrink-0" aria-hidden="true">
    <img src="/stage.svg" alt="" class="absolute top-[26.7%] left-[2.8%] w-[97.2%]" />
    <TaktwinMascot :mood="mood" :sign="sign" class="absolute -top-[2.6%] left-[11.8%] w-3/4" />
  </div>
</template>
