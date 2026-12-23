<script setup lang="ts">
import { computed } from 'vue'
import IconPending from '~icons/fluent/circle-16-regular'
import IconRunning from '~icons/fluent/spinner-ios-16-regular'
import IconPassed from '~icons/fluent/checkmark-circle-16-filled'
import IconFailed from '~icons/fluent/dismiss-circle-16-filled'
import IconCancelled from '~icons/fluent/subtract-circle-16-filled'

// How a step stands that something goes through, as an icon: grey not reached yet, amber and
// turning while it runs (still for those who ask for less motion), green passed, red failed, and
// grey with a bar where it was cancelled; small beside small text. label says it to screen readers.
export type StepState = 'pending' | 'running' | 'passed' | 'failed' | 'cancelled'
const props = defineProps<{ state: StepState; label: string; small?: boolean }>()
const look = {
  pending: [IconPending, 'text-muted'],
  running: [IconRunning, 'text-accent-ink motion-safe:animate-spin'],
  passed: [IconPassed, 'text-ok'],
  failed: [IconFailed, 'text-danger'],
  cancelled: [IconCancelled, 'text-muted'],
} as const
const shown = computed(() => look[props.state])
</script>

<template>
  <component :is="shown[0]" class="shrink-0" :class="[shown[1], small ? 'size-3.5' : 'size-4']" role="img" :aria-label="label" />
</template>
