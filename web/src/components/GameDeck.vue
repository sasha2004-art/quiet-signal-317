<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from "vue";
import type { Game } from "../api/types";
import GameArtwork from "./GameArtwork.vue";
import GBox from "./gravity/GBox.vue";
import GButton from "./gravity/GButton.vue";
import GCard from "./gravity/GCard.vue";
import GFlex from "./gravity/GFlex.vue";
import GIcon from "./gravity/GIcon.vue";
import GLabel from "./gravity/GLabel.vue";
import GSkeleton from "./gravity/GSkeleton.vue";
import GText from "./gravity/GText.vue";

const props = defineProps<{
  games: readonly Game[];
  activeId: string | null;
  canSelect: boolean;
  votes?: Record<string, number>;
  myVote?: string | null;
  canVote?: boolean;
}>();

const emit = defineEmits<{
  select: [gameId: string];
  vote: [gameId: string];
}>();

function voteCount(gameId: string): number {
  return props.votes?.[gameId] ?? 0;
}

function voteWord(count: number): string {
  const mod10 = count % 10;
  const mod100 = count % 100;
  if (mod10 === 1 && mod100 !== 11) return "голос";
  if (mod10 >= 2 && mod10 <= 4 && (mod100 < 12 || mod100 > 14)) return "голоса";
  return "голосов";
}

const activeIndex = computed(() => {
  const idx = props.games.findIndex((game) => game.id === props.activeId);
  return idx >= 0 ? idx : 0;
});

/*
 * Позиция карточек считается от focusIndex: у хоста он совпадает с выбранной
 * игрой, гость может пролистать каталог, не меняя выбор.
 */
const focusIndex = ref(0);

watch(
  activeIndex,
  (index) => {
    focusIndex.value = index;
  },
  { immediate: true }
);

watch(
  () => props.games.map((game) => game.id).join(","),
  () => {
    focusIndex.value = activeIndex.value;
  }
);

function position(index: number): number {
  const total = props.games.length;
  if (total === 0) return 0;
  let diff = (index - focusIndex.value) % total;
  if (diff > total / 2) diff -= total;
  if (diff < -total / 2) diff += total;
  return diff;
}

let wheelLock = false;
let touchStartX = 0;
let touchStartY = 0;
let isSwiping = false;

function moveTo(index: number) {
  const total = props.games.length;
  if (total === 0) return;
  const wrapped = ((index % total) + total) % total;
  focusIndex.value = wrapped;

  if (!props.canSelect) return;
  const game = props.games[wrapped];
  if (!game || game.id === props.activeId) return;
  emit("select", game.id);
}

function step(direction: number) {
  if (props.games.length < 2) return;
  moveTo(focusIndex.value + direction);
}

function onCardClick(game: Game) {
  if (!props.canSelect) return;
  const index = props.games.indexOf(game);
  if (index >= 0) moveTo(index);
}

function cardProps(game: Game) {
  return props.canSelect ? { onClick: () => onCardClick(game) } : {};
}

function onWheel(event: WheelEvent) {
  if (wheelLock || props.games.length < 2) return;
  if (Math.abs(event.deltaY) < 16 && Math.abs(event.deltaX) < 16) return;
  wheelLock = true;
  step((event.deltaY || event.deltaX) > 0 ? 1 : -1);
  window.setTimeout(() => {
    wheelLock = false;
  }, 240);
}

function onTouchStart(event: TouchEvent) {
  if (event.touches.length !== 1) return;
  const touch = event.touches[0];
  if (!touch) return;
  touchStartX = touch.clientX;
  touchStartY = touch.clientY;
  isSwiping = false;
}

function onTouchMove(event: TouchEvent) {
  if (event.touches.length !== 1) return;
  const touch = event.touches[0];
  if (!touch) return;
  const dx = touch.clientX - touchStartX;
  const dy = touch.clientY - touchStartY;
  if (!isSwiping && Math.abs(dx) > Math.abs(dy) * 1.2 && Math.abs(dx) > 10) {
    isSwiping = true;
  }
}

