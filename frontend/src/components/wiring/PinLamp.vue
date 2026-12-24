<script setup lang="ts">
import { computed } from 'vue'
import { Service } from '../../../bindings/github.com/toblu96/taktwin/internal/simapp'
import type { ScenePin } from '../../../bindings/github.com/toblu96/taktwin/internal/model'
import { simulation, useSim } from '../../state/sim'
import SignalLamp from '../io/SignalLamp.vue'
import SignalSwitch from '../io/SignalSwitch.vue'

// The lamp of a module's pin, live. In the library any free signal can be switched by it, in a
// running station a PLC output during the I/O test, which the top bar starts.
const props = defineProps<{ pin: ScenePin }>()

const sim = useSim()
const { service, snapshot, stateOn } = sim

const testOutput = computed(() => sim === simulation && !!snapshot.value?.ioTest && props.pin.output && !!props.pin.address)
const canSwitch = computed(() => (props.pin.forcible && !!service.SetPin) || testOutput.value)

function toggle() {
  const pin = props.pin
  const on = !stateOn(pin.state)
  if (testOutput.value) void Service.SetTestOutputFor(pin.plc ?? '', pin.address ?? '', on)
  else void service.SetPin?.(pin.state, on)
}
</script>

<template>
  <span class="grid w-4 shrink-0 place-items-center" :class="pin.wired ? '' : 'opacity-50'">
    <span v-if="pin.analog" class="text-title leading-none text-muted" v-tip="'Analogue signal'">~</span>
    <SignalSwitch v-else-if="canSwitch" :on="stateOn(pin.state)" :out="pin.output" :name="pin.function || pin.pin" @click="toggle" />
    <SignalLamp v-else :on="stateOn(pin.state)" :out="pin.output" />
  </span>
</template>
