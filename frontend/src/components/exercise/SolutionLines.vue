<script setup lang="ts">
import { useSheet } from '../../state/check'
import { solutionCheck } from '../../state/solution'
import CheckIcon from './CheckIcon.vue'
import CheckReasons from './CheckReasons.vue'

// The lines the check of a start or a solution goes through, each with how it stands, and why one failed.
// It runs on a station of its own, so a failed line is not shown in the station on the page.
const { result, lines } = useSheet(() => solutionCheck.value?.exercise, solutionCheck)
</script>

<template>
  <ol
    v-if="result && lines.length"
    class="m-0 flex list-none flex-col gap-1 p-0"
    :aria-label="solutionCheck?.version === 'start' ? 'Lines of the start\'s check' : 'Lines of the solution\'s check'"
  >
    <li v-for="(line, i) in lines" :key="i" class="flex items-start gap-2">
      <CheckIcon :state="line.state" class="mt-0.5" />
      <span class="min-w-0 flex-1">
        <span :class="line.state === 'pending' || line.state === 'passed' ? 'text-muted' : 'text-fg'">{{ line.line }}</span>
        <CheckReasons v-if="line.state === 'failed' && (line.why || line.reasons?.length)" :line="line" words />
      </span>
    </li>
  </ol>
</template>
