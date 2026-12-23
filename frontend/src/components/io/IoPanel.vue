<script setup lang="ts">
import { computed, ref } from 'vue'
import { simulation } from '../../state/sim'
import UiSegmented from '../../ui/UiSegmented.vue'
import IoTable from './IoTable.vue'

// The inputs and outputs of a running station, in the side bar while no module is selected: the
// signals of a PLC, live. During the I/O test, started in the top bar, the outputs are switched
// here, where their lamps turn into push buttons; what else there is to know about the test stands on
// the amber frame round the 3D view, so that nothing moves here. With several PLCs, the one shown is picked here.
const { scene } = simulation

const index = ref(0)
const plcs = computed(() => (scene.value?.plcs ?? []).map((p, i) => ({ value: String(i), label: scene.value?.instances?.find((m) => m.id === p.module)?.name ?? 'PLC' })))
const picked = computed({ get: () => String(index.value), set: (v: string) => (index.value = Number(v)) })
</script>

<template>
  <!-- It scrolls, so Tab gets there and the arrow keys scroll it. -->
  <div tabindex="0" role="region" aria-label="Inputs and outputs" class="focus-visible:-outline-offset-2">
    <section v-if="plcs.length > 1" class="t-section">
      <UiSegmented v-model="picked" label="PLC" :options="plcs" />
    </section>
    <section class="t-section">
      <IoTable :index="index" />
    </section>
  </div>
</template>
