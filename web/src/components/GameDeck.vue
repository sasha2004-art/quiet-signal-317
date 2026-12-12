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
  }, 420);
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
      ◀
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
          <span class="card-players">2+ ИГРОКА</span>
        </div>

        <div class="card-visual">
          <GameArtwork :game="game" />
        </div>

        <div class="card-footer">
          <div class="card-title">{{ game.title }}</div>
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
      ▶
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
  perspective: 1200px;
  touch-action: pan-y;
}

.carousel-track {
  position: relative;
  width: 100%;
  height: 410px;
  display: flex;
  align-items: center;
  justify-content: center;
}

.game-card {
  position: absolute;
  width: 340px;
  height: 365px;
  border-radius: var(--r-lg);
  cursor: pointer;
  border: 4px solid var(--ink-black);
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  padding: 22px;
  overflow: hidden;
  box-shadow:
    0 18px 34px rgba(0, 0, 0, 0.28),
    inset 0 3px 0 rgba(255, 255, 255, 0.65);
  transition:
    transform 0.62s var(--spring-card),
    opacity 0.4s ease,
    box-shadow 0.45s var(--spring-bounce),
    filter 0.4s ease;
}

.game-card::before {
  content: "";
  position: absolute;
  top: -35%;
  left: -25%;
  width: 150%;
  height: 68%;
  background: linear-gradient(
    180deg,
    rgba(255, 255, 255, 0.6) 0%,
    rgba(255, 255, 255, 0.14) 75%,
    rgba(255, 255, 255, 0) 100%
  );
  transform: rotate(-11deg);
  pointer-events: none;
  z-index: 2;
}

.game-card::after {
  content: "";
  position: absolute;
  right: -38px;
  bottom: -38px;
  width: 170px;
  height: 170px;
  border-radius: 50%;
  border: 18px solid rgba(255, 255, 255, 0.22);
  box-shadow: inset 0 0 0 12px rgba(18, 18, 18, 0.12);
  pointer-events: none;
  z-index: 1;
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
  background: var(--ink-black);
  color: #fff;
  font-size: 11px;
  font-weight: 800;
  text-transform: uppercase;
  letter-spacing: 0.08em;
  padding: 5px 11px;
  border-radius: var(--r-pill);
}

.card-players {
  background: rgba(255, 255, 255, 0.92);
  color: var(--ink-black);
  font-size: 12px;
  font-weight: 900;
  padding: 4px 10px;
  border: 2px solid var(--ink-black);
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
  margin: 10px 0;
}

.card-footer {
  position: relative;
  z-index: 3;
  background: rgba(255, 255, 255, 0.93);
  border: 2.5px solid var(--ink-black);
  border-radius: 16px;
  padding: 12px 14px;
  box-shadow: 0 4px 0 var(--ink-black);
}

.card-title {
  font-size: 19px;
  font-weight: 900;
  letter-spacing: -0.02em;
  line-height: 1.15;
  margin-bottom: 4px;
}

.card-desc {
  font-size: 12px;
  font-weight: 700;
  color: #333;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.game-card[data-pos="0"] {
  transform: translateX(0) scale(1) rotate(0deg);
  z-index: 30;
  opacity: 1;
  filter: brightness(1);
  box-shadow:
    0 26px 46px rgba(0, 0, 0, 0.36),
    0 0 0 5px #fff,
    inset 0 4px 0 rgba(255, 255, 255, 0.82);
}

.game-card[data-pos="0"]:hover {
  transform: translateX(0) translateY(-10px) scale(1.035);
}

.game-card[data-pos="0"]:active {
  transform: translateX(0) translateY(-2px) scale(0.97);
}

.game-card[data-pos="-1"] {
  transform: translateX(-238px) translateY(4px) scale(0.81) rotate(-2.2deg);
  z-index: 20;
  opacity: 0.97;
  filter: brightness(0.95);
}

.game-card[data-pos="1"] {
  transform: translateX(238px) translateY(4px) scale(0.81) rotate(2.2deg);
  z-index: 20;
  opacity: 0.97;
  filter: brightness(0.95);
}

.game-card[data-pos="-2"] {
  transform: translateX(-418px) translateY(10px) scale(0.64) rotate(-4deg);
  z-index: 10;
  opacity: 0.88;
  filter: brightness(0.88);
}

.game-card[data-pos="2"] {
  transform: translateX(418px) translateY(10px) scale(0.64) rotate(4deg);
  z-index: 10;
  opacity: 0.88;
  filter: brightness(0.88);
}

.game-card.is-wrapping {
  opacity: 0.4 !important;
}

.game-card.is-guest {
  cursor: default;
}

@keyframes popSquash {
  0% {
    transform: scale(1);
  }
  30% {
    transform: scale(1.13, 0.89);
  }
  60% {
    transform: scale(0.95, 1.06);
  }
  100% {
    transform: scale(1);
  }
}

.anim-pop {
  animation: popSquash 0.42s var(--spring-bounce);
}

.nav-arrow {
  position: absolute;
  top: 46%;
  z-index: 40;
  width: 52px;
  height: 52px;
  border-radius: 50%;
  background: #fff;
  border: 3px solid var(--ink-black);
  box-shadow: 0 6px 0 var(--ink-black);
  font-size: 20px;
  font-weight: 900;
  transition:
    transform 0.3s var(--spring-bounce),
    box-shadow 0.2s ease;
}

.nav-arrow:hover {
  background: #fff9d6;
  transform: translateY(-4px) scale(1.1);
  box-shadow: 0 9px 0 var(--ink-black);
}

.nav-arrow:active {
  transform: translateY(3px) scale(0.9);
  box-shadow: 0 2px 0 var(--ink-black);
}

.nav-prev {
  left: max(20px, calc(50% - 560px));
}

.nav-next {
  right: max(20px, calc(50% - 560px));
}

.deck-hint {
  position: absolute;
  bottom: 4px;
  margin: 0;
  padding: 4px 12px;
  border-radius: var(--r-pill);
  background: rgba(255, 255, 255, 0.75);
  font-size: 11px;
  font-weight: 800;
}

@media (max-width: 960px) {
  .game-card {
    width: 260px;
    height: 290px;
  }
  .game-card[data-pos="-1"] {
    transform: translateX(-165px) scale(0.8) rotate(-2deg);
  }
  .game-card[data-pos="1"] {
    transform: translateX(165px) scale(0.8) rotate(2deg);
  }
  .nav-prev {
    left: 8px;
  }
  .nav-next {
    right: 8px;
  }
}

@media (max-width: 768px) {
  .stage {
    height: 380px;
    perspective: 800px;
    margin-top: 10px;
  }
  .carousel-track {
    height: 100%;
  }
  .game-card {
    width: 240px;
    height: 320px;
    padding: 16px;
  }
  .game-card[data-pos="-1"] {
    transform: translateX(-140px) scale(0.75) rotate(-4deg);
  }
  .game-card[data-pos="1"] {
    transform: translateX(140px) scale(0.75) rotate(4deg);
  }
  .game-card[data-pos="-2"],
  .game-card[data-pos="2"] {
    opacity: 0;
    pointer-events: none;
  }
  .nav-arrow {
    display: none;
  }
  .card-title {
    font-size: 17px;
  }
  .card-desc {
    font-size: 11px;
  }
}
</style>