function onTouchEnd(event: TouchEvent) {
  if (!isSwiping) return;
  const touch = event.changedTouches[0];
  if (!touch) return;
  const dx = touch.clientX - touchStartX;
  if (Math.abs(dx) > 40) {
    step(dx < 0 ? 1 : -1);
  }
  isSwiping = false;
}

function onKey(event: KeyboardEvent) {
  if (props.games.length < 2) return;
  const target = event.target as HTMLElement | null;
  if (
    target &&
    (target.tagName === "INPUT" ||
      target.tagName === "TEXTAREA" ||
      target.isContentEditable ||
      target.closest('[role="dialog"]'))
  ) {
    return;
  }
  if (document.querySelector('[role="dialog"]')) return;
  if (event.key === "ArrowLeft") {
    event.preventDefault();
    step(-1);
  }
  if (event.key === "ArrowRight") {
    event.preventDefault();
    step(1);
  }
}

onMounted(() => window.addEventListener("keydown", onKey));
onBeforeUnmount(() => {
  window.removeEventListener("keydown", onKey);
});
</script>

<template>
  <section
    class="stage"
    @wheel.passive="onWheel"
    @touchstart.passive="onTouchStart"
    @touchmove.passive="onTouchMove"
    @touchend.passive="onTouchEnd"
  >
    <div class="deck">
      <div v-if="games.length === 0" class="deck-track" aria-hidden="true">
        <div v-for="n in 3" :key="n" class="deck-card" :data-pos="n - 2">
          <GCard
            view="outlined"
            size="m"
            style="--g-card-background-color: var(--app-surface); --g-card-border-color: var(--app-border); --g-card-border-radius: var(--deck-card-radius);"
          >
            <GFlex direction="column" gap="spacing-3" padding="spacing-4">
              <GFlex alignItems="center" justifyContent="space-between" gap="spacing-2">
                <GSkeleton variant="text" width="72px" />
                <GSkeleton variant="text" width="56px" />
              </GFlex>

              <GBox
                alignSelf="center"
                :width="{ xs: 120, m: 140, l: 160 }"
                :height="{ xs: 120, m: 140, l: 160 }"
                borderRadius="var(--g-border-radius-l)"
                overflow="hidden"
              >
                <GSkeleton variant="rect" width="100%" height="100%" />
              </GBox>

              <GFlex direction="column" gap="spacing-1">
                <GSkeleton variant="text" width="68%" />
                <GSkeleton variant="text" width="100%" />
                <GSkeleton variant="text" width="48%" />
              </GFlex>
            </GFlex>
          </GCard>
        </div>
      </div>

      <div v-else class="deck-track" role="radiogroup" aria-label="Каталог игр">
        <div
          v-for="(game, index) in games"
          :key="game.id"
          class="deck-card"
          :class="{ 'is-selectable': canSelect }"
          :data-pos="position(index)"
          :data-testid="`game-card-${game.id}`"
        >
          <GCard
            type="selection"
            size="m"
            :selected="game.id === activeId"
            :aria-label="game.title"
            v-bind="cardProps(game)"
            style="--g-card-background-color: var(--app-surface); --g-card-border-color: var(--app-border); --g-card-border-radius: var(--deck-card-radius);"
          >
            <GFlex direction="column" gap="spacing-3" padding="spacing-4">
              <GFlex alignItems="center" justifyContent="space-between" gap="spacing-2">
                <GLabel theme="normal" size="xs">{{ game.genres[0] ?? "Игра" }}</GLabel>
                <GFlex alignItems="center" gap="spacing-1">
                  <span
                    v-if="voteCount(game.id) > 0"
                    :data-testid="`votes-${game.id}`"
                  >
                    <GLabel theme="success" size="xs">
                      {{ voteCount(game.id) }} {{ voteWord(voteCount(game.id)) }}
                    </GLabel>
                  </span>
                  <GLabel theme="normal" size="xs">2+ игрока</GLabel>
                </GFlex>
              </GFlex>

              <GBox
                alignSelf="center"
                :width="{ xs: 120, m: 140, l: 160 }"
                :height="{ xs: 120, m: 140, l: 160 }"
                borderRadius="var(--g-border-radius-l)"
                overflow="hidden"
                style="background: var(--g-color-base-generic); box-shadow: 0 10px 24px var(--g-color-sfx-shadow);"
              >
                <GameArtwork :game="game" />
              </GBox>

              <GFlex direction="column" gap="spacing-1" style="min-width: 0;">
                <GFlex
                  alignItems="center"
                  justifyContent="space-between"
                  gap="spacing-2"
                  style="min-width: 0;"
                >
                  <GText
                    as="h3"
                    variant="subheader-2"
                    :ellipsis="true"
                    style="min-width: 0;"
                  >
                    {{ game.title }}
                  </GText>
                  <GLabel
                    v-if="game.id === activeId"
                    theme="warning"
                    size="xs"
                    style="flex-shrink: 0;"
                  >
                    Выбрана
                  </GLabel>
                </GFlex>

                <div class="deck-card__desc">
                  <GText as="p" variant="body-1" color="secondary">
                    {{ game.description }}
                  </GText>
                </div>

                <GButton
                  v-if="canVote && position(index) === 0"
                  view="outlined"
                  size="s"
                  :disabled="myVote === game.id"
                  :data-testid="`vote-${game.id}`"
                  @click.stop="emit('vote', game.id)"
                >
                  {{ myVote === game.id ? "Мой голос" : "Голосовать" }}
                </GButton>
              </GFlex>
            </GFlex>
          </GCard>
        </div>
      </div>

      <div v-if="games.length > 1" class="deck-arrow deck-arrow_prev">
        <GButton
          view="normal"
          size="l"
          pin="circle-circle"
          aria-label="Предыдущая игра"
          @click="step(-1)"
        >
          <GIcon name="chevron-left" :size="20" />
        </GButton>
      </div>

      <div v-if="games.length > 1" class="deck-arrow deck-arrow_next">
        <GButton
          view="normal"
          size="l"
          pin="circle-circle"
          aria-label="Следующая игра"
          @click="step(1)"
        >
          <GIcon name="chevron-right" :size="20" />
        </GButton>
      </div>
    </div>

    <GFlex
      v-if="games.length > 0"
      alignItems="center"
      justifyContent="center"
      gap="spacing-2"
      wrap="wrap"
      aria-live="polite"
    >
      <GText variant="body-1" color="hint">
        {{ focusIndex + 1 }} из {{ games.length }}
      </GText>
      <GText v-if="canVote" variant="body-1" color="hint">
        · Голосуйте за игру — хост увидит
      </GText>
      <GText v-else-if="!canSelect" variant="body-1" color="hint">· Игру выбирает хост</GText>
      <GText v-else variant="body-1" color="hint">· Гости могут голосовать</GText>
    </GFlex>
  </section>
