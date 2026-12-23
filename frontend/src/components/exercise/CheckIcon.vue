<script setup lang="ts">
import type { LineState } from '../../state/check'
import IconPending from '~icons/fluent/circle-16-regular'
import IconRunning from '~icons/fluent/spinner-ios-16-regular'
import IconPassed from '~icons/fluent/checkmark-circle-16-filled'
import IconFailed from '~icons/fluent/dismiss-circle-16-filled'
import IconCancelled from '~icons/fluent/subtract-circle-16-filled'

// How a line of a check stands, as its icon: grey not reached yet, amber and turning while it is
// being checked (still for those who ask for less motion), green passed, red failed, and
// grey with a bar where the check was cancelled, small
// beside small text. Its words go to screen readers.
defineProps<{ state: LineState; small?: boolean }>()
const look = {
  pending: { icon: IconPending, class: 'text-muted', label: 'Not checked yet' },
  running: { icon: IconRunning, class: 'text-accent-ink motion-safe:animate-spin', label: 'Being checked' },
  passed: { icon: IconPassed, class: 'text-ok', label: 'Passed' },
  failed: { icon: IconFailed, class: 'text-danger', label: 'Failed' },
  cancelled: { icon: IconCancelled, class: 'text-muted', label: 'Cancelled' },
}
</script>

<template>
  <component :is="look[state].icon" class="shrink-0" :class="[look[state].class, small ? 'size-3.5' : 'size-4']" role="img" :aria-label="look[state].label" />
</template>
