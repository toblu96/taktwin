<script setup lang="ts">
import type { WatchVar } from '../../../bindings/github.com/toblu96/taktwin/st/models'
import IconOpen from '~icons/fluent/chevron-down-12-regular'
import IconClosed from '~icons/fluent/chevron-right-12-regular'
import ValueBadge from './ValueBadge.vue'
import ValueEdit from './ValueEdit.vue'
import UiIconButton from '../../ui/UiIconButton.vue'

// The online variables as a tree: each with its value, and for one that can be written, a new
// one to prepare and write once or force (ValueEdit), as the I/O list has it. Its columns have
// fixed widths, set by the table it is in, so that values that change length, such as a timer's,
// move nothing.
defineProps<{ vars: WatchVar[]; depth: number; open: Set<string>; prepared: Record<string, string> }>()
const emit = defineEmits<{ toggle: [string]; write: [string]; force: [string]; release: [string] }>()
</script>

<template>
  <template v-for="v in vars" :key="v.path">
    <tr class="border-0 border-b border-solid border-line">
      <td class="truncate px-1.5 py-0.5" :style="{ paddingLeft: `${6 + depth * 14}px` }">
        <span class="flex min-w-0 items-center gap-1">
          <UiIconButton
            v-if="v.children?.length"
            size="sm"
            :label="`${open.has(v.path) ? 'Close' : 'Open'} ${v.name}`"
            :aria-expanded="open.has(v.path)"
            @click="emit('toggle', v.path)"
          >
            <component :is="open.has(v.path) ? IconOpen : IconClosed" />
          </UiIconButton>
          <span v-else class="inline-block w-5" />
          <span class="truncate font-mono" v-tip="v.path">{{ v.name }}</span>
        </span>
      </td>
      <td class="truncate px-1.5 py-0.5 font-mono text-muted" v-tip="v.type">{{ v.type }}</td>
      <td class="overflow-hidden px-1.5 py-0.5">
        <template v-if="!v.children?.length">
          <ValueEdit
            v-if="v.writable"
            :v="v"
            :name="v.name"
            :prepared="prepared"
            @write="emit('write', $event)"
            @force="emit('force', $event)"
            @release="emit('release', $event)"
          />
          <span v-else class="flex px-1"><ValueBadge :value="v.value" :type="v.type" :forced="v.forced" /></span>
        </template>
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
