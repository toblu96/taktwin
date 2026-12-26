<script setup lang="ts">
import { computed } from 'vue'
import { mentorOn, openAt, unread, type Place } from '../../state/mentor'
import { project } from '../../state/sim'
import MentorIcon from './MentorIcon.vue'

// Opens and folds the mentor's card, at the end of the bottom bar of the app and of the programming
// tool, while a project is open. The settings can take it away, and an exercise can switch it off,
// as for a test: then it is greyed and says so. It is
// amber while they have something to say about a check that nobody has seen.
const props = defineProps<{ place: Place }>()
const off = computed(() => !!project.value?.noMentor)
const open = computed(() => openAt.value === props.place)
const news = computed(() => unread.value && props.place === 'page' && !off.value && !open.value)
const toggle = () => (openAt.value = open.value ? null : props.place)
</script>

<template>
  <button
    v-if="mentorOn && project"
    class="flex h-6 shrink-0 cursor-default items-center gap-1.5 rounded-sm border-0 px-1.5 text-xs focus-visible:-outline-offset-2"
    :class="
      off
        ? 'bg-transparent text-faint'
        : open
          ? 'bg-highlight text-fg'
          : news
            ? 'bg-transparent text-accent-ink hover:bg-hover'
            : 'bg-transparent text-muted hover:bg-hover hover:text-fg'
    "
    :disabled="off"
    :aria-expanded="open"
    data-mentor
    v-tip="
      off
        ? 'Mentor: this exercise goes without it'
        : open
          ? ''
          : news
            ? 'Mentor: they have something to say about the check'
            : 'Mentor: Takt and Twin look why the station does not do what it should'
    "
    @click="toggle"
  >
    <MentorIcon />Mentor<span v-if="news" class="size-1.5 rounded-full bg-accent"><span class="sr-only">, has something to say</span></span>
  </button>
</template>
