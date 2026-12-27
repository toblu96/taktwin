<script setup lang="ts">
import { ref, watch } from 'vue'
import { openAt, useAdvice, type Place, type Tool } from '../../state/mentor'
import UiButton from '../../ui/UiButton.vue'
import UiIconButton from '../../ui/UiIconButton.vue'
import UiMessage from '../../ui/UiMessage.vue'
import TaktwinMascot from '../shell/TaktwinMascot.vue'
import IconFold from '~icons/fluent/chevron-down-16-regular'

// What the mentor says: Takt and Twin in the mood that fits, what is so, what it means, and a
// button or two to do something about it. It follows the station while it is open, so that the next
// reason shows once the first is put right, and has the same height for each of them. Where it is
// placed is its parent's to say.
const props = defineProps<{ place: Place; tool?: Tool }>()
const advice = useAdvice(props.place, props.tool)

const busy = ref(false)
const problem = ref('')
watch(
  () => advice.value?.title,
  () => (problem.value = ''),
)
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
  <!-- What they hold reaches up to 15 pixels past the picture at its left, so the margin is wider there. -->
  <section class="grid min-h-34 grid-cols-[96px_minmax(0,1fr)] items-center gap-x-2 py-2.5 pr-2.5 pl-6" aria-label="Mentor" data-mentor @keydown.esc.stop.prevent="openAt = null">
    <TaktwinMascot :mood="advice?.mood ?? 'idle'" ground />
    <div class="min-w-0" role="status">
      <template v-if="advice">
        <p class="m-0 pr-7 font-semibold">{{ advice.title }}</p>
        <p class="m-0 mt-0.5 wrap-anywhere">{{ advice.text }}</p>
        <div v-if="advice.action || advice.also" class="mt-2 flex flex-wrap gap-1.5">
          <UiButton v-for="a in [advice.action, advice.also].filter((a) => !!a)" :key="a.label" :disabled="busy" @click="act(a.run)">{{ a.label }}</UiButton>
        </div>
        <UiMessage v-if="problem" class="mt-1.5" shape="line">{{ problem }}</UiMessage>
      </template>
    </div>
    <UiIconButton class="absolute top-1.5 right-1.5" size="sm" label="Fold (Esc)" @click="openAt = null"><IconFold /></UiIconButton>
  </section>
</template>
