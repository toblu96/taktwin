<script setup lang="ts">
import CheckPanel from '../components/exercise/CheckPanel.vue'
import UiPanel from '../ui/UiPanel.vue'

// The exercise view of an open project, to read: what the exercise asks for and its check, or
// in a station's project the exercises written for the station. It takes the place of the 3D
// view, with a column wide enough to read.
</script>

<template>
  <UiPanel as="main">
    <div class="min-h-0 flex-1 [scrollbar-gutter:stable] overflow-auto">
      <div class="mx-auto max-w-5xl px-8 py-6">
        <CheckPanel />
      </div>
    </div>
  </UiPanel>
</template>
