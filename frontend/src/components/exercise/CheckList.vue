<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import { Service } from '../../../bindings/github.com/toblu96/taktwin/internal/simapp'
import { loadLines, startCheck, stopCheck, unwatchCheck, useSheet, watchCheck } from '../../state/check'
import { connectAsPlanned, plcStates, simulation } from '../../state/sim'
import CheckIcon from './CheckIcon.vue'
import CheckProgress from './CheckProgress.vue'
import CheckReasons from './CheckReasons.vue'
import UiButton from '../../ui/UiButton.vue'
import UiMessage from '../../ui/UiMessage.vue'
import IconPause from '~icons/fluent/pause-16-regular'
import IconWarning from '~icons/fluent/warning-16-regular'

// The check of an exercise as a grading sheet, with Check and Stop: every line it goes through
// from the start, each with how it stands, and why one failed. The Exercise view has it beside
// the task, and the simulation on its right side, to watch the station while it is checked.
// Compact, as there, the list scrolls, and follows the line being checked or the one that failed.
const props = defineProps<{ exercise: string; compact?: boolean }>()
const { scene, snapshot } = simulation
const { result, lines, status } = useSheet(() => props.exercise)
const error = ref('')
const list = ref<HTMLOListElement | null>(null)

watch(
  () => lines.value.findIndex((l) => l.state === 'running' || l.state === 'failed'),
  async (i) => {
    if (!props.compact || i < 0) return
    await nextTick()
    list.value?.children[i]?.scrollIntoView({ block: 'nearest' })
  },
)

onMounted(() => void watchCheck())
onUnmounted(unwatchCheck)
watch([() => props.exercise, () => scene.value?.id], () => void loadLines(props.exercise), { immediate: true })

async function run(job: () => Promise<unknown>) {
  error.value = ''
  try {
    await job()
  } catch (e) {
    error.value = (e as Error).message ?? String(e)
  }
}
// The check runs the station with its PLCs, so those not connected are connected first, as the
// project means them to be. One the project has no way to connect yet is set up on its card.
const unconnected = computed(() => Object.entries(plcStates.value).filter(([, st]) => st.running.mode === 'none'))
const notSetUp = computed(() => unconnected.value.some(([, st]) => st.planned.mode === 'none'))

// A teacher's check may load the station as their collections have it: the view follows.
async function check() {
  for (const [id] of unconnected.value) await connectAsPlanned(id)
  await startCheck(props.exercise)
  if ((await Service.Check()).note) scene.value = await Service.Scene()
}
</script>

<template>
  <div :class="compact ? 'flex h-full min-h-0 flex-col' : ''">
    <div class="flex shrink-0 items-center gap-2">
      <span class="font-semibold" :class="status.class" role="status">{{ status.text }}</span>
      <span class="flex-1" />
      <UiButton v-if="result?.running" @click="run(stopCheck)">Stop</UiButton>
      <UiButton
        v-else
        color="amber"
        :disabled="notSetUp"
        :tip="
          notSetUp ? 'Set up the PLC first' : unconnected.length ? 'Connect the PLC, reset the station and check it line by line' : 'Reset the station and check it line by line'
        "
        @click="run(check)"
      >
        {{ unconnected.length ? 'Connect and check' : result ? 'Check again' : 'Check' }}
      </UiButton>
    </div>
    <p v-if="result?.note" class="m-0 mt-2 flex items-start gap-1.5 text-xs text-muted" role="status">
      <IconWarning class="mt-px size-4 shrink-0 text-accent-ink" />{{ result.note }}
    </p>
    <p v-if="!result && !compact" class="m-0 mt-2 text-xs text-muted">The check resets the station, runs it with your PLC, and goes through these lines in order.</p>
    <p v-if="notSetUp && !result?.running" class="m-0 mt-2 text-xs text-muted">
      The check runs the station with its PLC: choose how it connects with <b>Set up…</b> on its card first.
    </p>
    <p v-if="result?.running && snapshot?.paused" class="m-0 mt-2 flex items-start gap-1.5 text-xs text-muted" role="status">
      <IconPause class="mt-px size-4 shrink-0" />The station is paused, and the check waits with it. Resume it in the top bar.
    </p>
    <p v-if="result?.paused && !result.running && snapshot?.paused" class="m-0 mt-2 flex items-start gap-1.5 text-xs text-muted" role="status">
      <IconPause class="mt-px size-4 shrink-0" />The station is paused where the line failed. Look at it as it was, then resume it in the top bar.
    </p>
    <UiMessage v-if="result?.error || error" class="mt-2">{{ result?.error || error }}</UiMessage>
    <ol
      ref="list"
      class="m-0 mt-2 flex list-none flex-col gap-1 p-0"
      :class="compact ? 'min-h-0 flex-1 overflow-auto focus-visible:outline-offset-[-2px]' : ''"
      :tabindex="compact ? 0 : undefined"
      aria-label="Lines of the check"
    >
      <li v-for="(line, i) in lines" :key="i" class="flex items-start gap-2">
        <CheckIcon :state="line.state" class="mt-0.5" />
        <span class="min-w-0 flex-1">
          <span :class="line.state === 'pending' || line.state === 'passed' ? 'text-muted' : 'text-fg'">{{ line.line }}</span>
          <CheckProgress v-if="line.timing" :timing="line.timing" />
          <CheckReasons v-if="line.state === 'failed' && (line.why || line.reasons?.length)" :line="line" />
        </span>
      </li>
    </ol>
  </div>
</template>
