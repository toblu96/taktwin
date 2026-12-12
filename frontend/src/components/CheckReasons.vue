<script setup lang="ts">
import type { Check } from '../../bindings/github.com/toblu96/taktwin/internal/exercise'
import { showLine, showsLine } from '../check'
import IconEye from '~icons/fluent/eye-20-regular'

// Why a line of a check failed, set off from the lines around it: what it expected and did
// not get, what of the station was not as it should be, in words, and below that the values
// the line's expression read, for those who want them as written. Where the line was about
// modules of the station, they can be shown in it.
// With words, only the reasons show, as for a check on a station that is not on the page.
defineProps<{ line: Check; words?: boolean }>()
</script>

<template>
  <div class="mt-1 rounded-control border border-solid border-danger bg-s1 px-2.5 py-1.5 text-xs select-text">
    <p v-if="line.missed" class="m-0 font-medium text-fg">{{ line.missed }}.</p>
    <ul v-if="line.reasons?.length" class="m-0 mt-0.5 pl-4 text-fg">
      <li v-for="(r, i) in line.reasons" :key="i">{{ r }}</li>
    </ul>
    <p v-if="line.why" class="m-0 mt-1 font-mono text-muted">{{ line.why }}</p>
    <button
      v-if="line.instances?.length && !words"
      class="t-btn mt-1.5 gap-1.5 text-xs"
      :class="showsLine(line) ? 'bg-highlight' : ''"
      :aria-pressed="showsLine(line)"
      title="Mark the modules this line is about in the 3D view"
      @click="showLine(line)"
    >
      <IconEye class="size-4" />Show in the station
    </button>
  </div>
</template>
