<script setup lang="ts">
import { Clipboard } from '@wailsio/runtime'
import { computed, onBeforeUnmount, ref } from 'vue'
import { tokenize, type TokenKind } from '../editor/st'
import UiButton from '../../ui/UiButton.vue'
import IconCopy from '~icons/fluent/copy-16-regular'
import IconDone from '~icons/fluent/checkmark-16-regular'

// An example in Structured Text under its heading, coloured as the editor colours code, with a
// button that copies it.
const props = defineProps<{ title: string; code: string }>()

const CODE: Partial<Record<TokenKind, string>> = {
  keyword: 'font-semibold text-[var(--t-code-keyword)]',
  type: 'text-[var(--t-code-type)]',
  function: 'text-[var(--t-code-function)]',
  comment: 'italic text-[var(--t-code-comment)]',
  string: 'text-[var(--t-code-string)]',
  number: 'text-[var(--t-code-number)]',
  bool: 'text-[var(--t-code-number)]',
  address: 'text-[var(--t-code-address)]',
}
const tokens = computed(() => tokenize(props.code).map((t) => ({ text: t.text, cls: CODE[t.kind] ?? '' })))

const copied = ref(false)
let timer = 0
async function copy() {
  try {
    await Clipboard.SetText(props.code)
  } catch {
    await navigator.clipboard?.writeText(props.code).catch(() => undefined)
  }
  copied.value = true
  window.clearTimeout(timer)
  timer = window.setTimeout(() => (copied.value = false), 1500)
}
onBeforeUnmount(() => window.clearTimeout(timer))
</script>

<template>
  <div>
    <div class="mt-4 mb-1.5 flex items-center">
      <h4 class="t-section-title m-0 flex-1">{{ title }}</h4>
      <UiButton size="sm" :aria-label="copied ? 'Copied' : 'Copy the example'" @click="copy">
        <component :is="copied ? IconDone : IconCopy" />{{ copied ? 'Copied' : 'Copy' }}
      </UiButton>
    </div>
    <pre
      class="m-0 rounded-control bg-s1 px-3 py-2 font-mono text-xs/[19px] break-words whitespace-pre-wrap [tab-size:4]"
    ><span v-for="(t, i) in tokens" :key="i" :class="t.cls">{{ t.text }}</span></pre>
  </div>
</template>
