<script setup lang="ts">
import { ref } from 'vue'
import { word } from '../../state/lesson'
import { mentorOn } from '../../state/mentor'
import UiButton from '../../ui/UiButton.vue'
import UiMessage from '../../ui/UiMessage.vue'
import StCode from '../help/StCode.vue'
import TaktwinMascot from '../shell/TaktwinMascot.vue'
import LessonText from './LessonText.vue'

// The foot of a lesson, where the mentor stands: what Takt and Twin say about the step, and Go on
// once it is done. It stays whatever the panel above it shows, such as a module that was clicked.
// Without the mentor, which the settings can switch off, it says the same, and nobody is drawn.
const busy = ref(false)
const problem = ref('')
async function act(run: () => unknown) {
  busy.value = true
  problem.value = ''
  try {
    await run()
  } catch (e) {
    problem.value = (e as Error).message ?? String(e)
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <section
    v-if="word"
    class="grid min-h-34 shrink-0 items-center gap-x-2 border-0 border-t border-solid border-line py-2.5"
    :class="mentorOn ? 'grid-cols-[96px_minmax(0,1fr)] pr-3 pl-6' : 'px-3'"
    aria-label="About the step"
  >
    <TaktwinMascot v-if="mentorOn" :mood="word.mood" ground />
    <div class="min-w-0">
      <div role="status">
        <p class="m-0 font-semibold">{{ word.title }}</p>
        <LessonText as="p" class="m-0 mt-0.5 wrap-anywhere" :text="word.text" />
        <!-- To read, not to copy: they are typed. -->
        <pre
          v-if="word.lines"
          class="m-0 mt-1.5 max-h-40 overflow-auto rounded-control bg-s1 px-2 py-1.5 font-mono text-xs/[19px] whitespace-pre-wrap"
        ><StCode :code="word.lines.join('\n')" /></pre>
      </div>
      <div v-if="word.actions?.length" class="mt-2 flex flex-wrap gap-1.5">
        <UiButton v-for="a in word.actions" :key="a.label" :color="a.main ? 'amber' : 'neutral'" :disabled="busy" @click="act(a.run)">{{ a.label }}</UiButton>
      </div>
      <UiMessage v-if="problem" class="mt-1.5" shape="line">{{ problem }}</UiMessage>
    </div>
  </section>
</template>
