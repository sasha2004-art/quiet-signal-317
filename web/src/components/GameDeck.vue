<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from "vue";
import type { Game } from "../api/types";
import GameArtwork from "./GameArtwork.vue";
import { getGameTheme } from "../utils/gameThemes";

const props = defineProps<{
  games: readonly Game[];
  activeId: string | null;
  canSelect: boolean;
}>();

const emit = defineEmits<{
  select: [gameId: string];
}>();

const activeIndex = computed(() => {
  const idx = props.games.findIndex((g) => g.id === props.activeId);
  return idx >= 0 ? idx : 0;
});

function position(index: number): number {
  const total = props.games.length;
  if (total === 0) return 0;
  let diff = (index - activeIndex.value) % total;
  if (diff > total / 2) diff -= total;
  if (diff < -total / 2) diff += total;
  return diff;
}

const popId = ref<string | null>(null);
const wrapping = ref(false);
let popTimer: number | undefined;
let wrapTimer: number | undefined;
let wheelLock = false;

// Touch swipe variables
let touchStartX = 0;
let touchStartY = 0;
let isSwiping = false;

function selectByIndex(index: number) {
  if (!props.canSelect) return;
  const total = props.games.length;
  if (total === 0) return;
  const wrapped = ((index % total) + total) % total;
  const game = props.games[wrapped];
  if (!game || game.id === props.activeId) return;

  wrapping.value = true;
  window.clearTimeout(wrapTimer);
  wrapTimer = window.setTimeout(() => {
    wrapping.value = false;
  }, 420);
  emit("select", game.id);
}

function onCardClick(game: Game, pos: number) {
  if (pos !== 0) {
    selectByIndex(props.games.indexOf(game));
    return;
  }
  popId.value = game.id;
  window.clearTimeout(popTimer);
  popTimer = window.setTimeout(() => {
    popId.value = null;
  }, 240);
}

function onWheel(event: WheelEvent) {
  if (!props.canSelect || wheelLock) return;
  if (Math.abs(event.deltaY) < 16 && Math.abs(event.deltaX) < 16) return;
  wheelLock = true;
  const dir = (event.deltaY || event.deltaX) > 0 ? 1 : -1;
  selectByIndex(activeIndex.value + dir);
  window.setTimeout(() => {
    wheelLock = false;
  }, 220);
}

function onTouchStart(e: TouchEvent) {
  if (e.touches.length !== 1) return;
  const touch = e.touches[0];
  if (!touch) return;
  touchStartX = touch.clientX;
  touchStartY = touch.clientY;
  isSwiping = false;
}

function onTouchMove(e: TouchEvent) {
  if (e.touches.length !== 1) return;
  const touch = e.touches[0];
  if (!touch) return;
  const dx = touch.clientX - touchStartX;
  const dy = touch.clientY - touchStartY;
  if (!isSwiping && Math.abs(dx) > Math.abs(dy) * 1.2 && Math.abs(dx) > 10) {
    isSwiping = true;
  }
}

function onTouchEnd(e: TouchEvent) {
  if (!isSwiping) return;
  const touch = e.changedTouches[0];
  if (!touch) return;
  const dx = touch.clientX - touchStartX;
  if (Math.abs(dx) > 40) {
    if (dx < 0) {
      selectByIndex(activeIndex.value + 1);
    } else {
      selectByIndex(activeIndex.value - 1);
    }
  }
  isSwiping = false;
}

function onKey(event: KeyboardEvent) {
  if (!props.canSelect) return;
  if (event.key === "ArrowLeft") {
    event.preventDefault();
    selectByIndex(activeIndex.value - 1);
  }
  if (event.key === "ArrowRight") {
    event.preventDefault();
    selectByIndex(activeIndex.value + 1);
  }
}

onMounted(() => window.addEventListener("keydown", onKey));
onBeforeUnmount(() => {
  window.removeEventListener("keydown", onKey);
  window.clearTimeout(popTimer);
  window.clearTimeout(wrapTimer);
});
</script>

<template>
  <main
    class="stage"
    @wheel.passive="onWheel"
    @touchstart.passive="onTouchStart"
    @touchmove.passive="onTouchMove"
    @touchend.passive="onTouchEnd"
  >
    <button
      v-if="canSelect"
      type="button"
      class="nav-arrow nav-prev"
      aria-label="Предыдущая игра"
      @click="selectByIndex(activeIndex - 1)"
    >
      <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
        <polyline points="15 18 9 12 15 6" />
      </svg>
    </button>

    <div class="carousel-track">
      <article
        v-for="(game, index) in games"
        :key="game.id"
        class="game-card"
        :class="{
          'anim-pop': popId === game.id,
          'is-wrapping': wrapping,
          'is-guest': !canSelect,
        }"
        :data-pos="position(index)"
        :data-testid="`game-card-${game.id}`"
        :style="{ background: getGameTheme(game.id).cardGradient }"
        :aria-label="game.title"
        @click="onCardClick(game, position(index))"
      >
        <div class="card-header">
          <span class="card-genre">{{ game.genres[0] ?? "Игра" }}</span>
          <span class="card-players">2+ игрока</span>
        </div>

        <div class="card-visual">
          <GameArtwork :game="game" />
        </div>

        <div class="card-footer">
          <div class="card-title-row">
            <div class="card-title">{{ game.title }}</div>
            <span v-if="position(index) === 0" class="selected-pill">Выбрана</span>
          </div>
          <div class="card-desc">{{ game.description }}</div>
        </div>
      </article>
    </div>

    <button
      v-if="canSelect"
      type="button"
      class="nav-arrow nav-next"
      aria-label="Следующая игра"
      @click="selectByIndex(activeIndex + 1)"
    >
      <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
        <polyline points="9 18 15 12 9 6" />
      </svg>
    </button>

    <p v-if="!canSelect" class="deck-hint">Игру выбирает хост</p>
  </main>