</template>

<style scoped>
.stage {
  --deck-height: 370px;

  position: relative;
  z-index: 10;
  flex: 1 1 auto;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: var(--g-spacing-2);
  min-width: 0;
  min-height: calc(var(--deck-height) + var(--g-spacing-8));
  touch-action: pan-y;
}

.deck {
  --deck-card-width: 320px;
  --deck-card-radius: var(--g-border-radius-l);
  --deck-offset: 280px;

  position: relative;
  width: 100%;
  height: var(--deck-height);
  overflow: hidden;
}

.deck-track {
  position: absolute;
  inset: 0;
  perspective: 1400px;
  perspective-origin: 50% 45%;
}

.deck-card {
  --deck-x: 0px;
  --deck-z: -420px;
  --deck-rotate: 0deg;
  --deck-scale: 0.78;

  position: absolute;
  top: 50%;
  left: 50%;
  width: var(--deck-card-width);
  z-index: 0;
  opacity: 0;
  visibility: hidden;
  pointer-events: none;
  transform: translate(-50%, -50%) translateX(var(--deck-x)) translateZ(var(--deck-z))
    rotateY(var(--deck-rotate)) scale(var(--deck-scale));
  transform-origin: center center;
  transition:
    transform 460ms cubic-bezier(0.22, 0.61, 0.36, 1),
    opacity 320ms ease,
    box-shadow 320ms ease;
  border-radius: var(--deck-card-radius);
  box-shadow: 0 6px 18px var(--g-color-sfx-shadow);
  will-change: transform, opacity;
  backface-visibility: hidden;
}

