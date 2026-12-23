<script setup lang="ts">
import { ref, watch } from 'vue'
import { ProgramService } from '../../../bindings/github.com/toblu96/taktwin/internal/simapp'
import UiChoiceCards from '../../ui/UiChoiceCards.vue'
import UiDialog from '../../ui/UiDialog.vue'
import UiButton from '../../ui/UiButton.vue'
import UiMessage from '../../ui/UiMessage.vue'
import IconProgram from '~icons/fluent/code-16-regular'
import IconBlock from '~icons/fluent/cube-16-regular'
import IconFunction from '~icons/fluent/math-formula-16-regular'
import IconGlobal from '~icons/fluent/globe-16-regular'
import IconType from '~icons/fluent/braces-16-regular'

// A new POU of a program: its name, its kind, each with a line on what it is for, and what its
// file starts with. Add makes the file and says its name.
// where names the PLC it goes into, in a station with more than one.
const props = defineProps<{ plc: string; version: string; kind: string; where?: string }>()
const open = defineModel<boolean>('open', { required: true })
const emit = defineEmits<{ added: [file: string] }>()

const KINDS = [
  { value: 'PROGRAM', label: 'Program', icon: IconProgram, description: "Runs when the task or another program calls it, and keeps its variables, such as a station's sequence." },
  { value: 'FUNCTION_BLOCK', label: 'Function block', icon: IconBlock, description: 'A part to use several times, each copy with variables of its own, such as one diverter.' },
  { value: 'FUNCTION', label: 'Function', icon: IconFunction, description: 'Gives a value from its inputs, and keeps nothing between calls.' },
  { value: 'GVL', label: 'Global variables', icon: IconGlobal, description: 'A list of variables that every POU can use.' },
  { value: 'TYPE', label: 'Data type', icon: IconType, description: "A structure of values that belong together, such as a parcel's code and its place." },
]

const name = ref('')
const kind = ref(props.kind)
const problem = ref('')
const preview = ref('')
const adding = ref(false)

watch(open, (now) => {
  if (!now) return
  name.value = ''
  kind.value = props.kind
  problem.value = ''
})
watch(
  [name, kind, open],
  async () => {
    if (!open.value) return
    problem.value = ''
    preview.value = await ProgramService.NewFileText(name.value.trim() || 'Name', kind.value).catch(() => '')
  },
  { immediate: true },
)

async function add() {
  if (!name.value.trim()) {
    problem.value = 'Give it a name: letters, digits and _, starting with a letter.'
    return
  }
  adding.value = true
  try {
    const file = await ProgramService.AddFile(props.plc, props.version, name.value.trim(), kind.value)
    open.value = false
    emit('added', file)
  } catch (e) {
    problem.value = (e as Error).message ?? String(e)
  } finally {
    adding.value = false
  }
}
</script>

<template>
  <UiDialog v-model:open="open" title="New POU" :description="`${where ? `In ${where}: it` : 'It'} gets a file of its own, which starts with what its kind needs.`">
    <form id="new-pou" class="flex flex-col gap-4" @submit.prevent="add">
      <label class="flex flex-col gap-1">
        <span class="t-label">Name</span>
        <input
          v-model="name"
          autofocus
          class="t-input font-mono"
          :class="problem ? 'border-danger' : ''"
          placeholder="Diverter"
          spellcheck="false"
          :aria-invalid="!!problem"
          aria-describedby="new-pou-problem"
        />
        <UiMessage v-if="problem" id="new-pou-problem" shape="line">{{ problem }}</UiMessage>
      </label>
      <div class="flex flex-col gap-1">
        <span class="t-label">Kind</span>
        <UiChoiceCards v-model="kind" label="Kind" :options="KINDS" />
      </div>
      <div class="flex flex-col gap-1">
        <span class="t-label">It starts with</span>
        <pre class="m-0 rounded-control border border-solid border-line bg-s0 px-3 py-2 font-mono text-xs leading-relaxed text-muted select-text">{{ preview }}</pre>
      </div>
    </form>
    <template #footer>
      <UiButton @click="open = false">Cancel</UiButton>
      <UiButton color="amber" type="submit" form="new-pou" :disabled="adding">Add</UiButton>
    </template>
  </UiDialog>
</template>
