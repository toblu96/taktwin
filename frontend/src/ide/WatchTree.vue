<script setup lang="ts">
import type { WatchVar } from '../../bindings/github.com/toblu96/taktwin/st/models'
import IconOpen from '~icons/fluent/chevron-down-12-regular'
import IconClosed from '~icons/fluent/chevron-right-12-regular'
import ValueBadge from './ValueBadge.vue'
import ValueActions from './ValueActions.vue'

// The online variables as a tree: each with its value, and for one that can be written, a
// prepared value to write once or force. Its columns have fixed widths, set by the table it is
// in, so that values that change length, such as a timer's, move nothing.
const props = defineProps<{ vars: WatchVar[]; depth: number; open: Set<string>; prepared: Record<string, string> }>()
const emit = defineEmits<{ toggle: [string]; write: [string]; force: [string]; release: [string] }>()

const isBool = (v: WatchVar) => v.type === 'BOOL'

// A click on a BOOL's prepared value toggles it, as in CODESYS.
function prepareBool(v: WatchVar) {
  props.prepared[v.path] = (props.prepared[v.path] ?? v.value) === 'TRUE' ? 'FALSE' : 'TRUE'
}
const none = (v: WatchVar) => props.prepared[v.path] === undefined || props.prepared[v.path] === ''
</script>

<template>
  <template v-for="v in vars" :key="v.path">
    <tr class="border-0 border-b border-solid border-line">
      <td class="truncate px-1.5 py-0.5" :style="{ paddingLeft: `${6 + depth * 14}px` }">
        <span class="flex min-w-0 items-center gap-1">
          <button
            v-if="v.children?.length"
            class="t-icon-btn size-5"
            :aria-expanded="open.has(v.path)"
            :aria-label="`${open.has(v.path) ? 'Close' : 'Open'} ${v.name}`"
            @click="emit('toggle', v.path)"
          >
            <component :is="open.has(v.path) ? IconOpen : IconClosed" class="size-3" />
          </button>
          <span v-else class="inline-block w-5" />
          <span class="truncate font-mono" :title="v.path">{{ v.name }}</span>
        </span>
      </td>
      <td class="truncate px-1.5 py-0.5 font-mono text-muted" :title="v.type">{{ v.type }}</td>
      <td class="overflow-hidden px-1.5 py-0.5">
        <ValueBadge v-if="!v.children?.length" :value="v.value" :type="v.type" :forced="v.forced" />
      </td>
      <td class="px-1.5 py-0.5">
        <template v-if="v.writable">
          <button v-if="isBool(v)" class="t-btn h-6 w-20 px-2 font-mono text-xs" :aria-label="`Prepared value of ${v.name}`" @click="prepareBool(v)">
            {{ prepared[v.path] ?? '' }}
          </button>
          <input
            v-else
            v-model="prepared[v.path]"
            class="t-input h-6 w-full px-1.5 font-mono text-xs"
            :placeholder="v.type"
            :aria-label="`Prepared value of ${v.name}`"
            @keydown.enter="emit('write', v.path)"
          />
        </template>
      </td>
      <td class="px-1.5 py-0.5">
        <ValueActions
          v-if="v.writable"
          :name="v.name"
          :prepared="!none(v)"
          :forced="v.forced"
          @write="emit('write', v.path)"
          @force="emit('force', v.path)"
          @release="emit('release', v.path)"
        />
      </td>
    </tr>
    <WatchTree
      v-if="v.children?.length && open.has(v.path)"
      :vars="v.children"
      :depth="depth + 1"
      :open="open"
      :prepared="prepared"
      @toggle="emit('toggle', $event)"
      @write="emit('write', $event)"
      @force="emit('force', $event)"
      @release="emit('release', $event)"
    />
  </template>
</template>
