<script setup lang="ts">
import { nextTick, ref, watch } from 'vue'
import type { ProjectInfo } from '../../../bindings/github.com/toblu96/taktwin/internal/simapp/models'

// A project's name, which opens it, or while it is renamed the field for its new one. stop makes it
// a stop of the Tab key, for a row of the list, where no picture beside it is one. Its tooltip is then
// only for a name that is cut off, as the file's path would cover the rows below.
const props = defineProps<{ project: ProjectInfo; busy?: boolean; stop?: boolean }>()
const renaming = defineModel<boolean>('renaming', { required: true })
const emit = defineEmits<{ rename: [to: string] }>()

const name = ref('')
const input = ref<HTMLInputElement | null>(null)
watch(
  renaming,
  async (on) => {
    if (!on) return
    name.value = props.project.name
    await nextTick()
    input.value?.select()
  },
  { immediate: true },
)
function finish() {
  if (!renaming.value) return
  renaming.value = false
  const to = name.value.trim()
  if (to && to !== props.project.name) emit('rename', to)
}
</script>

<template>
  <input
    v-if="renaming"
    ref="input"
    v-model="name"
    class="t-input t-input-sm text-body font-semibold"
    type="text"
    maxlength="80"
    aria-label="New name"
    @click.stop
    @keydown.enter="finish"
    @keydown.esc="renaming = false"
    @blur="finish"
  />
  <button
    v-else
    :tabindex="stop ? undefined : -1"
    :aria-label="stop ? `Open ${project.name}` : undefined"
    class="block max-w-full cursor-default truncate border-0 bg-transparent p-0 text-left font-semibold text-fg"
    v-tip="stop ? project.name : project.path"
    :disabled="busy || !!project.problem"
  >
    {{ project.name }}
  </button>
</template>
