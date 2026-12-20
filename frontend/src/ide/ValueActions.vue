<script setup lang="ts">
import IconWrite from '~icons/fluent/pen-16-regular'
import IconForce from '~icons/fluent/lock-closed-16-regular'
import IconRelease from '~icons/fluent/lock-open-16-regular'

// What can be done with a variable's prepared value, as small buttons after it: write it once,
// force it, and release a force. Each keeps its place when it is not there, so that a value
// being prepared or forced moves nothing on its row or in its column.
defineProps<{ name: string; prepared: boolean; forced?: boolean }>()
const emit = defineEmits<{ write: []; force: []; release: [] }>()
</script>

<template>
  <span class="flex shrink-0 items-center gap-0.5">
    <button
      class="t-icon-btn size-6"
      :class="{ invisible: !prepared }"
      :title="`Write the prepared value to ${name} once (Ctrl+F7)`"
      :aria-label="`Write ${name} once`"
      @click="emit('write')"
    >
      <IconWrite class="size-4" />
    </button>
    <button
      class="t-icon-btn size-6"
      :class="{ invisible: !prepared }"
      :title="`Force ${name}: hold it at the prepared value (F7)`"
      :aria-label="`Force ${name}`"
      @click="emit('force')"
    >
      <IconForce class="size-4" />
    </button>
    <button
      class="t-icon-btn size-6"
      :class="{ invisible: !forced }"
      :title="`Release ${name}: the program sets it again (Alt+F7 releases all)`"
      :aria-label="`Release ${name}`"
      @click="emit('release')"
    >
      <IconRelease class="size-4" />
    </button>
  </span>
</template>
