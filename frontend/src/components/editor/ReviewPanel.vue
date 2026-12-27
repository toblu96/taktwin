<script setup lang="ts">
import type { Finding, Place } from '../../../bindings/github.com/toblu96/taktwin/internal/review'
import UiButton from '../../ui/UiButton.vue'
import UiIconButton from '../../ui/UiIconButton.vue'
import UiPanelHeader from '../../ui/UiPanelHeader.vue'
import UiStateIcon from '../../ui/UiStateIcon.vue'
import LessonText from '../lesson/LessonText.vue'
import type { Idea } from './review'
import IconClose from '~icons/fluent/dismiss-16-regular'

// What looking a program over found, where its help stands: an idea a row, and below the one
// picked what it is about, with its places in the program.
defineProps<{ ideas: Idea[]; more: number; readOnly: boolean; plc?: string }>()
const picked = defineModel<string>('picked', { required: true })
const emit = defineEmits<{ go: [at: Place]; tidy: [finding: Finding]; close: [] }>()

// How many places of an idea are listed: the next ones move up as the first are put right.
const SHOWN = 6
const places = (f: Finding) => f.places ?? []
const several = (f: Finding) => new Set(places(f).map((p) => p.file)).size > 1
const where = (f: Finding) => {
  const all = places(f)
  if (all.length === 1) return `Line ${all[0].line} of ${name(all[0].file)}`
  return several(f) ? `${all.length} places` : `${all.length} places in ${name(all[0].file)}`
}
const name = (file: string) => file.replace(/\.st$/, '')

function pick(i: Idea) {
  picked.value = i.finding.rule
  emit('go', places(i.finding)[0])
}
function key(e: KeyboardEvent) {
  if (e.key !== 'Escape') return
  e.stopPropagation()
  e.preventDefault()
  emit('close')
}
const isOpen = (i: Idea) => !i.done && picked.value === i.finding.rule
</script>

<template>
  <section class="flex h-full min-h-0 flex-col" aria-label="Review" @keydown="key">
    <UiPanelHeader as="h3" title="Review">
      <template v-if="plc" #note>{{ plc }}</template>
      <template #actions
        ><UiIconButton size="sm" label="Close the review (Esc)" @click="emit('close')"><IconClose /></UiIconButton
      ></template>
    </UiPanelHeader>
    <div class="min-h-0 flex-1 overflow-auto px-1.5 pb-3">
      <ul class="m-0 flex list-none flex-col gap-0.5 p-0">
        <li v-for="i in ideas" :key="i.finding.rule" class="rounded-control" :class="isOpen(i) ? 't-selected' : ''">
          <component
            :is="i.done ? 'div' : 'button'"
            class="grid w-full cursor-default grid-cols-[16px_minmax(0,1fr)] gap-x-2 rounded-control border-0 bg-transparent px-2 py-1.5 text-left focus-visible:-outline-offset-2"
            :class="[isOpen(i) || i.done ? '' : 'hover:bg-hover', i.done ? 'text-muted [&_code]:text-muted' : 'text-fg']"
            :aria-expanded="i.done ? undefined : isOpen(i)"
            @click="i.done || pick(i)"
          >
            <UiStateIcon class="mt-0.5" :state="i.done ? 'passed' : 'pending'" :label="i.done ? 'Done' : 'Open'" />
            <LessonText class="wrap-anywhere" :text="i.finding.title" />
            <span v-if="!i.done" class="col-start-2 text-xs text-muted">{{ where(i.finding) }}</span>
          </component>
          <div v-if="isOpen(i)" class="pr-2 pb-2 pl-8 text-xs/[18px]">
            <LessonText as="p" class="m-0" :text="i.finding.text" />
            <ul v-if="places(i.finding).length > 1" class="-mx-1.5 mt-1 mb-0 list-none p-0">
              <li v-for="(p, k) in places(i.finding).slice(0, SHOWN)" :key="k">
                <button
                  class="flex w-full cursor-default items-baseline gap-2 rounded-sm border-0 bg-transparent px-1.5 py-0.5 text-left text-xs/[18px] text-fg hover:bg-hover focus-visible:-outline-offset-2"
                  @click="emit('go', p)"
                >
                  <span class="shrink-0 text-muted tabular-nums"
                    ><template v-if="several(i.finding)">{{ name(p.file) }}, line {{ p.line }}</template><template v-else>Line {{ p.line }}</template></span
                  >
                  <LessonText class="min-w-0 truncate" :text="p.what" />
                </button>
              </li>
              <li v-if="places(i.finding).length > SHOWN" class="px-1.5 py-0.5 text-muted">and {{ places(i.finding).length - SHOWN }} more</li>
            </ul>
            <UiButton v-if="i.finding.fix" class="mt-2" size="sm" :disabled="readOnly" @click="emit('tidy', i.finding)">Tidy it up</UiButton>
          </div>
        </li>
      </ul>
      <p v-if="more" class="mx-2 mt-2 mb-0 text-xs text-muted">{{ more === 1 ? 'One more' : `${more} more` }} after {{ ideas.length === 1 ? 'this' : 'these' }}.</p>
    </div>
  </section>
</template>
