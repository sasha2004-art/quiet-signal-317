<script setup lang="ts">
import { ref, watch } from "vue";
import type { Game } from "../api/types";
import GIcon from "./gravity/GIcon.vue";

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
    class="game-cover"
    :src="game.coverUrl"
    :alt="game.title"
    loading="lazy"
    @error="coverFailed = true"
  />

  <div v-else class="game-tile" aria-hidden="true">
    <GIcon name="puzzle" :size="32" />
  </div>
</template>

<style scoped>
.game-cover,
.game-tile {
  width: 100%;
  height: 100%;
  border-radius: inherit;
}

.game-cover {
  object-fit: cover;
}

.game-tile {
  display: flex;
  align-items: center;
  justify-content: center;
  color: var(--g-color-text-hint);
  background: var(--g-color-base-generic);
}
</style>
