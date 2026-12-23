<script setup lang="ts">
import { computed, useId } from 'vue'
import type { BuilderParam } from '../../../bindings/github.com/toblu96/taktwin/internal/simapp'
import UiSelect from '../../ui/UiSelect.vue'
import UiSwitch from '../../ui/UiSwitch.vue'
import IconReset from '~icons/fluent/arrow-counterclockwise-16-regular'
import UiField from '../../ui/UiField.vue'
import UiIconButton from '../../ui/UiIconButton.vue'
import LockToggle from '../exercise/LockToggle.vue'
import IconLock from '~icons/fluent/lock-closed-16-regular'
import { LOCKED } from '../../state/unlocks'

// One setting of a module in the builder: on or off, one of its options, or a value within its
// limits, which may be an expression of the station, with what it does said below it. A setting
// changed from how the module comes can be put back. On an exercise, one that is locked to a
// student shows a lock and cannot change, and a teacher opens it to students with the lock in
// front of it, which open gives, or not at all where it is undefined.
const props = defineProps<{ param: BuilderParam; busy: boolean; locked?: boolean; open?: boolean }>()
const emit = defineEmits<{ set: [value: string]; open: [open: boolean] }>()
const off = computed(() => props.busy || !!props.locked)

const current = computed(() => props.param.value || props.param.default)
const on = computed(() => ['true', '1'].includes(current.value))
// A value the station writes as an expression cannot be picked from a list.
const pickable = computed(() => (props.param.options ?? []).length > 0 && (props.param.options ?? []).some((o) => String(o) === current.value))
const options = computed(() => (props.param.options ?? []).map((o, i) => ({ value: String(o), label: props.param.names?.[i] ?? `${o} ${props.param.unit ?? ''}`.trim() })))
const limits = computed(() => {
  const p = props.param
  return p.min != null && p.max != null ? `${p.min} to ${p.max}${p.unit ? ` ${p.unit}` : ''}` : ''
})
const id = useId()
</script>

<template>
  <div>
    <div class="flex items-center gap-2">
      <LockToggle v-if="open !== undefined" :model-value="open" :label="param.label" @update:model-value="(v: boolean) => emit('open', v)" />
      <UiSwitch
        v-if="param.flag"
        class="flex-1"
        trailing
        :label="param.label"
        :disabled="off"
        :tip="locked ? LOCKED : undefined"
        :model-value="on"
        @update:model-value="(v: boolean) => emit('set', v ? 'true' : 'false')"
      />
      <template v-else>
        <label :for="id" class="min-w-0 flex-1">{{ param.label }}</label>
        <UiSelect
          v-if="pickable"
          class="w-40 shrink-0"
          hide-label
          :label="param.label"
          :options="options"
          :disabled="off"
          :model-value="current"
          @update:model-value="(v: string | null) => v !== null && emit('set', v)"
        />
        <span v-else class="flex shrink-0 items-center gap-1.5">
          <UiField
            :id="id"
            class="t-input w-24 text-right font-mono text-xs select-text"
            :value="param.value"
            :placeholder="param.default"
            v-tip="locked ? LOCKED : limits"
            :disabled="off"
            @change="emit('set', ($event.target as HTMLInputElement).value)"
          />
          <span class="w-9 text-xs text-muted">{{ param.unit }}</span>
        </span>
      </template>
      <IconLock v-if="locked" class="mx-1 size-4 shrink-0 text-faint" :aria-label="LOCKED" />
      <UiIconButton
        v-else
        class="shrink-0"
        size="sm"
        :label="`Put ${param.label} back to how it comes`"
        :tip="`${param.label}: back to how it comes`"
        :class="param.value ? '' : 'invisible'"
        :disabled="!param.value || busy"
        @click="emit('set', '')"
      >
        <IconReset />
      </UiIconButton>
    </div>
    <p v-if="param.description" class="m-0 mt-1 text-xs text-muted">{{ param.description }}<template v-if="limits && !pickable"> From {{ limits }}.</template></p>
  </div>
</template>
