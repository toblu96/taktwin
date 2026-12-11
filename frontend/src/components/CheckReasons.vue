<script setup lang="ts">
import type { Check } from '../../bindings/github.com/toblu96/taktwin/internal/exercise'

// Why a line of a check failed, set off from the lines around it: what it expected and did
// not get, what of the station was not as it should be, in words, and below that the values
// the line's expression read, for those who want them as written.
defineProps<{ line: Check }>()
</script>

<template>
  <div class="mt-1 rounded-control border border-solid border-danger bg-s1 px-2.5 py-1.5 text-xs select-text">
    <p v-if="line.missed" class="m-0 font-medium text-fg">{{ line.missed }}.</p>
    <ul v-if="line.reasons?.length" class="m-0 mt-0.5 pl-4 text-fg">
      <li v-for="(r, i) in line.reasons" :key="i">{{ r }}</li>
    </ul>
    <p v-if="line.why" class="m-0 mt-1 font-mono text-muted">{{ line.why }}</p>
  </div>
</template>
