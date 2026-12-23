<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { Service, type ExerciseInfo } from '../../../bindings/github.com/toblu96/taktwin/internal/simapp'
import { project, simulation } from '../../state/sim'
import CheckList from './CheckList.vue'
import MarkdownText from '../shell/MarkdownText.vue'
import UiButton from '../../ui/UiButton.vue'
import IconTask from '~icons/fluent/clipboard-task-16-regular'
import IconWarning from '~icons/fluent/warning-16-regular'
import IconUnlocks from '~icons/fluent/lock-open-16-regular'
import { putBackOpen, refreshUnlocks, unlocks } from '../../state/unlocks'

// What the project's exercise asks for, and its check against whatever PLC runs the station, line
// by line as on a grading sheet. Only a project on an exercise has it: other exercises written
// for the station, even ones that fit it as it is, are not the project's.
const { scene } = simulation
const exercises = ref<ExerciseInfo[]>([])
// What the project's exercise asks for, in Markdown, if it says more than its description.
const instructions = ref('')

async function load() {
  exercises.value = (await Service.Exercises()) ?? []
  instructions.value = await Service.Instructions()
  await refreshUnlocks()
}

// What the exercise opens of its station, and what of it is no longer as handed out, such as
// the wiring a student changed, which the teacher sees too in a project handed in.
const open = computed(() => unlocks.value?.items ?? [])
const changed = computed(() => open.value.filter((i) => i.changed))
const putBackProblem = ref('')
const putBack = () => putBackOpen().catch((e: Error) => (putBackProblem.value = e.message ?? String(e)))

onMounted(() => void load())
watch(() => scene.value?.id, load)

const current = computed(() => exercises.value.find((e) => e.open && e.id === project.value?.exercise) ?? null)
</script>

<template>
  <div v-if="current" class="grid gap-6 lg:grid-cols-[minmax(0,1fr)_minmax(300px,420px)]">
    <section class="min-w-0">
      <h3 class="m-0 flex items-center gap-1.5 text-body font-semibold"><IconTask class="size-4 text-muted" />{{ current.name }}</h3>
      <p v-if="project?.exerciseChanged" class="m-0 mt-2 flex max-w-[70ch] items-start gap-1.5 rounded-control border border-danger/40 bg-s1 px-2.5 py-2 text-xs" role="alert">
        <IconWarning class="mt-px size-4 shrink-0 text-danger" />
        <span>This exercise or its station is not as it was handed out. To start again from there, put everything back with ⋯ beside the project's name.</span>
      </p>
      <p v-if="current.description" class="m-0 mt-1 max-w-[70ch] text-muted">{{ current.description }}</p>
      <MarkdownText v-if="instructions" class="mt-2 max-w-[70ch]" :source="instructions" />
      <div v-if="open.length" class="mt-4 max-w-[70ch] rounded-card border border-solid border-line bg-s1 px-3 py-2.5">
        <h4 class="m-0 flex items-center gap-1.5 text-body font-semibold"><IconUnlocks class="size-4 text-accent-ink" />Open in this exercise</h4>
        <p class="m-0 mt-0.5 text-xs text-muted">
          You may change these, with Edit in <template v-if="unlocks?.wiring">Wiring</template><template v-if="unlocks?.wiring && unlocks?.station"> and </template
          ><template v-if="unlocks?.station">Simulation</template>. The rest of the station stays as the exercise has it.
        </p>
        <ul class="m-0 mt-1.5 pl-4">
          <li v-for="i in open" :key="`${i.kind}:${i.ref}`">{{ i.label }}</li>
        </ul>
        <template v-if="changed.length">
          <h4 class="m-0 mt-3 text-body font-semibold">Changed in the open parts</h4>
          <ul class="m-0 mt-1 pl-4">
            <li v-for="i in changed" :key="`${i.kind}:${i.ref}`">{{ i.label }}: {{ i.start || '—' }} <span class="text-muted">→</span> {{ i.now || '—' }}</li>
          </ul>
          <UiButton class="mt-2" @click="putBack">Put them back as handed out…</UiButton>
          <p v-if="putBackProblem" class="m-0 mt-1 text-xs text-danger" role="alert">{{ putBackProblem }}</p>
        </template>
      </div>
      <div v-if="current.changes?.length" class="mt-3 text-xs text-muted">
        <span class="font-medium">Set up for this exercise</span>
        <ul class="m-0 mt-1 pl-4">
          <li v-for="change in current.changes" :key="change">{{ change }}</li>
        </ul>
      </div>
    </section>

    <section class="min-w-0" aria-label="Check">
      <CheckList :exercise="current.id" />
    </section>
  </div>

  <p v-else class="m-0 text-muted">The exercise of this project is not found among the collections it carries or those installed here.</p>
</template>
