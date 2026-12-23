<script setup lang="ts">
import { question } from '../../state/ask'
import UiAlert from '../../ui/UiAlert.vue'

// Shows the questions of ask.ts over the page, one after the other: once in each window.
</script>

<template>
  <UiAlert
    v-if="question"
    :key="question.id"
    open
    :title="question.title"
    :text="question.text"
    :answers="question.answers"
    :cancel="question.cancel"
    :danger="question.danger"
    @answer="question?.answer($event)"
  />
</template>
