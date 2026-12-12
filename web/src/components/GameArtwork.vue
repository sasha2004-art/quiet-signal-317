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
  <svg v-else-if="game.id === 'dark-lands'" class="game-art-svg" viewBox="0 0 120 120" fill="none" aria-hidden="true">
    <path
      d="M60 14 L98 28 V60 C98 84 80 100 60 108 C40 100 22 84 22 60 V28 Z"
      fill="#ffffff"
      stroke="#121212"
      stroke-width="6"
      stroke-linejoin="round"
    />
    <path d="M60 28 V92 M42 52 H78" stroke="#121212" stroke-width="7" stroke-linecap="round" />
    <circle cx="60" cy="52" r="10" fill="#ffde3b" stroke="#121212" stroke-width="5" />
  </svg>

  <!-- Battle Arena: винил-арена и молния -->
  <svg v-else-if="game.id === 'battle-arena'" class="game-art-svg" viewBox="0 0 120 120" fill="none" aria-hidden="true">
    <circle cx="60" cy="60" r="46" fill="#121212" />
    <circle cx="60" cy="60" r="34" fill="none" stroke="#ffde3b" stroke-width="4" stroke-dasharray="10 6" />
    <polygon
      points="66,22 38,64 58,64 52,98 84,54 63,54"
      fill="#ffde3b"
      stroke="#ffffff"
      stroke-width="4"
      stroke-linejoin="round"
    />
  </svg>

  <!-- Рыцари и Принцессы: корона -->
  <svg v-else-if="game.id === 'knights-princesses'" class="game-art-svg" viewBox="0 0 120 120" fill="none" aria-hidden="true">
    <polygon
      points="20,86 26,38 48,60 60,28 72,60 94,38 100,86"
      fill="#ffde3b"
      stroke="#121212"
      stroke-width="6"
      stroke-linejoin="round"
    />
    <rect x="20" y="84" width="80" height="14" rx="6" fill="#ffffff" stroke="#121212" stroke-width="5" />
    <circle cx="60" cy="64" r="7" fill="#ff2a85" stroke="#121212" stroke-width="4" />
  </svg>

  <!-- Фоллбэк для любых других игр каталога -->
  <svg v-else class="game-art-svg" viewBox="0 0 120 120" fill="none" aria-hidden="true">
    <circle cx="60" cy="60" r="46" fill="#ffffff" stroke="#121212" stroke-width="6" />
    <polygon points="50,36 88,60 50,84" fill="#121212" />
  </svg>
</template>

<style scoped>
.game-cover-img {
  width: 148px;
  height: 148px;
  object-fit: cover;
  border-radius: 18px;
  border: 3px solid var(--ink-black);
  box-shadow: 4px 6px 0 rgba(18, 18, 18, 0.35);
  transition: transform 0.45s var(--spring-bounce);
}

.game-art-svg {
  width: 132px;
  height: 132px;
  filter: drop-shadow(4px 6px 0 rgba(18, 18, 18, 0.35));
  transition: transform 0.45s var(--spring-bounce);
}
</style>
