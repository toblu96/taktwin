<script setup lang="ts">
import { computed, nextTick, onDeactivated, onUnmounted, ref, watch } from 'vue'
import { at, current, goTo, leave, moments, pick, play, playing, steps, stop, within } from '../../state/laststeps'
import { openPlace } from '../../state/mentor'
import UiButton from '../../ui/UiButton.vue'
import UiIconButton from '../../ui/UiIconButton.vue'
import UiSlider from '../../ui/UiSlider.vue'
import IconPlay from '~icons/fluent/play-16-filled'
import IconPause from '~icons/fluent/pause-16-filled'
import IconCode from '~icons/fluent/code-16-regular'

// The last steps before a line of the check failed, in a tab below the station: each with its
// name from the program and how long it took. A click, the bar or Play shows the station as it was
// then, and beside the list stands what was measured of the step, with its lines in the program.
// Of a PLC outside the app only its signals are known, so it lists the moments they changed at.
// Going to another tab ends the look back.
onUnmounted(leave)
onDeactivated(leave)

const list = ref<HTMLOListElement | null>(null)
watch(current, async (i) => {
  await nextTick()
  list.value?.children[i]?.scrollIntoView({ block: 'nearest' })
})

// Until one is clicked, the last one shows: it is where the program was when the line failed.
const shown = computed(() => moments.value[current.value >= 0 ? current.value : moments.value.length - 1])
// How long a step took, and of a signal how long before the line failed it changed.
const took = (m: { from: number; to: number }) =>
  steps.value?.signals ? `${(steps.value.to - m.from).toFixed(1)} s before` : m.to - m.from < 0.1 ? 'at once' : `${(m.to - m.from).toFixed(1)} s`
const position = computed({ get: () => at.value ?? steps.value?.to ?? 0, set: (t: number) => goTo(t) })
const before = (t: number) => {
  const s = (steps.value?.to ?? 0) - t
  return s < 0.05 ? 'The line failed' : `${s.toFixed(1)} s before`
}
const several = computed(() => moments.value.some((m) => m.chain || m.plc))
</script>

<template>
  <div v-if="steps" class="flex min-h-0 flex-1 flex-col">
    <div class="flex shrink-0 items-center gap-1 px-3 pt-2">
      <UiIconButton :label="playing ? 'Pause' : 'Play'" :tip="playing ? 'Pause' : 'Play the last steps again'" @click="playing ? stop() : play()">
        <component :is="playing ? IconPause : IconPlay" />
      </UiIconButton>
      <UiSlider v-model="position" class="flex-1" :min="steps.from" :max="steps.to" :step="0.1" label="Moment of the check" :text="before" />
      <span class="w-24 shrink-0 text-right text-xs text-muted tabular-nums">{{ before(position) }}</span>
    </div>
    <div class="grid min-h-0 flex-1 gap-x-3 px-3 pt-1" :class="steps.signals ? '' : 'grid-cols-[minmax(0,5fr)_minmax(0,6fr)]'">
      <div class="min-h-0 overflow-y-auto pb-2">
        <p v-if="steps.signals" class="m-0 mb-1 text-xs text-muted">The app does not know the steps of this PLC’s program, so these are the last moments its signals changed.</p>
        <ol ref="list" class="m-0 list-none p-0" aria-label="Last steps">
          <li v-for="(m, i) in moments" :key="i">
            <button
              class="flex min-h-7 w-full cursor-default items-center gap-2 rounded-sm border-0 px-2 py-1 text-left focus-visible:-outline-offset-2"
              :class="i === current ? 't-selected' : within(m) ? 'bg-hover text-fg' : 'bg-transparent text-fg hover:bg-hover'"
              :aria-current="i === current || undefined"
              @click="pick(i)"
            >
              <span v-if="!steps.signals" class="w-7 shrink-0 font-mono text-xs">{{ m.number }}</span>
              <span class="min-w-0 flex-1 truncate" :class="m.name ? '' : 'text-muted'">{{ m.name || 'Without a name' }}</span>
              <span v-if="several" class="max-w-28 shrink-0 truncate text-xs text-muted">{{ [m.plc, m.chain].filter(Boolean).join(' · ') }}</span>
              <span class="min-w-14 shrink-0 text-right text-xs text-muted tabular-nums">{{ took(m) }}</span>
            </button>
          </li>
        </ol>
      </div>
      <!-- It scrolls, so the keyboard can reach it. -->
      <div v-if="!steps.signals && shown" tabindex="0" class="min-h-0 overflow-y-auto pb-2 focus-visible:-outline-offset-2" role="region" :aria-label="`Step ${shown.number}`">
        <p class="m-0 py-1 select-text">{{ shown.facts?.join(' ') }}</p>
        <div v-if="shown.at && shown.code?.length" class="mt-1 overflow-x-auto rounded-control bg-s1 py-1.5">
          <pre
            class="m-0 w-max min-w-full font-mono text-xs leading-5 select-text"
          ><span v-for="(line, n) in shown.code" :key="n" class="block pr-3" :class="shown.marks?.includes(shown.at.line + n) ? 'bg-highlight' : ''"><span class="mr-3 inline-block w-9 text-right text-muted select-none">{{ shown.at.line + n }}</span>{{ line }}</span></pre>
        </div>
        <UiButton v-if="shown.at" class="mt-2" size="sm" @click="openPlace(shown.at)"><IconCode />Open in the program</UiButton>
      </div>
    </div>
  </div>
</template>
