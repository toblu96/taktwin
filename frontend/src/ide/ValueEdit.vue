<script setup lang="ts">
import { computed, nextTick, ref } from 'vue'
import ValueBadge from './ValueBadge.vue'
import IconWrite from '~icons/fluent/pen-16-regular'
import IconForce from '~icons/fluent/lock-closed-16-regular'
import IconRelease from '~icons/fluent/lock-open-16-regular'

// A variable's value while online, and the new one prepared for it, as the I/O list and the
// watch list show them: the value now, an arrow and the prepared one, then buttons that write it
// once, force it and release a force, at the right end of the column, where nothing that is
// prepared moves them. Clicks on a BOOL, or on its prepared value, go through the
// other value, the value it has, which a force holds where it is, and nothing prepared; a click
// on another value opens a field after the arrow for the new one. The buttons show while something
// is prepared or forced, the ones that do not apply greyed, so that it is clear what they are.
export type EditedVar = { path: string; value: string; type: string; forced?: boolean; writable?: boolean }
const props = defineProps<{ v: EditedVar; name: string; prepared: Record<string, string> }>()
const emit = defineEmits<{ write: [path: string]; force: [path: string]; release: [path: string] }>()

const isBool = computed(() => props.v.type === 'BOOL')
const next = computed(() => props.prepared[props.v.path])
const has = computed(() => next.value !== undefined)
const field = ref<HTMLInputElement | null>(null)

function prepare() {
  const p = props.v.path
  if (isBool.value) {
    // The other value first, then the value it has, so that it can be held where it is, then
    // nothing prepared again.
    const other = props.v.value === 'TRUE' ? 'FALSE' : 'TRUE'
    if (!has.value) props.prepared[p] = other
    else if (next.value === other) props.prepared[p] = props.v.value
    else delete props.prepared[p]
    return
  }
  if (!has.value) props.prepared[p] = props.v.value
  void nextTick(() => {
    field.value?.focus()
    field.value?.select()
  })
}
// A field left empty, or Esc, takes the prepared value away.
function settle() {
  if (has.value && next.value.trim() === '') delete props.prepared[props.v.path]
}
function drop() {
  delete props.prepared[props.v.path]
}
</script>

<template>
  <span class="flex w-full min-w-0 items-center gap-1">
    <button
      v-if="v.writable"
      class="flex h-6 max-w-40 min-w-0 shrink cursor-pointer items-center rounded-control border-0 bg-transparent px-1 hover:bg-hover"
      :title="isBool ? `Prepare a value for ${name}: the other one, then the one it has, then none` : `Prepare a new value for ${name}`"
      :aria-label="`Value of ${name}: ${v.value}${v.forced ? ', forced' : ''}`"
      @click="prepare"
    >
      <ValueBadge :value="v.value" :type="v.type" :forced="v.forced" />
    </button>
    <span v-else class="flex max-w-40 min-w-0 px-1"><ValueBadge :value="v.value" :type="v.type" :forced="v.forced" /></span>
    <template v-if="v.writable && has">
      <span class="shrink-0 text-xs text-muted" aria-hidden="true">→</span>
      <button
        v-if="isBool"
        class="h-6 shrink-0 cursor-pointer rounded-control border-0 bg-transparent px-1 font-mono text-xs text-muted hover:bg-hover hover:text-fg"
        :title="`Prepared for ${name}: click for the other value, or none`"
        :aria-label="`Prepared value of ${name}: ${next}`"
        @click="prepare"
      >
        {{ next }}
      </button>
      <input
        v-else
        ref="field"
        v-model="prepared[v.path]"
        class="t-input h-6 w-20 shrink-0 px-1.5 font-mono text-xs focus-visible:outline-offset-[-2px]"
        :placeholder="v.type"
        :aria-label="`Prepared value of ${name}`"
        spellcheck="false"
        autocomplete="off"
        @keydown.enter="($event.target as HTMLInputElement).blur()"
        @keydown.esc.stop="drop"
        @blur="settle"
      />
    </template>
    <span v-if="v.writable" class="ml-auto flex shrink-0 items-center gap-0.5" :class="{ invisible: !has && !v.forced }">
      <button
        class="t-icon-btn size-6"
        :disabled="!has"
        :title="`Write the prepared value to ${name} once (Ctrl+F7)`"
        :aria-label="`Write ${name} once`"
        @click="emit('write', v.path)"
      >
        <IconWrite class="size-4" />
      </button>
      <button class="t-icon-btn size-6" :disabled="!has" :title="`Force ${name}: hold it at the prepared value (F7)`" :aria-label="`Force ${name}`" @click="emit('force', v.path)">
        <IconForce class="size-4" />
      </button>
      <button
        class="t-icon-btn size-6"
        :disabled="!v.forced"
        :title="v.forced ? `Release ${name}: the program sets it again (Alt+F7 releases all)` : `${name} is not forced`"
        :aria-label="`Release ${name}`"
        @click="emit('release', v.path)"
      >
        <IconRelease class="size-4" />
      </button>
    </span>
  </span>
</template>
