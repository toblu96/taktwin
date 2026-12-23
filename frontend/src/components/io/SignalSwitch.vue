<script setup lang="ts">
// A signal's lamp that switches it, as an illuminated push button on a control panel: raised and
// edged, so that it is seen to be pressed also while off, and lit in the lamp's colour while on.
// It takes the room of a SignalLamp and reaches over it, so that nothing moves when one takes the
// other's place, as the I/O test starts and ends.
defineProps<{ on: boolean; out?: boolean; name: string }>()
</script>

<template>
  <button
    type="button"
    class="-m-1.25 grid size-5 shrink-0 cursor-default place-items-center rounded-full border border-solid bg-s2 p-0 hover:bg-s3 active:bg-s0"
    :class="on ? (out ? 'border-lamp-out shadow-[0_0_6px_var(--t-lamp-out)]' : 'border-lamp-in shadow-[0_0_6px_var(--t-lamp-in)]') : 'border-control shadow-thumb'"
    :aria-pressed="on"
    :aria-label="`Switch ${name} ${on ? 'off' : 'on'}`"
  >
    <span class="size-2.5 rounded-full" :class="on ? (out ? 'bg-lamp-out' : 'bg-lamp-in') : 'bg-faint'" />
  </button>
</template>
