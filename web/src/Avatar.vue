<script setup>
import { computed } from "vue";
const p = defineProps({
  name: String,
  company: Boolean,
  size: { default: 28 },
});
const code = computed(() =>
  [...(p.name || "?")].reduce((s, c) => (s * 31 + c.codePointAt(0)) >>> 0, 0),
);
const palettes = [
  ["#d9ebff", "#2859a7"],
  ["#ffe6ce", "#a74b1d"],
  ["#dddafa", "#5746b1"],
  ["#f9dbed", "#ad416b"],
  ["#c7efea", "#076e62"],
  ["#fceab1", "#875b11"],
];
const logos = [
  "M3 20 12 3l9 17h-5l-4-8-4 8z",
  "M12 2 23 8 12 14 1 8zM1 15l4-2 7 4 7-4 4 2-11 7z",
  "M3 3h8v8H3zm10 10h8v8h-8zM3 13h8a8 8 0 0 1-8 8zm10-2a8 8 0 0 1 8-8v8z",
  "M2 12A10 10 0 0 1 12 2v10h10a10 10 0 0 1-20 0M15 2a7 7 0 0 1 7 7h-7z",
  "M12 1 23 12 12 23 1 12zm0 7-4 4 4 4 4-4z",
  "M2 9 9 2h6L2 15zm20 0v6l-7 7H9zM19 2h3v3L5 22H2v-3z",
];
</script>
<template>
  <span
    v-if="company"
    class="brandmark"
    :style="{
      width: size + 'px',
      height: size + 'px',
      color: ['#694fe6', '#0f9381', '#ee7b40', '#315fdb', '#dc467a', '#223046'][
        code % 6
      ],
    }"
    aria-hidden="true"
    ><svg viewBox="0 0 24 24" fill="currentColor" fill-rule="evenodd">
      <path :d="logos[code % 6]" /></svg
  ></span>
  <span
    v-else
    class="avatar"
    :title="name"
    :style="{
      width: size + 'px',
      height: size + 'px',
      background: palettes[code % 6][0],
      color: palettes[code % 6][1],
      fontSize: size * 0.37 + 'px',
    }"
    >{{
      (name || "?")
        .split(" ")
        .slice(0, 2)
        .map((x) => x[0])
        .join("")
        .toUpperCase()
    }}</span
  >
</template>
