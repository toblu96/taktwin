<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { checkSolution, handingOut, solutionCheck, stopSolution, unwatchSolution, watchSolution } from '../../state/solution'
import UiDialog from '../../ui/UiDialog.vue'
import UiProgress from '../../ui/UiProgress.vue'
import UiButton from '../../ui/UiButton.vue'
import UiMessage from '../../ui/UiMessage.vue'
import SolutionLines from '../exercise/SolutionLines.vue'

// Before an exercise is handed out, its solution is checked, unless it passed as it is: this
// shows how far that is, and goes on by itself when it passes. One that does not pass says why,
// and its author can hand the exercise out all the same, or not.
onMounted(() => void watchSolution())
onUnmounted(unwatchSolution)

const problem = ref('')
const failed = ref(false)
const done = computed(() => solutionCheck.value?.lines?.length ?? 0)
const all = computed(() => solutionCheck.value?.planned?.length ?? 0)

watch(handingOut, async (h) => {
  if (!h) return
  problem.value = ''
  failed.value = false
  solutionCheck.value = null
  try {
    const st = await checkSolution(h.path)
    if (handingOut.value !== h) return
    const passes = !st.error && !!st.lines?.length && st.lines.every((l) => l.ok)
    if (passes) h.answer(true)
    else failed.value = true
  } catch (e) {
    if (handingOut.value !== h) return
    failed.value = true
    problem.value = (e as Error).message ?? String(e)
  }
})

function answer(go: boolean) {
  const h = handingOut.value
  h?.answer(go)
  if (!failed.value) void stopSolution()
}
</script>

<template>
  <UiDialog
    v-if="handingOut"
    :open="true"
    :title="failed ? 'The solution does not pass' : 'Checking the solution'"
    :description="
      failed
        ? `Students may not be able to do ${handingOut.name} as it is. The solution itself is never handed out.`
        : `Before ${handingOut.name} is handed out, its solution shows that it can be done. The solution itself is never handed out.`
    "
    @update:open="(open: boolean) => !open && answer(false)"
  >
    <div v-if="!failed" class="mb-3 flex items-center gap-2" role="status">
      <UiProgress class="flex-1" :value="done" :max="all" label="Lines checked" :text="`${done} of ${all} lines`" />
      <span class="text-xs text-muted tabular-nums">{{ done }} of {{ all }} lines</span>
    </div>
    <UiMessage v-if="problem || solutionCheck?.error" class="mb-3">{{ problem || solutionCheck?.error }}</UiMessage>
    <SolutionLines />
    <template #footer>
      <UiButton @click="answer(true)">Hand out anyway</UiButton>
      <UiButton :color="failed ? 'amber' : 'neutral'" @click="answer(false)">Cancel</UiButton>
    </template>
  </UiDialog>
</template>
