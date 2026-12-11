<script setup lang="ts">
import { computed } from 'vue'
import { conditions, editable, evaluate, expressionNames, problemsAt } from '../exercise-edit'
import UiExpression from '../ui/UiExpression.vue'
import ExerciseExpressionHelp from './ExerciseExpressionHelp.vue'
import ExerciseHelp from './ExerciseHelp.vue'
import IconAdd from '~icons/fluent/add-16-regular'
import IconDelete from '~icons/fluent/delete-16-regular'
import IconWarning from '~icons/fluent/warning-16-regular'

// Named expressions, which steps and other conditions use by their name, such as base for the
// station's base position.
const exprNames = computed(() => expressionNames(false))
let ids = -1
function add() {
  const taken = new Set(conditions.value.map((c) => c.name))
  let n = 1
  while (taken.has(`condition${n}`)) n++
  conditions.value.push({ id: ids--, name: `condition${n}`, expr: '' })
}
</script>

<template>
  <div>
    <ExerciseHelp :empty="!conditions.length">
      <p>
        Short names for long expressions, so the lines of the steps stay readable. A step uses a condition by its name, as if it were a signal. They are optional: an expression can
        stand in a step as it is.
      </p>
      <template #more>
        <h4>Example, on a sorting station</h4>
        <table>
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
    <ul class="m-0 flex list-none flex-col gap-1.5 p-0" aria-label="Conditions">
      <li v-for="(c, i) in conditions" :id="`exercise-conditions-${c.name}`" :key="c.id" class="rounded-card border border-solid border-line bg-s1 px-2 py-1.5">
        <div class="flex items-start gap-2">
          <input v-model="c.name" class="t-input w-40 shrink-0 font-mono text-xs" :aria-label="`Name of condition ${i + 1}`" spellcheck="false" />
          <span class="h-7 leading-7 text-muted">=</span>
          <UiExpression
            v-model="c.expr"
            class="flex-1"
            :label="`Expression of the condition ${c.name}`"
            placeholder="Such as !out.M1 && in.B1"
            :names="exprNames.filter((n) => n.label !== c.name)"
            :evaluate="evaluate"
            :disabled="!editable"
          />
          <button v-if="editable" class="t-icon-btn shrink-0" :aria-label="`Remove the condition ${c.name}`" title="Remove" @click="conditions.splice(i, 1)">
            <IconDelete class="size-4" />
          </button>
        </div>
        <ul v-if="problemsAt('conditions', c.name).length" class="m-0 mt-1.5 list-none">
          <li v-for="(p, j) in problemsAt('conditions', c.name)" :key="j" class="flex items-start gap-1.5 text-xs text-danger">
            <IconWarning class="mt-px size-3.5 shrink-0" />{{ p.text }}
          </li>
        </ul>
      </li>
    </ul>
    <p v-if="!conditions.length" class="m-0 py-2 text-muted">No conditions.</p>
    <button v-if="editable" class="t-btn mt-1.5" @click="add"><IconAdd class="size-4" />Add condition</button>
  </div>
</template>
