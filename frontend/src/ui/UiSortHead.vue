<script lang="ts">
// What a table is sorted by: a column, and whether from its end, such as the latest first.
export type Sort = { by: string; down: boolean }
</script>

<script setup lang="ts">
import IconUp from '~icons/fluent/chevron-up-16-regular'
import IconDown from '~icons/fluent/chevron-down-16-regular'

// The heading of a column that sorts its table, once more the other way round. down-first is for a
// column whose end is asked for more often, such as a date. The arrow has its room always, so that
// no heading moves.
const props = defineProps<{ by: string; downFirst?: boolean }>()
const sort = defineModel<Sort>({ required: true })
const press = () => (sort.value = { by: props.by, down: sort.value.by === props.by ? !sort.value.down : !!props.downFirst })
</script>

<template>
  <th :aria-sort="sort.by === by ? (sort.down ? 'descending' : 'ascending') : 'none'">
    <button
      type="button"
      class="-mx-1.5 inline-flex h-6 cursor-default items-center gap-0.5 rounded-sm border-0 bg-transparent px-1.5 text-xs font-medium"
      :class="sort.by === by ? 'text-fg' : 'text-muted hover:text-fg'"
      @click="press"
    >
      <slot />
      <component :is="sort.down ? IconDown : IconUp" class="size-3.5 shrink-0" :class="sort.by === by ? '' : 'invisible'" />
    </button>
  </th>
</template>
