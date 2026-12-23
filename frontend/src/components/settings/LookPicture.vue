<script setup lang="ts">
// A small picture of the app in one of its looks: the menu and side bar, a station in the 3D view with
// the panel below it, and a PLC's card. It is drawn with the theme's own roles, so its colours are
// always the ones the app has in that look.
defineProps<{ look: 'dark' | 'light' }>()
</script>

<template>
  <svg :data-theme="look" viewBox="0 0 208 130" class="box-border block w-full rounded-sm border border-solid border-line" aria-hidden="true">
    <rect width="208" height="130" class="fill-ground" />
    <!-- The window's bar and the status bar -->
    <rect x="5" y="5" width="34" height="3" rx="1.5" class="fill-fg" />
    <rect x="90" y="4" width="8" height="5" rx="1.5" class="fill-highlight" />
    <rect x="101" y="4" width="17" height="5" rx="1.5" class="fill-highlight" />
    <rect x="5" y="124" width="24" height="2.5" rx="1.25" class="fill-faint" />
    <g class="fill-s0 stroke-line">
      <rect x="3.5" y="12.5" width="54" height="107" rx="3" />
      <rect x="60.5" y="90.5" width="94" height="29" rx="3" />
      <rect x="157.5" y="12.5" width="47" height="107" rx="3" />
      <path d="M14.5 12.5v107" />
    </g>
    <!-- The menu, and the side bar with a selected row -->
    <rect x="5.5" y="15" width="7" height="7" rx="1.5" class="fill-highlight" />
    <g class="fill-focus">
      <rect x="4.6" y="16.5" width="1.2" height="4" rx=".6" />
      <rect x="17.4" y="34" width="1.2" height="5" rx=".6" />
    </g>
    <rect x="18.5" y="32.5" width="36" height="8" rx="1.5" class="fill-highlight" />
    <g class="fill-muted">
      <rect x="7.5" y="17" width="3" height="3" rx=".8" />
      <rect x="7.5" y="27" width="3" height="3" rx=".8" />
      <rect x="7.5" y="37" width="3" height="3" rx=".8" />
      <rect x="19" y="17" width="16" height="2.4" rx="1.2" />
      <rect x="22" y="26" width="22" height="2.4" rx="1.2" />
      <rect x="22" y="45" width="26" height="2.4" rx="1.2" />
      <rect x="22" y="54" width="18" height="2.4" rx="1.2" />
      <rect x="22" y="63" width="24" height="2.4" rx="1.2" />
    </g>
    <rect x="22" y="35.3" width="20" height="2.4" rx="1.2" class="fill-fg" />
    <!-- The station -->
    <rect x="60" y="12" width="95" height="75" rx="3" class="fill-view" />
    <image href="/stage.svg" x="65" y="23" width="85" height="53" />
    <g transform="translate(107 46)">
      <path d="m-30-9 8-4.6L30 16l-8 4.6z" class="fill-on-view" />
      <path d="m-30-9v5l52 29.6v-5z" class="fill-on-view" />
      <g
        v-for="[x, y] in [
          [-17, -11],
          [9, 4],
        ]"
        :key="x"
        :transform="`translate(${x} ${y})`"
        class="fill-accent"
      >
        <path d="m0-4 7 4-7 4-7-4z" />
        <path d="m-7 0 7 4v7l-7-4z" class="opacity-80" />
        <path d="m7 0-7 4v7l7-4z" class="opacity-60" />
      </g>
    </g>
    <!-- The panel, and the PLC with its button and signals -->
    <g class="fill-muted">
      <rect x="65" y="95" width="14" height="2.4" rx="1.2" />
      <rect x="83" y="95" width="18" height="2.4" rx="1.2" />
      <rect x="65" y="104" width="52" height="2.4" rx="1.2" />
      <rect x="65" y="111" width="40" height="2.4" rx="1.2" />
      <rect x="162" y="17" width="15" height="2.4" rx="1.2" />
      <rect v-for="y in [51, 60, 69, 78, 87]" :key="y" x="170" :y="y" width="24" height="2.4" rx="1.2" />
    </g>
    <rect x="162" y="26" width="38" height="11" rx="2" class="fill-accent" />
    <rect x="171" y="30.3" width="20" height="2.4" rx="1.2" class="fill-on-accent" />
    <g class="fill-lamp-in">
      <circle cx="164" cy="52.2" r="2" />
      <circle cx="164" cy="70.2" r="2" />
    </g>
    <circle cx="164" cy="88.2" r="2" class="fill-lamp-out" />
    <g class="fill-none stroke-control">
      <circle cx="164" cy="61.2" r="1.6" />
      <circle cx="164" cy="79.2" r="1.6" />
    </g>
  </svg>
</template>
