<script setup lang="ts">
import { computed, type Component } from 'vue'
import { Menu, MenuContent, MenuItemIndicator, MenuRadioGroup, MenuRadioItem, MenuTrigger } from '@ui-sdk/vue/menu'
import { colorClass, type UiColor } from './color'
import IconCheck from '~icons/fluent/checkmark-16-regular'
import IconChevron from '~icons/fluent/chevron-down-16-regular'
import { vTip } from './tip'

// One of a few, chosen from a menu under a button that shows the one chosen, such as the version
// of a program an exercise's author works on. Each option can say in a line what it is, and have
// an icon. The button shows the chosen one's icon and name, and a chevron; iconOnly leaves the
// name out where there is little room, as on a PLC's card, and says it when pointed at. color
// tints the button, amber for the solution of an exercise's program, with that colour's focus ring.
export type ChoiceOption = { value: string; label: string; description?: string; icon?: Component }
const props = withDefaults(defineProps<{ options: ChoiceOption[]; label: string; color?: UiColor; iconOnly?: boolean }>(), { color: 'neutral' })
const model = defineModel<string>({ required: true })
// choose says which option was picked, with the pointer or the keyboard, also the one already
// chosen, where picking it does something, such as running the program it names; the radio
// group's own value changes only when another is picked.
const emit = defineEmits<{ choose: [value: string] }>()
const chosen = computed(() => props.options.find((o) => o.value === model.value))
</script>

<template>
  <Menu>
    <MenuTrigger
      :aria-label="chosen ? `${label}: ${chosen.label}` : label"
      v-tip="iconOnly ? label : undefined"
      class="t-btn pr-1.5"
      :class="[
        iconOnly ? 't-btn-sm pr-1.5 pl-1.5' : '',
        color === 'neutral' ? 'data-open:bg-s3' : [colorClass[color], 'border-tone-edge bg-tone-soft text-tone-ink hover:bg-tone-soft hover:brightness-110'],
      ]"
    >
      <component :is="chosen.icon" v-if="chosen?.icon" class="size-4" />
      <template v-if="!iconOnly">{{ chosen?.label }}</template>
      <IconChevron class="size-3.5 opacity-80" />
    </MenuTrigger>
    <MenuContent class="t-popup">
      <MenuRadioGroup :value="model" @update:value="(v: string) => (model = v)">
        <MenuRadioItem
          v-for="o in options"
          :key="o.value"
          :value="o.value"
          close-on-select
          class="t-item group h-auto py-1.5"
          @click="emit('choose', o.value)"
          @keydown.enter="emit('choose', o.value)"
          @keydown.space="emit('choose', o.value)"
        >
          <component :is="o.icon" v-if="o.icon" class="mt-0.5 size-4 shrink-0 self-start" />
          <span class="flex flex-1 flex-col">
            <span>{{ o.label }}</span>
            <span v-if="o.description" class="text-xs text-muted group-data-highlighted:text-fg/80">{{ o.description }}</span>
          </span>
          <MenuItemIndicator><IconCheck class="size-4 text-focus" /></MenuItemIndicator>
        </MenuRadioItem>
      </MenuRadioGroup>
    </MenuContent>
  </Menu>
</template>
