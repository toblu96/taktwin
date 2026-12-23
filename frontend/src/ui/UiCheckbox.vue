<script setup lang="ts">
import { Checkbox, CheckboxIndicator } from '@ui-sdk/vue/checkbox'
import { colorClass, type UiColor } from './color'
import IconCheck from '~icons/fluent/checkmark-12-filled'

// A box to tick, with its label beside it, or with the label only for screen readers where the
// row around it says what it is (hideLabel), as in a table. Ticked, it is filled with its color,
// grey unless another is given; the change is at once.
withDefaults(defineProps<{ label: string; hideLabel?: boolean; disabled?: boolean; color?: UiColor }>(), { color: 'neutral' })
const model = defineModel<boolean>({ required: true })
</script>

<template>
  <label class="inline-flex cursor-default items-center gap-2 select-none" :class="disabled ? 'opacity-45' : ''">
    <Checkbox
      v-model="model"
      :disabled="disabled"
      :aria-label="hideLabel ? label : undefined"
      class="grid size-4 shrink-0 cursor-default place-items-center rounded-sm border border-solid border-control bg-s0 p-0 data-checked:border-tone-edge data-checked:bg-tone"
      :class="colorClass[color]"
    >
      <CheckboxIndicator><IconCheck class="size-3 text-on-tone" /></CheckboxIndicator>
    </Checkbox>
    <span v-if="!hideLabel">{{ label }}</span>
  </label>
</template>
