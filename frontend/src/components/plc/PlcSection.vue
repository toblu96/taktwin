<script setup lang="ts">
import { computed, ref } from 'vue'
import { ProgramService } from '../../../bindings/github.com/toblu96/taktwin/internal/simapp'
import { openProgram, plcStates, simulation, useSim } from '../../state/sim'
import IoTable from '../io/IoTable.vue'
import PlcConnection from './PlcConnection.vue'
import IconCode from '~icons/fluent/code-16-regular'
import IconWindow from '~icons/fluent/window-new-16-regular'

// A PLC: in a running station how it is connected, then, for the soft PLC, its program, what runs
// and its step; its signals in the library. In the simulation the inputs and outputs have their
// own panel, so the PLC's own view leaves its signals out.
withDefaults(defineProps<{ signals?: boolean; connection?: boolean }>(), { signals: true, connection: true })

const sim = useSim()
const { plcId, plcScene, plcView, scene } = sim
// The mode the connection shows, which decides whether there is a program to write.
const mode = ref('none')
const hasSignals = computed(() => {
  const p = plcScene.value
  return !!(p?.inputs?.length || p?.outputs?.length || p?.analog?.length || p?.analogOutputs?.length)
})
</script>

<template>
  <PlcConnection v-if="sim === simulation && connection" :key="`${scene?.id}:${plcId}`" v-model:mode="mode" />
  <section v-if="sim === simulation && (!connection || mode === 'soft')" class="t-section">
    <h3 class="t-section-title">Program</h3>
    <dl class="m-0 mb-3 grid grid-cols-[auto_minmax(0,1fr)] gap-x-3 gap-y-1">
      <dt class="text-muted">Runs</dt>
      <dd class="m-0 truncate">{{ plcView?.plc || 'No PLC' }}</dd>
      <template v-if="plcView?.step">
        <dt class="text-muted">Step</dt>
        <dd class="m-0 truncate font-mono text-xs leading-5"><b class="font-semibold text-accent-ink">S{{ plcView.step.number }}</b> {{ plcView.step.label }}</dd>
      </template>
    </dl>
    <p class="m-0 mb-2.5 text-xs text-muted">Structured Text, run by the soft PLC. Watch and force its variables while it runs.</p>
    <div class="flex flex-wrap gap-2">
      <button class="t-btn" @click="openProgram(plcId, plcStates[plcId]?.version)"><IconCode class="size-4" />Edit program</button>
      <button class="t-btn" title="Beside the simulation, in a window of its own" @click="ProgramService.OpenWindow(plcId, plcStates[plcId]?.version ?? '')">
        <IconWindow class="size-4" />Open in window
      </button>
    </div>
  </section>
  <section v-if="signals && hasSignals" class="t-section">
    <IoTable />
  </section>
</template>
