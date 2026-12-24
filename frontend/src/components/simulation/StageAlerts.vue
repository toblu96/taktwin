<script setup lang="ts">
import { computed } from 'vue'
import { Service } from '../../../bindings/github.com/toblu96/taktwin/internal/simapp'
import { simulation } from '../../state/sim'
import IconAllOff from '~icons/fluent/circle-off-16-regular'
import UiButton from '../../ui/UiButton.vue'
import UiMessage from '../../ui/UiMessage.vue'

// What happened on the station that needs an answer, over the top of the 3D view: something ran
// into something, or workpieces fell off. A fall stays until it is acknowledged. During the I/O
// test an amber frame runs round the view, so that the outputs being off the programs is never
// missed, with a bar in its corner that switches every output off, and that says so when an
// external PLC keeps running on its own: the app's own soft PLC is reached over a link too, but
// nobody needs to know. The test ends at its switch in the top bar. While the computer is too
// slow for the station, an external PLC runs ahead of it, and what goes wrong may not be its
// program's fault: that is said before the faults it leads to.
const { snapshot } = simulation
const external = computed(() => (snapshot.value?.plcs ?? []).some((p) => p?.ownTime && p.link?.state === 'connected'))
const onAmber =
  'inline-flex h-5.5 cursor-default items-center gap-1 rounded-sm border-0 bg-transparent px-1.5 text-xs font-medium text-on-accent hover:bg-on-accent/12 [--t-ring-color:var(--t-on-accent)]'
</script>

<template>
  <div v-if="snapshot?.ioTest" class="pointer-events-none absolute inset-0 z-10 rounded-card-fill border-2 border-solid border-accent">
    <div
      class="pointer-events-auto absolute bottom-0 left-0 flex items-center gap-1 rounded-tr-card bg-accent py-1 pr-1 pl-2 text-xs whitespace-nowrap text-on-accent"
      role="toolbar"
      aria-label="I/O test"
    >
      <span class="mr-1 font-semibold">I/O test: outputs by hand</span>
      <span v-if="external" class="mr-1">The external PLC runs on</span>
      <span class="h-3.5 w-px bg-on-accent/30" />
      <button type="button" :class="onAmber" @click="Service.ClearTestOutputs()"><IconAllOff class="size-3.5" />All outputs off</button>
    </div>
  </div>
  <div class="pointer-events-none absolute inset-x-0 top-3 z-10 flex flex-col items-center gap-2 px-4" role="status">
    <UiMessage v-if="snapshot?.reaches && snapshot.reaches < 1 && external" class="pointer-events-auto max-w-full" color="amber" floating>
      This computer is too slow, and the PLC outside the app runs ahead: faults may not come from its program.
    </UiMessage>
    <UiMessage v-for="text in snapshot?.collisions ?? []" :key="text" class="pointer-events-auto max-w-full" floating>{{ text }}</UiMessage>
    <UiMessage v-if="snapshot?.fellOff" class="pointer-events-auto" floating>
      {{ snapshot.fellOff === 1 ? 'A workpiece' : `${snapshot.fellOff} workpieces` }} fell off the station.
      <template #action><UiButton size="sm" @click="Service.AcknowledgeFellOff()">Acknowledge</UiButton></template>
    </UiMessage>
  </div>
</template>
