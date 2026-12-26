<script setup lang="ts">
import { onBeforeUnmount, ref } from 'vue'
import { copyText } from '../../utils/clipboard'
import StCode from './StCode.vue'
import UiButton from '../../ui/UiButton.vue'
import IconCopy from '~icons/fluent/copy-16-regular'
import IconDone from '~icons/fluent/checkmark-16-regular'

// An example in Structured Text under its heading, coloured as the editor colours code, with a
// button that copies it.
const props = defineProps<{ title: string; code: string }>()

const copied = ref(false)
let timer = 0
async function copy() {
  await copyText(props.code)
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
    <pre class="m-0 rounded-control bg-s1 px-3 py-2 font-mono text-xs/[19px] break-words whitespace-pre-wrap [tab-size:4]"><StCode :code="code" /></pre>
  </div>
</template>
