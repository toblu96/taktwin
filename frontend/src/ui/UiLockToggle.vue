<script setup lang="ts">
import IconLocked from '~icons/fluent/lock-closed-16-regular'
import IconOpen from '~icons/fluent/lock-open-16-regular'

// Whether something is open to others or locked: a small button with a lock, closed or open,
// that a click switches, as a teacher opens an item of an exercise's station to students. Open
// shows in the accent's ink, so that what may change stands out among what stays.
const props = defineProps<{ label: string; disabled?: boolean }>()
const open = defineModel<boolean>({ required: true })
</script>

<template>
  <button
    type="button"
    class="t-icon-btn size-6 shrink-0 disabled:opacity-45"
    :class="open ? 'text-accent-ink hover:text-accent-ink' : ''"
    :aria-pressed="open"
    :aria-label="`Open to students: ${props.label}`"
    :title="open ? `${props.label}: open to students. Click to lock it` : `${props.label}: locked. Click to open it to students`"
    :disabled="disabled"
    @click="open = !open"
  >
    <component :is="open ? IconOpen : IconLocked" class="size-4" />
  </button>
</template>