.deck-card[data-pos="0"] {
  --deck-x: 0px;
  --deck-z: 40px;
  --deck-rotate: 0deg;
  --deck-scale: 1;

  z-index: 30;
  opacity: 1;
  visibility: visible;
  pointer-events: auto;
  box-shadow: 0 10px 28px var(--g-color-sfx-shadow);
}

.deck-card[data-pos="-1"],
.deck-card[data-pos="1"] {
  --deck-z: -110px;
  --deck-scale: 0.9;

  z-index: 20;
  opacity: 0.8;
  visibility: visible;
  pointer-events: auto;
}

.deck-card[data-pos="-1"] {
  --deck-x: calc(var(--deck-offset) * -1);
  --deck-rotate: 26deg;
}

.deck-card[data-pos="1"] {
  --deck-x: var(--deck-offset);
  --deck-rotate: -26deg;
}

.deck-card[data-pos="-2"],
.deck-card[data-pos="2"] {
  --deck-z: -240px;
  --deck-scale: 0.84;

  z-index: 10;
  opacity: 0.35;
  visibility: visible;
  pointer-events: none;
}

.deck-card[data-pos="-2"] {
  --deck-x: calc(var(--deck-offset) * -1.72);
  --deck-rotate: 32deg;
}

.deck-card[data-pos="2"] {
  --deck-x: calc(var(--deck-offset) * 1.72);
  --deck-rotate: -32deg;
}

.deck-card.is-selectable[data-pos="0"]:hover {
  --deck-z: 64px;
}

.deck-card.is-selectable[data-pos="-1"]:hover,
.deck-card.is-selectable[data-pos="1"]:hover {
  opacity: 1;
}

.deck-arrow {
  position: absolute;
  top: 50%;
  z-index: 40;
  transform: translateY(-50%);
}

.deck-arrow_prev {
  left: var(--g-spacing-4);
}

.deck-arrow_next {
  right: var(--g-spacing-4);
}

.deck-card__desc {
  min-height: calc(var(--g-text-body-1-line-height) * 2);
}

.deck-card__desc :deep(p) {
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

@media (max-width: 1100px) {
  .stage {
    --deck-height: 350px;
  }

  .deck {
    --deck-card-width: 300px;
    --deck-offset: 250px;
  }

  .deck-arrow_prev {
    left: var(--g-spacing-2);
  }

  .deck-arrow_next {
    right: var(--g-spacing-2);
  }
}

@media (max-width: 900px) {
  .stage {
    --deck-height: 340px;
  }

  .deck {
    --deck-card-width: 280px;
    --deck-offset: 225px;
  }
}

@media (max-width: 640px) {
  .stage {
    --deck-height: 320px;
  }

  .deck {
    --deck-card-width: 260px;
    --deck-offset: 200px;
  }

  .deck-arrow {
    display: none;
  }
}

@media (max-width: 400px) {
  .stage {
    --deck-height: 312px;
  }

  .deck {
    --deck-card-width: 248px;
    --deck-offset: 186px;
  }
}

@media (prefers-reduced-motion: reduce) {
  .deck-card {
    transition: none;
  }
}
</style>
