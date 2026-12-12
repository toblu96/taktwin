<script setup lang="ts">
import { ref } from 'vue'
import IconChevron from '~icons/fluent/chevron-right-12-regular'

// What a part of an exercise is for: a sentence or two always shown, and how it works with an
// example behind a fold, open at first while the part is still empty.
const props = defineProps<{ empty?: boolean; label?: string }>()
const open = ref(!!props.empty)
</script>

<template>
  <div
    class="mb-4 max-w-[80ch] [&_code]:rounded-sm [&_code]:bg-s3 [&_code]:px-1 [&_code]:font-mono [&_code]:text-xs [&_code]:text-fg [&_h4]:m-0 [&_h4]:mt-3 [&_h4]:mb-1 [&_h4]:text-[13px] [&_h4]:font-semibold [&_h4]:text-fg [&_h4:first-child]:mt-0 [&_li]:my-0.5 [&_p]:m-0 [&_p+p]:mt-2 [&_table]:border-collapse [&_table+p]:mt-2 [&_td]:py-1 [&_td]:pr-4 [&_td]:align-top [&_th]:py-1 [&_th]:pr-4 [&_th]:text-left [&_th]:text-xs [&_th]:font-medium [&_th]:text-muted [&_tr+tr]:border-0 [&_tr+tr]:border-t [&_tr+tr]:border-solid [&_tr+tr]:border-line [&_ul]:m-0 [&_ul]:pl-5"
  >
    <div class="text-muted"><slot /></div>
    <details class="group mt-2" :open="open" @toggle="open = ($event.target as HTMLDetailsElement).open">
      <summary class="inline-flex cursor-default list-none items-center gap-1 rounded-[3px] text-[13px] font-medium text-fg select-none [&::-webkit-details-marker]:hidden">
        <IconChevron class="size-3 group-open:rotate-90" />{{ label ?? 'How it works, with an example' }}
      </summary>
      <div class="mt-2 rounded-card border border-solid border-line bg-s1 px-4 py-3 select-text">
        <slot name="more" />
      </div>
    </details>
  </div>
</template>
