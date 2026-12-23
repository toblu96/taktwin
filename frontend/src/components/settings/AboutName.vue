<script setup lang="ts">
import { BEAT } from '../../../../branding/mascot/mascot.js'

// Where the name comes from, told as a timing diagram: Takt's signal, and Twin's, which is the
// same one beat later. The two run by at the pace the mascot moves in, and stand still for those
// who ask for less motion.
const [beat, high] = [40, 22]
// Low, high, low, a beat each, as Takt's own shape is, from well before the picture to well after it.
const wave = `h${beat}v${-high}h${beat}v${high}h${beat}`.repeat(9)
const rows = [
  { name: 'Takt', word: 'text-accent-ink', line: 'text-accent-ring', text: 'German for the beat of a machine or a production line.', late: 0 },
  { name: 'Twin', word: 'text-focus', line: 'text-focus', text: 'The digital twin of that machine, simulated in 3D.', late: beat },
]
</script>

<template>
  <section aria-labelledby="about-name" class="mt-6">
    <h3 id="about-name" class="m-0 mb-1.5 text-xs font-semibold text-muted">The name</h3>
    <div class="rounded-card border border-solid border-line bg-s1">
      <div v-for="r in rows" :key="r.name" class="flex items-center gap-6 px-5 pt-4">
        <p class="m-0 w-56 shrink-0"><strong class="block text-title font-semibold" :class="r.word">{{ r.name }}</strong>{{ r.text }}</p>
        <svg class="fade h-10 min-w-0 flex-1" :class="r.line" viewBox="0 0 400 40" preserveAspectRatio="xMinYMid slice" aria-hidden="true">
          <g class="run" :style="{ animationDuration: `${3 * BEAT}ms` }">
            <path :d="`M${r.late - 6 * beat} 31${wave}`" fill="none" stroke="currentColor" stroke-width="3" stroke-linejoin="round" />
          </g>
        </svg>
      </div>
      <p class="m-0 mt-4 border-0 border-t border-solid border-line px-5 py-3">
        Takt sets the beat, and Twin repeats it one beat later. The two words share a t: <strong class="font-semibold">Taktwin</strong>.
      </p>
    </div>
  </section>
</template>

<style scoped>
/* The signals come and go at the ends of the picture rather than being cut off. */
.fade {
  mask-image: linear-gradient(to right, transparent, currentColor 12%, currentColor 88%, transparent);
}
/* One pulse, in three beats. */
@keyframes run {
  to {
    transform: translateX(-120px);
  }
}
@media (prefers-reduced-motion: no-preference) {
  .run {
    animation: run linear infinite;
  }
}
</style>
