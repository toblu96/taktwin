<script setup lang="ts">
// What an expression of an exercise can use, for the help of the parts that have them.
const uses: [string, string][] = [
  ['in.B1, out.M1', "The PLC's inputs and outputs"],
  ['branch.taken.count', 'States of the station, such as how many parcels a belt took away'],
  ['base', 'A condition, by its name'],
  ['count("conveyor.surface")', 'How many workpieces are on a transport, or of one kind: count("conveyor.surface", "pallet")'],
  ['at("conveyor.surface", 2400, 5)', 'A workpiece stands within 5 mm of 2400 mm along the transport'],
  ['loads("conveyor.surface", "carton")', 'How many are loaded onto the workpieces there, such as cartons on a pallet'],
  ['rules()', 'Every workpiece put in so far is where its rule wants it'],
  ['lost, hits', 'Workpieces that fell off, and collisions, so far'],
]
</script>

<template>
  <h4>Expressions</h4>
  <p>
    An expression is true or false, or a number. Join tests with <code>&amp;&amp;</code> (and), <code>||</code> (or) and <code>!</code> (not), and compare with <code>==</code>,
    <code>!=</code>, <code>&lt;</code> and <code>&gt;</code>. Type in a field to see the names it can use; while it has focus, its value on the running station shows beside it.
  </p>
  <table class="mt-1">
    <tbody>
      <tr v-for="[name, what] in uses" :key="name">
        <td class="whitespace-nowrap"><code>{{ name }}</code></td>
        <td>{{ what }}</td>
      </tr>
    </tbody>
  </table>
</template>
