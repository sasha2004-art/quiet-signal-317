<script setup lang="ts">
import { ref, watch } from "vue";
import type { Game } from "../api/types";

const props = defineProps<{
  game: Game;
}>();

const coverFailed = ref(false);

watch(
  () => props.game.coverUrl,
  () => {
    coverFailed.value = false;
  }
);
</script>

<template>
  <img
    v-if="game.coverUrl && !coverFailed"
    class="game-cover-img"
    :src="game.coverUrl"
    :alt="game.title"
    @error="coverFailed = true"
  />

  <!-- Тёмные Земли: щит и клинок -->
  <div v-else-if="game.id === 'dark-lands'" class="game-art-tile tile-crimson" aria-hidden="true">
    <svg class="game-art-svg" viewBox="0 0 80 80" fill="none">
      <path
        d="M40 12L64 21V41C64 56.5 52.8 66.8 40 72C27.2 66.8 16 56.5 16 41V21L40 12Z"
        fill="rgba(255, 53, 51, 0.1)"
        stroke="#e32b3a"
        stroke-width="2.5"
        stroke-linejoin="round"
      />
      <path d="M40 22V60M30 36H50" stroke="#2d2d2f" stroke-width="3" stroke-linecap="round" />
      <circle cx="40" cy="36" r="4.5" fill="#ff3533" stroke="#ffffff" stroke-width="2" />
    </svg>
  </div>

  <!-- Battle Arena: энергетический знак арены -->
  <div v-else-if="game.id === 'battle-arena'" class="game-art-tile tile-gold" aria-hidden="true">
    <svg class="game-art-svg" viewBox="0 0 80 80" fill="none">
      <circle
        cx="40"
        cy="40"
        r="28"
        fill="rgba(255, 208, 13, 0.24)"
        stroke="rgba(237, 178, 0, 0.5)"
        stroke-width="2"
      />
      <polygon
        points="44,16 25,43 39,43 35,64 56,37 42,37"
        fill="#edb200"
        stroke="#ffffff"
        stroke-width="1.8"
        stroke-linejoin="round"
      />
    </svg>
  </div>

  <!-- Рыцари и Принцессы: корона -->
  <div v-else-if="game.id === 'knights-princesses'" class="game-art-tile tile-cyan" aria-hidden="true">
    <svg class="game-art-svg" viewBox="0 0 80 80" fill="none">
      <path
        d="M16 56L21 26L33 40L40 20L47 40L59 26L64 56H16Z"
        fill="rgba(6, 144, 255, 0.16)"
        stroke="#0690ff"
        stroke-width="2.5"
        stroke-linejoin="round"
      />
      <rect x="16" y="56" width="48" height="6" rx="3" fill="#0690ff" />
      <circle cx="40" cy="43" r="3.5" fill="#ffd00d" />
    </svg>
  </div>

  <!-- Фоллбэк для любых других игр каталога -->
  <div v-else class="game-art-tile tile-neutral" aria-hidden="true">
    <svg class="game-art-svg" viewBox="0 0 80 80" fill="none">
      <circle cx="40" cy="40" r="26" stroke="rgba(45, 45, 47, 0.28)" stroke-width="2.2" />
      <polygon points="34,27 55,40 34,53" fill="#2d2d2f" />
    </svg>
  </div>
</template>

<style scoped>
.game-cover-img {
  width: 152px;
  height: 152px;
  object-fit: cover;
  border-radius: 26px;
  border: 1px solid rgba(45, 45, 47, 0.06);
  box-shadow: 0 10px 24px rgba(45, 45, 47, 0.16);
  transition: transform 0.25s var(--ease-out);
}

.game-art-tile {
  width: 152px;
  height: 152px;
  border-radius: 26px;
  display: flex;
  align-items: center;
  justify-content: center;
  border: 1px solid rgba(45, 45, 47, 0.06);
  background: #f7f7f8;
  box-shadow: 0 10px 24px rgba(45, 45, 47, 0.12);
  transition: transform 0.25s var(--ease-out);
}

.tile-crimson {
  background: radial-gradient(circle at 50% 30%, #ffe4e6, #fff 78%);
}

.tile-gold {
  background: radial-gradient(circle at 50% 30%, #fff3c4, #fff 78%);
}

.tile-cyan {
  background: radial-gradient(circle at 50% 30%, #e0f1ff, #fff 78%);
}

.game-art-svg {
  width: 76px;
  height: 76px;
}
</style>
