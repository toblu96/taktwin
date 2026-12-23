<script setup lang="ts" generic="T extends string">
// One of a few, each as a picture of what it gives, such as the looks of the app: side by side, each
// with its name below. The slot draws an option's picture. Each is a button of its own, as in
// UiSegmented, and the one chosen has the highlight and a filled dot.
defineProps<{ options: { value: T; label: string }[]; label: string }>()
const model = defineModel<T>({ required: true })
</script>

<template>
  <div role="group" :aria-label="label" class="grid auto-cols-fr grid-flow-col gap-3">
    <button
      v-for="o in options"
      :key="o.value"
      type="button"
      :aria-pressed="model === o.value"
      class="flex min-w-0 cursor-default flex-col gap-2 rounded-card border border-solid p-2 text-left text-fg"
      :class="model === o.value ? 'border-focus bg-highlight' : 'border-line bg-transparent hover:bg-hover'"
      @click="model = o.value"
    >
      <slot :value="o.value" />
      <span class="flex items-center gap-2 px-0.5 font-medium">
        <span class="size-3.5 shrink-0 rounded-full border-solid" :class="model === o.value ? 'border-4 border-focus' : 'border-[1.5px] border-control'" aria-hidden="true" />{{
          o.label
        }}
      </span>
    </button>
  </div>
</template>
