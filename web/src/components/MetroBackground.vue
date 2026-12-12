<script setup lang="ts">
import { computed } from "vue";
import type { Game } from "../api/types";
import { getGameTheme } from "../utils/gameThemes";

const props = defineProps<{
  games: readonly Game[];
  activeIndex: number;
  adminMode?: boolean;
}>();

const fallbackBg = computed(() => getGameTheme("battle-arena").bgGradient);
</script>

<template>
  <div class="bg-root" aria-hidden="true">
    <div class="bg-stage">
      <div
        v-if="props.games.length === 0"
        class="bg-layer active"
        :style="{ background: fallbackBg }"
      />
      <div
        v-for="(game, idx) in props.games"
        :key="game.id"
        class="bg-layer"
        :class="{ active: idx === props.activeIndex }"
        :style="{ background: getGameTheme(game.id).bgGradient }"
      />
    </div>

    <div class="grid-layer" />
  </div>
</template>

<style scoped>
.bg-root {
  position: fixed;
  inset: 0;
  pointer-events: none;
  z-index: 0;
  overflow: hidden;
  background: var(--bg);
}

.bg-stage {
  position: absolute;
  inset: 0;
}

.bg-layer {
  position: absolute;
  inset: 0;
  opacity: 0;
  transition: opacity 0.45s var(--ease-out);
}

.bg-layer.active {
  opacity: 1;
}

.grid-layer {
  position: absolute;
  inset: 0;
  background-image:
    linear-gradient(to right, rgba(45, 45, 47, 0.035) 1px, transparent 1px),
    linear-gradient(to bottom, rgba(45, 45, 47, 0.035) 1px, transparent 1px);
  background-size: 32px 32px;
  mask-image: radial-gradient(circle at 50% 40%, rgba(0, 0, 0, 0.9) 0%, transparent 74%);
}
</style>
