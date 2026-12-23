<script setup lang="ts">
import { exerciseHelpOpen } from '../../state/layout'

// What a part of an exercise is for: a sentence or two, always shown above its fields, and how
// it works with an example, in the help column at the right of the editor, while it is open.
</script>

<template>
  <div class="mb-4 max-w-[80ch] text-muted [&_code]:rounded-sm [&_code]:bg-s3 [&_code]:px-1 [&_code]:font-mono [&_code]:text-xs [&_code]:text-fg [&_p]:m-0 [&_p+p]:mt-2">
    <slot />
    <Teleport v-if="exerciseHelpOpen && $slots.more" defer to="#exercise-help">
      <slot name="more" />
    </Teleport>
  </div>
</template>
