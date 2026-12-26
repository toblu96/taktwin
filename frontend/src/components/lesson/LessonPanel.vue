<script setup lang="ts">
import { computed } from 'vue'
import { answer, blockHelp, goTo, lesson, showing, solution, startAgain, step, stepDone, whatsMissing } from '../../state/lesson'
import UiButton from '../../ui/UiButton.vue'
import LessonText from './LessonText.vue'
import IconDone from '~icons/fluent/checkmark-12-filled'

// A step of the lesson: why, then what to do, one new thing at a time, and the help from little to
// much. The marks at the top show how far it is and go back to a step that is done.
const steps = computed(() => lesson.value?.steps ?? [])
const right = computed(() => !!step.value?.ask && answer.value === step.value.ask.right)
</script>

<template>
  <section v-if="lesson && step" class="flex flex-col gap-3 p-3" aria-label="Lesson">
    <ol class="m-0 flex list-none gap-1 p-0" aria-label="Steps">
      <li v-for="(s, i) in steps" :key="i">
        <button
          class="grid size-6 cursor-default place-items-center rounded-full border border-solid p-0 text-xs tabular-nums"
          :class="[
            i === lesson.at ? 'border-focus bg-select text-fg' : 'border-line',
            i === lesson.at ? '' : i < lesson.done ? 'bg-s1 text-ok hover:bg-hover' : i === lesson.done ? 'bg-s1 text-fg hover:bg-hover' : 'bg-transparent text-faint',
          ]"
          :disabled="i > lesson.done"
          :aria-current="i === lesson.at ? 'step' : undefined"
          :aria-label="`Step ${i + 1}: ${s.title}${i < lesson.done ? ', done' : ''}`"
          v-tip="s.title"
          @click="goTo(i)"
        >
          <IconDone v-if="i < lesson.done" class="size-3" /><template v-else>{{ i + 1 }}</template>
        </button>
      </li>
    </ol>
    <div>
      <p class="m-0 text-xs text-muted">Step {{ lesson.at + 1 }} of {{ steps.length }}</p>
      <h2 class="m-0 text-title font-semibold">{{ step.title }}</h2>
    </div>
    <LessonText as="p" class="m-0 text-muted" :text="step.why" />
    <fieldset v-if="step.ask" class="m-0 flex flex-col gap-1.5 rounded-card border border-solid border-line bg-s1 px-3 py-2.5">
      <legend class="sr-only">A question first</legend>
      <LessonText as="p" class="m-0 font-semibold" aria-hidden="true" :text="step.ask.question" />
      <div class="flex flex-wrap gap-1.5" role="group" :aria-label="step.ask.question.replaceAll('`', '')">
        <UiButton v-for="(a, i) in step.ask.answers" :key="i" size="sm" :aria-pressed="answer === i + 1" @click="answer = i + 1">{{ a }}</UiButton>
      </div>
      <!-- The machine answers it, so what is right is said once the step is done, in room kept for it. -->
      <LessonText
        as="p"
        class="m-0 text-xs text-muted"
        :class="{ invisible: !answer && !stepDone }"
        role="status"
        :text="stepDone ? `${right ? 'You were right. ' : ''}${step.ask.because ?? ''}` : 'You’ll see.'"
      />
    </fieldset>
    <LessonText as="p" class="m-0 border-0 border-l-2 border-solid border-focus pl-2.5" :text="step.do" />
    <div class="flex flex-wrap gap-1.5">
      <UiButton v-if="step.show && !step.alone" size="sm" :aria-pressed="showing" :disabled="stepDone" @click="showing = !showing">Show me where</UiButton>
      <UiButton size="sm" :disabled="stepDone" @click="whatsMissing">What’s missing?</UiButton>
      <UiButton v-if="step.block" size="sm" @click="blockHelp = step.block">Help for {{ step.block }}</UiButton>
      <UiButton v-if="step.solves && (!step.alone || stepDone)" size="sm" @click="solution">{{ stepDone ? 'Compare with ours' : 'Show the solution' }}</UiButton>
      <UiButton size="sm" variant="ghost" @click="startAgain">Start this step again</UiButton>
    </div>
  </section>
</template>
