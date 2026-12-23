<script setup lang="ts">
import { autocompletion, closeBrackets, closeBracketsKeymap, completionKeymap, type Completion, type CompletionContext } from '@codemirror/autocomplete'
import { defaultKeymap, history, historyKeymap } from '@codemirror/commands'
import { Compartment, EditorState } from '@codemirror/state'
import { EditorView, keymap, placeholder as placeholderExt } from '@codemirror/view'
import { computed, onBeforeUnmount, onMounted, ref, shallowRef, watch } from 'vue'
import UiMessage from '../../ui/UiMessage.vue'

// A field for an expression, such as in.B1 && !out.M1, on one line: the names it can use are
// completed as they are typed (Ctrl+Space shows them all), what does not fit the station shows
// under it, and while it has focus what it comes to right now shows beside it, so that whoever
// writes it sees whether it means what they think. Names are given with what kind of name they
// are, such as signal or state; a function's name is completed with its brackets.
export type ExpressionName = { label: string; type?: string; detail?: string; apply?: string }
export type ExpressionValue = { value: number; error?: string }
const props = defineProps<{
  label: string
  names?: ExpressionName[]
  problem?: string
  placeholder?: string
  disabled?: boolean
  // evaluate works the expression out now; given, the field shows its value while it has focus.
  evaluate?: (expr: string) => Promise<ExpressionValue | null>
}>()
const model = defineModel<string>({ required: true })

const host = ref<HTMLDivElement | null>(null)
const view = shallowRef<EditorView | null>(null)
const focused = ref(false)
// Whether it can be typed in, which changes when the exercise it is part of becomes editable.
const editableConf = new Compartment()

function complete(context: CompletionContext) {
  const word = context.matchBefore(/[\w./{}-]*/)
  if (!word || (word.from === word.to && !context.explicit)) return null
  const options: Completion[] = (props.names ?? []).map((n) => ({ label: n.label, type: n.type, detail: n.detail, apply: n.apply }))
  return { from: word.from, options, validFor: /^[\w./{}-]*$/ }
}

const theme = EditorView.theme({
  '&': { fontSize: '12px', minHeight: '26px' },
  '&.cm-focused': { outline: 'none' },
  // The text's own line height, with the rest of the field as padding, so that the cursor is as
  // tall as the text and drawn as in every other field: thin, in the text's colour.
  '.cm-scroller': { fontFamily: 'var(--font-mono)', lineHeight: '16px', overflow: 'hidden' },
  '.cm-content': { caretColor: 'var(--t-fg)', padding: '5px 0' },
  '.cm-line': { padding: '0 8px' },
  '.cm-cursor': { borderLeftColor: 'var(--t-fg)', borderLeftWidth: '1px' },
  '.cm-placeholder': { color: 'var(--t-faint)' },
  '&.cm-focused > .cm-scroller > .cm-selectionLayer .cm-selectionBackground, .cm-selectionBackground, .cm-content ::selection': {
    backgroundColor: 'var(--t-select)',
  },
  '.cm-tooltip': { backgroundColor: 'var(--t-s2)', border: '1px solid var(--t-line)', borderRadius: '6px', boxShadow: 'var(--t-shadow)', color: 'var(--t-fg)' },
  '.cm-tooltip-autocomplete > ul': { fontFamily: 'var(--font-mono)', maxHeight: '16em' },
  '.cm-tooltip-autocomplete > ul > li': { padding: '2px 8px 2px 4px', lineHeight: '19px' },
  '.cm-tooltip-autocomplete > ul > li[aria-selected]': { backgroundColor: 'var(--t-highlight)', color: 'var(--t-fg)' },
  '.cm-completionDetail': { color: 'var(--t-muted)', fontStyle: 'normal', marginLeft: '8px' },
  '.cm-completionIcon': { display: 'none' },
})

onMounted(() => {
  view.value = new EditorView({
    parent: host.value!,
    state: EditorState.create({
      doc: model.value,
      extensions: [
        theme,
        history(),
        closeBrackets(),
        autocompletion({ override: [complete], icons: false }),
        keymap.of([...closeBracketsKeymap, ...completionKeymap, ...historyKeymap, ...defaultKeymap]),
        // One line: a line break typed or pasted becomes a space.
        EditorState.transactionFilter.of((tr) =>
          tr.newDoc.lines > 1 ? [tr, { changes: { from: 0, to: tr.newDoc.length, insert: tr.newDoc.toString().replace(/\s*\n\s*/g, ' ') }, sequential: true }] : tr,
        ),
        EditorView.updateListener.of((u) => {
          if (u.docChanged) model.value = u.state.doc.toString()
          if (u.focusChanged) focused.value = u.view.hasFocus
        }),
        editableConf.of(EditorView.editable.of(!props.disabled)),
        EditorView.contentAttributes.of({ 'aria-label': props.label, 'aria-multiline': 'false' }),
        placeholderExt(props.placeholder ?? ''),
      ],
    }),
  })
})
onBeforeUnmount(() => {
  view.value?.destroy()
  clearInterval(timer)
})

watch(
  () => props.disabled,
  (off) => view.value?.dispatch({ effects: editableConf.reconfigure(EditorView.editable.of(!off)) }),
)

// A value from outside, such as when a row is loaded again, replaces the text unless it is the same.
watch(model, (v) => {
  const ed = view.value
  if (ed && ed.state.doc.toString() !== v) ed.dispatch({ changes: { from: 0, to: ed.state.doc.length, insert: v } })
})

// --- What it comes to now, while it has focus, about four times a second.

const now = ref<ExpressionValue | null>(null)
let timer: ReturnType<typeof setInterval> | undefined
async function measure() {
  if (!props.evaluate || !model.value.trim()) {
    now.value = null
    return
  }
  now.value = await props.evaluate(model.value).catch(() => null)
}
watch(focused, (on) => {
  clearInterval(timer)
  if (on && props.evaluate) {
    void measure()
    timer = setInterval(() => void measure(), 250)
  } else now.value = null
})
const shown = computed(() => {
  const v = now.value
  if (!v) return null
  if (v.error) return { text: 'cannot be worked out', title: v.error, class: 'text-muted' }
  const n = Math.round(v.value * 1000) / 1000
  if (n === 1) return { text: 'true', title: 'Holds right now (1)', class: 'text-ok' }
  if (n === 0) return { text: 'false', title: 'Does not hold right now (0)', class: 'text-muted' }
  return { text: String(n), title: n >= 0.5 ? 'Holds right now' : 'Does not hold right now', class: 'text-fg' }
})
</script>

<template>
  <div class="min-w-0">
    <div
      class="flex min-w-0 items-center rounded-control border border-solid bg-s0 focus-within:border-focus focus-within:outline-2 focus-within:outline-offset-2 focus-within:outline-focus"
      :class="[problem ? 'border-danger' : 'border-control', disabled ? 'border-line bg-s1 text-muted' : '']"
      :aria-disabled="disabled || undefined"
    >
      <div ref="host" class="min-w-0 flex-1" :class="{ 'pointer-events-none': disabled }" />
      <span v-if="shown" class="shrink-0 pr-2 font-mono text-2xs" :class="shown.class" v-tip="shown.title" role="status">= {{ shown.text }}</span>
    </div>
    <UiMessage v-if="problem" class="mt-1" shape="line">{{ problem }}</UiMessage>
  </div>
</template>
