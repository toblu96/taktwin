<script setup lang="ts">
import { Menu, MenuContent, MenuItemIndicator, MenuRadioGroup, MenuRadioItem, MenuTrigger } from '@ui-sdk/vue/menu'
import IconCheck from '~icons/fluent/checkmark-16-regular'
import IconChevron from '~icons/fluent/chevron-down-16-regular'

// One of a few, chosen from a menu under a button that shows the one chosen, such as the version
// of a program an exercise's author works on. Each option can say in a line what it is. The
// button shows what the slot holds, and a chevron; accent makes it amber, as the solution of an
// exercise's program is marked, with an amber focus ring.
defineProps<{ options: { value: string; label: string; description?: string }[]; label: string; accent?: boolean }>()
const model = defineModel<string>({ required: true })
</script>

<template>
  <Menu>
    <MenuTrigger
      :aria-label="label"
      class="t-btn h-7 gap-1.5 pr-1.5 pl-2"
      :class="accent ? 'border-accent bg-accent-soft text-accent-ink [--t-ring-color:var(--t-accent-ring)] hover:bg-accent-soft hover:brightness-110' : 'data-open:bg-s3'"
    >
      <slot />
      <IconChevron class="size-3.5 opacity-80" />
    </MenuTrigger>
    <MenuContent class="t-popup">
      <MenuRadioGroup :value="model" @update:value="(v: string) => (model = v)">
        <MenuRadioItem v-for="o in options" :key="o.value" :value="o.value" close-on-select class="t-item group h-auto py-1.5">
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
