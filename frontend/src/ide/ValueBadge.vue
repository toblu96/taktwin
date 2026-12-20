<script setup lang="ts">
// A variable's value while online, drawn as the code draws it beside the variable: a light box,
// filled blue for TRUE, with a red F before a value that is forced. The I/O list and the watch
// list show values with it, so that a value looks the same wherever it is. A long one, such as
// a time, is cut short to its column, and shows whole under the pointer.
defineProps<{ value: string; type?: string; forced?: boolean }>()
</script>

<template>
  <span
    class="inline-flex h-4 max-w-full min-w-0 items-center gap-[3px] rounded-[2px] border border-solid px-1 font-mono text-[11px] leading-[14px]"
    :title="value"
    :class="type === 'BOOL' && value === 'TRUE' ? 'border-value-on bg-value-on text-value-on-fg' : 'border-value-edge bg-value-bg text-value-fg'"
  >
    <span v-if="forced" class="rounded-[2px] bg-value-forced px-0.5 font-bold text-value-on-fg" title="Forced">F</span><span class="truncate">{{ value }}</span>
  </span>
</template>
