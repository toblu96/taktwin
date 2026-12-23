<script setup lang="ts">
import IconLocked from '~icons/fluent/lock-closed-16-regular'
import IconOpen from '~icons/fluent/lock-open-16-regular'
import UiIconButton from '../../ui/UiIconButton.vue'

// Whether something is open to others or locked: a small button with a lock, closed or open,
// that a click switches, as a teacher opens an item of an exercise's station to students. Open
// shows in the accent's ink, so that what may change stands out among what stays.
const props = defineProps<{ label: string; disabled?: boolean }>()
const open = defineModel<boolean>({ required: true })
</script>

<template>
  <UiIconButton
    class="shrink-0"
    size="sm"
    :label="`Open to students: ${props.label}`"
    :tip="open ? `${props.label}: open to students. Click to lock it` : `${props.label}: locked. Click to open it to students`"
    :class="open ? 'text-accent-ink hover:text-accent-ink' : ''"
    :aria-pressed="open"
    :disabled="disabled"
    @click="open = !open"
  >
    <component :is="open ? IconOpen : IconLocked" />
  </UiIconButton>
</template>
