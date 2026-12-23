<script setup lang="ts">
import { computed } from 'vue'
import { conditions, editable, evaluate, expressionNames, problemsAt } from '../../state/exercise-edit'
import ExpressionField from './ExpressionField.vue'
import ExerciseExpressionHelp from './ExerciseExpressionHelp.vue'
import ExerciseHelp from './ExerciseHelp.vue'
import { moveIn, useListOrder } from '../../ui/list'
import UiListRow from '../../ui/UiListRow.vue'
import UiButton from '../../ui/UiButton.vue'
import UiEmpty from '../../ui/UiEmpty.vue'
import IconAdd from '~icons/fluent/add-16-regular'

// Named expressions, which steps and other conditions use by their name, such as base for the
// station's base position.
const exprNames = computed(() => expressionNames(false))
let ids = -1
// A name no condition has yet, from the one given, as condition1 or base2.
function free(base: string) {
  const taken = new Set(conditions.value.map((c) => c.name))
  const stem = base.replace(/\d+$/, '')
  let n = 1
  while (taken.has(`${stem}${n}`)) n++
  return `${stem}${n}`
}
const add = () => conditions.value.push({ id: ids--, name: free('condition'), expr: '' })
const order = useListOrder((from, to) => moveIn(conditions.value, from, to))
// A copy gets a name of its own, as names must differ.
const duplicate = (i: number) => conditions.value.splice(i + 1, 0, { id: ids--, name: free(conditions.value[i].name), expr: conditions.value[i].expr })
</script>

<template>
  <div>
    <ExerciseHelp>
      <p>
        Short names for long expressions, so the lines of the steps stay readable. A step uses a condition by its name, as if it were a signal. They are optional: an expression can
        stand in a step as it is.
      </p>
      <template #more>
        <h4>Example, on a sorting station</h4>
        <table class="t-table">
          <thead>
            <tr>
              <th>Name</th>
              <th>Expression</th>
              <th>A step that uses it</th>
            </tr>
          </thead>
          <tbody>
            <tr>
              <td><code>base</code></td>
              <td><code>!out.M1 &amp;&amp; !out.M2 &amp;&amp; in.S2 &amp;&amp; in.S3</code></td>
              <td>“The station is in its base position”: <code>base</code></td>
            </tr>
            <tr>
              <td><code>sorted</code></td>
              <td><code>branch.taken.count + chuteB.taken.count + chuteC.taken.count</code></td>
              <td>“All six parcels are sorted”: <code>sorted == 6</code></td>
            </tr>
          </tbody>
        </table>
        <ExerciseExpressionHelp />
      </template>
    </ExerciseHelp>
    <ol class="m-0 flex list-none flex-col gap-1.5 p-0" aria-label="Conditions">
      <UiListRow
        v-for="(c, i) in conditions"
        :id="`exercise-conditions-${c.name}`"
        :key="c.id"
        :index="i"
        :count="conditions.length"
        :name="`condition ${c.name}`"
        :editable="editable"
        :order="order"
        duplicable
        :problems="problemsAt('conditions', c.name).map((p) => p.text)"
        @remove="conditions.splice(i, 1)"
        @duplicate="duplicate(i)"
      >
        <input v-model="c.name" class="t-input w-40 shrink-0 font-mono text-xs" :aria-label="`Name of condition ${i + 1}`" spellcheck="false" />
        <span class="text-muted">=</span>
        <ExpressionField
          v-model="c.expr"
          class="min-w-60 flex-1"
          :label="`Expression of the condition ${c.name}`"
          placeholder="Such as !out.M1 && in.B1"
          :names="exprNames.filter((n) => n.label !== c.name)"
          :evaluate="evaluate"
          :disabled="!editable"
        />
      </UiListRow>
    </ol>
    <UiEmpty v-if="!conditions.length" class="py-2">No conditions yet.</UiEmpty>
    <UiButton v-if="editable" class="mt-1.5" @click="add"><IconAdd />Add condition</UiButton>
  </div>
</template>
