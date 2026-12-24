<script setup lang="ts">
import { useSim } from '../../state/sim'
import PinLamp from './PinLamp.vue'
import type { SceneConnector } from '../../../bindings/github.com/toblu96/taktwin/internal/model'

// The pins of a module, connector by connector, with their live state, what each is for and
// which PLC signal is wired to it. In the library any free signal can be switched by its lamp,
// in a running station a PLC output during the I/O test, which the top bar starts.
defineProps<{ connectors: SceneConnector[] }>()

const sim = useSim()
const { service, snapshot } = sim

const row = 'flex min-h-7 items-center gap-2.5 py-0.5'
</script>

<template>
  <section v-for="connector in connectors" :key="connector.id" class="t-section">
    <h3 class="t-section-title">
      {{ connector.type === 'wires' ? 'Signals' : connector.id }}
      <span v-if="connector.type !== 'wires'" class="ml-1 font-normal tracking-normal normal-case">{{ connector.label }}</span>
    </h3>
    <ul class="m-0 list-none p-0">
      <li v-for="pin in connector.pins" :key="pin.pin" :class="row">
        <PinLamp :pin="pin" />
        <span v-if="connector.type !== 'wires'" class="w-6 shrink-0 font-mono text-xs font-semibold" :class="pin.wired ? '' : 'text-faint'">{{ pin.pin }}</span>
        <span class="min-w-0 flex-1">
          <template v-if="pin.function">
            <span class="block truncate">{{ pin.function }}</span>
            <span v-if="pin.source" class="block truncate text-xs text-muted">{{ pin.source }}</span>
          </template>
          <span v-else class="text-xs text-faint">{{ pin.spare ? 'Spare' : 'Not used' }}</span>
        </span>
        <span class="shrink-0 text-right font-mono text-xs leading-tight" v-tip="pin.invert ? 'Inverted at the source' : undefined">
          <span v-if="pin.analog && pin.wired" class="mr-2 text-lamp-in">{{ (snapshot?.states?.[pin.state] ?? 0).toFixed(2) }} V</span>
          <template v-if="pin.plcName">
            <span class="block">{{ pin.invert ? '¬' : '' }}{{ pin.plcName }}</span>
            <span class="block text-2xs text-muted" v-tip="pin.address">{{ pin.shown || pin.address }}</span>
          </template>
          <span v-else-if="pin.wired && !pin.address && !service.SetPin && !pin.analog" class="text-2xs text-muted">not wired to the PLC</span>
        </span>
      </li>
    </ul>
  </section>
</template>
