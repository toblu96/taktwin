<script setup lang="ts">
import UiDialog from '../../ui/UiDialog.vue'

// Where the name comes from, as a sum in a dialog of its own: Takt and Twin make Taktwin, as in branding/name.svg. Each has
// its figure, what its word means and its signal, of which Twin's is Takt's one beat later. All of
// it stands still: the two move on the stage of the page behind it.
const open = defineModel<boolean>('open', { required: true })
const [beat, high] = [24, 14]
// Low, high, low, high, low, a beat each. Twin's starts a beat later.
const signal = (late: number, y: number) => `M0 ${y}h${(1 + late) * beat}v${-high}h${beat}v${high}h${beat}v${-high}h${beat}v${high}H${6 * beat}`
const takt = { line: 'text-accent-ring', late: 0 }
const twin = { line: 'text-focus', late: 1 }
const terms = [
  { figure: '/name-takt.svg', text: 'German for the beat of a machine or a production line', signals: [takt] },
  { figure: '/name-twin.svg', text: 'The digital twin of that machine, simulated in 3D', signals: [twin] },
  { figure: '/name-taktwin.svg', text: 'Takt sets the beat, and Twin repeats it one beat later', signals: [takt, twin] },
]
</script>

<template>
  <UiDialog v-model:open="open" wide title="The name">
    <div class="flex px-1 pb-5">
      <template v-for="(t, i) in terms" :key="t.figure">
        <span v-if="i" class="flex h-46 w-5 shrink-0 items-center justify-center text-page text-faint" aria-hidden="true">{{ i === 1 ? '+' : '=' }}</span>
        <div class="flex min-w-0 flex-1 flex-col items-center text-center">
          <img :src="t.figure" alt="" class="h-46" />
          <strong class="mt-2 text-page font-bold">
            <span v-if="i === 0" class="text-accent-ink">Takt</span>
            <span v-else-if="i === 1" class="text-focus">Twin</span>
            <!-- The t that the two words share is half of each, as in the wordmark. -->
            <template v-else
              ><span class="text-accent-ink">Tak</span><span class="bg-linear-to-r from-accent-ink from-50% to-focus to-50% bg-clip-text text-transparent">t</span
              ><span class="text-focus">win</span></template
            >
          </strong>
          <p class="m-0 mt-1 max-w-59 text-title text-balance text-muted">{{ t.text }}</p>
          <svg class="mt-4 w-48" :viewBox="`0 0 ${6 * beat} 40`" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linejoin="round" aria-hidden="true">
            <path v-for="(s, j) in t.signals" :key="s.line" :class="s.line" :d="signal(s.late, t.signals.length > 1 ? 16 + j * 21 : 27)" />
          </svg>
        </div>
      </template>
    </div>
  </UiDialog>
</template>