</template>

<style scoped>
.stage {
  position: relative;
  z-index: 10;
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
  width: 100%;
  min-height: 0;
  touch-action: pan-y;
}

.carousel-track {
  position: relative;
  width: 100%;
  height: 380px;
  display: flex;
  align-items: center;
  justify-content: center;
}

.game-card {
  position: absolute;
  width: 320px;
  height: 350px;
  border-radius: var(--r-lg);
  cursor: pointer;
  border: 1px solid var(--border);
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  padding: 18px;
  overflow: hidden;
  box-shadow:
    var(--shadow-md),
    inset 0 1px 0 rgba(255, 255, 255, 0.9);
  transition:
    transform 0.3s var(--ease-out),
    opacity 0.24s var(--ease-out),
    border-color 0.2s var(--ease-out),
    box-shadow 0.24s var(--ease-out);
}

.card-header {
  position: relative;
  z-index: 3;
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 8px;
}

.card-genre {
  background: var(--surface-3);
  border: 1px solid var(--border);
  color: var(--muted);
  font-size: 11px;
  font-weight: 500;
  padding: 4px 10px;
  border-radius: var(--r-pill);
}

.card-players {
  background: rgba(255, 255, 255, 0.86);
  border: 1px solid var(--border);
  color: var(--faint);
  font-size: 11px;
  font-weight: 500;
  padding: 4px 10px;
  border-radius: var(--r-pill);
  white-space: nowrap;
}

.card-visual {
  position: relative;
  z-index: 3;
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
  margin: 8px 0;
}

.card-footer {
  position: relative;
  z-index: 3;
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.card-title-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.card-title {
  font-size: 16px;
  font-weight: 700;
  letter-spacing: -0.01em;
  line-height: 1.25;
  color: var(--text);
}

.selected-pill {
  flex-shrink: 0;
  font-size: 10.5px;
  font-weight: 500;
  color: var(--accent-ink);
  background: var(--accent);
  padding: 2px 8px;
  border-radius: var(--r-pill);
}

.card-desc {
  font-size: 12.5px;
  font-weight: 400;
  color: var(--muted);
  line-height: 1.45;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.game-card[data-pos="0"] {
  transform: translateX(0) scale(1);
  z-index: 30;
  opacity: 1;
  border-color: rgba(255, 208, 13, 0.95);
  box-shadow:
    var(--shadow-lg),
    0 0 0 1px rgba(255, 208, 13, 0.9),
    inset 0 1px 0 rgba(255, 255, 255, 0.9);
}

.game-card[data-pos="0"]:not(.is-guest):hover {
  transform: translateX(0) translateY(-3px) scale(1.005);
  box-shadow:
    var(--shadow-lg),
    0 0 0 1px rgba(255, 208, 13, 0.9),
    0 24px 48px rgba(45, 45, 47, 0.18);
}

.game-card[data-pos="-1"] {
  transform: translateX(-296px) scale(0.84);
  z-index: 20;
  opacity: 0.82;
}

.game-card[data-pos="1"] {
  transform: translateX(296px) scale(0.84);
  z-index: 20;
  opacity: 0.82;
}

.game-card[data-pos="-1"]:not(.is-guest):hover {
  opacity: 1;
  transform: translateX(-296px) scale(0.86);
}

.game-card[data-pos="1"]:not(.is-guest):hover {
  opacity: 1;
  transform: translateX(296px) scale(0.86);
}

.game-card[data-pos="-2"] {
  transform: translateX(-460px) scale(0.72);
  z-index: 10;
  opacity: 0.52;
}

.game-card[data-pos="2"] {
  transform: translateX(460px) scale(0.72);
  z-index: 10;
  opacity: 0.52;
}

.game-card.is-guest {
  cursor: default;
}

.game-card.is-wrapping {
  opacity: 0.4 !important;
}

.anim-pop {
  transform: translateX(0) scale(0.985) !important;
}

.nav-arrow {
  position: absolute;
  top: 50%;
  transform: translateY(-50%);
  z-index: 40;
  width: 40px;
  height: 40px;
  border-radius: 50%;
  background: var(--surface);
  color: var(--text);
  border: 1px solid var(--border-strong);
  box-shadow: var(--shadow-sm);
  display: flex;
  align-items: center;
  justify-content: center;
  transition:
    background 0.16s var(--ease-out),
    border-color 0.16s var(--ease-out),
    transform 0.16s var(--ease-out);
}

.nav-arrow:hover {
  background: var(--surface-2);
  border-color: rgba(45, 45, 47, 0.24);
}

.nav-arrow:active {
  transform: translateY(-50%) scale(0.95);
}

.nav-prev {
  left: max(20px, calc(50% - 460px));
}

.nav-next {
  right: max(20px, calc(50% - 460px));
}

.deck-hint {
  position: absolute;
  bottom: 0;
  margin: 0;
  padding: 4px 12px;
  border-radius: var(--r-pill);
  background: var(--surface);
  border: 1px solid var(--border);
  color: var(--faint);
  font-size: 11.5px;
  font-weight: 500;
}

@media (max-width: 960px) {
  .game-card {
    width: 260px;
    height: 300px;
  }
  .game-card[data-pos="-1"] {
    transform: translateX(-175px) scale(0.84);
  }
  .game-card[data-pos="1"] {
    transform: translateX(175px) scale(0.84);
  }
  .nav-prev {
    left: 12px;
  }
  .nav-next {
    right: 12px;
  }
}
</style>
