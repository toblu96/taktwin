<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import type { UiColor } from '../ui/color'
import UiCheckbox from '../ui/UiCheckbox.vue'
import UiChoiceMenu from '../ui/UiChoiceMenu.vue'
import UiProgress from '../ui/UiProgress.vue'
import UiSwitch from '../ui/UiSwitch.vue'
import UiTag from '../ui/UiTag.vue'
import IconHand from '~icons/fluent/hand-point-16-filled'

// The palette as the theme has it, and every control in each of its colours, on and off.
const ramps = ref<{ name: string; steps: { step: string; token: string }[] }[]>([])
onMounted(() => {
  const found = new Map<string, { step: string; token: string }[]>()
  for (const sheet of Array.from(document.styleSheets))
    for (const rule of Array.from(sheet.cssRules))
      if (rule instanceof CSSStyleRule && rule.selectorText === ':root')
        for (const token of Array.from(rule.style)) {
          const [, name, step] = token.match(/^--([a-z]+)-(\d+)$/) ?? []
          if (name && step && !found.get(name)?.some((s) => s.step === step)) found.set(name, [...(found.get(name) ?? []), { step, token }])
        }
  ramps.value = [...found].map(([name, steps]) => ({ name, steps }))
})

const surfaces = ['s0', 's1', 's2', 's3', 'ground', 'highlight']
const inks = ['fg', 'muted', 'faint', 'focus', 'accent-ink', 'ok', 'danger']
const colors: UiColor[] = ['neutral', 'teal', 'amber', 'red']
const on = reactive<Record<string, boolean>>({ neutral: true, teal: true, amber: true, red: true })
const choice = ref('a')
const options = [
  { value: 'a', label: 'Start' },
  { value: 'b', label: 'Solution' },
]
const tags: Record<UiColor, string> = { neutral: 'Exercise', teal: 'Open here', amber: 'Not saved', red: 'Failed' }
</script>

<template>
  <section class="flex flex-col gap-2">
    <h2 class="t-section-title mb-0">Palette</h2>
    <div v-for="r in ramps" :key="r.name" class="flex items-center gap-2">
      <span class="w-14 text-xs text-muted">{{ r.name }}</span>
      <span v-for="s in r.steps" :key="s.step" class="flex w-14 flex-col gap-0.5">
        <span class="h-7 rounded-sm border border-solid border-line" :style="{ background: `var(${s.token})` }" />
        <span class="text-2xs text-muted">{{ s.step }}</span>
      </span>
    </div>
  </section>
  <section class="flex flex-col gap-2">
    <h2 class="t-section-title mb-0">Text on surfaces</h2>
    <div class="flex flex-wrap gap-2">
      <div v-for="s in surfaces" :key="s" class="flex w-32 flex-col rounded-card border border-solid border-line p-2" :style="{ background: `var(--t-${s})` }">
        <b>{{ s }}</b>
        <template v-for="i in inks" :key="i"><span v-if="s.startsWith('s') && s !== 's3'" :style="{ color: `var(--t-${i})` }">{{ i }}</span></template>
        <span v-if="!s.startsWith('s') || s === 's3'" class="text-muted">muted</span>
      </div>
    </div>
  </section>
  <section class="flex flex-col gap-2">
    <h2 class="t-section-title mb-0">Controls in each colour</h2>
    <div v-for="c in colors" :key="c" class="flex items-center gap-5">
      <span class="w-14 text-xs text-muted">{{ c }}</span>
      <UiSwitch v-model="on[c]" :label="`A ${c} switch`" :color="c" hide-label />
      <UiSwitch v-model="on[c]" :label="`A ${c} switch with an icon`" :icon="IconHand" :color="c" hide-label />
      <UiCheckbox v-model="on[c]" :label="`A ${c} checkbox`" :color="c" hide-label />
      <UiChoiceMenu v-model="choice" :label="`A ${c} choice`" :color="c" :options="options" />
      <UiProgress class="w-32" :value="60" :max="100" :label="`Progress in ${c}`" :color="c" />
      <UiTag :color="c">{{ tags[c] }}</UiTag>
    </div>
  </section>
  <section class="flex flex-col gap-1">
    <h2 class="t-section-title mb-1">Text sizes</h2>
    <span class="text-page">text-page: the name of a page</span>
    <span class="text-title">text-title: titles</span>
    <span class="text-body">text-body: text and controls</span>
    <span class="text-xs">text-xs: what stands beside</span>
    <span class="text-2xs">text-2xs: tags and small headings</span>
  </section>
</template>
