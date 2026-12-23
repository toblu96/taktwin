<script setup lang="ts">
import type { LineState } from '../../state/check'
import UiStateIcon from '../../ui/UiStateIcon.vue'

// How a line of a check stands, as its icon, small beside small text.
defineProps<{ state: LineState; small?: boolean }>()
const label = { pending: 'Not checked yet', running: 'Being checked', passed: 'Passed', failed: 'Failed', cancelled: 'Cancelled' }
</script>

<template><UiStateIcon :state="state" :label="label[state]" :small="small" /></template>
