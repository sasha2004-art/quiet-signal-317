<script setup lang="ts">
import type { Game } from "../api/types";

defineProps<{
  games: readonly Game[];
  activeIndex: number;
  adminMode?: boolean;
}>();
</script>

<template>
  <div class="app-surface" aria-hidden="true" />
</template>

<style scoped>
.app-surface {
  position: fixed;
  inset: 0;
  z-index: 0;
  pointer-events: none;
  background: var(--app-surface-muted, var(--g-color-base-generic-ultralight));
}
</style>
