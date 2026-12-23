<script setup lang="ts">
import { ref } from 'vue'
import IconSearch from '~icons/fluent/search-16-regular'

// A field to search in what is on the page. label says what is searched, to a screen reader and
// in the empty field, unless placeholder says more. Esc empties it, and only then does what Esc
// does around it, such as closing a panel.
const props = defineProps<{ label: string; placeholder?: string }>()
const model = defineModel<string>({ required: true })
const field = ref<HTMLInputElement | null>(null)
function clear(e: KeyboardEvent) {
  if (!model.value) return
  model.value = ''
  e.stopPropagation()
}
defineExpose({ focus: () => field.value?.focus(), select: () => field.value?.select() })
</script>

<template>
  <div class="relative">
    <IconSearch class="pointer-events-none absolute top-1.5 left-2 size-4 text-faint" />
    <input ref="field" v-model="model" class="t-input pl-8" type="search" :placeholder="props.placeholder ?? label" :aria-label="label" @keydown.esc="clear" />
  </div>
</template>
