<script setup lang="ts">
import { computed } from 'vue'
import { tokenize, type TokenKind } from '../editor/st'

// Structured Text to read, coloured as the editor colours it.
const props = defineProps<{ code: string }>()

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
</script>

<template>
  <span v-for="(t, i) in tokens" :key="i" :class="t.cls">{{ t.text }}</span>
</template>
